package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
	// ==========================================================
	// ▼▼▼ TAMBAHAN YANG DIPERLUKAN ADA DI SINI ▼▼▼
	// ==========================================================

	// ==========================================================
	// ▲▲▲ AKHIR DARI TAMBAHAN ▲▲▲
	// ==========================================================
	"creanomic/backend/internal/model"
	"creanomic/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrInvalidOrExpiredToken = errors.New("token tidak valid atau kadaluarsa")
// ==========================================================
// ▼▼▼ TAMBAHAN YANG DIPERLUKAN ADA DI SINI ▼▼▼
// ==========================================================
var ErrWrongCurrentPassword = errors.New("password lama salah")
// ==========================================================
// ▲▲▲ AKHIR DARI TAMBAHAN ▲▲▲
// ==========================================================
// RequestPasswordReset creates token + sends email.
// NOTE: for security, if email not found, return nil (do not reveal existence)
// ==========================================================
// ▼▼▼ FUNGSI BARU YANG PERLU ANDA TAMBAHKAN ▼▼▼
// ==========================================================
// ChangeUserPassword memvalidasi password lama dan mengupdate ke yang baru
func ChangeUserPassword(userID uint, currentPassword, newPassword string) error {
    // 1. Ambil data pengguna dari database
    // Pastikan Anda memiliki fungsi GetUserByID di repository
    user, err := repository.GetUserByID(userID) 
    if err != nil {
        return errors.New("pengguna tidak ditemukan")
    }

    // 2. Bandingkan password lama yang diinput dengan hash di database
    // Pastikan model User Anda memiliki field `PasswordHash`
    err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword))
    if err != nil {
        // Jika tidak cocok, kembalikan error spesifik agar controller bisa menanganinya
        return ErrWrongCurrentPassword
    }

    // 3. Jika cocok, hash password yang baru
    newHashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
    if err != nil {
        return errors.New("gagal hashing password baru")
    }

    // 4. Update password di database menggunakan repository
    err = repository.UpdateUserPassword(userID, string(newHashedPassword))
    if err != nil {
        return errors.New("gagal menyimpan password baru di database")
    }

    return nil
}
// ==========================================================
// ▲▲▲ AKHIR DARI TAMBAHAN ▲▲▲
// ==========================================================

func RequestPasswordReset(email string) error {
	user, err := repository.GetUserByEmail(email)
	if err != nil {
		// don't leak whether email exists
		// return nil so controller always returns same message
		return nil
	}

	token := uuid.NewString()
	pr := model.PasswordReset{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	if err := repository.CreatePasswordReset(&pr); err != nil {
		return err
	}

	// send email (Mailtrap in dev)
	if err := SendResetEmail(user.Email, token); err != nil {
		// Option: delete the reset record if email sending failed
		_ = repository.DeletePasswordReset(pr.ID)
		return err
	}
	return nil
}

// ResetUserPassword validates token and updates password
func ResetUserPassword(token, newPassword string) error {
	pr, err := repository.GetPasswordResetByToken(token)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalidOrExpiredToken
		}
		return err
	}

	if time.Now().After(pr.ExpiresAt) {
		// token expired => delete record
		_ = repository.DeletePasswordReset(pr.ID)
		return ErrInvalidOrExpiredToken
	}

	// hash new password
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// update user password
	if err := repository.UpdateUserPassword(pr.UserID, string(hashed)); err != nil {
		return err
	}

	// delete token
	if err := repository.DeletePasswordReset(pr.ID); err != nil {
		// not fatal
		return err
	}

	return nil
}
