package main

import (
	"contact-api/config"
	"contact-api/database"
	"contact-api/routes"
	"os"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	config.LoadEnv()
	database.Connect()

	routes.SetupRoutes(app)
	
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})
	
	port := os.Getenv("PORT")
	
	app.Listen(":" + port)
}