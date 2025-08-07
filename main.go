package main

import (
	"context"

	"github.com/scheidti/matrix-bot-ai-assistant/config"
	"github.com/scheidti/matrix-bot-ai-assistant/logging"
	"go.uber.org/zap"
	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/crypto/cryptohelper"
	"maunium.net/go/mautrix/id"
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

	client, err := mautrix.NewClient(cfg.Matrix.Homeserver, "", "")
	if err != nil {
		logger.Fatal("Failed to create Matrix client", zap.Error(err))
	}

	client.UserID = id.UserID(cfg.Matrix.Username)
	client.DeviceID = id.DeviceID("bot-device")
	client.AccessToken = cfg.Matrix.AccessToken

	cryptoHelper, err := cryptohelper.NewCryptoHelper(client, []byte(cfg.Matrix.CryptoPickleKey), cfg.Database.Path)
	if err != nil {
		logger.Fatal("Failed to create crypto helper", zap.Error(err))
	}

	err = cryptoHelper.Init(context.TODO())
	if err != nil {
		logger.Fatal("Failed to initialize crypto helper", zap.Error(err))
	}
	client.Crypto = cryptoHelper

	logger.Info("Bot initialized successfully")
}
