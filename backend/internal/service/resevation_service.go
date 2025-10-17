package service

import (
	"fmt"
	"math/rand"
	"time"

	"creanomic/backend/internal/dto"
	"creanomic/backend/internal/model"
	"creanomic/backend/internal/repository"
)

// Daftar karakter yang akan digunakan untuk membuat kode
var letters = []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890")

// Fungsi baru untuk membuat kode acak yang pendek
func generateOrderCode(length int) string {
	// Inisialisasi generator angka acak
	source := rand.NewSource(time.Now().UnixNano())
	r := rand.New(source)

	b := make([]rune, length)
	for i := range b {
		b[i] = letters[r.Intn(len(letters))]
	}
	return "HB-" + string(b)
}

// ----------------------
// Create Reservation
// ----------------------
// func CreateReservation(userID uint, req dto.CreateReservationRequest) (*dto.ReservationResponse, error) {
// 	// 1. Ambil data offer untuk mendapatkan waktu pickup
// 	//    (Saya asumsikan Anda punya fungsi GetOfferByID di repository)
// 	offer, err := repository.GetOfferByID(req.OfferID)
// 	if err != nil {
// 		return nil, fmt.Errorf("offer with id %d not found", req.OfferID)
// 	}

// 	// 2. Buat Kode Pesanan yang unik
// 	//    Contoh sederhana menggunakan timestamp. Anda bisa menggunakan library UUID untuk hasil yang lebih baik.
// 	orderCode := generateOrderCode(4) // <-- DIPERBARUI

// 	// 3. Siapkan data reservasi lengkap dengan field baru
// 	res := model.Reservation{
// 		UserID:      userID,
// 		OfferID:     req.OfferID,
// 		Quantity:    req.Quantity,
// 		Status:      "pending",
// 		OrderCode:   orderCode,         // <-- DIISI
// 		PickupStart: offer.PickupStart, // <-- DIISI dari data offer
// 		PickupEnd:   offer.PickupEnd,   // <-- DIISI dari data offer
// 	}

// 	if err := repository.CreateReservation(&res); err != nil {
// 		return nil, err
// 	}

// 	// Ambil kembali dengan preload relasi
// 	fullRes, err := repository.GetReservationByID(res.ID)
// 	if err != nil {
// 		return nil, err
// 	}

// 	resp := mapReservationToDTO(*fullRes)
// 	return &resp, nil
// }

// ----------------------
// List all reservations
// ----------------------
func ListReservations() ([]dto.ReservationResponse, error) {
	rs, err := repository.GetReservations()
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReservationResponse, 0, len(rs))
	for _, r := range rs {
		out = append(out, mapReservationToDTO(r))
	}
	return out, nil
}

// ----------------------
// Get reservation by ID
// ----------------------
func GetReservationByID(id uint) (*dto.ReservationResponse, error) {
	r, err := repository.GetReservationByID(id)
	if err != nil {
		return nil, err
	}
	resp := mapReservationToDTO(*r)
	return &resp, nil
}

// ----------------------
// Helper mapping ke DTO
// ----------------------
func mapReservationToDTO(r model.Reservation) dto.ReservationResponse {
	// ▼▼▼ 1. DEKLARASIKAN VARIABEL DI SINI ▼▼▼
	// Buat variabel TransactionSummary kosong terlebih dahulu
	var transactionSummary dto.TransactionSummary

	// ▼▼▼ 2. LAKUKAN PENGECEKAN KEAMANAN ▼▼▼
	// Cek apakah relasi Transaction benar-benar ada (tidak nil)
	// if r.Transaction.ID != 0 {
	// 	// Jika ada, isi variabel transactionSummary dengan data
	// 	transactionSummary = dto.TransactionSummary{
	// 		InvoiceCode:   r.Transaction.InvoiceCode,
	// 		PaymentMethod: r.Transaction.PaymentMethod,
	// 		PaymentStatus: r.Transaction.PaymentStatus,
	// 	}
	// }
	// ▼▼▼ TAMBAHKAN PENGECEKAN 'r.Transaction != nil' DI SINI ▼▼▼
	if r.Transaction != nil && r.Transaction.ID != 0 {
		transactionSummary = dto.TransactionSummary{
			InvoiceCode:   r.Transaction.InvoiceCode,
			PaymentMethod: r.Transaction.PaymentMethod,
			PaymentStatus: r.Transaction.PaymentStatus,
		}
	}
	return dto.ReservationResponse{
		ID:          r.ID,
		OrderCode:   r.OrderCode,
		PickupStart: r.PickupStart,
		PickupEnd:   r.PickupEnd,
		UserID:      r.UserID,
		OfferID:     r.OfferID,
		Quantity:    r.Quantity,
		Status:      r.Status,
		CreatedAt:   r.CreatedAt,
		User: dto.UserSummary{
			ID:          r.User.ID,
			Name:        r.User.Name,
			Email:       r.User.Email,
			Role:        r.User.Role,
			PhoneNumber: r.User.PhoneNumber,
		},
		Offer: dto.OfferSummary{
			ID:               r.Offer.ID,
			Title:            r.Offer.Title,
			Description:      r.Offer.Description,
			Price:            r.Offer.Price,
			RemainingPortion: r.Offer.RemainingPortion,
			ImageURL:         r.Offer.ImageURL,
			PickupStart:      r.Offer.PickupStart,
			PickupEnd:        r.Offer.PickupEnd,
			Business: dto.BusinessSummary{
				ID:           r.Offer.Business.ID,
				BusinessName: r.Offer.Business.BusinessName,
				Address:      r.Offer.Business.Address,
				Latitude:     r.Offer.Business.Latitude,
				Longitude:    r.Offer.Business.Longitude,
				PhoneNumber:  r.Offer.Business.PhoneNumber,
				User: dto.UserSummary{
					ID:          r.Offer.Business.User.ID,
					Name:        r.Offer.Business.User.Name,
					Email:       r.Offer.Business.User.Email,
					Role:        r.Offer.Business.User.Role,
					PhoneNumber: r.Offer.Business.User.PhoneNumber,
				},
			},
		},
		    // ▼▼▼ TAMBAHKAN PEMETAAN YANG HILANG DI SINI ▼▼▼
		Transaction: transactionSummary,
        // ▲▲▲ PENAMBAHAN SELESAI ▲▲▲
	}
}

// ----------------------
// Get reservations by user
// ----------------------
func GetReservationsByUser(userID uint) ([]dto.ReservationResponse, error) {
	rs, err := repository.GetReservationsByUser(userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReservationResponse, 0, len(rs))
	for _, r := range rs {
		out = append(out, mapReservationToDTO(r))
	}
	return out, nil
}

// ----------------------
// Update reservation status
// ----------------------
// func UpdateReservationStatus(id uint, status string) error {
// 	// Validasi status yang diperbolehkan
// 	allowedStatus := map[string]bool{
// 		"pending":   true,
// 		"confirmed": true,
// 		"cancelled": true,
// 	}
// 	if !allowedStatus[status] {
// 		return fmt.Errorf("invalid status: %s", status)
// 	}

// 	// Update status di database
// 	return repository.UpdateReservationStatus(id, status)
// }

// // ----------------------
// // Cancel reservation
// // ----------------------
// func CancelReservation(id uint, userID uint) error {
// 	// Cek apakah reservasi milik user yang bersangkutan
// 	res, err := repository.GetReservationByID(id)
// 	if err != nil {
// 		return err
// 	}
// 	if res.UserID != userID {
// 		return fmt.Errorf("unauthorized to cancel this reservation")
// 	}
// 	if res.Status == "cancelled" {
// 		return fmt.Errorf("reservation is already cancelled")
// 	}

// 	// Update status menjadi cancelled
// 	return repository.UpdateReservationStatus(id, "cancelled")
// }
// ▼▼▼ TAMBAHKAN DUA FUNGSI BARU INI ▼▼▼

// func UpdateReservation(id uint, req dto.UpdateReservationRequest) (*dto.ReservationResponse, error) {
// 	// 1. Ambil data reservasi dan transaksi terkait
// 	reservation, err := repository.GetReservationByID(id)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// ▼▼▼ TAMBAHKAN BLOK DEBUG INI ▼▼▼
//     if reservation.Transaction != nil {
//         fmt.Println("DEBUG: Transaksi DITEMUKAN, ID:", reservation.Transaction.ID)
//     } else {
//         fmt.Println("DEBUG: Transaksi TIDAK ditemukan (nil). Preload di GetReservationByID GAGAL.")
//     }
//     // ▲▲▲ AKHIR BLOK DEBUG ▲▲▲

// 	// 2. Update status pesanan (reservasi)
// 	if req.Status != "" {
// 		reservation.Status = req.Status
// 	}
// 	if err := repository.UpdateReservation(reservation); err != nil {
// 		return nil, err
// 	}

// 	// 3. Update status pembayaran (transaksi)
// 	if req.PaymentStatus != "" && reservation.Transaction != nil && reservation.Transaction.ID != 0 {
// 		reservation.Transaction.PaymentStatus = req.PaymentStatus
// 		if err := repository.UpdateTransaction(reservation.Transaction); err != nil {
// 			return nil, err
// 		}
// 	}
    
//     // Ambil data terbaru yang sudah di-join untuk dikembalikan
//     updatedData, err := repository.GetReservationByID(id)
//     if err != nil {
//         return nil, err
//     }
    
//     dto := mapReservationToDTO(*updatedData)
// 	return &dto, nil
// }
// internal/service/reservation_service.go

func UpdateReservation(id uint, req dto.UpdateReservationRequest) (*dto.ReservationResponse, error) {
	// 1. Ambil data reservasi dan transaksi terkait
	reservation, err := repository.GetReservationByID(id)
	if err != nil {
		return nil, err
	}

	// ▼▼▼ PERBAIKAN UTAMA ADA DI SINI ▼▼▼

	// 2. Ubah SEMUA data di memori TERLEBIH DAHULU
	if req.Status != "" {
		reservation.Status = req.Status
	}
	if req.PaymentStatus != "" && reservation.Transaction != nil && reservation.Transaction.ID != 0 {
		reservation.Transaction.PaymentStatus = req.PaymentStatus
	}

	// 3. Simpan perubahan ke database SETELAH semua data diubah
	// Simpan perubahan pada tabel 'transactions' jika ada
	if reservation.Transaction != nil && reservation.Transaction.ID != 0 {
		if err := repository.UpdateTransaction(reservation.Transaction); err != nil {
			return nil, err
		}
	}
	// Simpan perubahan pada tabel 'reservations'
	if err := repository.UpdateReservation(reservation); err != nil {
		return nil, err
	}
    
    // ▲▲▲ PERBAIKAN SELESAI ▲▲▲

    // 4. Ambil data terbaru yang sudah di-join untuk dikembalikan
    updatedData, err := repository.GetReservationByID(id)
    if err != nil {
        return nil, err
    }
    
    dto := mapReservationToDTO(*updatedData)
	return &dto, nil
}

func DeleteReservation(id uint) error {
	return repository.DeleteReservation(id)
}

// ▲▲▲ PENAMBAHAN SELESAI ▲▲▲

// ----------------------
// Filter reservations by status
// ----------------------
func FilterReservationsByStatus(status string) ([]dto.ReservationResponse, error) {
	if status != "" {
		// Validasi status yang diperbolehkan
		allowedStatus := map[string]bool{
			"pending":   true,
			"confirmed": true,
			"cancelled": true,
		}
		if !allowedStatus[status] {
			return nil, fmt.Errorf("invalid status: %s", status)
		}
	}

	// Ambil reservasi berdasarkan status
	rs, err := repository.GetReservationsByStatus(status)
	if err != nil {
		return nil, err
	}

	out := make([]dto.ReservationResponse, 0, len(rs))
	for _, r := range rs {
		out = append(out, mapReservationToDTO(r))
	}
	return out, nil
}

// ▼▼▼ TAMBAHKAN FUNGSI SERVICE BARU INI ▼▼▼
// ----------------------
// Get reservations for a specific business
// ----------------------
func GetBusinessReservations(userID uint) ([]dto.ReservationResponse, error) {
	// 1. Dapatkan profil bisnis berdasarkan userID yang sedang login
	// (Asumsi Anda punya fungsi ini di business_repository.go)
	business, err := repository.GetBusinessByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("profil bisnis tidak ditemukan untuk pengguna ini")
	}

	// 2. Gunakan business.ID untuk mengambil semua reservasi yang relevan
	reservations, err := repository.GetReservationsByBusinessID(business.ID)
	if err != nil {
		return nil, err
	}

	// 3. Petakan hasilnya ke DTO
	var dtos []dto.ReservationResponse
	for _, r := range reservations {
		dtos = append(dtos, mapReservationToDTO(r))
	}

	return dtos, nil
}
// ▲▲▲ FUNGSI BARU DITAMBAHKAN ▲▲▲
