package repository

import (
	"creanomic/backend/config/database"
	"creanomic/backend/internal/model"
)

func CreateUser(user *model.User) error {
	return database.DB.Create(user).Error
}

func GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	err := database.DB.Where("email = ?", email).First(&user).Error
	return &user, err
}


// ==========================================================
// ▼▼▼ TAMBAHKAN FUNGSI BARU INI ▼▼▼
// ==========================================================
// GetUserByID finds a user by their ID.
func GetUserByID(userID uint) (*model.User, error) {
	var user model.User
	err := database.DB.Where("id = ?", userID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
// ==========================================================
// ▲▲▲ AKHIR DARI TAMBAHAN ▲▲▲
// ==========================================================