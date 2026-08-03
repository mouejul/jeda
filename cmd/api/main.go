package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	chatws "jeda-backend/internal/chat/delivery/websocket"
	chatusecase "jeda-backend/internal/chat/usecase"
	placehttp "jeda-backend/internal/place/delivery/http"
	placerepo "jeda-backend/internal/place/repository/postgres"
	placeusecase "jeda-backend/internal/place/usecase"
	planrepo "jeda-backend/internal/plan/repository/postgres"
	planusecase "jeda-backend/internal/plan/usecase"
)

func main() {
	// 1. Initialize Database Connection (Supabase PostgreSQL)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Fallback for local dev if not provided
		dsn = "postgres://postgres:postgres@localhost:5432/jeda?sslmode=disable"
	}

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Set connection pool limits
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 2. Initialize Repositories
	placeRepository := placerepo.NewPlaceRepository(db)
	planRepository := planrepo.NewPlanRepository(db)

	// 3. Initialize Usecases
	placeUsecase := placeusecase.NewPlaceUsecase(placeRepository)
	_ = planusecase.NewPlanUsecase(planRepository) // Plan handler skipped for brevity, but usecase is ready

	// Initialize Real-Time Chat/Radar Hub
	hub := chatusecase.NewHub()
	// Start the Hub background worker
	go hub.Run()

	// 4. Initialize Gin Router Engine
	router := gin.Default()

	// Global Middleware can be added here (e.g., CORS, Logger, Firebase Auth Guard)

	// 5. Register Delivery/Handlers
	// Place REST routes (e.g., POST /api/v1/places, GET /api/v1/places)
	placehttp.NewPlaceHandler(router, placeUsecase)
	
	// Chat WebSocket route (e.g., ws://.../api/v1/radar/connect)
	chatws.NewChatHandler(router, hub)

	// 6. Start HTTP Server with Graceful Shutdown
	srv := &http.Server{
		Addr:    ":8080", // Could be loaded from ENV (PORT)
		Handler: router,
	}

	// Run server in a goroutine so that it doesn't block
	go func() {
		log.Println("Server is starting on port 8080...")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be caught
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")
}
