package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"skyhouse-go/internal/config"
	httpDelivery "skyhouse-go/internal/delivery/http"
	"skyhouse-go/internal/delivery/http/handler"
	"skyhouse-go/internal/infrastructure/mysql"
	"skyhouse-go/internal/infrastructure/rabbitmq"
	"skyhouse-go/internal/infrastructure/redis"
	"skyhouse-go/internal/usecase"
	"skyhouse-go/pkg/jwt"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Println("Starting application...")

	// Initialize MySQL
	db, err := mysql.NewDatabase(cfg.Database.GetDSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to MySQL")

	// Initialize Redis
	cache, err := redis.NewCache(cfg.Redis.GetAddr(), cfg.Redis.Password)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer cache.Close()
	log.Println("Connected to Redis")

	// Initialize RabbitMQ
	rmq, err := rabbitmq.NewRabbitMQ(cfg.RabbitMQ.GetURL())
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rmq.Close()
	log.Println("Connected to RabbitMQ")

	// Initialize JWT service
	jwtService := jwt.NewJWTService(cfg.JWT.Secret, cfg.JWT.Expiration)

	// Initialize repositories
	userRepo := mysql.NewUserRepository(db)
	cacheRepo := redis.NewCacheRepository(cache)

	// Initialize usecases
	authUsecase := usecase.NewAuthUsecase(userRepo, jwtService)
	userUsecase := usecase.NewUserUsecase(userRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authUsecase)
	userHandler := handler.NewUserHandler(userUsecase)
	healthHandler := handler.NewHealthHandler(db, cache, rmq)

	// Setup router
	router := httpDelivery.NewRouter(authHandler, userHandler, healthHandler, jwtService)
	r := router.Setup()

	// Setup HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server is running on port %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	// Close database connection
	if err := db.Close(); err != nil {
		log.Printf("Failed to close database: %v", err)
	}

	// Close Redis connection
	if err := cache.Close(); err != nil {
		log.Printf("Failed to close Redis: %v", err)
	}

	// Close RabbitMQ connection
	if err := rmq.Close(); err != nil {
		log.Printf("Failed to close RabbitMQ: %v", err)
	}

	// Suppress unused variable warning for cacheRepo
	_ = cacheRepo

	log.Println("Server stopped gracefully")
}
