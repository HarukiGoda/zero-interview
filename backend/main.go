package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"

	"github.com/HarukiGoda/zero-interview/backend/gen/auth/v1/authv1connect"
	"github.com/HarukiGoda/zero-interview/backend/gen/user/v1/userv1connect"
	"github.com/HarukiGoda/zero-interview/backend/internal/auth"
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

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("Starting server on %s...", addr)

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
