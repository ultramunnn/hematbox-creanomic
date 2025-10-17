package repository

import (
	"time"

	"creanomic/backend/config/database"
	"creanomic/backend/internal/model"
)

// Create password reset record
func CreatePasswordReset(pr *model.PasswordReset) error {
	return database.DB.Create(pr).Error
}

// Get by token
func GetPasswordResetByToken(token string) (*model.PasswordReset, error) {
	var pr model.PasswordReset
	err := database.DB.Where("token = ?", token).First(&pr).Error
	if err != nil {
		return nil, err
	}
	return &pr, nil
}

// Delete record
func DeletePasswordReset(id uint) error {
	return database.DB.Delete(&model.PasswordReset{}, id).Error
}

// Optional: cleanup expired tokens (cron job)
func DeleteExpiredPasswordResets() error {
	return database.DB.Where("expires_at < ?", time.Now()).Delete(&model.PasswordReset{}).Error
}

// Update user password helper (repository)
func UpdateUserPassword(userID uint, passwordHash string) error {
	// assuming model.User exists and database.DB is configured
	return database.DB.Model(&model.User{}).Where("id = ?", userID).Update("password_hash", passwordHash).Error
}
