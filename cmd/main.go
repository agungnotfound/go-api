package main

import (
	"github.com/gofiber/fiber/v2"
	"gitlab.spesolution.net/yogi.subekti/vault-project/config"
	"gitlab.spesolution.net/yogi.subekti/vault-project/internal/user"
	"gitlab.spesolution.net/yogi.subekti/vault-project/pkg/database"
	"gitlab.spesolution.net/yogi.subekti/vault-project/pkg/log"
)

func main() {
	// Initialize logger
	log.Init()
	log.Logger.Info("Logger initialized")

	// Load config
	config.LoadEnv()
	cfg := config.GetConfig()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Logger.Fatal("Failed to connect to DB:", err)
	}
	defer db.Close()

	userRepo := user.NewMySQLUserRepository(db)
	userUC := user.NewUserUseCase(userRepo)

	app := fiber.New()

	user.NewUserHandler(app, userUC)

	log.Logger.Info("Server running at :8080")
	log.Logger.Fatal(app.Listen(":8080"))
}
