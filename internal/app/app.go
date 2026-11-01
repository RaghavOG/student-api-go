package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"student-api/internal/config"
	"student-api/internal/domain"
	"student-api/internal/handler"
	"student-api/internal/middleware"
	"student-api/internal/repository"
	"student-api/internal/service"
	"student-api/pkg/idgen"
)

const Version = "1.0.0"

// Run boots up the student API server.
func Run() {
	cfg := config.Load()

	// Initialize structured logger
	var logHandler slog.Handler
	if cfg.Env == "production" {
		logHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		logHandler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	logger.Info("starting student api server",
		"version", Version,
		"env", cfg.Env,
		"port", cfg.Port,
	)

	// Dependency Injection: Storage Layer
	repo := repository.NewMemoryStudentRepository()
	if cfg.SeedData {
		seedDemoStudents(repo)
		logger.Info("seeded demo student data")
	}

	// Business Logic Layer
	studentService := service.NewStudentService(repo, logger)

	// HTTP Transport Layer
	mux := http.NewServeMux()

	healthHandler := handler.NewHealthHandler(Version)
	healthHandler.RegisterRoutes(mux)

	studentHandler := handler.NewStudentHandler(studentService)
	studentHandler.RegisterRoutes(mux)

	// Middlewares setup
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimitRPS, cfg.RateLimitBurst)
	corsMiddleware := middleware.CORS(middleware.CORSConfig{
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"},
		AllowedHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		MaxAge:         86400,
	})

	wrappedHandler := middleware.Chain(
		mux,
		middleware.RequestID(),
		middleware.Logger(logger),
		middleware.Recoverer(logger),
		corsMiddleware,
		rateLimiter.Handler(),
	)

	// HTTP Server configuration with hardened timeouts
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      wrappedHandler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// Graceful shutdown context
	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Server runner goroutine
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info(fmt.Sprintf("server listening on port :%s", cfg.Port))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// Wait for termination signal or server error
	select {
	case err := <-serverErrors:
		logger.Error("server startup error", "error", err)
		os.Exit(1)
	case <-shutdownCtx.Done():
		logger.Info("shutdown signal received, draining active connections...")
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			logger.Error("server shutdown forced", "error", err)
			_ = server.Close()
		}
		logger.Info("server gracefully stopped")
	}
}

func seedDemoStudents(repo *repository.MemoryStudentRepository) {
	now := time.Now().UTC()
	demoStudents := []domain.Student{
		{
			ID:             idgen.NewUUID(),
			FirstName:      "Alice",
			LastName:       "Johnson",
			Email:          "alice.johnson@university.edu",
			Age:            20,
			Department:     "Computer Science",
			GPA:            3.92,
			Status:         domain.StatusActive,
			EnrollmentDate: "2023-09-01",
			CreatedAt:      now.Add(-200 * 24 * time.Hour),
			UpdatedAt:      now.Add(-10 * 24 * time.Hour),
		},
		{
			ID:             idgen.NewUUID(),
			FirstName:      "Liam",
			LastName:       "Martinez",
			Email:          "liam.martinez@university.edu",
			Age:            22,
			Department:     "Electrical Engineering",
			GPA:            3.65,
			Status:         domain.StatusActive,
			EnrollmentDate: "2022-09-01",
			CreatedAt:      now.Add(-400 * 24 * time.Hour),
			UpdatedAt:      now.Add(-15 * 24 * time.Hour),
		},
		{
			ID:             idgen.NewUUID(),
			FirstName:      "Sophia",
			LastName:       "Williams",
			Email:          "sophia.williams@university.edu",
			Age:            21,
			Department:     "Mathematics",
			GPA:            3.88,
			Status:         domain.StatusActive,
			EnrollmentDate: "2023-01-15",
			CreatedAt:      now.Add(-300 * 24 * time.Hour),
			UpdatedAt:      now.Add(-5 * 24 * time.Hour),
		},
		{
			ID:             idgen.NewUUID(),
			FirstName:      "Ethan",
			LastName:       "Davis",
			Email:          "ethan.davis@university.edu",
			Age:            23,
			Department:     "Computer Science",
			GPA:            3.15,
			Status:         domain.StatusInactive,
			EnrollmentDate: "2021-09-01",
			CreatedAt:      now.Add(-600 * 24 * time.Hour),
			UpdatedAt:      now.Add(-30 * 24 * time.Hour),
		},
		{
			ID:             idgen.NewUUID(),
			FirstName:      "Emma",
			LastName:       "Brown",
			Email:          "emma.brown@university.edu",
			Age:            24,
			Department:     "Physics",
			GPA:            3.78,
			Status:         domain.StatusGraduated,
			EnrollmentDate: "2020-09-01",
			CreatedAt:      now.Add(-800 * 24 * time.Hour),
			UpdatedAt:      now.Add(-60 * 24 * time.Hour),
		},
	}

	repo.Seed(demoStudents...)
}
