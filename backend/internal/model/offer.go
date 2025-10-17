package model

import "time"

type Offer struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	BusinessID       uint      `gorm:"not null" json:"business_id"` // FK → businesses.id
	Title            string    `gorm:"type:varchar(150);not null" json:"title"`
	Description      string    `gorm:"type:text" json:"description"`
	Price            float64   `gorm:"type:decimal(10,2)" json:"price"`
	TotalPortion     int       `json:"total_portion"`
	RemainingPortion int       `json:"remaining_portion"`
	PickupStart      time.Time `json:"pickup_start"`
	PickupEnd        time.Time `json:"pickup_end"`
	ImageURL         string    `gorm:"type:varchar(255)" json:"image_url"`
	Status           string    `gorm:"type:varchar(20);default:'tidak_aktif'" json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	// Relasi
	Business Business `gorm:"foreignKey:BusinessID" json:"business"`
}
