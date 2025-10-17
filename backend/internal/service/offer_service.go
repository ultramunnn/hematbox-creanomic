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

func MapOfferToDTO(o model.Offer) dto.OfferResponse {
	return dto.OfferResponse{
		ID:               o.ID,
		Title:            o.Title,
		Description:      o.Description,
		Price:            o.Price,
		TotalPortion:     o.TotalPortion,
		RemainingPortion: o.RemainingPortion,
		PickupStart:      o.PickupStart,
		PickupEnd:        o.PickupEnd,
		ImageURL:         o.ImageURL,
		Status:           o.Status, 
		Business: dto.BusinessSummary{
			ID:           o.Business.ID,
			BusinessName: o.Business.BusinessName,
			Address:      o.Business.Address,
			Latitude:     o.Business.Latitude,
			Longitude:    o.Business.Longitude,
			PhoneNumber:  o.Business.PhoneNumber,
			User: dto.UserSummary{
				ID:          o.Business.User.ID,
				Name:        o.Business.User.Name,
				Email:       o.Business.User.Email,
				Role:        o.Business.User.Role,
				PhoneNumber: o.Business.PhoneNumber,
			},
		},
	}
}

func CreateOffer(businessID uint, req dto.CreateOfferRequest, imagePath string) (*model.Offer, error) {
    // TAMBAHKAN VALIDASI INI
	if req.PickupStart == "" || req.PickupEnd == "" {
        return nil, errors.New("waktu mulai dan waktu berakhir tidak boleh kosong")
    }
	start, err := time.Parse(time.RFC3339, req.PickupStart)
	if err != nil {
		return nil, fmt.Errorf("invalid pickup_start format, use RFC3339")
	}

	end, err := time.Parse(time.RFC3339, req.PickupEnd)
	if err != nil {
		return nil, fmt.Errorf("invalid pickup_end format, use RFC3339")
	}

	offer := model.Offer{
		BusinessID:       businessID,
		Title:            req.Title,
		Description:      req.Description,
		Price:            req.Price,
		TotalPortion:     req.TotalPortion,
		RemainingPortion: req.TotalPortion,
		PickupStart:      start,
		PickupEnd:        end,
		ImageURL:         imagePath,
		Status:           req.Status, 
	}

	if err := repository.CreateOffer(&offer); err != nil {
		return nil, err
	}
	return &offer, nil
}

func GetOffers() ([]model.Offer, error) {
	return repository.GetOffers()
}

func GetOfferByID(id uint) (*model.Offer, error) {
	return repository.GetOfferByID(id)
}

// func UpdateOffer(id uint, req dto.UpdateOfferRequest, file *multipart.FileHeader) (*model.Offer, error) {
// 	offer, err := repository.GetOfferByID(id)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// ✅ parse time jika ada perubahan
// 	if req.Title != nil {
// 		offer.Title = *req.Title
// 	}
// 	if req.Price != nil {
// 		offer.Price = *req.Price
// 	}
// 	// ✅ langsung assign tanpa time.Parse
// 	if req.PickupStart != nil {
// 		offer.PickupStart = *req.PickupStart
// 	}
// 	if req.PickupEnd != nil {
// 		offer.PickupEnd = *req.PickupEnd
// 	}
// 	if req.PickupEnd != nil {
// 		offer.PickupEnd = *req.PickupEnd
// 	}
// 	if req.PickupStart != nil {
// 		offer.PickupStart = *req.PickupStart
// 	}

// 	// ✅ ganti image jika upload baru
// 	if file != nil {
// 		uploadDir := "uploads/offers"
// 		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
// 			return nil, err
// 		}
// 		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
// 		path := filepath.Join(uploadDir, filename)
// 		if err := helper.SaveUploadedFile(file, path); err != nil {
// 			return nil, err
// 		}
// 		offer.ImageURL = path
// 	}

// 	if err := repository.UpdateOffer(offer); err != nil {
// 		return nil, err
// 	}
// 	return offer, nil
// }
// Di file: service/offer_service.go

// func UpdateOffer(id uint, req dto.UpdateOfferRequest, file *multipart.FileHeader) (*model.Offer, error) {
//     // 1. Cari penawaran yang ada dari repository
//     offer, err := repository.GetOfferByID(id)
//     if err != nil {
//         return nil, err // Mengembalikan error jika offer tidak ditemukan
//     }

//     // 2. Handle upload file baru (jika ada)
//     if file != nil {
//         // Hapus file lama jika ada untuk mencegah penumpukan file sampah
//         if offer.ImageURL != "" {
//             os.Remove(offer.ImageURL)
//         }

//         // Simpan file baru (Anda bisa menggunakan helper atau logika langsung)
//         uploadDir := "uploads/offers"
//         if err := os.MkdirAll(uploadDir, 0755); err != nil {
//             return nil, err
//         }
//         filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
//         newImagePath := filepath.ToSlash(filepath.Join(uploadDir, filename))

//         if err := helper.SaveUploadedFile(file, newImagePath); err != nil {
//             return nil, err
//         }
//         offer.ImageURL = newImagePath // Update path gambar di objek offer
//     }

//     // 3. TERAPKAN SEMUA PERUBAHAN DARI REQUEST (INI BAGIAN YANG HILANG/TIDAK LENGKAP)
//     // Asumsi DTO Anda menggunakan pointer agar bisa membedakan field kosong dan null
//     if req.Title != nil {
//         offer.Title = *req.Title
//     }
//     if req.Description != nil {
//         offer.Description = *req.Description
//     }
//     if req.Price != nil {
//         offer.Price = *req.Price
//     }
//     if req.TotalPortion != nil {
//         offer.TotalPortion = *req.TotalPortion
//     }
//     if req.RemainingPortion != nil {
//         offer.RemainingPortion = *req.RemainingPortion
//     }
//     if req.Status != nil {
//         offer.Status = *req.Status
//     }

//     // 4. KONVERSI STRING WAKTU DARI FORM (INI SOLUSI MASALAH WAKTU)
//     layout := "2006-01-02T15:04" // Format yang cocok dengan input <input type="datetime-local">
//     if req.PickupStart != nil {
//         if t, err := time.Parse(layout, *req.PickupStart); err == nil {
//             offer.PickupStart = t
//         }
//     }
//     if req.PickupEnd != nil {
//         if t, err := time.Parse(layout, *req.PickupEnd); err == nil {
//             offer.PickupEnd = t
//         }
//     }
    
//     // 5. SIMPAN PERUBAHAN KE DATABASE
//     if err := repository.UpdateOffer(offer); err != nil {
//         return nil, err
//     }

//     // 6. Kembalikan objek offer yang sudah benar-benar ter-update
//     return offer, nil
// }
// Di file: service/offer_service.go

func UpdateOffer(id uint, req dto.UpdateOfferRequest, file *multipart.FileHeader) (*model.Offer, error) {
    // 1. Ambil data penawaran yang ada dari database
    offer, err := repository.GetOfferByID(id)
    if err != nil {
        return nil, err // Error jika penawaran tidak ditemukan
    }

    // 2. Handle upload gambar baru (jika ada)
    if file != nil {
        // Hapus gambar lama untuk menghemat ruang
        if offer.ImageURL != "" {
            os.Remove(offer.ImageURL)
        }

        // Simpan gambar baru
        uploadDir := "uploads/offers"
        if err := os.MkdirAll(uploadDir, 0755); err != nil {
            return nil, err
        }
        filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
        newImagePath := filepath.ToSlash(filepath.Join(uploadDir, filename))

        if err := helper.SaveUploadedFile(file, newImagePath); err != nil {
            return nil, err
        }
        offer.ImageURL = newImagePath // Update path gambar di objek offer
    }

    // 3. Terapkan semua perubahan dari request ke objek 'offer'
    // Pengecekan '!= nil' penting karena kita menggunakan pointer di DTO
    if req.Title != nil {
        offer.Title = *req.Title
    }
    if req.Description != nil {
        offer.Description = *req.Description
    }
    if req.Price != nil {
        offer.Price = *req.Price
    }
    if req.TotalPortion != nil {
        offer.TotalPortion = *req.TotalPortion
    }
    if req.RemainingPortion != nil {
        offer.RemainingPortion = *req.RemainingPortion
    }
    if req.Status != nil {
        offer.Status = *req.Status
    }

    // 4. Konversi string waktu dari formulir menjadi format time.Time
    // Ini adalah bagian krusial yang memperbaiki bug waktu
    // layout := "2006-01-02T15:04" // Format yang dikirim oleh <input type="datetime-local">
    // if req.PickupStart != nil {
    //     // TAMBAHKAN VALIDASI STRING KOSONG
	// 	if *req.PickupStart == "" { 
    //         return nil, errors.New("waktu mulai tidak boleh dikosongkan") 
    //     }
    //     if t, err := time.Parse(layout, *req.PickupStart); err == nil {
    //         offer.PickupStart = t
    //     } else { 
    //         // Tambahkan error eksplisit jika formatnya salah
    //         return nil, errors.New("format waktu mulai tidak valid")
    //     }
    // }
    // if req.PickupEnd != nil {
    //     // TAMBAHKAN VALIDASI STRING KOSONG
	// 	if *req.PickupEnd == "" { 
    //         return nil, errors.New("waktu berakhir tidak boleh dikosongkan") 
    //     }
    //     if t, err := time.Parse(layout, *req.PickupEnd); err == nil {
    //         offer.PickupEnd = t
    //     } else { 
    //         // Tambahkan error eksplisit jika formatnya salah
    //         return nil, errors.New("format waktu berakhir tidak valid")
    //     }
    // }

    // KODE BARU YANG BENAR
// 4. Konversi string waktu dari formulir
// KARENA VUE MENGIRIM ISO STRING, GUNAKAN time.RFC3339
if req.PickupStart != nil {
    if t, err := time.Parse(time.RFC3339, *req.PickupStart); err == nil {
        offer.PickupStart = t
    } else {
        // Beri error jika format salah
        return nil, errors.New("format waktu mulai tidak valid, gunakan ISO 8601")
    }
}
if req.PickupEnd != nil {
    if t, err := time.Parse(time.RFC3339, *req.PickupEnd); err == nil {
        offer.PickupEnd = t
    } else {
        return nil, errors.New("format waktu berakhir tidak valid, gunakan ISO 8601")
    }
}
    
    // 5. Simpan semua perubahan ke database melalui repository
    if err := repository.UpdateOffer(offer); err != nil {
        return nil, err
    }

    // 6. Kembalikan objek 'offer' yang sudah ter-update
    return offer, nil
}

// func DeleteOffer(id uint) error {
// 	return repository.DeleteOffer(id)
// }
// GANTI FUNGSI LAMA DENGAN YANG INI
// func DeleteOffer(businessID uint, offerID uint) error {
//     // Mulai sebuah transaksi database
//     tx := config.DB.Begin()
//     if tx.Error != nil {
//         return tx.Error
//     }

//     // 1. Validasi: Pastikan offer yang akan dihapus milik bisnis yang benar
//     offer, err := repository.GetOfferByID(offerID)
//     if err != nil {
//         tx.Rollback()
//         return errors.New("penawaran tidak ditemukan")
//     }
//     if offer.BusinessID != businessID {
//         tx.Rollback()
//         return errors.New("tidak diizinkan menghapus penawaran milik bisnis lain")
//     }

//     // 2. Hapus semua reservasi yang terkait dengan offerId ini
//     //    (Asumsi Anda akan membuat fungsi ini di repository/reservation_repository.go)
//     if err := repository.DeleteReservationsByOfferID(tx, offerID); err != nil {
//         tx.Rollback() // Batalkan transaksi jika gagal
//         return fmt.Errorf("gagal menghapus reservasi terkait: %w", err)
//     }

//     // 3. Setelah reservasi berhasil dihapus, baru hapus penawarannya
//     if err := repository.DeleteOffer(tx, offerID); err != nil {
//         tx.Rollback() // Batalkan transaksi jika gagal
//         return fmt.Errorf("gagal menghapus penawaran: %w", err)
//     }

//     // Jika semua langkah berhasil, simpan perubahan secara permanen
//     return tx.Commit().Error
// }
func DeleteOffer(businessID uint, offerID uint) error {
    // 1. Lakukan validasi kepemilikan (ini tetap penting untuk keamanan)
    offer, err := repository.GetOfferByID(offerID)
    if err != nil {
        return errors.New("penawaran tidak ditemukan")
    }
    if offer.BusinessID != businessID {
        return errors.New("tidak diizinkan menghapus penawaran milik bisnis lain")
    }

    // 2. Hapus gambar dari server (TAMBAHKAN INI)
	if offer.ImageURL != "" {
		if err := os.Remove(offer.ImageURL); err != nil && !os.IsNotExist(err) {
            // Log error ini, tapi jangan batalkan penghapusan data DB
            // karena DB lebih penting dari file yang hilang.
            fmt.Printf("Gagal menghapus file gambar: %s\n", err) 
        }
	}

    // 2. Langsung panggil repository untuk menghapus.
    //    Database akan otomatis menghapus reservasi yang terkait karena ON DELETE CASCADE.
    return repository.DeleteOffer(offerID)
}

// FUNGSI BARU YANG DITAMBAHKAN
// func GetOffersByBusinessID(businessID uint) ([]model.Offer, error) {
// 	return repository.GetOffersByBusinessID(businessID)
// }
func GetOffersByBusinessIDs(businessIDs []uint) ([]model.Offer, error) {
	return repository.GetOffersByBusinessIDs(businessIDs)
}
// ▼▼▼ TAMBAHKAN FUNGSI BARU INI ▼▼▼
// GetOffersByBusinessID mengambil semua penawaran untuk satu ID bisnis tertentu.
func GetOffersByBusinessID(businessID uint) ([]model.Offer, error) {
	// Asumsi Anda punya fungsi ini di offer_repository.go
	return repository.GetOffersByBusinessID(businessID)
}
// ▲▲▲ FUNGSI BARU DITAMBAHKAN ▲▲▲
