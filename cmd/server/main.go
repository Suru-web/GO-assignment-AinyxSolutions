package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"github.com/Suru-web/go-user-api/config"
	db "github.com/Suru-web/go-user-api/db/sqlc"
	"github.com/Suru-web/go-user-api/internal/handler"
	"github.com/Suru-web/go-user-api/internal/repository"
	"github.com/Suru-web/go-user-api/internal/routes"
	"github.com/Suru-web/go-user-api/internal/service"
)

func main() {
	cfg := config.Load()

	if cfg.DBURL == "" {
		log.Fatal("DATABASE_URL not set")
	}

	dbPool := repository.NewDBPool(cfg.DBURL)
	defer dbPool.Close()

	app := fiber.New()

	queries := db.New(dbPool)
	userRepo := repository.NewUserRepository(queries)

	_ = userRepo
	userService := service.NewUserService(userRepo)
	
	_ = userService
	userHandler := handler.NewUserHandler(userService)
	routes.RegisterUserRoutes(app, userHandler)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	log.Println("Server running on http://localhost:3000")
	log.Fatal(app.Listen(":3000"))

	_ = queries // silence unused warning for now
}
