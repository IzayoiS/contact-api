package controllers

import (
	"contact-api/models"
	"contact-api/services"

	"github.com/gofiber/fiber/v2"
)

func CreateContact(c *fiber.Ctx) error {
	contact := new(models.Contact)
	if err := c.BodyParser(contact); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status": "error",
			"message": "Invalid request"})
	}

	err := services.CreateContact(contact)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status": "error",
			"message": err.Error()})
	}

	return c.Status(201).JSON(contact)
}

func GetContact(c *fiber.Ctx) error {
	id := c.Params("id")
	contact, err := services.GetContactByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status": "error",
			"message": "Contact not found"})
	}
	return c.JSON(contact)
}

func GetContacts(c *fiber.Ctx) error {
	page := c.Query("page", "1")
	limit := c.Query("limit", "10")
	gender := c.Query("gender", "")

	contacts, err := services.GetAllContacts(page, limit, gender)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status": "error",
			"message": err.Error()})
	}
	return c.JSON(fiber.Map{
		"data":  contacts,
		"page":  page,
		"limit": limit,
	})
}

func UpdateContact(c *fiber.Ctx) error {
	id := c.Params("id")
	contact := new(models.Contact)
	if err := c.BodyParser(contact); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status": "error",
			"message": "Invalid input"})
	}

	err := services.UpdateContact(id, contact)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status": "error",
			"message": err.Error()})
	}
	return c.JSON(fiber.Map{
		"status": "success",
		"message": "Contact updated"})
}

func DeleteContact(c *fiber.Ctx) error {
	id := c.Params("id")
	err := services.DeleteContact(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status": "error",
			"message": "Contact not found"})
	}
	return c.JSON(fiber.Map{
		"status": "success",
		"message": "Contact deleted"})
}
