package repository

import (
	"creanomic/backend/config/database"
	"creanomic/backend/internal/model"
	"gorm.io/gorm"
)

// CreateTransaction menggunakan *gorm.DB untuk mendukung transaksi database
func CreateTransaction(tx *gorm.DB, transaction *model.Transaction) error {
	return tx.Create(transaction).Error
}

// GetTransactionsByUserID mengambil semua transaksi untuk user tertentu
func GetTransactionsByUserID(userID uint) ([]model.Transaction, error) {
	var transactions []model.Transaction
	// Query ini mengambil transaksi dengan menggabungkan tabel reservasi untuk memfilter berdasarkan user_id
	err := database.DB.
		Joins("JOIN reservations ON reservations.id = transactions.reservation_id").
		Where("reservations.user_id = ?", userID).
		Preload("Reservation.Offer"). // Muat detail penawaran
		Preload("Reservation.User").  // Muat detail user yang memesan
		Order("transactions.created_at DESC").
		Find(&transactions).Error
	return transactions, err
}

// GetTransactionByInvoiceCode mengambil detail satu transaksi berdasarkan kodenya
func GetTransactionByInvoiceCode(invoiceCode string) (*model.Transaction, error) {
	var transaction model.Transaction
	// Preload(clause.Associations) akan memuat semua relasi terkait (Reservation, dan relasi di dalamnya)
	err := database.DB.
		Where("invoice_code = ?", invoiceCode).
		// Preload(clause.Associations). 
		Preload("Reservation.Offer.Business"). // Eksplisit memuat semua relasi yang dibutuhkan
		First(&transaction).Error
	return &transaction, err
}

// ▼▼▼ TAMBAHKAN FUNGSI BARU INI ▼▼▼
func UpdateTransaction(trans *model.Transaction) error {
    return database.DB.Save(trans).Error
}
// ▲▲▲ PENAMBAHAN SELESAI ▲▲▲