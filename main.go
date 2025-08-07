package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/scheidti/matrix-bot-ai-assistant/config"
	"github.com/scheidti/matrix-bot-ai-assistant/logging"
	"github.com/scheidti/matrix-bot-ai-assistant/matrix"
	"go.uber.org/zap"
	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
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

	client, cryptoHelper, err := matrix.NewClient(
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

	syncer := client.Syncer.(*mautrix.DefaultSyncer)
	syncer.OnEventType(event.EventMessage, func(ctx context.Context, evt *event.Event) {
		logger.Info("Received message",
			zap.String("room", evt.RoomID.String()),
			zap.String("sender", evt.Sender.String()),
			zap.String("type", evt.Type.String()),
			zap.String("id", evt.ID.String()),
			zap.String("body", evt.Content.AsMessage().Body))
	})

	logger.Info("Bot initialized successfully")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		logger.Info("Starting sync...")
		err := client.SyncWithContext(ctx)
		if err != nil && ctx.Err() == nil {
			logger.Error("Sync failed", zap.Error(err))
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("Bot is running. Press Ctrl+C to stop.")
	<-sigChan
	logger.Info("Received shutdown signal. Stopping bot...")
	cancel()

	logger.Info("Closing crypto helper...")
	err = cryptoHelper.Close()
	if err != nil {
		logger.Error("Failed to close crypto helper", zap.Error(err))
	} else {
		logger.Info("Crypto helper closed successfully")
	}
}
