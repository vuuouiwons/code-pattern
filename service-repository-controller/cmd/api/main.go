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

	"github.com/gin-gonic/gin"

	"service-repository-controller/internal/config"
	"service-repository-controller/internal/controller"
	"service-repository-controller/internal/database"
	"service-repository-controller/internal/repository"
	"service-repository-controller/internal/router"
	"service-repository-controller/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	gin.SetMode(cfg.GinMode)

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("database migration error: %v", err)
	}

	// Dependency Injection: Repository -> Service -> Controller
	userRepo := repository.NewUserRepository(db)
	dataRepo := repository.NewDataRepository(db)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiration)
	dataService := service.NewDataService(dataRepo)

	authController := controller.NewAuthController(authService)
	dataController := controller.NewDataController(dataService)

	engine := router.Setup(authController, dataController, authService)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.AppPort),
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("server listening on http://localhost:%s (driver=%s)", cfg.AppPort, cfg.DBDriver)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	// Graceful shutdown on SIGINT / SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced server shutdown: %v", err)
	}

	sqlDB, err := db.DB()
	if err == nil {
		_ = sqlDB.Close()
	}

	log.Println("server exited cleanly")
}
