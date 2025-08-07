package config

import (
	"os"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestLoad_ValidConfig(t *testing.T) {
	setupTest()
	defer teardownTest()

	setEnvVars(map[string]string{
		"MATRIX_HOMESERVER":        "https://matrix.example.com",
		"MATRIX_USERNAME":          "testbot",
		"MATRIX_ACCESS_TOKEN":      "testpass",
		"MATRIX_ROOM":              "!testroom:example.com",
		"MATRIX_DATABASE_PATH":     "/path/to/database.db",
		"MATRIX_CRYPTO_PICKLE_KEY": "testpicklekey",
		"MATRIX_DEVICE_ID":         "test-device",
		"HTTP_PORT":                "8080",
	})

	config, err := Load()
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if config.Matrix.Homeserver != "https://matrix.example.com" {
		t.Errorf("Expected homeserver 'https://matrix.example.com', got: %s", config.Matrix.Homeserver)
	}
	if config.Matrix.Username != "testbot" {
		t.Errorf("Expected username 'testbot', got: %s", config.Matrix.Username)
	}
	if config.Matrix.AccessToken != "testpass" {
		t.Errorf("Expected password 'testpass', got: %s", config.Matrix.AccessToken)
	}
	if config.Matrix.Room != "!testroom:example.com" {
		t.Errorf("Expected room '!testroom:example.com', got: %s", config.Matrix.Room)
	}
	if config.Database.Path != "/path/to/database.db" {
		t.Errorf("Expected database path '/path/to/database.db', got: %s", config.Database.Path)
	}
	if config.Matrix.CryptoPickleKey != "testpicklekey" {
		t.Errorf("Expected crypto pickle key 'testpicklekey', got: %s", config.Matrix.CryptoPickleKey)
	}
	if config.Matrix.DeviceID != "test-device" {
		t.Errorf("Expected device ID 'test-device', got: %s", config.Matrix.DeviceID)
	}
	if config.HTTP.Port != "8080" {
		t.Errorf("Expected HTTP port '8080', got: %s", config.HTTP.Port)
	}
}

func TestLoad_MissingHomeserver(t *testing.T) {
	setupTest()
	defer teardownTest()

	setEnvVars(map[string]string{
		"MATRIX_USERNAME":          "testbot",
		"MATRIX_ACCESS_TOKEN":      "testpass",
		"MATRIX_ROOM":              "!testroom:example.com",
		"MATRIX_DATABASE_PATH":     "/path/to/database.db",
		"MATRIX_CRYPTO_PICKLE_KEY": "testpicklekey",
		"MATRIX_DEVICE_ID":         "test-device",
		"HTTP_PORT":                "8080",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for missing homeserver, got nil")
	}

	if !strings.Contains(err.Error(), "config validation failed") || !strings.Contains(err.Error(), "Homeserver") {
		t.Errorf("Expected validation error for Homeserver, got: %s", err.Error())
	}
}

func TestLoad_MissingUsername(t *testing.T) {
	setupTest()
	defer teardownTest()

	setEnvVars(map[string]string{
		"MATRIX_HOMESERVER":        "https://matrix.example.com",
		"MATRIX_ACCESS_TOKEN":      "testpass",
		"MATRIX_ROOM":              "!testroom:example.com",
		"MATRIX_DATABASE_PATH":     "/path/to/database.db",
		"MATRIX_CRYPTO_PICKLE_KEY": "testpicklekey",
		"MATRIX_DEVICE_ID":         "test-device",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for missing username, got nil")
	}

	if !strings.Contains(err.Error(), "config validation failed") || !strings.Contains(err.Error(), "Username") {
		t.Errorf("Expected validation error for Username, got: %s", err.Error())
	}
}

func TestLoad_MissingPassword(t *testing.T) {
	setupTest()
	defer teardownTest()

	setEnvVars(map[string]string{
		"MATRIX_HOMESERVER":        "https://matrix.example.com",
		"MATRIX_USERNAME":          "testbot",
		"MATRIX_ROOM":              "!testroom:example.com",
		"MATRIX_DATABASE_PATH":     "/path/to/database.db",
		"MATRIX_CRYPTO_PICKLE_KEY": "testpicklekey",
		"MATRIX_DEVICE_ID":         "test-device",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for missing password, got nil")
	}

	if !strings.Contains(err.Error(), "config validation failed") || !strings.Contains(err.Error(), "AccessToken") {
		t.Errorf("Expected validation error for AccessToken, got: %s", err.Error())
	}
}

func TestLoad_MissingRoom(t *testing.T) {
	setupTest()
	defer teardownTest()

	setEnvVars(map[string]string{
		"MATRIX_HOMESERVER":        "https://matrix.example.com",
		"MATRIX_USERNAME":          "testbot",
		"MATRIX_ACCESS_TOKEN":      "testpass",
		"MATRIX_DATABASE_PATH":     "/path/to/database.db",
		"MATRIX_CRYPTO_PICKLE_KEY": "testpicklekey",
		"MATRIX_DEVICE_ID":         "test-device",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for missing room, got nil")
	}

	if !strings.Contains(err.Error(), "config validation failed") || !strings.Contains(err.Error(), "Room") {
		t.Errorf("Expected validation error for Room, got: %s", err.Error())
	}
}

func TestLoad_MissingDatabasePath(t *testing.T) {
	setupTest()
	defer teardownTest()

	setEnvVars(map[string]string{
		"MATRIX_HOMESERVER":        "https://matrix.example.com",
		"MATRIX_USERNAME":          "testbot",
		"MATRIX_ACCESS_TOKEN":      "testpass",
		"MATRIX_ROOM":              "!testroom:example.com",
		"MATRIX_CRYPTO_PICKLE_KEY": "testpicklekey",
		"MATRIX_DEVICE_ID":         "test-device",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for missing database path, got nil")
	}

	if !strings.Contains(err.Error(), "config validation failed") || !strings.Contains(err.Error(), "Path") {
		t.Errorf("Expected validation error for Path, got: %s", err.Error())
	}
}

func TestLoad_MissingCryptoPickleKey(t *testing.T) {
	setupTest()
	defer teardownTest()

	setEnvVars(map[string]string{
		"MATRIX_HOMESERVER":    "https://matrix.example.com",
		"MATRIX_USERNAME":      "testbot",
		"MATRIX_ACCESS_TOKEN":  "testpass",
		"MATRIX_ROOM":          "!testroom:example.com",
		"MATRIX_DATABASE_PATH": "/path/to/database.db",
		"MATRIX_DEVICE_ID":     "test-device",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for missing crypto pickle key, got nil")
	}

	if !strings.Contains(err.Error(), "config validation failed") || !strings.Contains(err.Error(), "CryptoPickleKey") {
		t.Errorf("Expected validation error for CryptoPickleKey, got: %s", err.Error())
	}
}

func TestLoad_MissingDeviceID(t *testing.T) {
	setupTest()
	defer teardownTest()

	setEnvVars(map[string]string{
		"MATRIX_HOMESERVER":        "https://matrix.example.com",
		"MATRIX_USERNAME":          "testbot",
		"MATRIX_ACCESS_TOKEN":      "testpass",
		"MATRIX_ROOM":              "!testroom:example.com",
		"MATRIX_DATABASE_PATH":     "/path/to/database.db",
		"MATRIX_CRYPTO_PICKLE_KEY": "testpicklekey",
		"HTTP_PORT":                "8080",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for missing device ID, got nil")
	}

	if !strings.Contains(err.Error(), "config validation failed") || !strings.Contains(err.Error(), "DeviceID") {
		t.Errorf("Expected validation error for DeviceID, got: %s", err.Error())
	}
}

func TestLoad_MissingHTTPPort(t *testing.T) {
	setupTest()
	defer teardownTest()

	setEnvVars(map[string]string{
		"MATRIX_HOMESERVER":        "https://matrix.example.com",
		"MATRIX_USERNAME":          "testbot",
		"MATRIX_ACCESS_TOKEN":      "testpass",
		"MATRIX_ROOM":              "!testroom:example.com",
		"MATRIX_DATABASE_PATH":     "/path/to/database.db",
		"MATRIX_CRYPTO_PICKLE_KEY": "testpicklekey",
		"MATRIX_DEVICE_ID":         "test-device",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for missing HTTP port, got nil")
	}

	if !strings.Contains(err.Error(), "config validation failed") || !strings.Contains(err.Error(), "Port") {
		t.Errorf("Expected validation error for Port, got: %s", err.Error())
	}
}

func TestLoad_InvalidHomeserverURL(t *testing.T) {
	setupTest()
	defer teardownTest()

	setEnvVars(map[string]string{
		"MATRIX_HOMESERVER":        "not-a-valid-url",
		"MATRIX_USERNAME":          "testbot",
		"MATRIX_ACCESS_TOKEN":      "testpass",
		"MATRIX_ROOM":              "!testroom:example.com",
		"MATRIX_DATABASE_PATH":     "/path/to/database.db",
		"MATRIX_CRYPTO_PICKLE_KEY": "testpicklekey",
		"MATRIX_DEVICE_ID":         "test-device",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for invalid homeserver URL, got nil")
	}

	if !strings.Contains(err.Error(), "config validation failed") || !strings.Contains(err.Error(), "Homeserver") || !strings.Contains(err.Error(), "url") {
		t.Errorf("Expected validation error for Homeserver URL, got: %s", err.Error())
	}
}

func TestLoad_FromEnvFile(t *testing.T) {
	setupTest()
	defer teardownTest()

	envContent := `MATRIX_HOMESERVER=https://matrix.file.com
MATRIX_USERNAME=filebot
MATRIX_ACCESS_TOKEN=filepass
MATRIX_ROOM=!fileroom:example.com
MATRIX_DATABASE_PATH=/file/database.db
MATRIX_CRYPTO_PICKLE_KEY=filepicklekey
MATRIX_DEVICE_ID=file-device
HTTP_PORT=8080
`

	testFile := ".env.test"
	if err := os.WriteFile(testFile, []byte(envContent), 0644); err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}
	defer os.Remove(testFile)

	config, err := LoadFromFile(testFile)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if config.Matrix.Homeserver != "https://matrix.file.com" {
		t.Errorf("Expected homeserver from file 'https://matrix.file.com', got: %s", config.Matrix.Homeserver)
	}
	if config.Matrix.Username != "filebot" {
		t.Errorf("Expected username from file 'filebot', got: %s", config.Matrix.Username)
	}
}

func TestLoad_EnvVariableOverridesFile(t *testing.T) {
	setupTest()
	defer teardownTest()

	envContent := `MATRIX_HOMESERVER=https://matrix.file.com
MATRIX_USERNAME=filebot
MATRIX_ACCESS_TOKEN=filepass
MATRIX_ROOM=!fileroom:example.com
MATRIX_DATABASE_PATH=/file/database.db
MATRIX_CRYPTO_PICKLE_KEY=filepicklekey
MATRIX_DEVICE_ID=file-device
HTTP_PORT=8080
`

	testFile := ".env.test"
	if err := os.WriteFile(testFile, []byte(envContent), 0644); err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}
	defer os.Remove(testFile)

	setEnvVars(map[string]string{
		"MATRIX_HOMESERVER": "https://matrix.env.com",
		"MATRIX_USERNAME":   "envbot",
	})

	config, err := LoadFromFile(testFile)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if config.Matrix.Homeserver != "https://matrix.env.com" {
		t.Errorf("Expected homeserver from env 'https://matrix.env.com', got: %s", config.Matrix.Homeserver)
	}
	if config.Matrix.Username != "envbot" {
		t.Errorf("Expected username from env 'envbot', got: %s", config.Matrix.Username)
	}
	if config.Matrix.AccessToken != "filepass" {
		t.Errorf("Expected password from file 'filepass', got: %s", config.Matrix.AccessToken)
	}
}

func setupTest() {
	viper.Reset()
}

func teardownTest() {
	clearEnvVars([]string{
		"MATRIX_HOMESERVER",
		"MATRIX_USERNAME",
		"MATRIX_ACCESS_TOKEN",
		"MATRIX_ROOM",
		"MATRIX_DATABASE_PATH",
		"MATRIX_CRYPTO_PICKLE_KEY",
		"MATRIX_DEVICE_ID",
		"HTTP_PORT",
	})
}

func setEnvVars(vars map[string]string) {
	for key, value := range vars {
		os.Setenv(key, value)
	}
}

func clearEnvVars(vars []string) {
	for _, key := range vars {
		os.Unsetenv(key)
	}
}
