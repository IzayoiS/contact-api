package main

import (
	"contact-api/database"
	"os"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	database.Connect()
	
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})
	
	port := os.Getenv("PORT")
	
	app.Listen(":" + port)
}