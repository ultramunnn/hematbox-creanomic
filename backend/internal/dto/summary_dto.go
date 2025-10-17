package dto

import "time"

// Struct untuk data lokasi
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Struct untuk data kontak
type ContactPerson struct {
	Name        string `json:"name"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"` // Pastikan email sudah ada
}

// --------- USER ---------
type UserSummary struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	PhoneNumber string `json:"phone_number"`
}

// --------- BUSINESS ---------
type BusinessSummary struct {
	ID           uint        `json:"id"`
	BusinessName string      `json:"business_name"`
	Address      string      `json:"address"`
	Latitude     float64     `json:"latitude"`
	Longitude    float64     `json:"longitude"`
	PhoneNumber  string      `json:"phone_number"`
	User         UserSummary `json:"user"`
}

// --------- OFFER ---------
type OfferSummary struct {
	ID               uint            `json:"id"`
	Title            string          `json:"title"`
	Description      string          `json:"description"`
	Price            float64         `json:"price"`
	RemainingPortion int             `json:"remaining_portion"`
	PickupStart      time.Time       `json:"pickup_start"`
	PickupEnd        time.Time       `json:"pickup_end"`
	ImageURL         string          `json:"image_url"`
	Status           string          `json:"status"` // <-- TAMBAHKAN BARIS INI
	Business         BusinessSummary `json:"business"`
}
