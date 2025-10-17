package service

import (
	"creanomic/backend/config/database" // <-- sesuaikan dgn module path di go.mod
	"creanomic/backend/internal/model"
)

// GetUserByID mengambil user berdasarkan ID
func GetUserByID(id uint) (*model.User, error) {
	var user model.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func SaveUser(user *model.User) error {
	return database.DB.Save(user).Error
}

// ▼▼▼ TAMBAHKAN FUNGSI BARU INI ▼▼▼
func UpdateUser(user *model.User) error {
	// Gunakan GORM .Save() untuk memperbarui semua field dari objek user
	// ke dalam database berdasarkan Primary Key (ID).
	result := database.DB.Save(user)
	return result.Error
}