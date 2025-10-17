package repository

import (
	"creanomic/backend/config/database"
	"creanomic/backend/internal/model"
)

func CreateOffer(o *model.Offer) error {
	if err := database.DB.Create(o).Error; err != nil {
		return err
	}
	return database.DB.
		Preload("Business").
		Preload("Business.User").
		First(o, o.ID).Error
}

func GetOffers() ([]model.Offer, error) {
	var offers []model.Offer
	err := database.DB.
		Preload("Business").
		Preload("Business.User").
		Find(&offers).Error
	return offers, err
}

func GetOfferByID(id uint) (*model.Offer, error) {
	var o model.Offer
	err := database.DB.
		Preload("Business").
		Preload("Business.User").
		First(&o, id).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func UpdateOffer(o *model.Offer) error {
	if err := database.DB.Save(o).Error; err != nil {
		return err
	}
	return database.DB.
		Preload("Business").
		Preload("Business.User").
		First(o, o.ID).Error
}

// func DeleteOffer(id uint) error {
// 	return database.DB.Delete(&model.Offer{}, id).Error
// }
// repository/offer_repository.go

// UBAH FUNGSI INI
// func DeleteOffer(tx *gorm.DB, id uint) error {
//     // Gunakan 'tx' bukan 'database.DB'
//     return tx.Delete(&model.Offer{}, id).Error 
// }
// repository/offer_repository.go

func DeleteOffer(id uint) error {
    // Gunakan koneksi database global, bukan 'tx'
    return database.DB.Delete(&model.Offer{}, id).Error
}

// FUNGSI BARU YANG DITAMBAHKAN
func GetOffersByBusinessID(businessID uint) ([]model.Offer, error) {
	var offers []model.Offer
	err := database.DB.
		Where("business_id = ?", businessID).
		Preload("Business").
		Preload("Business.User").
		Find(&offers).Error
	return offers, err
}
func GetOffersByBusinessIDs(businessIDs []uint) ([]model.Offer, error) {
	var offers []model.Offer
	// Menggunakan 'IN' untuk mencari semua offers yang business_id-nya ada di dalam slice
	err := database.DB.
		Where("business_id IN ?", businessIDs).
		Preload("Business").
		Preload("Business.User").
		Find(&offers).Error
	return offers, err
}