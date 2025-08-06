package models

import (
	"github.com/google/uuid"
)

type Terminal struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Name     string    `gorm:"size:100" json:"name"`
	Location string    `gorm:"size:255" json:"location"`
}
