package main

import (
	"github.com/scheidti/matrix-bot-ai-assistant/config"
	"github.com/scheidti/matrix-bot-ai-assistant/logging"
	"github.com/scheidti/matrix-bot-ai-assistant/matrix"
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

	client, err := matrix.NewClient(
		cfg.Matrix.Homeserver,
		cfg.Matrix.Username,
		cfg.Matrix.AccessToken,
		cfg.Matrix.CryptoPickleKey,
		cfg.Database.Path,
		cfg.Matrix.DeviceID,
	)
	if err != nil {
		logger.Fatal("Failed to create Matrix client", zap.Error(err))
	}

	err = matrix.JoinRoomIfNeeded(client, cfg.Matrix.Room, logger)
	if err != nil {
		logger.Fatal("Failed to join room", zap.Error(err))
	}

	logger.Info("Bot initialized successfully")
}
