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

	"taskflow-api/internal/config"
	"taskflow-api/internal/database"
	"taskflow-api/internal/handler"
	"taskflow-api/internal/pkg/jwtutil"
	"taskflow-api/internal/repository"
	"taskflow-api/internal/router"
	"taskflow-api/internal/service"
)

func main() {
	// 1. Load konfigurasi dari environment / .env
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi error: %v", err)
	}

	// 2. Koneksi ke MySQL
	db, err := database.NewMySQL(cfg.DSN())
	if err != nil {
		log.Fatalf("database error: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("gagal menutup koneksi database: %v", err)
		}
	}()
	log.Println("berhasil terhubung ke MySQL")

	// 3. Dependency Injection: Utility -> Repository -> Service -> Handler
	jwtManager := jwtutil.NewManager(cfg.JWTSecret, cfg.JWTExpiry)

	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	authService := service.NewAuthService(userRepo, jwtManager)
	categoryService := service.NewCategoryService(categoryRepo)
	projectService := service.NewProjectService(projectRepo, categoryRepo)
	taskService := service.NewTaskService(taskRepo, projectRepo, userRepo)
	commentService := service.NewCommentService(commentRepo, taskRepo, projectRepo)

	appRouter := router.New(jwtManager, router.Handlers{
		Auth:     handler.NewAuthHandler(authService),
		Category: handler.NewCategoryHandler(categoryService),
		Project:  handler.NewProjectHandler(projectService),
		Task:     handler.NewTaskHandler(taskService),
		Comment:  handler.NewCommentHandler(commentService),
	})

	// 4. Jalankan HTTP Server dengan Graceful Shutdown
	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      appRouter,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("TaskFlow API berjalan di http://localhost:%s (env: %s)", cfg.AppPort, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Tunggu sinyal CTRL+C / SIGTERM untuk menutup server secara rapi
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("mematikan server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server dipaksa berhenti: %v", err)
	}
	log.Println("server berhenti dengan aman")
}
