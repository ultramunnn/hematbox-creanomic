package model

import (
	"time"

	"gorm.io/gorm"
)

// Transaction merepresentasikan tabel 'transactions' di database
type Transaction struct {
	// gorm.Model menyediakan ID, CreatedAt, UpdatedAt, DeletedAt
	gorm.Model

	// Foreign Key yang menghubungkan ke tabel 'reservations'
	ReservationID          uint
	Reservation            Reservation `gorm:"foreignKey:ReservationID"`

	InvoiceCode            string      `gorm:"type:varchar(255);uniqueIndex;not null"`
	Amount                 float64     `gorm:"type:decimal(10,2);not null"`
	ServiceFee             float64     `gorm:"type:decimal(10,2);default:0"`
	PaymentMethod          string      `gorm:"type:varchar(50)"`
	PaymentStatus          string      `gorm:"type:varchar(50);not null;default:'pending'"`
	PaymentGatewayResponse string      `gorm:"type:text"`
	PaidAt                 *time.Time
}