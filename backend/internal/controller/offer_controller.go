package controller

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"creanomic/backend/internal/dto"
	"creanomic/backend/internal/service"
)

func CreateOffer(c *gin.Context) {
	var req dto.CreateOfferRequest
	if err := c.ShouldBindWith(&req, binding.Form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file, _ := c.FormFile("image")
	var imagePath string
	if file != nil {
		uploadDir := "uploads/offers"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create directory"})
			return
		}
		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
		imagePath = filepath.ToSlash(filepath.Join(uploadDir, filename))

		if err := c.SaveUploadedFile(file, imagePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
			return
		}
	}

	uidAny, _ := c.Get("user_id")
	userID := uint(uidAny.(float64))

	// Mengambil semua bisnis milik user
	// businesses, err := service.GetBusinessesByUserID(userID)
	// if err != nil || len(businesses) == 0 {
	// 	log.Printf("Error finding business for user ID %d: %v", userID, err)
	// 	c.JSON(http.StatusNotFound, gin.H{"error": "business profile not found for the logged-in user"})
	// 	return
	// }
	// // Menggunakan bisnis pertama yang ditemukan untuk membuat penawaran
	// business := businesses[0]

	// offer, err := service.CreateOffer(business.ID, req, imagePath)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	// 	return
	// }
	// c.JSON(http.StatusOK, service.MapOfferToDTO(*offer))
	 // ▼▼▼ PERBAIKI PEMANGGILAN FUNGSI DI SINI ▼▼▼
    // Panggil service yang mengembalikan SATU detail bisnis
    businessDetail, err := service.GetBusinessDetailByUserID(userID)
    if err != nil {
        log.Printf("Error finding business for user ID %d: %v", userID, err)
        c.JSON(http.StatusNotFound, gin.H{"error": "business profile not found for the logged-in user"})
        return
    }
    // ▲▲▲ PERBAIKAN SELESAI ▲▲▲

    // Gunakan ID dari detail bisnis yang ditemukan
    offer, err := service.CreateOffer(businessDetail.ID, req, imagePath)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, service.MapOfferToDTO(*offer))
}

func GetOffers(c *gin.Context) {
	// Fungsi ini mengambil SEMUA penawaran dari SEMUA bisnis
	offers, err := service.GetOffers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := make([]dto.OfferResponse, 0, len(offers))
	for _, o := range offers {
		resp = append(resp, service.MapOfferToDTO(o))
	}
	c.JSON(http.StatusOK, resp)
}

func GetOfferByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	offer, err := service.GetOfferByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "offer not found"})
		return
	}
	c.JSON(http.StatusOK, service.MapOfferToDTO(*offer))
}

func UpdateOffer(c *gin.Context) {
	idParam := c.Param("id")
	id, _ := strconv.Atoi(idParam)

	var req dto.UpdateOfferRequest
	// Jika update BISA menyertakan file, ganti menjadi c.ShouldBindWith(&req, binding.Form)
	// if err := c.ShouldBind(&req); err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	// 	return
	// }
	  // ▼▼▼ GANTI BARIS INI ▼▼▼
    if err := c.ShouldBindWith(&req, binding.Form); err != nil { 
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    // ▲▲▲ PERBAIKAN SELESAI ▲▲▲

	// Menggunakan kunci "image" agar konsisten
	file, _ := c.FormFile("image")

	offer, err := service.UpdateOffer(uint(id), req, file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, service.MapOfferToDTO(*offer))
}

// func DeleteOffer(c *gin.Context) {
// 	idParam := c.Param("id")
// 	id, err := strconv.Atoi(idParam)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
// 		return
// 	}

// 	offer, err := service.GetOfferByID(uint(id))
// 	if err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "offer not found"})
// 		return
// 	}

// 	if offer.ImageURL != "" {
// 		if err := os.Remove(offer.ImageURL); err != nil && !os.IsNotExist(err) {
// 			// Log error tapi jangan hentikan proses jika file tidak ada
// 			log.Printf("could not delete file %s: %v", offer.ImageURL, err)
// 		}
// 	}

// 	if err := service.DeleteOffer(uint(id)); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"message": "offer deleted"})
// }
// offer_controller.go

func DeleteOffer(c *gin.Context) {
    // 1. Ambil KEDUA parameter dari URL
    // businessIdParam := c.Param("businessId")
	// ▼▼▼ PERBAIKI BARIS INI ▼▼▼
	// Ambil parameter dengan nama "id", bukan "businessId"
	businessIdParam := c.Param("id")
    offerIdParam := c.Param("offerId")

    // 2. Konversi parameter string ke integer
    businessId, err := strconv.Atoi(businessIdParam)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Business ID"})
        return
    }

    offerId, err := strconv.Atoi(offerIdParam)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Offer ID"})
        return
    }

    // 3. Pindahkan logika hapus gambar ke dalam service
    //    Controller seharusnya tidak mengelola file secara langsung.
    //    Fungsi service.DeleteOffer yang baru akan menangani ini.

    // 4. Panggil service dengan DUA argumen yang benar
    if err := service.DeleteOffer(uint(businessId), uint(offerId)); err != nil {
        // Service akan mengembalikan error jika tidak diizinkan, tidak ditemukan, atau gagal
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    // 5. Kirim respons sukses
    c.JSON(http.StatusOK, gin.H{"message": "Offer deleted successfully"})
}