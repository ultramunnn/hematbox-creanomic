package dto

import "time"

// Request ketika user membuat reservasi
type CreateReservationRequest struct {
	OfferID  uint `json:"offer_id" binding:"required"`
	Quantity int  `json:"quantity" binding:"required,min=1"`
}

// ▼▼▼ 1. TAMBAHKAN STRUCT BARU INI ▼▼▼
// Struct untuk ringkasan data transaksi yang akan digabungkan
type TransactionSummary struct {
	InvoiceCode   string `json:"invoice_code"`
	PaymentMethod string `json:"payment_method"`
	PaymentStatus string `json:"payment_status"`
}
// ▲▲▲ PENAMBAHAN SELESAI ▲▲▲

// Response saat menampilkan 1 atau banyak reservasi
type ReservationResponse struct {
	ID        uint         `json:"id"`
	OrderCode   string     `json:"order_code"`  
	PickupStart time.Time  `json:"pickup_start"`
	PickupEnd   time.Time  `json:"pickup_end"`  
	UserID    uint         `json:"user_id"`
	OfferID   uint         `json:"offer_id"`
	Quantity  int          `json:"quantity"`
	Status    string       `json:"status"`
	CreatedAt time.Time    `json:"created_at"`
	User      UserSummary  `json:"user"`
	Offer     OfferSummary `json:"offer"`
	Transaction TransactionSummary `json:"transaction"` // <-- TAMBAHKAN FIELD INI
}

// Request untuk update status reservasi
// type UpdateReservationStatusRequest struct {
// 	Status string `json:"status" binding:"required,oneof=pending confirmed cancelled"`
// }
// DTO untuk request update reservasi dari form edit
type UpdateReservationRequest struct {
	Status        string `json:"status"`         // Status pesanan: pending, confirmed, dll.
	PaymentStatus string `json:"payment_status"` // Status bayar: pending, paid, dll.
}
