# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Matrix bot AI assistant written in Go. The project has evolved from a basic skeleton to include functional Matrix client initialization, room management, and structured logging.

**Module**: `github.com/scheidti/matrix-bot-ai-assistant`
**Go Version**: 1.24.5

## Development Commands

### Build and Run
```bash
go build -o matrix-bot main.go
./matrix-bot
```

### Development
```bash
go run main.go
```

### Testing
```bash
go test ./...
```

### Dependencies
```bash
go mod tidy          # Update dependencies
go mod download      # Download dependencies
```

## Architecture

### Package Structure
- **main.go**: Application entry point with configuration loading, Matrix client initialization with E2EE support, room joining, message handling, HTTP server startup, and graceful shutdown
- **config/**: Configuration management package using Viper
  - `config.go`: Configuration structs and loading logic with validation
  - `config_test.go`: Comprehensive test suite for configuration loading
- **logging/**: Structured logging package using Zap
  - `logger.go`: Logger configuration with production and development modes
  - `logger_test.go`: Tests for logger functionality
- **matrix/**: Matrix client functionality
  - `client.go`: Matrix client initialization with cryptographic support
  - `room.go`: Room management including automatic room joining
- **http/**: HTTP REST API server functionality
  - `server.go`: Gin-based HTTP server with structured logging and Matrix message sending

### Configuration System
Configuration is managed through the `config` package using Viper with struct-based validation. The system:
- Loads from `.env` file and environment variables (env vars take priority)
- Uses `go-playground/validator` for declarative validation with struct tags
- Validates required fields and data formats (e.g., URL validation for homeserver)
- Supports both development (.env file) and production (env vars) deployment
- Provides `Load()` for production and `LoadFromFile()` for testing with custom config files

**Required Environment Variables:**
- `MATRIX_HOMESERVER`: Matrix homeserver URL (validated as proper URL)
- `MATRIX_USERNAME`: Bot username
- `MATRIX_ACCESS_TOKEN`: Bot access token for Matrix authentication
- `MATRIX_ROOM`: Matrix room ID (e.g., !room_id:example.com)
- `MATRIX_CRYPTO_PICKLE_KEY`: Encryption key for E2EE crypto store
- `MATRIX_DATABASE_PATH`: SQLite database file path for crypto store
- `MATRIX_DEVICE_ID`: Device ID for Matrix client
- `HTTP_PORT`: HTTP server port (e.g., 8080)

**Validation Features:**
- URL validation for homeserver
- Required field validation for all config values
- Detailed error messages for validation failures

### Matrix Client System
The `matrix` package provides Matrix protocol functionality:
- **Client Initialization**: Creates authenticated Matrix client with E2EE support via `mautrix` library
- **Cryptographic Support**: Integrated `cryptohelper` for end-to-end encryption using SQLite crypto store
- **Room Management**: Automatic room joining with membership verification
- **Device Management**: Configurable device ID for consistent crypto identity
- **Message Processing**: Event handling system that processes incoming Matrix messages with structured logging

### HTTP REST API System
The `http` package provides REST API functionality via Gin framework:
- **REST Endpoint**: `POST /message` endpoint for sending messages to Matrix room
- **JSON Input**: Accepts `{"message": "text"}` JSON payload with validation
- **Matrix Integration**: Automatically sends received messages to configured Matrix room
- **Structured Logging**: Integrated with Zap logger using `gin-contrib/zap` middleware
- **Error Handling**: Proper HTTP status codes and JSON error responses
- **Graceful Shutdown**: HTTP server shutdown with timeout handling

### Logging System  
The `logging` package provides structured logging via Zap:
- **Production Mode**: JSON formatted logs with info level and above
- **Development Mode**: Console formatted logs with color coding and debug level
- **HTTP Integration**: HTTP requests logged as structured JSON via `gin-contrib/zap`
- **Configurable**: Supports custom log levels and output destinations

### Dependencies
- **maunium.net/go/mautrix**: Matrix client library with E2EE support (v0.24.2)
- **Gin**: HTTP web framework for REST API endpoints (v1.10.1)
- **gin-contrib/zap**: Gin middleware for Zap structured logging integration (v1.1.5)
- **Viper**: Configuration management with support for files and environment variables
- **go-playground/validator**: Struct validation with tags for declarative validation rules
- **Zap**: Structured logging with production and development configurations
- **SQLite3**: Database backend for Matrix crypto store

## Environment Setup

1. Copy `.env.example` to `.env`
2. Update the values in `.env` with your Matrix server details:
   - Set `MATRIX_HOMESERVER` to your Matrix homeserver URL
   - Set `MATRIX_USERNAME` to your bot's Matrix user ID
   - Set `MATRIX_ACCESS_TOKEN` to your bot's access token
   - Set `MATRIX_ROOM` to the room ID where the bot should operate
   - Set `MATRIX_CRYPTO_PICKLE_KEY` to a secure key for E2EE crypto store
   - Set `MATRIX_DATABASE_PATH` to the SQLite database file path
   - Set `HTTP_PORT` to the desired HTTP server port (e.g., 8080)
3. The `.gitignore` excludes `.env` from version control for security

## Current Functionality

The bot currently provides:
- **Authentication**: Secure Matrix client authentication using access tokens
- **E2EE Support**: Full end-to-end encryption support with persistent crypto store
- **Room Management**: Automatic room joining with membership verification  
- **Message Handling**: Real-time processing of Matrix messages with event logging
- **HTTP REST API**: POST /message endpoint for sending messages to Matrix room via HTTP
- **JSON API**: Accepts JSON payloads with message content and validation
- **Dual Server Mode**: Concurrent operation of Matrix client and HTTP server
- **Graceful Shutdown**: Signal handling (SIGINT/SIGTERM) with proper cleanup of both Matrix client and HTTP server
- **Structured Logging**: Comprehensive logging of bot operations, Matrix events, and HTTP requests
- **Configuration Management**: Robust configuration loading with validation for all components

## HTTP API Usage

### Send Message to Matrix Room
```bash
# Send a message via HTTP POST
curl -X POST http://localhost:8080/message \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello from REST API!"}'

# Response on success (200 OK)
{"status": "Message sent successfully"}

# Response on error (400 Bad Request)
{"error": "Invalid JSON or missing message field"}

# Response on server error (500 Internal Server Error)  
{"error": "Failed to send message to Matrix room"}
```

### API Endpoint Details
- **URL**: `POST /message`
- **Content-Type**: `application/json`
- **Request Body**: `{"message": "your_message_text"}`
- **Authentication**: None (internal use)
- **Logging**: All requests logged with structured JSON via Zap

## Database Files

The application creates several SQLite database files for crypto operations:
- `matrix.db`: Main crypto store database
- `matrix.db-shm`: Shared memory file for SQLite WAL mode
- `matrix.db-wal`: Write-ahead log file for SQLite WAL mode