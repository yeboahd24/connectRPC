package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"connectrpc-auth/gen/proto/auth/v1/authv1connect"
	"connectrpc-auth/internal/auth"
	"connectrpc-auth/internal/db"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func main() {
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPass := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "authdb")

	database, err := db.New(dbHost, dbPort, dbUser, dbPass, dbName)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()

	mux := http.NewServeMux()
	authService := auth.NewAuthService(database)
	path, handler := authv1connect.NewAuthServiceHandler(authService)
	mux.Handle(path, handler)

	addr := ":8080"
	fmt.Printf("Server listening on %s\n", addr)
	
	if err := http.ListenAndServe(addr, h2c.NewHandler(mux, &http2.Server{})); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
