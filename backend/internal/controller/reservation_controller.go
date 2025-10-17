package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"creanomic/backend/internal/dto"
	"creanomic/backend/internal/service"
)

// POST /api/v1/reservations
// func CreateReservation(c *gin.Context) {
// 	var req dto.CreateReservationRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	// ambil user dari JWT middleware
// 	uidAny, _ := c.Get("user_id")
// 	userID := uint(uidAny.(float64))

// 	resp, err := service.CreateReservation(userID, req)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 	c.JSON(http.StatusOK, resp)
// }

// GET /api/v1/reservations
func ListReservations(c *gin.Context) {
	reservations, err := service.ListReservations()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, reservations)
}

// GET /api/v1/reservations/:id
func GetReservationByID(c *gin.Context) {
	idParam := c.Param("id")
	id, _ := strconv.Atoi(idParam)

	res, err := service.GetReservationByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "reservation not found"})
		return
	}
	c.JSON(http.StatusOK, res)
}

// GET /api/v1/reservations/history
func GetUserReservationHistory(c *gin.Context) {
	uidAny, _ := c.Get("user_id")
	userID := uint(uidAny.(float64))

	reservations, err := service.GetReservationsByUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, reservations)
}

// PUT /api/v1/reservations/:id/status
// func UpdateReservationStatus(c *gin.Context) {
// 	var req dto.UpdateReservationStatusRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	idParam := c.Param("id")
// 	id, _ := strconv.Atoi(idParam)

// 	if err := service.UpdateReservationStatus(uint(id), req.Status); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"message": "status updated successfully"})
// }

// DELETE /api/v1/reservations/:id
// func CancelReservation(c *gin.Context) {
// 	idParam := c.Param("id")
// 	id, _ := strconv.Atoi(idParam)

// 	// Ambil user dari JWT middleware
// 	uidAny, _ := c.Get("user_id")
// 	userID := uint(uidAny.(float64))

// 	if err := service.CancelReservation(uint(id), userID); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"message": "reservation cancelled successfully"})
// }
// ▼▼▼ TAMBAHKAN DUA FUNGSI BARU INI ▼▼▼

// PUT /api/v1/reservations/:id
func UpdateReservation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var req dto.UpdateReservationRequest // Menggunakan DTO baru
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedReservation, err := service.UpdateReservation(uint(id), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedReservation)
}

// DELETE /api/v1/reservations/:id
func DeleteReservation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	err = service.DeleteReservation(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reservation deleted successfully"})
}

// ▲▲▲ PENAMBAHAN SELESAI ▲▲▲

// GET /api/v1/reservations/filter
func FilterReservations(c *gin.Context) {
	status := c.Query("status")
	reservations, err := service.FilterReservationsByStatus(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, reservations)
}
