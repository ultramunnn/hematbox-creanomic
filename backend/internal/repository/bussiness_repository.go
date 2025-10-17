package repository

import (
	"creanomic/backend/config/database"
	"creanomic/backend/internal/model"
)

func CreateBusiness(b *model.Business) error {
	if err := database.DB.Create(b).Error; err != nil {
		return err
	}

	if err := database.DB.
		Preload("Offers").
		First(b, b.ID).Error; err != nil {
		return err
	}

	return nil
}

func GetAllBusinesses() ([]model.Business, error) {
	var businesses []model.Business
	err := database.DB.
		Preload("User").
		Preload("Offers").Find(&businesses).Error
	return businesses, err
}

// func GetBusinessByID(id uint) (*model.Business, error) {
// 	var b model.Business
// 	err := database.DB.
// 		Preload("User").
// 		Preload("Offers").
// 		First(&b, id).Error
// 	return &b, err
// }
// repository/business_repository.go

func GetBusinessByID(id uint) (model.Business, error) {
    var business model.Business
    // TAMBAHKAN .Preload("Offers") DAN .Preload("User") DI SINI
    if err := database.DB.Preload("Offers").Preload("User").First(&business, id).Error; err != nil {
        return business, err
    }
    return business, nil
}

func UpdateBusiness(b *model.Business) error {
	return database.DB.Save(b).Error
}

func DeleteBusiness(id uint) error {
	return database.DB.Delete(&model.Business{}, id).Error
}

// [BARU] Mencari bisnis berdasarkan user_id
// func GetBusinessByUserID(userID uint) (*model.Business, error) {
//     var b model.Business
//     err := database.DB.
//         Preload("User").
//         Preload("Offers").
//         Where("user_id = ?", userID).
//         First(&b).Error
//     return &b, err
// }
// [BARU] Mengembalikan slice/array dari business
// func GetBusinessesByUserID(userID uint) ([]model.Business, error) {
// 	var businesses []model.Business
// 	// Ganti First() menjadi Find() untuk mengambil semua data yang cocok
// 	err := database.DB.
// 		Preload("User").
// 		Preload("Offers").
// 		Where("user_id = ?", userID).
// 		Find(&businesses).Error
// 	return businesses, err
// }
// GetBusinessByUserID mencari SATU profil bisnis berdasarkan user_id pemiliknya.
func GetBusinessByUserID(userID uint) (*model.Business, error) {
	var business model.Business
    // Menggunakan First() untuk mendapatkan satu record saja.
	err := database.DB.Where("user_id = ?", userID).First(&business).Error
	if err != nil {
		return nil, err
	}
	return &business, nil
}