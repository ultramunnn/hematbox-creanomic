package model

import "time"

type Business struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	UserID       uint   `gorm:"column:user_id;not null" json:"user_id"`
	BusinessName string `gorm:"type:varchar(150);not null" json:"business_name"`
	Address      string `gorm:"type:text" json:"address"`
	Description  string    `gorm:"type:text" json:"description"` // <-- TAMBAHKAN BARIS INI
	ImageURL     string `gorm:"type:varchar(255)" json:"image_url"`
	Latitude    float64   `gorm:"type:decimal(10,8)" json:"latitude"`
	Longitude   float64   `gorm:"type:decimal(11,8)" json:"longitude"`
	PhoneNumber string    `gorm:"type:varchar(20)" json:"phone_number"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relasi
	User   User    `gorm:"foreignKey:UserID;references:ID" json:"User"`
	Offers []Offer `gorm:"foreignKey:BusinessID" json:"Offers"`
}
