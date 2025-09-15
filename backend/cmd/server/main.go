package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-redis/redis/v8"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/nats-io/nats.go"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/config"
	"github.com/pratikab/athena/backend/internal/handlers"
	custommiddleware "github.com/pratikab/athena/backend/internal/middleware"
	"github.com/pratikab/athena/backend/internal/repository"
	"github.com/pratikab/athena/backend/internal/service"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	// Load configuration
	cfg := config.Load()

	// Database connection
	dbPool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbPool.Close()

	// Test database connection
	if err := dbPool.Ping(context.Background()); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Successfully connected to database")

	// Redis connection
	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.RedisURL[8:], // Remove redis:// prefix
	})
	defer redisClient.Close()

	// Test Redis connection
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		log.Printf("Failed to connect to Redis: %v (continuing without Redis)", err)
		redisClient = nil
	} else {
		log.Println("Successfully connected to Redis")
	}

	// NATS connection (optional)
	natsConn, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		log.Printf("Failed to connect to NATS: %v (continuing without NATS)", err)
		natsConn = nil
	} else {
		defer natsConn.Close()
		log.Println("Successfully connected to NATS")
	}

	// Initialize file service
	fileService, err := service.NewFileService(context.Background(), cfg.GCSBucket, cfg.GCSProjectID, cfg.GCSCredentialsPath)
	if err != nil {
		log.Fatal("Failed to initialize file service:", err)
	} else {
		log.Println("Successfully connected to Google Cloud Storage")
	}

	// Initialize JWT manager (keeping for backward compatibility)
	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiration)

	// Initialize Paseto manager
	pasetoManager := auth.NewPasetoManager(cfg.JWTSecret, cfg.PasetoAccessTokenExpiration, cfg.PasetoRefreshTokenExpiration)

	// Initialize rate limiter
	var rateLimiter *custommiddleware.RateLimiter
	if redisClient != nil {
		rateLimiter = custommiddleware.NewRateLimiter(redisClient, cfg.RateLimitRequests, cfg.RateLimitWindow)
	}

	// Initialize services
	repo := repository.NewRepository(dbPool)
	wsService := service.NewWebSocketService(natsConn)
	substitutionService := service.NewSubstitutionService(repo, natsConn)
	onDutyService := service.NewOnDutyService(repo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandlerWithPaseto(repo, jwtManager, pasetoManager)
	userHandler := handlers.NewUserHandler(repo)
	departmentHandler := handlers.NewDepartmentHandler(repo)
	sectionHandler := handlers.NewSectionHandler(repo)
	subjectHandler := handlers.NewSubjectHandler(repo)
	dayOrderHandler := handlers.NewDayOrderHandler(repo)
	periodHandler := handlers.NewPeriodHandler(repo)
	substitutionHandler := handlers.NewSubstitutionHandler(substitutionService)
	onDutyHandler := handlers.NewOnDutyHandler(onDutyService)
	fileHandler := handlers.NewFileHandler(fileService)
	wsHandler := handlers.NewWebSocketHandler(wsService)

	// Setup router
	router := setupRouter(authHandler, userHandler, departmentHandler, sectionHandler, subjectHandler, dayOrderHandler, periodHandler, substitutionHandler, onDutyHandler, fileHandler, wsHandler, jwtManager, pasetoManager, rateLimiter)

	// Server configuration
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func setupRouter(
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	departmentHandler *handlers.DepartmentHandler,
	sectionHandler *handlers.SectionHandler,
	subjectHandler *handlers.SubjectHandler,
	dayOrderHandler *handlers.DayOrderHandler,
	periodHandler *handlers.PeriodHandler,
	substitutionHandler *handlers.SubstitutionHandler,
	onDutyHandler *handlers.OnDutyHandler,
	fileHandler *handlers.FileHandler,
	wsHandler *handlers.WebSocketHandler,
	jwtManager *auth.JWTManager,
	pasetoManager *auth.PasetoManager,
	rateLimiter *custommiddleware.RateLimiter,
) chi.Router {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(corsMiddleware())

	// Rate limiting middleware (if Redis is available)
	if rateLimiter != nil {
		r.Use(rateLimiter.Middleware())
	}

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok", "timestamp": "` + time.Now().Format(time.RFC3339) + `"}`))
	})

	// Public routes (no authentication required)
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/login", authHandler.Login)
		r.Post("/register", authHandler.Register)
		r.Post("/refresh", authHandler.RefreshToken)
	})

	// WebSocket endpoint (requires authentication)
	r.Route("/ws", func(r chi.Router) {
		r.Use(custommiddleware.PasetoAuth(pasetoManager))
		r.Get("/", wsHandler.HandleWebSocket)
	})

	// Protected routes (authentication required)
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(custommiddleware.PasetoAuth(pasetoManager))

		// Auth routes
		r.Get("/me", authHandler.Me)

		// User routes (admin only for most operations)
		r.Route("/users", func(r chi.Router) {
			r.With(custommiddleware.RequireAdmin()).Post("/", userHandler.CreateUser)
			r.Get("/{id}", userHandler.GetUser)
			r.With(custommiddleware.RequireAdmin()).Get("/", userHandler.ListUsers)
			r.With(custommiddleware.RequireAdmin()).Put("/{id}", userHandler.UpdateUser)
			r.With(custommiddleware.RequireAdmin()).Delete("/{id}", userHandler.DeleteUser)
		})

		// Department routes (admin only)
		r.Route("/departments", func(r chi.Router) {
			r.With(custommiddleware.RequireAdmin()).Post("/", departmentHandler.CreateDepartment)
			r.Get("/{id}", departmentHandler.GetDepartment)
			r.With(custommiddleware.RequireAdmin()).Get("/", departmentHandler.ListDepartments)
			r.With(custommiddleware.RequireAdmin()).Put("/{id}", departmentHandler.UpdateDepartment)
			r.With(custommiddleware.RequireAdmin()).Delete("/{id}", departmentHandler.DeleteDepartment)
		})

		// Section routes (admin only)
		r.Route("/sections", func(r chi.Router) {
			r.With(custommiddleware.RequireAdmin()).Post("/", sectionHandler.CreateSection)
			r.Get("/{id}", sectionHandler.GetSection)
			r.With(custommiddleware.RequireAdmin()).Get("/", sectionHandler.ListSections)
			r.With(custommiddleware.RequireAdmin()).Put("/{id}", sectionHandler.UpdateSection)
			r.With(custommiddleware.RequireAdmin()).Delete("/{id}", sectionHandler.DeleteSection)
		})

		// Subject routes (admin only)
		r.Route("/subjects", func(r chi.Router) {
			r.With(custommiddleware.RequireAdmin()).Post("/", subjectHandler.CreateSubject)
			r.Get("/{id}", subjectHandler.GetSubject)
			r.Get("/code/{code}", subjectHandler.GetSubjectByCode)
			r.With(custommiddleware.RequireAdmin()).Get("/", subjectHandler.ListSubjects)
			r.Get("/department/{department_id}", subjectHandler.ListSubjectsByDepartment)
			r.Get("/year/{year}", subjectHandler.ListSubjectsByYear)
			r.With(custommiddleware.RequireAdmin()).Put("/{id}", subjectHandler.UpdateSubject)
			r.With(custommiddleware.RequireAdmin()).Delete("/{id}", subjectHandler.DeleteSubject)
		})

		// Day order routes (admin only)
		r.Route("/day-orders", func(r chi.Router) {
			r.With(custommiddleware.RequireAdmin()).Post("/", dayOrderHandler.CreateDayOrder)
			r.Get("/{id}", dayOrderHandler.GetDayOrder)
			r.With(custommiddleware.RequireAdmin()).Get("/", dayOrderHandler.ListDayOrders)
			r.With(custommiddleware.RequireAdmin()).Put("/{id}", dayOrderHandler.UpdateDayOrder)
			r.With(custommiddleware.RequireAdmin()).Delete("/{id}", dayOrderHandler.DeleteDayOrder)
		})

		// Period routes (admin only)
		r.Route("/periods", func(r chi.Router) {
			r.With(custommiddleware.RequireAdmin()).Post("/", periodHandler.CreatePeriod)
			r.Get("/{id}", periodHandler.GetPeriod)
			r.With(custommiddleware.RequireAdmin()).Get("/", periodHandler.ListPeriods)
			r.With(custommiddleware.RequireAdmin()).Put("/{id}", periodHandler.UpdatePeriod)
			r.With(custommiddleware.RequireAdmin()).Delete("/{id}", periodHandler.DeletePeriod)
			r.Get("/schedule/{section_id}/{day_order_id}", periodHandler.GetScheduleByDayOrder)
		})

		// Substitution routes (teachers and admins)
		r.Route("/substitutions", func(r chi.Router) {
			r.Use(custommiddleware.PasetoAuth(pasetoManager))
			r.With(custommiddleware.RequireTeacher()).Post("/", substitutionHandler.CreateSubstitution)
			r.Get("/active/{section_id}/{day_order_id}", substitutionHandler.GetActiveSubstitutions)
			r.Get("/active/today", substitutionHandler.GetActiveSubstitutionsToday)
			r.Get("/active/my", substitutionHandler.GetMyActiveSubstitutions)
		})

		// On-duty request routes
		r.Route("/on-duty", func(r chi.Router) {
			// Students can create requests (with rate limiting)
			if rateLimiter != nil {
				r.With(rateLimiter.DailyOnDutyLimit()).Post("/", onDutyHandler.CreateOnDutyRequest)
			} else {
				r.Post("/", onDutyHandler.CreateOnDutyRequest)
			}

			// Teachers can approve/reject
			r.With(custommiddleware.RequireTeacher()).Put("/{id}/approve/tutor", onDutyHandler.ApproveByTutor)
			r.With(custommiddleware.RequireTeacher()).Put("/{id}/approve/hod", onDutyHandler.ApproveByHOD)
			r.With(custommiddleware.RequireTeacher()).Put("/{id}/reject", onDutyHandler.RejectRequest)
		})

		// File upload routes
		r.Route("/files", func(r chi.Router) {
			r.Use(custommiddleware.PasetoAuth(pasetoManager))
			r.Post("/upload-url", fileHandler.GenerateUploadURL)
			r.Get("/download/*", fileHandler.GenerateDownloadURL)
			r.Get("/", fileHandler.ListUserFiles)
			r.Delete("/*", fileHandler.DeleteFile)
		})

		// WebSocket stats (admin only)
		r.With(custommiddleware.RequireAdmin()).Get("/ws/stats", wsHandler.GetStats)
	})

	return r
}

func corsMiddleware() func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})
}
