package routes

import (
	"contact-api/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
    api := app.Group("/api/contacts")

    api.Get("/", controllers.GetContacts)
    api.Post("/", controllers.CreateContact)
    api.Get("/:id", controllers.GetContact)
    api.Patch("/:id", controllers.UpdateContact)
    api.Delete("/:id", controllers.DeleteContact)
}
