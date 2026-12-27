
package main

import (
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

	client := agent.NewClient(controlPlane)

	log.Println("FAULTLINE LINUX AGENT STARTING")
	log.Println("Connecting to Control Plane:", controlPlane)

	id, err := client.Register()
	if err != nil {
		log.Fatal("Agent registration failed:", err)
	}

	log.Println("Agent registered successfully:", id)

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)

	log.Println("Heartbeat monitoring started")

	for {
		select {
		case <-ticker.C:
			if err := client.Heartbeat(id); err != nil {
				log.Println("Heartbeat failed:", err)
				continue
			}

			log.Println("Heartbeat sent successfully")

		case sig := <-signals:
			log.Println("Shutdown signal received:", sig)
			log.Println("FAULTLINE AGENT STOPPED")
			return
		}
	}
}
