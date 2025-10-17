package dto

import "time"

// Request yang dikirim dari frontend saat checkout
type CheckoutRequest struct {
	OfferID       uint   `json:"offer_id" binding:"required"`
	Quantity      int    `json:"quantity" binding:"required,min=1"`
	PaymentMethod string `json:"payment_method" binding:"required"`
}

// Respons detail untuk halaman invoice & riwayat
type TransactionResponse struct {
	ID                     uint               `json:"id"`
	InvoiceCode            string             `json:"invoice_code"`
	Amount                 float64            `json:"amount"`
	ServiceFee             float64            `json:"service_fee"`
	PaymentMethod          string             `json:"payment_method"`
	PaymentStatus          string             `json:"payment_status"`
	CreatedAt              time.Time          `json:"created_at"`
	PaidAt                 *time.Time         `json:"paid_at,omitempty"`
	Reservation            ReservationSummary `json:"reservation"`
}

// Ringkasan reservasi untuk disertakan di dalam invoice
// (Sesuaikan ini dengan DTO Anda yang sudah ada jika perlu)
type ReservationSummary struct {
	ID       uint         `json:"id"`
	Quantity int          `json:"quantity"`
	User     UserSummary  `json:"user"`
	Offer    OfferSummary `json:"offer"`
}

// // Anda mungkin sudah punya DTO ini, pastikan ada
// type UserSummary struct {
//     ID   uint   `json:"id"`
//     Name string `json:"name"`
//     Email string `json:"email"`
// }

// type OfferSummary struct {
//     ID    uint    `json:"id"`
//     Title string  `json:"title"`
//     Price float64 `json:"price"`
//     ImageURL string `json:"image_url"`
// }