Project Specification: Monolog (v3.1)
1. Overview
Monolog is an E Ink-optimized journaling application designed to enforce the "Three-Line Diary" habit. It features "Voice Magic Fill" for instant voice-to-text structuring and utilizes a Robust Async Architecture (DB State Pattern) to ensure AI feedback is generated reliably without external message queues, even across server restarts.

2. Core Features
Voice Magic Fill (Synchronous): User speaks, AI instantly categorizes speech into "Bad", "Good", and "Tomorrow" fields on the UI.

AI Partner Feedback (Asynchronous): After submission, AI analyzes the entry and appends a supportive comment in the background.

Self-Healing System: Automatically recovers interrupted tasks upon application startup.

3. Technology Stack
Core: Go 1.23+ (Goroutines for concurrency)

Web: net/http + templ + htmx

AI: Google Gemini 1.5 Flash

Database: PostgreSQL (Production) / SQLite (Dev)

Infrastructure: Dokku (Single Container)

4. Database Schema & State Machine
The status column is critical for controlling the async workflow and recovery.

SQL

CREATE TABLE entries (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- User Inputs (The Three Lines)
    bad_thing TEXT,
    good_thing TEXT,
    tomorrow TEXT,
    
    -- AI Output
    ai_comment TEXT,
    
    -- State Management
    status VARCHAR(20) NOT NULL DEFAULT 'pending', 
    -- 'pending': Saved to DB, waiting for AI.
    -- 'completed': AI feedback generated successfully.
    -- 'failed': AI generation failed (for retry logic).
    
    error_message TEXT -- To store API errors if failed
);
5. Async Architecture (The DB State Pattern)
Instead of Redis, we use the Database as the "Job Queue" and Go's native concurrency.

5.1. Submission Flow (Happy Path)
Request: User submits the form (POST /add).

Persistence: Main thread saves the entry to DB with status = 'pending'.

Trigger: Main thread immediately launches a Goroutine: go processFeedback(entryID).

Response: Server returns the HTML card immediately to the user (showing "Processing..." state).

Background Work:

Goroutine fetches entry by ID.

Calls Gemini API.

Updates DB: sets ai_comment and changes status to 'completed'.

5.2. Recovery Flow (Self-Healing)
Scenario: The server crashes or is re-deployed via Dokku while a Goroutine is running (leaving an entry as 'pending').

Resolution: On application startup (main() function):

Query DB for all records where status = 'pending'.

Loop through them and re-launch go processFeedback(id) for each.

Log: "Recovered X pending tasks."

6. API & Implementation Details
6.1. Main Loop (main.go)
Go

func main() {
    db := connectDB()
    
    // 1. RECOVERY SEQUENCE
    // Before accepting traffic, pick up dropped tasks.
    go recoverPendingTasks(db)

    // 2. SERVER START
    http.HandleFunc("/add", handleAdd(db))
    // ... other routes
    http.ListenAndServe(":8080", nil)
}

func recoverPendingTasks(db *gorm.DB) {
    var pendings []Entry
    db.Where("status = ?", "pending").Find(&pendings)
    for _, e := range pendings {
        log.Printf("Recovering entry: %s", e.ID)
        go processFeedback(db, e.ID) // Re-launch Goroutine
    }
}
6.2. Submission Handler (POST /add)
Go

func handleAdd(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // 1. Parse Form & Create Struct
        entry := Entry{
            ID: uuid.New(),
            BadThing: r.FormValue("bad"),
            GoodThing: r.FormValue("good"),
            Tomorrow: r.FormValue("tomorrow"),
            Status: "pending", // <--- IMPORTANT
        }
        
        // 2. Commit to DB (Synchronous Safety)
        if err := db.Create(&entry).Error; err != nil {
            http.Error(w, "DB Error", 500)
            return
        }

        // 3. Fire Goroutine (Fire-and-Forget)
        go processFeedback(db, entry.ID)

        // 4. Render UI immediately
        views.EntryCard(entry).Render(r.Context(), w)
    }
}
6.3. Background Worker (processFeedback)
Go

func processFeedback(db *gorm.DB, id uuid.UUID) {
    // 1. Fetch Data
    var entry Entry
    if err := db.First(&entry, id).Error; err != nil {
        return
    }

    // 2. Call AI
    comment, err := geminiClient.GenerateComment(entry)
    
    // 3. State Update
    if err != nil {
        db.Model(&entry).Updates(Entry{
            Status: "failed", 
            ErrorMessage: err.Error(),
        })
    } else {
        db.Model(&entry).Updates(Entry{
            Status: "completed", 
            AiComment: comment,
        })
    }
}
7. AI Prompt Engineering
For Voice Magic Fill (Synchronous)
Input: Audio File

Output: JSON { "bad_thing": "...", "good_thing": "...", "tomorrow": "..." }

Directive: "Transcribe and strictly categorize the user's speech into these three fields. Do not summarize; preserve the user's details."

For Feedback Generation (Asynchronous)
Input: The three text fields.

Output: JSON { "comment": "..." }

Directive: "Read the user's Three-Line Diary. Provide a short, warm, and insightful comment that validates their feelings and encourages their tomorrow's goal."

8. Deployment Strategy
Dokku Config:

Set GEMINI_API_KEY.

Link Postgres plugin.

Enable Let's Encrypt (SSL).

Process Model: Single web process. No separate worker process is needed due to the DB State Pattern described in Section 5.
