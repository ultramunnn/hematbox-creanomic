package repository

import (
	"creanomic/backend/config/database"
	"creanomic/backend/internal/model"
	"gorm.io/gorm"
)

// ----------------------
// Create Reservation
// ----------------------
// func CreateReservation(res *model.Reservation) error {
// 	if err := database.DB.Create(res).Error; err != nil {
// 		return err
// 	}
// 	// reload untuk mendapatkan relasi dan update field
// 	return database.DB.
// 		Preload("User").
// 		Preload("Offer").
// 		Preload("Offer.Business").
// 		Preload("Offer.Business.User").
// 		First(res, res.ID).Error
// }

// ----------------------
// Get all reservations (with related Offer & Business & User)
// ----------------------

// ▼▼▼ PERBAIKI FUNGSI INI ▼▼▼
// func CreateReservation(tx *gorm.DB, res *model.Reservation) error {
// 	// Menggunakan 'tx' yang dioper dari service untuk memastikan bagian dari transaksi.
// 	// Logika Preload dan First yang lama sudah dihapus karena tidak perlu.
// 	return tx.Create(res).Error
// }
// ▲▲▲ PERBAIKAN SELESAI ▲▲▲

// ▼▼▼ FUNGSI LAMA UNTUK OPERASI BIASA ▼▼▼
// Fungsi ini tetap ada untuk digunakan di luar proses checkout.
// Hanya menerima satu argumen dan menggunakan koneksi database global.
// ▼▼▼ TAMBAHKAN FUNGSI BARU INI ▼▼▼
// Fungsi ini KHUSUS untuk digunakan di dalam sebuah transaksi database (seperti saat checkout).
// Nama "InTx" menandakan "In Transaction".
func CreateReservationInTx(tx *gorm.DB, res *model.Reservation) error {
	// Menggunakan 'tx' yang dioper dari service, bukan 'database.DB' global.
	return tx.Create(res).Error
}
// ▲▲▲ FUNGSI BARU DITAMBAHKAN ▲▲▲
func CreateReservation(res *model.Reservation) error {
	if err := database.DB.Create(res).Error; err != nil {
		return err
	}
	// reload untuk mendapatkan relasi (jika diperlukan)
	return database.DB.
		Preload("User").
		Preload("Offer").
		Preload("Offer.Business").
		First(res, res.ID).Error
}
// ▲▲▲ FUNGSI LAMA SELESAI ▲▲▲
// ----------------------
// Get all reservations (with related Offer & Business & User)
// ----------------------
func GetReservations() ([]model.Reservation, error) {
	var reservations []model.Reservation
	err := database.DB.
		Preload("User").
		Preload("Offer").
		Preload("Offer.Business").
		Preload("Offer.Business.User").
		Find(&reservations).Error
	return reservations, err
}

// ----------------------
// Get reservation by ID
// ----------------------
func GetReservationByID(id uint) (*model.Reservation, error) {
	var reservation model.Reservation
	err := database.DB.
		Preload("User").
		Preload("Offer").
		Preload("Offer.Business").
		Preload("Offer.Business.User").
		Preload("Transaction"). // <-- TAMBAHKAN BARIS INI
		First(&reservation, id).Error
	if err != nil {
		return nil, err
	}
	return &reservation, nil
}

// ----------------------
// Get reservations by User (history user tertentu)
// ----------------------
func GetReservationsByUser(userID uint) ([]model.Reservation, error) {
	var reservations []model.Reservation
	err := database.DB.
		Preload("User").
		Preload("Offer").
		Preload("Offer.Business").
		Preload("Offer.Business.User").
		Where("user_id = ?", userID).
		Find(&reservations).Error
	return reservations, err
}

// ▼▼▼ TAMBAHKAN FUNGSI BARU INI SECARA LENGKAP ▼▼▼
// ----------------------
// Get reservations for a specific Business
// ----------------------
func GetReservationsByBusinessID(businessID uint) ([]model.Reservation, error) {
	var reservations []model.Reservation

	// 1. Temukan semua ID penawaran (offers) yang dimiliki oleh bisnis ini.
	var offerIDs []uint
	if err := database.DB.Model(&model.Offer{}).Where("business_id = ?", businessID).Pluck("id", &offerIDs).Error; err != nil {
		return nil, err
	}

	// 2. Jika bisnis ini tidak punya penawaran, kembalikan array kosong (tidak ada pesanan).
	if len(offerIDs) == 0 {
		return []model.Reservation{}, nil
	}

	// 3. Cari semua reservasi yang terkait dengan ID penawaran tersebut.
	err := database.DB.
		Where("offer_id IN ?", offerIDs).
		Preload("User").
		Preload("Offer").
		Preload("Transaction"). // <-- INSTRUKSI UTAMA DITERAPKAN DI SINI
		Order("created_at DESC").
		Find(&reservations).Error

	return reservations, err
}
// ▲▲▲ FUNGSI BARU DITAMBAHKAN ▲▲▲


// ----------------------
// Update status reservation (misal: confirmed, canceled)
// ----------------------
// func UpdateReservationStatus(id uint, status string) error {
// 	return database.DB.Model(&model.Reservation{}).
// 		Where("id = ?", id).
// 		Update("status", status).Error
// }

// // ----------------------
// // Delete reservation
// // ----------------------
// func DeleteReservation(id uint) error {
// 	return database.DB.Delete(&model.Reservation{}, id).Error
// }
// Menggantikan UpdateReservationStatus
func UpdateReservation(res *model.Reservation) error {
    return database.DB.Save(res).Error
}

// Menggantikan fungsi Delete yang lama agar lebih aman
// func DeleteReservation(id uint) error {
//     // Menghapus juga transaksi yang terkait (cascading)
//     return database.DB.Select("Transaction").Delete(&model.Reservation{ID: id}).Error
// }
func DeleteReservationsByOfferID(tx *gorm.DB, offerID uint) error {
    // Menghapus semua record di tabel 'reservations' yang memiliki offer_id yang cocok
    // Kita menggunakan tx di sini agar menjadi bagian dari transaksi
    result := tx.Where("offer_id = ?", offerID).Delete(&model.Reservation{})
    return result.Error
}

// ----------------------
// Get reservations by status
// ----------------------
func GetReservationsByStatus(status string) ([]model.Reservation, error) {
	var reservations []model.Reservation
	query := database.DB.
		Preload("User").
		Preload("Offer").
		Preload("Offer.Business").
		Preload("Offer.Business.User")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Find(&reservations).Error
	return reservations, err
}

// ▼▼▼ TAMBAHKAN FUNGSI BARU INI ▼▼▼
// func DeleteReservation(id uint) error {
//     // Fungsi ini akan menghapus reservasi berdasarkan ID-nya
//     return config.DB.Delete(&model.Reservation{}, id).Error
// }
// reservation_service.go

// func DeleteReservation(id uint) error {
//     return repository.DeleteReservation(id) // <-- ERROR: Fungsi ini tidak ada
// }
// ▼▼▼ PINDAHKAN FUNGSI INI KE SINI ▼▼▼
func DeleteReservation(id uint) error {
    // Fungsi ini akan menghapus reservasi berdasarkan ID-nya
    return database.DB.Delete(&model.Reservation{}, id).Error
}