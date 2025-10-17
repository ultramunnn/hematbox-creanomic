package service

import (
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"creanomic/backend/internal/dto"
	"creanomic/backend/internal/helper"
	"creanomic/backend/internal/model"
	"creanomic/backend/internal/repository"
)


func MapBusinessToDTO(b model.Business) dto.BusinessDetailResponse {
	offers := make([]dto.OfferSummary, 0, len(b.Offers))
	for _, o := range b.Offers {
		offers = append(offers, dto.OfferSummary{
			ID:               o.ID,
			Title:            o.Title,
			Price:            o.Price,
			RemainingPortion: o.RemainingPortion,
			Status:           o.Status,   // <-- TAMBAHKAN INI
            ImageURL:         o.ImageURL, // <-- TAMBAHKAN INI
		})
	}

	return dto.BusinessDetailResponse{
		ID:           b.ID,
		BusinessName: b.BusinessName,
		Role:         b.User.Role,
		Address:      b.Address,
		Description:  b.Description, // <-- TAMBAHKAN BARIS INI
		ImageURL:     b.ImageURL,
		Location: dto.Location{
			Latitude:  b.Latitude,
			Longitude: b.Longitude,
		},
		ContactPerson: dto.ContactPerson{
			Name:        b.User.Name,
			PhoneNumber: b.User.PhoneNumber,
			Email:       b.User.Email, // <-- TAMBAHKAN BARIS INI
		},
		Offers: offers,
	}
}


func CreateBusiness(b *model.Business) error {
	return repository.CreateBusiness(b)
}

func ListBusinesses() ([]model.Business, error) {
	return repository.GetAllBusinesses()
}

// func GetBusinessByID(id uint) (*model.Business, error) {
// 	return repository.GetBusinessByID(id)
// }
// business_service.go

func GetBusinessByID(id uint) (*model.Business, error) {
    // 1. Panggil repository dan simpan hasilnya di variabel 'business'
    business, err := repository.GetBusinessByID(id)
    if err != nil {
        return nil, err // Jika ada error, kembalikan nil untuk pointernya
    }

    // 2. Kembalikan alamat memori (&) dari variabel 'business'
    return &business, nil
}

// TAMBAHKAN FUNGSI BARU INI
// func GetBusinessByUserID(userID uint) (*model.Business, error) {
// 	return repository.GetBusinessByUserID(userID)
// }
// func GetBusinessByUserID(userID uint) ([]model.Business, error) {
// 	return repository.GetBusinessByUserID(userID)
// }

func UpdateBusiness(userID uint, b *model.Business, file *multipart.FileHeader) (*model.Business, error) {
	existing, err := repository.GetBusinessByID(b.ID)
	if err != nil {
		// return err
		return nil, err // Kembalikan nil untuk business jika ada error
	}
	if existing.UserID != userID {
		// return errors.New("tidak diizinkan")
			return nil, errors.New("tidak diizinkan")
	}

	if file != nil {
		uploadDir := "uploads/business"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			// return err
			return nil, err // <-- PERBAIKAN DI SINI
		}
		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
		imagePath := filepath.Join(uploadDir, filename)

		if err := helper.SaveUploadedFile(file, imagePath); err != nil {
			// return err
			return nil, err // <-- PERBAIKAN DI SINI
		}
		b.ImageURL = imagePath
	} else {
		b.ImageURL = existing.ImageURL 
	}

	// return repository.UpdateBusiness(b)
	 // Panggil repository untuk menyimpan
	err = repository.UpdateBusiness(b)
	if err != nil {
		return nil, err // Kembalikan nil jika update gagal
	}
    // Kembalikan model yang sudah diupdate dan error nil jika berhasil
	return b, nil
}

func DeleteBusiness(userID, id uint) error {
	b, err := repository.GetBusinessByID(id)
	if err != nil {
		return err
	}
	if b.UserID != userID {
		return errors.New("tidak diizinkan")
	}
	return repository.DeleteBusiness(id)
}

// --- Response DTO -------------------------------------------------------------

func GetBusinessDetail(id uint) (*dto.BusinessDetailResponse, error) {
	b, err := repository.GetBusinessByID(id)
	if err != nil {
		return nil, err
	}
	// res := MapBusinessToDTO(*b)
	 // Cukup teruskan variabel 'b' secara langsung tanpa tanda bintang (*)
    res := MapBusinessToDTO(b) 
	return &res, nil
}

func ListBusinessDetails() ([]dto.BusinessDetailResponse, error) {
	bs, err := repository.GetAllBusinesses()
	if err != nil {
		return nil, err
	}
	result := make([]dto.BusinessDetailResponse, 0, len(bs))
	for _, b := range bs {
		result = append(result, MapBusinessToDTO(b))
	}
	return result, nil
}

// [BARU] Mengambil detail bisnis berdasarkan User ID
// func GetBusinessDetailByUserID(userID uint) (*dto.BussinessDetailResponse, error) {
//     b, err := repository.GetBusinessByUserID(userID)
//     if err != nil {
//         return nil, err
//     }
//     res := mapBusinessToDTO(*b) // Kita gunakan lagi fungsi mapping yang sudah ada
//     return &res, nil
// }
// [BARU] Mengambil detail bisnis berdasarkan User ID
// func GetBusinessDetailByUserID(userID uint) (*dto.BussinessDetailResponse, error) {
//     // Ganti dengan pemanggilan fungsi jamak yang baru
// 	businesses, err := repository.GetBusinessesByUserID(userID)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// Jika user tidak punya bisnis, kembalikan error
// 	if len(businesses) == 0 {
// 		return nil, errors.New("no business found for this user")
// 	}

// 	// Untuk endpoint ini, kita ambil detail dari bisnis pertama saja
// 	res := mapBusinessToDTO(businesses[0])
// 	return &res, nil
// }
// INI ADALAH KODE YANG BENAR
func GetBusinessDetailByUserID(userID uint) (*dto.BusinessDetailResponse, error) {
    // Panggil fungsi repository yang benar (singular)
    business, err := repository.GetBusinessByUserID(userID)
    if err != nil {
        // Jika GORM tidak menemukan record, itu juga akan mengembalikan error
        return nil, fmt.Errorf("no business found for this user: %v", err)
    }

    // Langsung petakan hasilnya ke DTO karena kita sudah mendapatkan satu objek
    resp := MapBusinessToDTO(*business)
    return &resp, nil
}