package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"connectrpc.com/connect"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/rs/cors"

	"github.com/HarukiGoda/zero-interview/backend/gen/application/v1/applicationv1connect"
	"github.com/HarukiGoda/zero-interview/backend/gen/auth/v1/authv1connect"
	"github.com/HarukiGoda/zero-interview/backend/gen/evaluation/v1/evaluationv1connect"
	"github.com/HarukiGoda/zero-interview/backend/gen/job/v1/jobv1connect"
	"github.com/HarukiGoda/zero-interview/backend/gen/user/v1/userv1connect"
	"github.com/HarukiGoda/zero-interview/backend/internal/application"
	"github.com/HarukiGoda/zero-interview/backend/internal/auth"
	"github.com/HarukiGoda/zero-interview/backend/internal/evaluation"
	"github.com/HarukiGoda/zero-interview/backend/internal/job"
	"github.com/HarukiGoda/zero-interview/backend/internal/user"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@postgres:5432/zero_interview?sslmode=disable"
	}

	ctx := context.Background()
	db, err := sqlx.ConnectContext(ctx, "pgx", dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Println("Successfully connected to PostgreSQL")

	mux := http.NewServeMux()

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	path, handler := userv1connect.NewUserServiceHandler(userHandler)
	mux.Handle(path, handler)

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, userService)
	authHandler := auth.NewHandler(authService)

	path, handler = authv1connect.NewAuthServiceHandler(authHandler)
	mux.Handle(path, handler)

	jobRepo := job.NewRepository(db)
	jobService := job.NewService(jobRepo)
	jobHandler := job.NewHandler(jobService)

	authInterceptor := connect.WithInterceptors(auth.Interceptor(authService, nil))
	path, handler = jobv1connect.NewJobServiceHandler(jobHandler, authInterceptor)
	mux.Handle(path, handler)

	applicatoinRepo := application.NewRepository(db)
	applicationService := application.NewService(applicatoinRepo)
	applicationHandler := application.NewHandler(applicationService, jobService)

	path, handler = applicationv1connect.NewApplicationServiceHandler(applicationHandler, authInterceptor)
	mux.Handle(path, handler)

	evaluationRepo := evaluation.NewRepository(db)
	evaluationService := evaluation.NewService(evaluationRepo)
	evaluationHandler := evaluation.NewHandler(evaluationService, applicationService)

	path, handler = evaluationv1connect.NewEvaluationServiceHandler(evaluationHandler, authInterceptor)
	mux.Handle(path, handler)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Requested-With", "Connect-Protocol-Version", "Connect-Timeout-Ms"},
		AllowCredentials: true,
	})

	var handlerWithCORS http.Handler = c.Handler(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("Starting server on %s...", addr)

	server := &http.Server{
		Addr:         addr,
		Handler:      handlerWithCORS,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
