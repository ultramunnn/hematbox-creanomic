package controller

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"creanomic/backend/internal/dto"
	"creanomic/backend/internal/model"
	"creanomic/backend/internal/repository"
	"creanomic/backend/internal/service"
)

// POST /api/v1/businesses
func CreateBusiness(c *gin.Context) {
	if c.GetString("role") != "business" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Hanya pemilik bisnis"})
		return
	}

	var req dto.CreateBusinessRequest
	// if err := c.ShouldBind(&req); err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	// 	return
	// }
	// GANTI menjadi ShouldBindWith(binding.Form) untuk menerima form-data
    if err := c.ShouldBindWith(&req, binding.Form); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }


	// file, err := c.FormFile("image_url")
	file, err := c.FormFile("image")
	if err != nil && !errors.Is(err, http.ErrMissingFile) {
		log.Println("FormFile error:", err)
	}

	var imagePath string
	if file != nil {
		uploadDir := "uploads/business"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

        // 1. Ganti spasi di nama file dengan tanda hubung (-)
        cleanFilename := strings.ReplaceAll(filepath.Base(file.Filename), " ", "-")
        filename := fmt.Sprintf("%d-%s", time.Now().Unix(), cleanFilename)
		// filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
		// imagePath = filepath.Join(uploadDir, filename)
		  // VVV UBAH MENJADI SEPERTI INI VVV
        // ToSlash akan memastikan path selalu menggunakan '/', tidak peduli sistem operasinya
        imagePath = filepath.ToSlash(filepath.Join(uploadDir, filename))

		if err := c.SaveUploadedFile(file, imagePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	userID := uint(c.GetFloat64("user_id"))
	b := model.Business{
		UserID:       userID,
		BusinessName: req.BusinessName,
		Address:      req.Address,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		PhoneNumber:  req.PhoneNumber,
		ImageURL:     imagePath,
	}

	if err := service.CreateBusiness(&b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	detail, err := service.GetBusinessDetail(b.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, detail)
}

// GET /api/v1/businesses
func ListBusinesses(c *gin.Context) {
	res, err := service.ListBusinessDetails()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// GET /api/v1/businesses/:id
// func GetBusinessByID(c *gin.Context) {
// 	id, _ := strconv.Atoi(c.Param("id"))
// 	res, err := service.GetBusinessDetail(uint(id))
// 	if err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Business not found"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, res)
// }
// GET /api/v1/businesses/:id
func GetBusinessByID(c *gin.Context) {
    // 1. Ambil ID dari URL
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
        return
    }

    // 2. Ambil data bisnis dari repository (menggunakan Preload untuk menyertakan Offers)
    business, err := repository.GetBusinessByID(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Business not found"})
        return
    }

    // 3. Siapkan struct untuk response offers (ini bisa didefinisikan di DTO)
    type OfferResponse struct {
        ID               uint        `json:"id"`
        Title            string      `json:"title"`
        Description      string      `json:"description"`
        Price            float64     `json:"price"`
        RemainingPortion int         `json:"remaining_portion"`
        PickupStart      time.Time   `json:"pickup_start"`
        PickupEnd        time.Time   `json:"pickup_end"`
        ImageURL         string      `json:"image_url"`
        Status           string      `json:"status"` // <-- FIELD PENTING
    }

    // 4. Lakukan looping/iterasi untuk mengubah model.Offer menjadi OfferResponse
    offerResponses := []OfferResponse{}
    for _, offer := range business.Offers {
        offerResponses = append(offerResponses, OfferResponse{
            ID:               offer.ID,
            Title:            offer.Title,
            Description:      offer.Description,
            Price:            offer.Price,
            RemainingPortion: offer.RemainingPortion,
            PickupStart:      offer.PickupStart,
            PickupEnd:        offer.PickupEnd,
            ImageURL:         offer.ImageURL,
            Status:           offer.Status, // <-- MEMASUKKAN DATA STATUS DARI DATABASE
        })
    }

    // 5. Siapkan struct untuk response akhir (ini juga bisa di DTO)
    type ContactPersonResponse struct {
        Name        string `json:"name"`
        PhoneNumber string `json:"phone_number"`
        Email       string `json:"email"`
    }

    type LocationResponse struct {
        Latitude  float64 `json:"latitude"`
        Longitude float64 `json:"longitude"`
    }
    
    finalResponse := gin.H{
        "id":             business.ID,
        "business_name":  business.BusinessName,
        "address":        business.Address,
        "description":    business.Description,
        "image_url":      business.ImageURL,
        "location": LocationResponse{
            Latitude:  business.Latitude,
            Longitude: business.Longitude,
        },
        "contact_person": ContactPersonResponse{
            Name:        business.User.Name,
            PhoneNumber: business.PhoneNumber,
            Email:       business.User.Email,
        },
        "offers": offerResponses, // <-- Menggunakan data offers yang sudah kita proses
    }

    // 6. Kirim response JSON yang sudah lengkap
    c.JSON(http.StatusOK, finalResponse)
}

// PUT /api/v1/businesses/:id
// func UpdateBusiness(c *gin.Context) {
// 	if c.GetString("role") != "business" {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Hanya pemilik bisnis"})
// 		return
// 	}
// 	id, _ := strconv.Atoi(c.Param("id"))

// 	b, err := service.GetBusinessByID(uint(id))
// 	if err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Business not found"})
// 		return
// 	}

// 	var req dto.UpdateBusinessRequest
// 	if err := c.ShouldBind(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	// Handle image upload
// 	file, _ := c.FormFile("image_url")
// 	if file != nil {
// 		// If there's an existing image, delete it
// 		if b.ImageURL != "" {
// 			if err := os.Remove(b.ImageURL); err != nil && !os.IsNotExist(err) {
// 				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete old image"})
// 				return
// 			}
// 		}

// 		uploadDir := "uploads/business"
// 		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 			return
// 		}
// 		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
// 		imagePath := fmt.Sprintf("/uploads/business/%s", filename)
// 		fullPath := filepath.Join(".", imagePath)

// 		if err := c.SaveUploadedFile(file, fullPath); err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 			return
// 		}

// 		b.ImageURL = imagePath
// 	}

// 	if req.BusinessName != "" {
// 		b.BusinessName = req.BusinessName
// 	}
// 	if req.Address != "" {
// 		b.Address = req.Address
// 	}
// 	if req.PhoneNumber != "" {
// 		b.PhoneNumber = req.PhoneNumber
// 	}
// 	if req.Latitude != 0 {
// 		b.Latitude = req.Latitude
// 	}
// 	if req.Longitude != 0 {
// 		b.Longitude = req.Longitude
// 	}

// 	userID := uint(c.GetFloat64("user_id"))
// 	if err := service.UpdateBusiness(userID, b, file); err != nil {
// 		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
// 		return
// 	}

// 	detail, err := service.GetBusinessDetail(b.ID)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, detail)
// }
// GANTI SELURUH FUNGSI LAMA DENGAN FUNGSI BARU INI

func UpdateBusiness(c *gin.Context) {
	// 1. Ambil ID dari URL
	idParam := c.Param("id")
	businessID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid business ID"})
		return
	}

	// 2. Cari bisnis yang ada di database terlebih dahulu
	business, err := service.GetBusinessByID(uint(businessID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Business not found"})
		return
	}


	// Tambahan: Dapatkan userID dari token untuk verifikasi
	userID := uint(c.GetFloat64("user_id"))


	// 3. Handle upload file (MENGGUNAKAN KUNCI "image" YANG BENAR)
	file, err := c.FormFile("image")
	if err == nil { // 'err == nil' berarti ada file baru yang di-upload
		// Hapus file lama jika ada
		if business.ImageURL != "" {
			os.Remove(business.ImageURL)
		}

		// Buat path penyimpanan baru
		uploadDir := "uploads/business"
		if err := os.MkdirAll(uploadDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create directory"})
			return
		}
		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
		newImagePath := filepath.ToSlash(filepath.Join(uploadDir, filename))

		// Simpan file baru ke server
		if err := c.SaveUploadedFile(file, newImagePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
			return
		}
		// Update path gambar di objek 'business'
		business.ImageURL = newImagePath
	}

	// 4. Update field-field teks dari form MENGGUNAKAN c.PostForm()
	business.BusinessName = c.PostForm("business_name")
	business.Address = c.PostForm("address")
	business.Description = c.PostForm("description")
	business.PhoneNumber = c.PostForm("phone_number")
	
	if lat, err := strconv.ParseFloat(c.PostForm("latitude"), 64); err == nil {
		business.Latitude = lat
	}
	if lon, err := strconv.ParseFloat(c.PostForm("longitude"), 64); err == nil {
		business.Longitude = lon
	}
	
	// 5. Panggil service untuk menyimpan SEMUA perubahan ke database
    // Pastikan service.UpdateBusiness menerima (*model.Business)
	// updatedBusiness, err := service.UpdateBusiness(business) 
	// 5. Panggil service untuk menyimpan SEMUA perubahan ke database
updatedBusiness, err := service.UpdateBusiness(userID, business, file) // Panggil service yang sudah diperbaiki
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 6. Kembalikan data yang sudah benar-benar ter-update
	c.JSON(http.StatusOK, service.MapBusinessToDTO(*updatedBusiness))
}

// DELETE /api/v1/businesses/:id
func DeleteBusiness(c *gin.Context) {
	if c.GetString("role") != "business" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Hanya pemilik bisnis"})
		return
	}
	id, _ := strconv.Atoi(c.Param("id"))
	// userID := uint(c.GetFloat64("user_id"))
	uidAny, _ := c.Get("user_id")
	userID := uint(uidAny.(float64))


	// Get business first to check image
	// business, err := service.GetBusinessByID(uint(id))
	// if err != nil {
	// 	c.JSON(http.StatusNotFound, gin.H{"error": "Business not found"})
	// 	return
	// }
	// 1. Panggil service yang mengembalikan SATU detail bisnis
	business, err := service.GetBusinessDetailByUserID(userID)
	if err != nil {
		log.Printf("Error finding business for user ID %d: %v", userID, err)
		c.JSON(http.StatusNotFound, gin.H{"error": "No business profile found for the logged-in user"})
		return
	}

	// Delete image file if exists
	if business.ImageURL != "" {
		fullPath := filepath.Join(".", business.ImageURL)
		if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete image"})
			return
		}
	}

	if err := service.DeleteBusiness(userID, uint(id)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Business deleted"})
}

// ▼▼▼ TAMBAHKAN FUNGSI BARU INI ▼▼▼
// GET /api/v1/businesses/me
func GetMyBusinessProfile(c *gin.Context) {
    // Ambil user ID dari token JWT yang sudah diproses oleh middleware
    userID := uint(c.GetFloat64("user_id"))

    // Panggil service untuk mendapatkan detail bisnis berdasarkan user ID
    detail, err := service.GetBusinessDetailByUserID(userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Profil bisnis tidak ditemukan"})
        return
    }

    c.JSON(http.StatusOK, detail)
}
// ▲▲▲ TAMBAHKAN FUNGSI BARU INI ▲▲▲
// func GetMyBusinessOffers(c *gin.Context) {
// 	uidAny, _ := c.Get("user_id")
// 	userID := uint(uidAny.(float64))

// 	// 1. Cari dulu profil bisnis berdasarkan user yang login
// 	business, err := service.GetBusinessByUserID(userID)
// 	if err != nil {
// 		log.Printf("Error finding business for user ID %d: %v", userID, err)
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Business profile not found for the logged-in user"})
// 		return
// 	}

// 	// 2. Ambil semua penawaran berdasarkan ID bisnis yang ditemukan
// 	offers, err := service.GetOffersByBusinessID(business.ID)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch offers"})
// 		return
// 	}

// 	// 3. Mapping hasilnya ke DTO dan kirim sebagai response
// 	resp := make([]dto.OfferResponse, 0, len(offers))
// 	for _, o := range offers {
// 		resp = append(resp, service.MapOfferToDTO(o))
// 	}

// 	c.JSON(http.StatusOK, resp)
// }
// func GetMyBusinessOffers(c *gin.Context) {
// 	uidAny, _ := c.Get("user_id")
// 	userID := uint(uidAny.(float64))

// 	// 1. Ambil SEMUA bisnis milik user
// 	businesses, err := service.GetBusinessesByUserID(userID)
// 	if err != nil {
// 		log.Printf("Error finding businesses for user ID %d: %v", userID, err)
// 		c.JSON(http.StatusNotFound, gin.H{"error": "No business profile found for the logged-in user"})
// 		return
// 	}

//     // Jika user tidak punya bisnis sama sekali
// 	if len(businesses) == 0 {
// 		c.JSON(http.StatusOK, []dto.OfferResponse{}) // Kembalikan array kosong
// 		return
// 	}

// 	// 2. Kumpulkan semua ID bisnis ke dalam sebuah slice
// 	var businessIDs []uint
// 	for _, b := range businesses {
// 		businessIDs = append(businessIDs, b.ID)
// 	}

// 	// 3. Ambil semua penawaran yang 'business_id'-nya ada di dalam slice 'businessIDs'
// 	// offers, err := service.GetOffersByBusinessIDs(businessIDs) // Kita butuh fungsi baru ini
// 	// if err != nil {
// 	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch offers"})
// 	// 	return
// 	// }
// 	// 2. Gunakan ID dari bisnis yang ditemukan untuk mengambil penawarannya
// 	//    (Asumsi Anda punya fungsi GetOffersByBusinessID di offer_service.go)
// 	offers, err := service.GetOffersByBusinessID(businessDetail.ID)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch offers"})
// 		return
// 	}

// 	// 4. Mapping dan kirim response (tetap sama)
// 	resp := make([]dto.OfferResponse, 0, len(offers))
// 	for _, o := range offers {
// 		resp = append(resp, service.MapOfferToDTO(o))
// 	}
// 	c.JSON(http.StatusOK, resp)
// }
func GetMyBusinessOffers(c *gin.Context) {
	uidAny, _ := c.Get("user_id")
	userID := uint(uidAny.(float64))

	// 1. Panggil service yang mengembalikan SATU detail bisnis
	businessDetail, err := service.GetBusinessDetailByUserID(userID)
	if err != nil {
		log.Printf("Error finding business for user ID %d: %v", userID, err)
		c.JSON(http.StatusNotFound, gin.H{"error": "No business profile found for the logged-in user"})
		return
	}

	// 2. Gunakan ID dari bisnis yang ditemukan untuk mengambil penawarannya
	//    (Asumsi Anda punya fungsi GetOffersByBusinessID di offer_service.go)
	offers, err := service.GetOffersByBusinessID(businessDetail.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch offers"})
		return
	}

	// 3. Mapping dan kirim response
	resp := make([]dto.OfferResponse, 0, len(offers))
	for _, o := range offers {
		resp = append(resp, service.MapOfferToDTO(o))
	}
	c.JSON(http.StatusOK, resp)
}
// ▼▼▼ TAMBAHKAN FUNGSI BARU INI ▼▼▼
// GetOffersByBusinessID mengambil semua penawaran untuk satu ID bisnis tertentu.
func GetOffersByBusinessID(businessID uint) ([]model.Offer, error) {
	// Asumsi Anda punya fungsi ini di offer_repository.go
	return repository.GetOffersByBusinessID(businessID)
}
// ▲▲▲ FUNGSI BARU DITAMBAHKAN ▲▲▲
// ▼▼▼ TAMBAHKAN FUNGSI CONTROLLER BARU INI ▼▼▼
// GET /api/v1/businesses/me/reservations
func GetMyBusinessReservations(c *gin.Context) {
	// Ambil user ID dari token JWT
	uidAny, _ := c.Get("user_id")
	userID := uint(uidAny.(float64))

	// Panggil service yang relevan untuk mengambil data reservasi
	reservations, err := service.GetBusinessReservations(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reservations)
}
// ▲▲▲ PENAMBAHAN SELESAI ▲▲▲