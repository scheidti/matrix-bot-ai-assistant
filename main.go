package main

import (
	"github.com/scheidti/matrix-bot-ai-assistant/config"
	"github.com/scheidti/matrix-bot-ai-assistant/logging"
	"go.uber.org/zap"
)

func main() {
	logger := logging.NewProduction()
	defer logger.Sync()

	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load configuration", zap.Error(err))
	}

	logger.Info("Matrix Bot AI Assistant starting",
		zap.String("homeserver", cfg.Matrix.Homeserver),
		zap.String("username", cfg.Matrix.Username),
		zap.String("room", cfg.Matrix.Room),
		zap.String("database_path", cfg.Database.Path))

	logger.Info("Bot initialized successfully")
}
