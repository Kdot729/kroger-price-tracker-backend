package config

import (
	"github.com/joho/godotenv"

	coreModuleEnv "go-core-module/config/env"
)

type KrogerConfig struct {
	ClientID     string
	ClientSecret string
	LocationID   string
	DatabaseURL  string
}

func LoadEnv() (KrogerConfig, error) {
	_ = godotenv.Load()

	env := coreModuleEnv.OsEnv{}

	clientID, err := coreModuleEnv.RequiredEnv(env, "KROGER_CLIENT_ID")
	if err != nil {
		return KrogerConfig{}, err
	}

	clientSecret, err := coreModuleEnv.RequiredEnv(env, "KROGER_CLIENT_SECRET")
	if err != nil {
		return KrogerConfig{}, err
	}

	locationID, err := coreModuleEnv.RequiredEnv(env, "KROGER_LOCATION_ID")
	if err != nil {
		return KrogerConfig{}, err
	}

	databaseUrl, err := coreModuleEnv.RequiredEnv(env, "DATABASE_URL")
	if err != nil {
		return KrogerConfig{}, err
	}

	return KrogerConfig{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		LocationID:   locationID,
		DatabaseURL:  databaseUrl,
	}, nil
}
