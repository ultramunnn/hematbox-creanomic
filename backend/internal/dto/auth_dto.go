package dto

// Hanya untuk menerima payload dari client (DTO = Data Transfer Object)

type RegisterRequest struct {
	Name        string `json:"name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=6"`
	Role        string `json:"role" binding:"required,oneof=business consumer"`
	PhoneNumber string `json:"phone_number" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}


// ==========================================================
// ▼▼▼ TAMBAHAN YANG DIPERLUKAN ADA DI SINI ▼▼▼
// ==========================================================
// Struct ini akan digunakan oleh controller ResetPassword yang "pintar"
type ResetPasswordRequest struct {
	// Untuk skenario LUPA PASSWORD (dari link email)
	Token string `json:"token"`

	// Untuk skenario GANTI PASSWORD (saat sudah login)
	CurrentPassword string `json:"current_password"`

	// Diperlukan di kedua skenario
	NewPassword string `json:"new_password" binding:"required,min=8"`
}
// ==========================================================
// ▲▲▲ AKHIR DARI TAMBAHAN ▲▲▲
// ==========================================================