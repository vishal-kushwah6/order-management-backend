package main

import (
	"context"
	"log"
	"orderManagement/configs"
	database "orderManagement/internal/Database"
	"orderManagement/internal/server"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Load config
	cfg := configs.Load()

	// Connect DB
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	// Create server
	srv := server.New(cfg, db)

	// Run server in goroutine
	go func() {
		if err := srv.Start(); err != nil {
			log.Println("server stopped:", err)
		}
	}()

	// ---- Graceful Shutdown ----

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit // wait for signal

	log.Println("⚠️ Received shutdown signal")

	// Context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Shutdown server
	if err := srv.Shutdown(ctx); err != nil {
		log.Println("Server forced to shutdown:", err)
	}

	log.Println("✅ Server exited gracefully")
}
