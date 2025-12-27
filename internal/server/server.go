package server

import (
	"context"
	"encoding/json"
	"log"
	"monolog/internal/ai"
	"monolog/internal/db"
	"monolog/internal/views"
	"net/http"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type App struct {
	DB *gorm.DB
	AI *ai.Client
}

func (a *App) getTodayEntry() (*db.Entry, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	var entry db.Entry
	err := a.DB.Where("created_at >= ? AND created_at < ?", startOfDay, endOfDay).First(&entry).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &entry, nil
}

func (a *App) HandleIndex(w http.ResponseWriter, r *http.Request) {
	todayEntry, _ := a.getTodayEntry()
	
	var history []db.Entry
	// Fetch history excluding today's entry if it exists
	query := a.DB.Order("created_at desc")
	if todayEntry != nil {
		query = query.Where("id != ?", todayEntry.ID)
	}
	query.Find(&history)

	dateStr := time.Now().Format("Monday, January 02, 2006")
	views.Layout(views.Index(dateStr, todayEntry, history)).Render(r.Context(), w)
}

func (a *App) HandleAdd(w http.ResponseWriter, r *http.Request) {
	bad := r.FormValue("bad")
	good := r.FormValue("good")
	tomorrow := r.FormValue("tomorrow")

	todayEntry, err := a.getTodayEntry()
	if err != nil {
		http.Error(w, "DB Error", http.StatusInternalServerError)
		return
	}

	var entryID uuid.UUID

	if todayEntry != nil {
		// Update existing
		todayEntry.BadThing = bad
		todayEntry.GoodThing = good
		todayEntry.Tomorrow = tomorrow
		todayEntry.Status = "pending" // Reset status to trigger AI again
		todayEntry.AiComment = ""     // Clear old comment
		
		if err := a.DB.Save(todayEntry).Error; err != nil {
			http.Error(w, "DB Error", http.StatusInternalServerError)
			return
		}
		entryID = todayEntry.ID
	} else {
		// Create new
		newEntry := db.Entry{
			ID:        uuid.New(),
			BadThing:  bad,
			GoodThing: good,
			Tomorrow:  tomorrow,
			Status:    "pending",
		}
		if err := a.DB.Create(&newEntry).Error; err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		entryID = newEntry.ID
	}

	go a.ProcessFeedback(entryID)

	// Since we are reloading the page (hx-swap="none" + reload), we don't strictly need to render the card,
	// but it's good practice to return 200 OK.
	w.WriteHeader(http.StatusOK)
}

func (a *App) HandleStatus(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		http.Error(w, "Missing ID", http.StatusBadRequest)
		return
	}
	
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var entry db.Entry
	if err := a.DB.First(&entry, id).Error; err != nil {
		http.Error(w, "Entry not found", http.StatusNotFound)
		return
	}

	views.EntryCard(entry).Render(r.Context(), w)
}

func (a *App) HandleStatusRaw(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		http.Error(w, "Missing ID", http.StatusBadRequest)
		return
	}
	
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var entry db.Entry
	if err := a.DB.First(&entry, id).Error; err != nil {
		http.Error(w, "Entry not found", http.StatusNotFound)
		return
	}

	if entry.Status == "pending" {
		w.Write([]byte("AI is thinking..."))
	} else if entry.Status == "failed" {
		w.Write([]byte("AI generation failed: " + entry.ErrorMessage))
	} else {
		w.Header().Set("HX-Retarget", "closest .ai-feedback")
		w.Header().Set("HX-Reswap", "innerHTML")
		// Return the full block to replace the loading div
		w.Write([]byte("<h3>Today's Partner Feedback</h3><p><em>" + entry.AiComment + "</em></p>"))
	}
}

func (a *App) HandleMagicFill(w http.ResponseWriter, r *http.Request) {
	if a.AI == nil {
		http.Error(w, "AI features are disabled", http.StatusServiceUnavailable)
		return
	}
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("audio")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	audioData := make([]byte, header.Size)
	_, err = file.Read(audioData)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	result, err := a.AI.MagicFill(r.Context(), audioData, header.Header.Get("Content-Type"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (a *App) ProcessFeedback(id uuid.UUID) {
	if a.AI == nil {
		return
	}
	var entry db.Entry
	if err := a.DB.First(&entry, id).Error; err != nil {
		return
	}

	comment, err := a.AI.GenerateComment(context.Background(), entry)
	if err != nil {
		log.Printf("AI error for %s: %v", id, err)
		a.DB.Model(&entry).Updates(db.Entry{
			Status:       "failed",
			ErrorMessage: err.Error(),
		})
		return
	}

	a.DB.Model(&entry).Updates(db.Entry{
		Status:    "completed",
		AiComment: comment,
	})
}

func (a *App) RecoverPendingTasks() {
	var pendings []db.Entry
	a.DB.Where("status = ?", "pending").Find(&pendings)
	if len(pendings) > 0 {
		log.Printf("Recovering %d pending tasks", len(pendings))
	}
	for _, e := range pendings {
		log.Printf("Recovering entry: %s", e.ID)
		go a.ProcessFeedback(e.ID)
	}
}
