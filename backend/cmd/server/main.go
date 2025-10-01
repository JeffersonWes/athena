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
	leaveRequestService := service.NewLeaveRequestService(repo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandlerWithPaseto(repo, pasetoManager)
	userHandler := handlers.NewUserHandler(repo)
	departmentHandler := handlers.NewDepartmentHandler(repo)
	sectionHandler := handlers.NewSectionHandler(repo)
	subjectHandler := handlers.NewSubjectHandler(repo.GetQueries())
	dayOrderHandler := handlers.NewDayOrderHandler(repo)
	periodHandler := handlers.NewPeriodHandler(repo)
	scheduleHandler := handlers.NewScheduleHandler(repo)
	substitutionHandler := handlers.NewSubstitutionHandler(substitutionService)
	onDutyHandler := handlers.NewOnDutyHandler(onDutyService)
	leaveRequestHandler := handlers.NewLeaveRequestHandler(leaveRequestService)
	requestHandler := handlers.NewRequestHandler(onDutyService, leaveRequestService)
	fileHandler := handlers.NewFileHandler(fileService, repo)
	notificationHandler := handlers.NewNotificationHandler(repo)
	wsHandler := handlers.NewWebSocketHandler(wsService)

	// Setup router
	router := setupRouter(authHandler, userHandler, departmentHandler, sectionHandler, subjectHandler, dayOrderHandler, periodHandler, scheduleHandler, substitutionHandler, onDutyHandler, leaveRequestHandler, requestHandler, fileHandler, notificationHandler, wsHandler, pasetoManager, rateLimiter)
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
	scheduleHandler *handlers.ScheduleHandler,
	substitutionHandler *handlers.SubstitutionHandler,
	onDutyHandler *handlers.OnDutyHandler,
	leaveRequestHandler *handlers.LeaveRequestHandler,
	requestHandler *handlers.RequestHandler,
	fileHandler *handlers.FileHandler,
	notificationHandler *handlers.NotificationHandler,
	wsHandler *handlers.WebSocketHandler,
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

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/login", authHandler.Login)
		r.Post("/auth/register", authHandler.Register)
		r.Post("/auth/refresh", authHandler.RefreshToken)
		r.Post("/auth/logout", authHandler.Logout)
		r.Post("/auth/forgot-password", authHandler.ForgotPassword)
		r.Post("/auth/reset-password", authHandler.ResetPassword)

		// Public routes (no authentication required)
		r.Route("/public", func(r chi.Router) {
			r.Get("/departments", departmentHandler.ListDepartmentsPublic)
			r.Get("/sections", sectionHandler.ListSectionsPublic)
		})

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(custommiddleware.Auth(pasetoManager))

			// Auth routes (auth required)
			r.Get("/auth/me", authHandler.Me)
			r.Post("/auth/change-password", authHandler.ChangePassword)

			// User routes
			r.Route("/users", func(r chi.Router) {
				// Public user info endpoint (for file uploader names, etc.)
				r.Get("/{id}", userHandler.GetUser)
				
				// Admin-only routes
				r.Group(func(r chi.Router) {
					r.Use(custommiddleware.RequireRole("admin"))
					r.Get("/", userHandler.ListUsers)
					r.Post("/", userHandler.CreateUser)
					r.Post("/bulk", userHandler.BulkCreateUsers)
					r.Get("/stats", userHandler.GetUserStats)
					r.Get("/search", userHandler.SearchUsers)
					r.Get("/role/{role}", userHandler.GetUsersByRole)
					r.Put("/{id}", userHandler.UpdateUser)
					r.Put("/{id}/role", userHandler.AssignRole)
					r.Delete("/{id}", userHandler.DeleteUser)
					r.Post("/{id}/reset-password", userHandler.AdminResetPassword)
					r.Put("/{id}/status", userHandler.UpdateUserStatus)
				})
			})

			// Self-delete account route (any authenticated user)
			r.Delete("/account", userHandler.DeleteMyAccount)

			// Department routes
			r.Route("/departments", func(r chi.Router) {
				r.Get("/{id}", departmentHandler.GetDepartment)
				r.With(custommiddleware.RequireAdmin()).Get("/", departmentHandler.ListDepartments)
				r.With(custommiddleware.RequireAdmin()).Post("/", departmentHandler.CreateDepartment)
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

			// Schedule routes
			r.Route("/schedule", func(r chi.Router) {
				r.Get("/", scheduleHandler.GetSchedules)
				r.Get("/today", scheduleHandler.GetTodaySchedule)
				r.Get("/week", scheduleHandler.GetWeekSchedule)
				r.Get("/{id}", scheduleHandler.GetScheduleById)
				r.With(custommiddleware.RequireAdmin()).Post("/", scheduleHandler.CreateSchedule)
				r.With(custommiddleware.RequireAdmin()).Put("/{id}", scheduleHandler.UpdateSchedule)
				r.With(custommiddleware.RequireAdmin()).Delete("/{id}", scheduleHandler.DeleteSchedule)
				r.Get("/day-order/current", scheduleHandler.GetCurrentDayOrder)
				r.With(custommiddleware.RequireAdmin()).Post("/day-order/set", scheduleHandler.SetDayOrder)
				r.Get("/periods", scheduleHandler.GetPeriodConfiguration)
				r.With(custommiddleware.RequireAdmin()).Put("/periods", scheduleHandler.UpdatePeriodConfiguration)
			})

			// Timetable routes
			r.Route("/timetable", func(r chi.Router) {
				r.Get("/", scheduleHandler.GetTimetable)
				r.With(custommiddleware.RequireAdmin()).Post("/generate", scheduleHandler.GenerateTimetable)
				r.With(custommiddleware.RequireAdmin()).Put("/bulk-update", scheduleHandler.BulkUpdateSchedules)
			})

			// Substitution routes (teachers and admins)
			r.Route("/substitutions", func(r chi.Router) {
				r.With(custommiddleware.RequireTeacher()).Post("/", substitutionHandler.CreateSubstitution)
				r.Get("/active/{section_id}/{day_order_id}", substitutionHandler.GetActiveSubstitutions)
				r.Get("/active/today", substitutionHandler.GetActiveSubstitutionsToday)
				r.Get("/active/my", substitutionHandler.GetMyActiveSubstitutions)
				r.Get("/today", substitutionHandler.GetSubstitutionsToday)
				r.Get("/stats", substitutionHandler.GetSubstitutionStats)
				r.With(custommiddleware.RequireTeacher()).Put("/{id}", substitutionHandler.UpdateSubstitution)
				r.With(custommiddleware.RequireTeacher()).Put("/{id}/approve", substitutionHandler.ApproveSubstitution)
				r.With(custommiddleware.RequireTeacher()).Put("/{id}/reject", substitutionHandler.RejectSubstitution)
				r.With(custommiddleware.RequireTeacher()).Delete("/{id}", substitutionHandler.DeleteSubstitution)
			})

			// On-duty request routes
			r.Route("/on-duty", func(r chi.Router) {
				// List on-duty requests (all authenticated users)
				r.Get("/", onDutyHandler.ListOnDutyRequests)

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
				
				// Update on-duty requests
				r.Put("/{id}", onDutyHandler.UpdateOnDutyRequest)
				
				// Delete on-duty requests (students can delete their own, teachers/admins can delete assigned ones)
				r.Delete("/{id}", onDutyHandler.DeleteOnDutyRequest)
			})

			// Leave request routes
			r.Route("/leave-requests", func(r chi.Router) {
				// List leave requests (all authenticated users)
				r.Get("/", leaveRequestHandler.ListLeaveRequests)

				// Students can create leave requests
				r.Post("/", leaveRequestHandler.CreateLeaveRequest)

				// Teachers can update status
				r.With(custommiddleware.RequireTeacher()).Put("/{id}/status", leaveRequestHandler.UpdateLeaveRequestStatus)
				
				// Update leave requests
				r.Put("/{id}", leaveRequestHandler.UpdateLeaveRequest)
				
				// Delete leave requests (students can delete their own, teachers/admins can delete assigned ones)
				r.Delete("/{id}", leaveRequestHandler.DeleteLeaveRequest)
			})

			// Unified requests endpoint (combines on-duty + leave)
			r.Route("/requests", func(r chi.Router) {
				// Get all requests for current user with optional filters
				// Query params: type (on_duty|leave), status (pending|approved|rejected)
				r.Get("/my", requestHandler.GetMyRequests)
			})

			// File upload routes
			r.Route("/files", func(r chi.Router) {
				r.Post("/upload-url", fileHandler.GenerateUploadURL)
				r.Get("/download/*", fileHandler.GenerateDownloadURL)
				r.Get("/search", fileHandler.SearchFiles)
				r.Get("/shared", fileHandler.ListSharedFiles)
				r.Get("/my", fileHandler.ListMyFiles)
				r.Get("/stats", fileHandler.GetFileStats)
				r.Get("/{id}", fileHandler.GetFileById)
				r.Get("/", fileHandler.ListUserFiles)
				r.Post("/{id}/share", fileHandler.ShareFile)
				r.Delete("/{id}/unshare", fileHandler.UnshareFile)
				r.Delete("/*", fileHandler.DeleteFile)
			})

			// Notification routes
			r.Route("/notifications", func(r chi.Router) {
				r.Get("/", notificationHandler.GetNotifications)
				r.Get("/unread", notificationHandler.GetUnreadNotifications)
				r.Get("/count", notificationHandler.GetNotificationCounts)
				r.Get("/{id}", notificationHandler.GetNotificationById)
				r.Post("/", notificationHandler.CreateNotification)
				r.Put("/{id}/read", notificationHandler.MarkAsRead)
				r.Put("/{id}/unread", notificationHandler.MarkAsUnread)
				r.Put("/mark-all-read", notificationHandler.MarkAllAsRead)
				r.Put("/{id}/archive", notificationHandler.ArchiveNotification)
				r.Delete("/{id}", notificationHandler.DeleteNotification)
				r.Post("/bulk-read", notificationHandler.BulkMarkAsRead)
				r.Post("/bulk-delete", notificationHandler.BulkDeleteNotifications)
				r.Get("/settings", notificationHandler.GetNotificationSettings)
				r.Put("/settings", notificationHandler.UpdateNotificationSettings)
				r.Post("/register-device", notificationHandler.RegisterDevice)
				r.Delete("/unregister-device", notificationHandler.UnregisterDevice)
			})

			// WebSocket stats (admin only)
			r.With(custommiddleware.RequireAdmin()).Get("/ws/stats", wsHandler.GetStats)
		})
	})

	// WebSocket endpoint (outside API versioning)
	r.With(custommiddleware.Auth(pasetoManager)).Get("/ws", wsHandler.HandleWebSocket)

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
