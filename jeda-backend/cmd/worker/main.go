package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"

	"jeda-backend/internal/config"
	redisrepo "jeda-backend/internal/repository/redis"
	"jeda-backend/pkg/notification"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := sqlx.Connect("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}
	defer db.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	defer rdb.Close()

	// Initialize repos and senders
	presenceRepo := redisrepo.NewPresenceRepo(rdb, 15*time.Minute)
	// _ = notification.NewFCMSender() // for production
	_ = notification.NewMockSender()

	log.Println("Starting background workers...")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// [1] Presence Cleanup Worker
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				log.Println("Presence Cleanup Worker stopped")
				return
			case <-ticker.C:
				count, err := presenceRepo.CleanupExpired(ctx)
				if err != nil {
					log.Printf("Presence Cleanup Worker error: %v", err)
				} else if count > 0 {
					log.Printf("Presence Cleanup Worker: removed %d expired members", count)
				}
			}
		}
	}()

	// [2] Notification Worker
	// Note: Currently SendContributionNotification is a function meant to be called on demand,
	// or connected to a queue/pubsub. Since we are not using a framework queue (MVP),
	// it can be exposed to HTTP handlers or triggered directly in code elsewhere.
	// We've successfully prepared the function and interface.

	// Graceful Stop
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down workers gracefully...")
	cancel()
	time.Sleep(1 * time.Second) // allow goroutines to finish
	log.Println("Workers exited successfully")
}
