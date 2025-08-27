package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	VaultToken    string
	VaultAddr     string
	VaultRoleID   string
	VaultSecretID string
}

// Load Env
func LoadEnv() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file ... | " + err.Error())
	}
}

// Get Config from env
func GetConfig() Config {
	return Config{
		VaultToken:    os.Getenv("VAULT_TOKEN"),
		VaultAddr:     os.Getenv("VAULT_ADDR"),
		VaultRoleID:   os.Getenv("VAULT_ROLE_ID"),
		VaultSecretID: os.Getenv("VAULT_SECRET_ID"),
	}
}
