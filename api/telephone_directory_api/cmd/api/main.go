package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"phone_directory_api/internal/background"
	"phone_directory_api/internal/config"
	"phone_directory_api/internal/handlers/auth"
	"phone_directory_api/internal/handlers/department"
	"phone_directory_api/internal/handlers/employee"
	"phone_directory_api/internal/handlers/organization"
	"phone_directory_api/internal/handlers/phone"
	"phone_directory_api/internal/handlers/position"
	"phone_directory_api/internal/handlers/user"
	"phone_directory_api/internal/lib/jwt"
	"phone_directory_api/internal/lib/logger/sl"
	middlewareAuth "phone_directory_api/internal/middleware/auth"
	"phone_directory_api/internal/middleware/logger"
	"phone_directory_api/internal/postgres"
	"phone_directory_api/internal/repository"
	"phone_directory_api/internal/service"
	"time"

	_ "phone_directory_api/docs"

	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

// @title Phone Directory API
// @version 1.0
// @description Simple Phone Directory service.
// @host localhost:8080
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token. Example: "Bearer eyJhbGciOiJIUzI1NiIs..."
// @scheme http
func main() {
	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)

	log.Info("starting api", slog.String("env", cfg.Env))
	log.Debug("debug messages are enabled")

	dbPool, err := postgres.NewPostgresPool(&cfg.StorageConfig)
	if err != nil {
		log.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}
	defer dbPool.Close()

	jwtCfg := jwt.Config{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 7 * 24 * time.Hour,
		SecretKey:       cfg.JWT.Secret,
	}

	userRepo := repository.NewUserRepository(dbPool)
	deptRepo := repository.NewDepartmentRepository(dbPool)
	emplRepo := repository.NewEmployeeRepository(dbPool)
	posRepo := repository.NewPositionRepository(dbPool)
	phoneRepo := repository.NewPhoneRepository(dbPool)

	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userRepo, jwtCfg)
	deptService := service.NewDepartmentService(deptRepo)
	emplService := service.NewEmployeeService(emplRepo, deptRepo, posRepo, phoneRepo)
	posService := service.NewPositionService(posRepo, emplRepo)
	phoneService := service.NewPhoneService(phoneRepo, emplRepo)
	orgService := service.NewOrganizationService(deptRepo, emplRepo, posRepo, phoneRepo)
	cleanupService := background.NewUserCleanupService(
		userService,
		log,
		1*time.Hour,
	)
	go cleanupService.Start(context.Background())
	defer cleanupService.Stop()

	userHandler := user.NewUserHandler(log, userService)
	authHandler := auth.NewAuthHandler(log, authService)
	deptHandler := department.NewDepartmentHandler(log, deptService)
	emplHandler := employee.NewEmployeeHandler(log, emplService)
	posHandler := position.NewPositionHandler(log, posService)
	phoneHandler := phone.NewPhoneHandler(log, phoneService)
	orgHandler := organization.NewOrganizationHandler(log, orgService)

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(logger.New(log))
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-type"},
	}))

	router.Route("/api", func(r chi.Router) {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
		auth.RegisterRoutes(r, authHandler)
		organization.RegisterRoutes(r, orgHandler)

		r.Route("/admin", func(r chi.Router) {
			r.Use(middlewareAuth.RequireAuth(authService))
			r.Use(middlewareAuth.RequireRoles(userRepo, "ADMIN"))

			user.RegisterRoutes(r, userHandler)
			department.RegisterRoutes(r, deptHandler)
			employee.RegisterRoutes(r, emplHandler)
			position.RegisterRoutes(r, posHandler)
			phone.RegisterRoutes(r, phoneHandler)
		})
	})

	log.Info("starting server", slog.String("address", cfg.Address))

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Error("failed to start server")
	}

	log.Error("server stopped")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return log
}
