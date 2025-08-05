package models

import (
	"time"

	"github.com/google/uuid"
)

type Contact struct {
    ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
    Name      string    `json:"name" validate:"required"`
    Gender    string    `json:"gender" validate:"required,oneof=male female"`
    Phone     string    `json:"phone" validate:"required,e164"`
    Email     string    `json:"email" validate:"required,email"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
