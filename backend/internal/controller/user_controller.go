package controller

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"creanomic/backend/internal/dto" 
	"creanomic/backend/internal/service"
)

func GetProfile(c *gin.Context) {
	uid, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	userIDFloat, ok := uid.(float64)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID is of invalid type"})
		return
	}

	user, err := service.GetUserByID(uint(userIDFloat))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	response := dto.GetProfileResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		PhoneNumber: user.PhoneNumber,
		Role:        user.Role,
		 AvatarURL:   user.AvatarURL,   // Tambahkan ini
        CreatedAt:   user.CreatedAt,   // Tambahkan ini
        UpdatedAt:   user.UpdatedAt,   // Tambahkan ini
	}

	c.JSON(http.StatusOK, response)
}

// func UpdateProfile(c *gin.Context) {
//     uidAny, _ := c.Get("user_id")
//     userID := uint(uidAny.(float64))

//     var req dto.UpdateProfileRequest
//     if err := c.ShouldBindJSON(&req); err != nil {
//         c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
//         return
//     }

//     user, err := service.GetUserByID(userID)
//     if err != nil {
//         c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
//         return
//     }

//     // ✅ Hanya update field yang TIDAK nil
//     if req.Name != nil {
//         user.Name = *req.Name
//     }
//     if req.Email != nil {
//         user.Email = *req.Email
//     }
//     if req.PhoneNumber != nil {
//         user.PhoneNumber = *req.PhoneNumber
//     }

//     if err := service.SaveUser(user); err != nil {
//         c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
//         return
//     }

//     c.JSON(http.StatusOK, dto.UpdateProfileResponse{
//         Name:        user.Name,
//         Email:       user.Email,
//         PhoneNumber: user.PhoneNumber,
//     })
// }
// GANTI FUNGSI LAMA ANDA DENGAN INI
func UpdateProfile(c *gin.Context) {
	// 1. Ambil userID dari token
	uidAny, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found"})
		return
	}
	userID := uint(uidAny.(float64))

	// 2. Ambil data user yang ada dari database
	user, err := service.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// 3. Ambil data teks dari form multipart
	// Kita tidak menggunakan ShouldBind karena data berupa form-data
	user.Name = c.PostForm("name")
	user.Email = c.PostForm("email")
	user.PhoneNumber = c.PostForm("phone_number")

	// 4. Handle upload file avatar
	file, err := c.FormFile("avatar")
	// Hanya proses jika ada file baru yang di-upload (err == nil)
	if err == nil {
		uploadDir := "uploads/avatars"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat direktori"})
			return
		}

		// Hapus avatar lama jika ada untuk menghemat ruang
		if user.AvatarURL != "" {
			os.Remove(user.AvatarURL)
		}

		// Bersihkan nama file dari spasi dan buat nama unik
		cleanFilename := strings.ReplaceAll(filepath.Base(file.Filename), " ", "-")
		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), cleanFilename)
		avatarPath := filepath.ToSlash(filepath.Join(uploadDir, filename))

		// Simpan file baru
		if err := c.SaveUploadedFile(file, avatarPath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan file"})
			return
		}
		// Update path avatar di model user
		user.AvatarURL = avatarPath
	}

	// 5. Panggil service untuk menyimpan semua perubahan ke database
	if err := service.UpdateUser(user); err != nil { // Anda perlu fungsi UpdateUser di service Anda
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui profil"})
		return
	}

	// 6. Kembalikan respons sukses dengan data pengguna yang sudah diperbarui
    // Menggunakan DTO agar tidak mengekspos semua data user
	response := dto.GetProfileResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		PhoneNumber: user.PhoneNumber,
		Role:        user.Role,
        AvatarURL:   user.AvatarURL, // Sertakan AvatarURL di response
	}
	c.JSON(http.StatusOK, gin.H{"message": "Profil berhasil diperbarui", "data": response})
}