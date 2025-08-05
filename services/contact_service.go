package services

import (
	"contact-api/database"
	"contact-api/models"

	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func CreateContact(contact *models.Contact) error {
	var existing models.Contact
	if err := database.DB.Where("email = ?", contact.Email).First(&existing).Error; err == nil {
		return errors.New("email already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	contact.ID = uuid.New()
	contact.CreatedAt = time.Now()
	contact.UpdatedAt = time.Now()

	return database.DB.Create(&contact).Error
}

func GetContactByID(id string) (*models.Contact, error) {
	var contact models.Contact
	err := database.DB.First(&contact, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &contact, nil
}

func GetAllContacts(pageStr, limitStr, gender string) ([]models.Contact, error) {
	var contacts []models.Contact
	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	query := database.DB.Limit(limit).Offset(offset)
	if gender != "" {
		query = query.Where("gender = ?", gender)
	}

	err := query.Find(&contacts).Error
	return contacts, err
}

func UpdateContact(id string, updateData *models.Contact) error {
	var contact models.Contact
	err := database.DB.First(&contact, "id = ?", id).Error
	if err != nil {
		return errors.New("Contact not found")
	}

	contact.Name = updateData.Name
	contact.Gender = updateData.Gender
	contact.Phone = updateData.Phone
	contact.Email = updateData.Email
	contact.UpdatedAt = time.Now()

	return database.DB.Save(&contact).Error
}

func DeleteContact(id string) error {
	return database.DB.Where("id = ?").Delete(&models.Contact{}, "id = ?", id).Error
}
