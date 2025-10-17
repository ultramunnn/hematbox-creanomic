package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"creanomic/backend/internal/dto"
	"creanomic/backend/internal/helper"
	"creanomic/backend/internal/model"
	"creanomic/backend/internal/service"
)

// --------------------
// Register
// --------------------
func Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := model.User{
		Name:        req.Name,
		Email:       req.Email,
		Role:        req.Role,
		PhoneNumber: req.PhoneNumber,
	}

	if err := service.Register(&user, req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Registrasi berhasil"})
}

// --------------------
// Login: return access & refresh token
// --------------------
func Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ✅ cukup tangkap user dan token
	user, accessToken, err := service.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// ✅ generate refresh token di controller
	refreshToken, err := helper.GenerateRefreshToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate refresh token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login sukses",
		"data": gin.H{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
		},
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// --------------------
// Refresh: kirim refresh_token -> balikan access_token baru
// --------------------
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token required"})
		return
	}

	token, err := helper.VerifyRefreshToken(req.RefreshToken)
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}

	claims := token.Claims.(jwt.MapClaims)
	uid := uint(claims["user_id"].(float64))

	// ambil data user agar role selalu up to date
	user, err := service.GetUserByID(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	newAccess, err := helper.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate access token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": newAccess,
	})
}

// --------------------
// Lupa Password: kirim email -> send link reset
// --------------------
// POST /api/v1/auth/forgot-password
func ForgotPassword(c *gin.Context) {
	var body struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Service handles "email not found" safely
	if err := service.RequestPasswordReset(body.Email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memproses permintaan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Jika email terdaftar, link reset sudah dikirim"})
}

// POST /api/v1/auth/reset-password
// func ResetPassword(c *gin.Context) {
// 	var body struct {
// 		Token       string `json:"token" binding:"required"`
// 		NewPassword string `json:"new_password" binding:"required,min=6"`
// 	}
// 	if err := c.ShouldBindJSON(&body); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	if err := service.ResetUserPassword(body.Token, body.NewPassword); err != nil {
// 		if err == service.ErrInvalidOrExpiredToken {
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "token tidak valid atau kadaluarsa"})
// 			return
// 		}
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mereset password"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"message": "Password berhasil direset"})
// }

// ==========================================================
// ▼▼▼ PERBAIKAN UTAMA ADA DI FUNGSI INI ▼▼▼
// ==========================================================
// POST /api/v1/auth/reset-password (Hybrid Function)
func ResetPassword(c *gin.Context) {
    // Menggunakan DTO baru yang bisa menerima 'token' ATAU 'current_password'
    var req dto.ResetPasswordRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // --- Skenario 1: GANTI PASSWORD (untuk pengguna yang sudah login) ---
    // Controller mendeteksi skenario ini jika `current_password` diisi.
    if req.CurrentPassword != "" {
        // Karena ini adalah aksi untuk user yang sudah login, kita butuh otentikasi.
        // Ambil userID dari token JWT yang sudah diproses oleh middleware.
        uid, exists := c.Get("user_id")
        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Akses ditolak. Anda harus login untuk melakukan aksi ini."})
            return
        }
        userID := uint(uid.(float64))

        // Panggil service untuk ganti password (memvalidasi password lama)
        err := service.ChangeUserPassword(userID, req.CurrentPassword, req.NewPassword)
        if err != nil {
            if err == service.ErrWrongCurrentPassword {
                c.JSON(http.StatusUnauthorized, gin.H{"error": "Password lama yang Anda masukkan salah"})
                return
            }
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengubah password"})
            return
        }
        
        c.JSON(http.StatusOK, gin.H{"message": "Password Anda telah berhasil diubah!"})
        return // Selesai
    }

    // --- Skenario 2: LUPA PASSWORD (untuk pengguna yang tidak login) ---
    // Controller mendeteksi skenario ini jika `token` diisi.
    if req.Token != "" {
        // Panggil service untuk reset password (memvalidasi token dari email)
        err := service.ResetUserPassword(req.Token, req.NewPassword)
        if err != nil {
            if err == service.ErrInvalidOrExpiredToken {
                c.JSON(http.StatusBadRequest, gin.H{"error": "Token tidak valid atau sudah kedaluwarsa"})
                return
            }
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mereset password"})
            return
        }
        
        c.JSON(http.StatusOK, gin.H{"message": "Password berhasil direset. Silakan login dengan password baru Anda."})
        return // Selesai
    }

    // Jika tidak ada `current_password` ataupun `token`, maka input tidak valid.
    c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak lengkap. 'token' atau 'current_password' diperlukan."})
}
// ==========================================================
// ▲▲▲ AKHIR DARI PERBAIKAN ▲▲▲
// ==========================================================
