package main

import (
	dbpkg "gitlab.spesolution.net/yogi.subekti/vault-project/pkg/database"

	"github.com/gofiber/fiber/v2"
	"gitlab.spesolution.net/yogi.subekti/vault-project/config"
	"gitlab.spesolution.net/yogi.subekti/vault-project/internal/user"
	"gitlab.spesolution.net/yogi.subekti/vault-project/pkg/log"
	"gitlab.spesolution.net/yogi.subekti/vault-project/pkg/vault"
)

func main() {
	// Initialize logger
	log.Init()
	log.Logger.Info("Logger initialized")

	// Load config
	config.LoadEnv()
	cfg := config.GetConfig()

	vClient := vault.NewClient(cfg.VaultAddr)

	// ambil dari env atau secret file
	roleID := cfg.VaultRoleID
	secretID := cfg.VaultSecretID

	token, err := vClient.LoginWithAppRole(roleID, secretID)
	if err != nil {
		log.Logger.Errorf("Vault login failed: %v", err)
	}

	// ambil env config dari vault
	env, err := vClient.GetKVSecret(token, "kv/data/final-project")
	if err != nil {
		log.Logger.Errorf("Get env from Vault failed: %v", err)
	}

	// ambil static DB creds
	username, password, err := vClient.GetStaticDBCreds(token, "database/static-creds/root")
	if err != nil {
		log.Logger.Errorf("Get DB credentials failed: %v", err)
	}

	db, err := dbpkg.Connect(&dbpkg.DBParams{
		Username: username,
		Password: password,
		Host:     env["MYSQL_HOST"].(string),
		Port:     env["MYSQL_PORT"].(string),
		Name:     env["MYSQL_DATABASE"].(string),
	})
	if err != nil {
		log.Logger.Fatal("DB connection failed: ", err)
	}
	defer db.Close()

	userRepo := user.NewMySQLUserRepository(db)
	userUC := user.NewUserUseCase(userRepo)

	app := fiber.New()

	user.NewUserHandler(app, userUC)

	log.Logger.Info("Server running at :8080")
	log.Logger.Fatal(app.Listen(":8080"))
}
