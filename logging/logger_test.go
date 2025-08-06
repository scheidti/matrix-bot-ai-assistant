package logging

import (
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name   string
		config Config
	}{
		{
			name: "production config",
			config: Config{
				Level:       zapcore.InfoLevel,
				Development: false,
			},
		},
		{
			name: "development config",
			config: Config{
				Level:       zapcore.DebugLevel,
				Development: true,
			},
		},
		{
			name: "warn level config",
			config: Config{
				Level:       zapcore.WarnLevel,
				Development: false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := New(tt.config)
			if logger == nil {
				t.Error("New() returned nil logger")
			}
			
			defer logger.Sync()
		})
	}
}

func TestNewProduction(t *testing.T) {
	logger := NewProduction()
	if logger == nil {
		t.Error("NewProduction() returned nil logger")
	}
	
	defer logger.Sync()
}

func TestNewDevelopment(t *testing.T) {
	logger := NewDevelopment()
	if logger == nil {
		t.Error("NewDevelopment() returned nil logger")
	}
	
	defer logger.Sync()
}

func TestLoggerOutput(t *testing.T) {
	core, recorded := observer.New(zapcore.InfoLevel)
	logger := zap.New(core)
	
	logger.Info("test message", zap.String("key", "value"))
	
	entries := recorded.All()
	if len(entries) != 1 {
		t.Errorf("Expected 1 log entry, got %d", len(entries))
	}
	
	entry := entries[0]
	if entry.Message != "test message" {
		t.Errorf("Expected message 'test message', got '%s'", entry.Message)
	}
	
	if entry.Level != zapcore.InfoLevel {
		t.Errorf("Expected level Info, got %v", entry.Level)
	}
	
	if len(entry.Context) != 1 {
		t.Errorf("Expected 1 context field, got %d", len(entry.Context))
	}
	
	if entry.Context[0].Key != "key" || entry.Context[0].String != "value" {
		t.Errorf("Expected context field 'key': 'value', got '%s': '%s'", 
			entry.Context[0].Key, entry.Context[0].String)
	}
}

func TestLogLevels(t *testing.T) {
	tests := []struct {
		name     string
		level    zapcore.Level
		logLevel zapcore.Level
		shouldLog bool
	}{
		{
			name:      "debug level with debug log",
			level:     zapcore.DebugLevel,
			logLevel:  zapcore.DebugLevel,
			shouldLog: true,
		},
		{
			name:      "info level with debug log",
			level:     zapcore.InfoLevel,
			logLevel:  zapcore.DebugLevel,
			shouldLog: false,
		},
		{
			name:      "info level with info log",
			level:     zapcore.InfoLevel,
			logLevel:  zapcore.InfoLevel,
			shouldLog: true,
		},
		{
			name:      "warn level with info log",
			level:     zapcore.WarnLevel,
			logLevel:  zapcore.InfoLevel,
			shouldLog: false,
		},
		{
			name:      "warn level with warn log",
			level:     zapcore.WarnLevel,
			logLevel:  zapcore.WarnLevel,
			shouldLog: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core, recorded := observer.New(tt.level)
			logger := zap.New(core)
			
			switch tt.logLevel {
			case zapcore.DebugLevel:
				logger.Debug("test message")
			case zapcore.InfoLevel:
				logger.Info("test message")
			case zapcore.WarnLevel:
				logger.Warn("test message")
			}
			
			entries := recorded.All()
			if tt.shouldLog && len(entries) == 0 {
				t.Error("Expected log entry but none was recorded")
			}
			if !tt.shouldLog && len(entries) > 0 {
				t.Error("Expected no log entry but one was recorded")
			}
		})
	}
}