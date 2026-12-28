package main

import (
	"log"

	"github.com/alexsamaralns/deckhub/internal/config"
)

func main() {
	log.Println("Starting DeckHub...")

	configPath, err := config.GetConfigPath()
	if err != nil {
		log.Fatalf("Failed to determine configuration path: %v", err)
	}

	settings, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Configuration loaded from: %s", configPath)
	log.Printf("Configuration version: %d", settings.Version)
	log.Printf("Language: %s", settings.General.Language)
	log.Printf("Theme: %s", settings.General.Theme)
	log.Printf("Server port: %d", settings.Server.Port)

	log.Println("DeckHub initialized successfully.")
}
