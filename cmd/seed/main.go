package main

import (
	"log"
	"monolog/internal/db"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	database, err := db.InitDB()
	if err != nil {
		log.Fatalf("Failed to init DB: %v", err)
	}

	entries := []db.Entry{
		{
			ID:        uuid.New(),
			CreatedAt: time.Now().AddDate(0, 0, -1), // Yesterday
			BadThing:  "Stuck in traffic for an hour.",
			GoodThing: "Finished a good book.",
			Tomorrow:  "Wake up early for a run.",
			AiComment: "It's great you found solace in reading despite the commute. A morning run sounds like a refreshing start!",
			Status:    "completed",
		},
		{
			ID:        uuid.New(),
			CreatedAt: time.Now().AddDate(0, 0, -2), // 2 days ago
			BadThing:  "Felt unproductive at work.",
			GoodThing: "Cooked a healthy dinner.",
			Tomorrow:  "Focus on one big task.",
			AiComment: "Nourishing your body is a huge win. Tackling one big thing tomorrow is a perfect strategy for focus.",
			Status:    "completed",
		},
		{
			ID:        uuid.New(),
			CreatedAt: time.Now().AddDate(0, 0, -5), // 5 days ago
			BadThing:  "Argued with a friend.",
			GoodThing: "Saw a beautiful sunset.",
			Tomorrow:  "Call friend to apologize.",
			AiComment: "Sunsets remind us that days end beautifully. Reaching out to your friend shows great maturity and care.",
			Status:    "completed",
		},
	}

	for _, e := range entries {
		if err := database.Create(&e).Error; err != nil {
			log.Printf("Error creating entry: %v", err)
		} else {
			log.Printf("Created entry for %s", e.CreatedAt.Format("2006-01-02"))
		}
	}
}
