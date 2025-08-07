package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/scheidti/matrix-bot-ai-assistant/config"
	httpserver "github.com/scheidti/matrix-bot-ai-assistant/http"
	"github.com/scheidti/matrix-bot-ai-assistant/logging"
	"github.com/scheidti/matrix-bot-ai-assistant/matrix"
	"go.uber.org/zap"
	"maunium.net/go/mautrix/id"
)

func main() {
	logger := logging.NewProduction()
	defer logger.Sync()

	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load configuration", zap.Error(err))
	}

	logger.Info("Matrix Bot AI Assistant starting...",
		zap.String("homeserver", cfg.Matrix.Homeserver),
		zap.String("username", cfg.Matrix.Username),
		zap.String("room", cfg.Matrix.Room),
		zap.String("database_path", cfg.Database.Path),
		zap.String("http_port", cfg.HTTP.Port))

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

	matrix.SetupMessageHandler(client, logger, cfg.Matrix.Room, cfg.Matrix.Username)
	logger.Info("Bot initialized successfully")

	server := httpserver.NewServer(client, id.RoomID(cfg.Matrix.Room), logger)
	router := server.SetupRoutes()

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.HTTP.Port),
		Handler: router,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		logger.Info("Starting HTTP server", zap.String("port", cfg.HTTP.Port))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server failed", zap.Error(err))
		}
	}()

	go func() {
		logger.Info("Starting sync...")
		err := client.SyncWithContext(ctx)
		if err != nil && ctx.Err() == nil {
			logger.Error("Sync failed", zap.Error(err))
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("Bot is running. Press Ctrl+C to stop")
	<-sigChan
	logger.Info("Received shutdown signal. Stopping bot...")
	cancel()

	logger.Info("Shutting down HTTP server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown failed", zap.Error(err))
	} else {
		logger.Info("HTTP server shut down successfully")
	}

	logger.Info("Closing crypto helper...")
	err = cryptoHelper.Close()
	if err != nil {
		logger.Error("Failed to close crypto helper", zap.Error(err))
	} else {
		logger.Info("Crypto helper closed successfully")
	}
}
