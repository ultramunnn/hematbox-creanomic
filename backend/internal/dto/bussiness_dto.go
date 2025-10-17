package dto

type CreateBusinessRequest struct {
	BusinessName string  `form:"business_name" binding:"required"`
	Address      string  `form:"address" binding:"required"`
	Latitude     float64 `form:"latitude" binding:"required"`
	Longitude    float64 `form:"longitude" binding:"required"`
	PhoneNumber  string  `form:"phone_number" binding:"required"`
	Description  string  `form:"description"`
}

type UpdateBusinessRequest struct {
	BusinessName string  `form:"business_name"`
	Address      string  `form:"address"`
	Latitude     float64 `form:"latitude"`
	Longitude    float64 `form:"longitude"`
	PhoneNumber  string  `form:"phone_number"`
	Description  string  `form:"description"`
}

// Struct untuk contact person di dalam response
// ANDA PERLU MENAMBAHKAN STRUCT INI


// Struct utama untuk response detail bisnis
type BusinessDetailResponse struct {
	ID            uint           `json:"id"`
	BusinessName  string         `json:"business_name"`
	Role          string         `json:"role"`
	Address       string         `json:"address"`
	Description   string         `json:"description"`   // <-- TAMBAHKAN FIELD INI
	ImageURL      string         `json:"image_url"`
	Location      Location       `json:"location"`
	ContactPerson ContactPerson  `json:"contact_person"`
	Offers        []OfferSummary `json:"offers"` // Gunakan []interface{} jika offers bisa berisi apa saja
}
