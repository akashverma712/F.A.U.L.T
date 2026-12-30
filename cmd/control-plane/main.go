package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/akashverma712/faultline/internal/agent"
	"github.com/akashverma712/faultline/internal/api"
	"github.com/akashverma712/faultline/internal/coordination"
	"github.com/akashverma712/faultline/internal/database"
	"github.com/akashverma712/faultline/internal/experiment"
	"github.com/akashverma712/faultline/internal/fault"
	"github.com/akashverma712/faultline/internal/job"
	"github.com/akashverma712/faultline/internal/remote"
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

	if err := db.PingContext(ctx); err != nil {
		log.Fatal("Database ping failed:", err)
	}

	jobStore := job.NewStore(db)
	experimentStore := experiment.NewStore(db)
	agentStore := agent.NewStore(db)

	recoveryStore := fault.NewRecoveryStore(db)
	recoveryManager := fault.NewRecoveryManager(recoveryStore)

	var recoveryExecutor fault.RecoveryFunc

	ansibleInventory := os.Getenv("ANSIBLE_INVENTORY")
	ansiblePlaybook := os.Getenv("ANSIBLE_RECOVERY_PLAYBOOK")

	if ansibleInventory != "" && ansiblePlaybook != "" {
		ansibleRunner := &remote.AnsibleRunner{
			Inventory: ansibleInventory,
			Playbook:  ansiblePlaybook,
			Binary:    os.Getenv("ANSIBLE_BINARY"),
			Timeout:   5 * time.Minute,
		}

		recoveryExecutor = func(
			recoveryCtx context.Context,
			recovery fault.Recovery,
		) error {
			log.Printf(
				"Starting Ansible recovery: id=%s target=%s",
				recovery.ID,
				recovery.Target,
			)

			result, err := ansibleRunner.Execute(
				recoveryCtx,
				recovery.Target,
			)

			if err != nil {
				if result != nil {
					log.Printf(
						"Ansible recovery output: %s",
						result.Output,
					)
				}

				return fmt.Errorf(
					"ansible recovery failed for target %s: %w",
					recovery.Target,
					err,
				)
			}

			log.Printf(
				"Ansible recovery completed: id=%s duration=%s",
				recovery.ID,
				result.Duration,
			)

			return nil
		}

		log.Println("Ansible recovery executor configured")
	} else {
		log.Println(
			"WARNING: Ansible recovery executor disabled; " +
				"set ANSIBLE_INVENTORY and ANSIBLE_RECOVERY_PLAYBOOK",
		)
	}

	recoveryHandler := fault.NewRecoveryHandler(
		recoveryManager,
		recoveryExecutor,
	)

	scheduler := coordination.NewScheduler(
		agentStore,
		jobStore,
	)

	schedulerCtx, stopScheduler := context.WithCancel(ctx)

	go scheduler.Run(schedulerCtx, 10*time.Second)

	router := api.NewRouter(
		experimentStore,
		agentStore,
		jobStore,
		recoveryHandler,
	)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Println("FAULTLINE CONTROL PLANE")
		log.Println("Server running on http://localhost:" + port)

		serverErrors <- server.ListenAndServe()
	}()

	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			stopScheduler()
			log.Fatal("Server failed:", err)
		}

	case <-shutdownCtx.Done():
		log.Println("Shutdown signal received")

		stopScheduler()

		timeoutCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(timeoutCtx); err != nil {
			log.Println("Graceful shutdown failed:", err)

			if closeErr := server.Close(); closeErr != nil {
				log.Println("Server close failed:", closeErr)
			}
		}
	}

	log.Println("FAULTLINE CONTROL PLANE SHUTDOWN")
}
