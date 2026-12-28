package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/akashverma712/faultline/internal/agent"
)

func main() {

	controlPlane := os.Getenv("CONTROL_PLANE_URL")

	if controlPlane == "" {
		controlPlane = "http://localhost:8080"
	}

	log.Println("FAULTLINE LINUX AGENT STARTING")
	log.Println("Connecting to Control Plane:", controlPlane)

	client := agent.NewClient(controlPlane)

	// Register Agent
	id, err := client.Register()
	if err != nil {
		log.Fatal("Agent registration failed:", err)
	}

	log.Println("Agent registered successfully:", id)

	// Graceful shutdown context
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Initialize Executor
	executor := agent.NewExecutor()

	// Initialize Worker
	worker := agent.NewWorker(
		client,
		executor,
		id,
	)

	// Start Worker
	go worker.Run(ctx)

	log.Println("FAULTLINE WORKER STARTED")
	log.Println("Job polling interval: 3 seconds")

	// Heartbeat
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	log.Println("Heartbeat monitoring started")

	for {
		select {

		case <-ctx.Done():
			log.Println("Shutdown signal received")
			log.Println("Stopping Faultline Agent...")
			log.Println("FAULTLINE AGENT STOPPED")
			return

		case <-ticker.C:

			if err := client.Heartbeat(id); err != nil {
				log.Println("Heartbeat failed:", err)
				continue
			}

			log.Println("Heartbeat sent successfully")
		}
	}
}
