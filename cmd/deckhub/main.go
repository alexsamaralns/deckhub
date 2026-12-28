package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alexsamaralns/deckhub/internal/applications"
	"github.com/alexsamaralns/deckhub/internal/config"
	"github.com/alexsamaralns/deckhub/internal/platform"
	"github.com/alexsamaralns/deckhub/internal/server"
)

const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatalf("DeckHub failed: %v", err)
	}
}

func run() error {
	log.Println("Starting DeckHub...")

	configPath, err := config.GetConfigPath()
	if err != nil {
		return fmt.Errorf("failed to determine configuration path: %w", err)
	}

	settings, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	log.Printf("Configuration loaded from: %s", configPath)

	catalog := applications.NewCachedCatalog(platform.NewCatalog(), 30*time.Second)
	iconResolver, err := platform.NewIconResolver(context.Background())
	if err != nil {
		return fmt.Errorf("initialize icon resolver: %w", err)
	}
	router := server.NewRouter(catalog, iconResolver)
	httpServer := server.New(settings.Server.Port, router)

	signalContext, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("Starting HTTP server at http://%s", httpServer.Address())
		serverErrors <- httpServer.Start()
	}()

	select {
	case err := <-serverErrors:
		return err

	case <-signalContext.Done():
		log.Println("Shutdown signal received.")
	}

	stop()

	shutdownContext, cancel := context.WithTimeout(
		context.Background(),
		shutdownTimeout,
	)

	defer cancel()

	log.Println("Shutting down HTTP server...")

	if err := httpServer.Shutdown(shutdownContext); err != nil {
		return fmt.Errorf("failed to shut down HTTP server: %w", err)
	}

	if err := <-serverErrors; err != nil {
		return fmt.Errorf("HTTP server failed: %w", err)
	}

	log.Println("DeckHub stopped successfully.")

	return nil
}
