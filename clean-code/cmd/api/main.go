package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"clean-code/internal/adapter/http/handler"
	"clean-code/internal/adapter/repository"
	"clean-code/internal/infrastructure/config"
	"clean-code/internal/infrastructure/database"
	"clean-code/internal/infrastructure/router"
	"clean-code/internal/infrastructure/security"
	"clean-code/internal/usecase"
)

func main() {
	// 1. Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Initialize database & run auto-migrations (Frameworks & Drivers)
	db, err := database.NewConnection(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// 3. Instantiate infrastructure drivers (Frameworks & Drivers)
	passwordHasher := security.NewBcryptHasher()
	tokenProvider := security.NewJWTProvider(cfg.JWTSecret, cfg.JWTExpiration)

	// 4. Instantiate repositories (Interface Adapters - Persistence)
	userRepo := repository.NewUserRepository(db)
	dataRepo := repository.NewDataRepository(db)

	// 5. Instantiate use cases (Application / Use Cases)
	userUseCase := usecase.NewUserUseCase(userRepo, passwordHasher, tokenProvider)
	dataUseCase := usecase.NewDataUseCase(dataRepo)

	// 6. Instantiate HTTP handlers (Interface Adapters - HTTP Delivery)
	authHandler := handler.NewAuthHandler(userUseCase)
	dataHandler := handler.NewDataHandler(dataUseCase)

	// 7. Wire Gin router & middleware (Frameworks & Drivers)
	engine := router.NewEngine(cfg.GinMode, authHandler, dataHandler, tokenProvider)

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// 8. Start server with graceful shutdown
	go func() {
		log.Printf("server listening on :%s (db=%s)", cfg.AppPort, cfg.DBDriver)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("server exited cleanly")
}
