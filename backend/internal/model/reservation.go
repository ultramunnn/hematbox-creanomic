package model

import "time"

type Reservation struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	OfferID   uint      `gorm:"not null" json:"offer_id"`
	OrderCode string    `gorm:"type:varchar(50);unique;not null" json:"order_code"`
	PickupStart time.Time `gorm:"not null" json:"pickup_start"` // Waktu Mulai Ambil
	PickupEnd   time.Time `gorm:"not null" json:"pickup_end"`   // Waktu Selesai Ambil
	Quantity  int       `gorm:"not null" json:"quantity"`
	Status    string    `gorm:"type:enum('pending','confirmed','cancelled');default:'pending'" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User  User  `gorm:"foreignKey:UserID"`
	// Offer Offer `gorm:"foreignKey:OfferID"`
	// ▼▼▼ TAMBAHKAN CONSTRAINT DI BARIS INI ▼▼▼
Offer Offer `gorm:"foreignKey:OfferID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
// ▲▲▲ PERBAIKAN SELESAI ▲▲▲

	// ▼▼▼ PERBAIKAN DI SINI: HAPUS TAG GORM ▼▼▼
	Transaction *Transaction
	// ▲▲▲ PERBAIKAN SELESAI ▲▲▲
}
