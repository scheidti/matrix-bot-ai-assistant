package config

import (
	"fmt"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

type Config struct {
	Matrix   MatrixConfig   `mapstructure:"matrix" validate:"required"`
	Database DatabaseConfig `mapstructure:"database" validate:"required"`
	HTTP     HTTPConfig     `mapstructure:"http" validate:"required"`
}

type MatrixConfig struct {
	Homeserver       string `mapstructure:"homeserver" validate:"required,url"`
	Username         string `mapstructure:"username" validate:"required"`
	AccessToken      string `mapstructure:"access_token" validate:"required"`
	Room             string `mapstructure:"room" validate:"required"`
	CryptoPickleKey  string `mapstructure:"crypto_pickle_key" validate:"required"`
	DeviceID         string `mapstructure:"device_id" validate:"required"`
}

type DatabaseConfig struct {
	Path string `mapstructure:"path" validate:"required"`
}

type HTTPConfig struct {
	Port string `mapstructure:"port" validate:"required"`
}

func Load() (*Config, error) {
	return LoadFromFile(".env")
}

func LoadFromFile(configFile string) (*Config, error) {
	viper.SetConfigFile(configFile)
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("error reading config file: %w", err)
			}
		}
	}

	config := &Config{
		Matrix: MatrixConfig{
			Homeserver:      viper.GetString("MATRIX_HOMESERVER"),
			Username:        viper.GetString("MATRIX_USERNAME"),
			AccessToken:     viper.GetString("MATRIX_ACCESS_TOKEN"),
			Room:            viper.GetString("MATRIX_ROOM"),
			CryptoPickleKey: viper.GetString("MATRIX_CRYPTO_PICKLE_KEY"),
			DeviceID:        viper.GetString("MATRIX_DEVICE_ID"),
		},
		Database: DatabaseConfig{
			Path: viper.GetString("MATRIX_DATABASE_PATH"),
		},
		HTTP: HTTPConfig{
			Port: viper.GetString("HTTP_PORT"),
		},
	}

	validate := validator.New()
	if err := validate.Struct(config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return config, nil
}
