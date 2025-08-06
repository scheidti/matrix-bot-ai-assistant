# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Matrix bot AI assistant written in Go. The project is in early development stage with a basic skeleton structure.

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
- **main.go**: Application entry point that loads configuration and starts the bot
- **config/**: Configuration management package using Viper
  - `config.go`: Configuration structs and loading logic
  - `config_test.go`: Comprehensive test suite for configuration loading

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
- `MATRIX_PASSWORD`: Bot password (minimum 1 character)
- `MATRIX_ROOM`: Matrix room ID (e.g., !room_id:example.com)
- `MATRIX_DATABASE_PATH`: SQLite database file path

**Validation Features:**
- URL validation for homeserver
- Required field validation for all config values
- Detailed error messages for validation failures

### Dependencies
- **Viper**: Configuration management with support for files and environment variables
- **go-playground/validator**: Struct validation with tags for declarative validation rules
- **Zap**: Structured logging (configured but not yet used)

## Environment Setup

1. Copy `.env.example` to `.env`
2. Update the values in `.env` with your Matrix server details
3. The `.gitignore` excludes `.env` from version control for security