
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/akashverma712/faultline/internal/api"
	"github.com/akashverma712/faultline/internal/database"
	"github.com/akashverma712/faultline/internal/experiment"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	ctx := context.Background()

	db, err := database.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Connected to PostgreSQL")

	migrationCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := database.RunMigrations(migrationCtx, db); err != nil {
		log.Fatal(err)
	}

	log.Println("Database migrations completed")

	store := experiment.NewStore(db)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           api.NewRouter(store),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("FAULTLINE CONTROL PLANE")
	log.Println("Server running on http://localhost:8080")

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
