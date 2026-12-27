
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/akashverma712/faultline/internal/agent"
	"github.com/akashverma712/faultline/internal/api"
	"github.com/akashverma712/faultline/internal/database"
	"github.com/akashverma712/faultline/internal/experiment"
	"github.com/akashverma712/faultline/internal/job"
)

func main() {
	ctx := context.Background()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := database.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	if err := database.RunMigrations(ctx, db); err != nil {
		log.Fatal("Database migrations failed:", err)
	}

	jobStore := job.NewStore(db)
	experimentStore := experiment.NewStore(db)
	agentStore := agent.NewStore(db)

	router := api.NewRouter(experimentStore, agentStore, jobStore)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("FAULTLINE CONTROL PLANE")
	log.Println("Server running on http://localhost:" + port)

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal("Server failed:", err)
	}
}
