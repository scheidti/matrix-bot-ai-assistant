package main

import (
	"fmt"
	"log"

	"github.com/scheidti/matrix-bot-ai-assistant/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	fmt.Printf("Matrix Homeserver: %s\n", cfg.Matrix.Homeserver)
	fmt.Printf("Matrix Username: %s\n", cfg.Matrix.Username)
	fmt.Printf("Matrix Room: %s\n", cfg.Matrix.Room)
	fmt.Printf("Database Path: %s\n", cfg.Database.Path)
}
