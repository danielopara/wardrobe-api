package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	PinHash      *string   `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
	Items        []Item    `gorm:"constraint:OnDelete:CASCADE" json:"-"`
}

type Item struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserId    uuid.UUID `gorm:"type:uuid;not null;index" json:"-"`
	Name      string    `gorm:"not null" json:"name"`
	Category  string    `gorm:"not null;check:chk_items_category,category IN ('tops', 'trousers', 'footwear', 'accessories', 'underwear')" json:"category"`
	Color     *string   `json:"color"`
	Brand     *string   `json:"brand"`
	Size      *string   `json:"size"`
	IsPrivate bool      `gorm:"not null;default:false" json:"isPrivate"`
	PhotoURL  *string   `json:"photoUrl"`
	CreatedAt time.Time `json:"createdAt"`
}
