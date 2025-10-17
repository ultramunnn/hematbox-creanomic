package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"creanomic/backend/internal/dto"
	"creanomic/backend/internal/service"
)

func CreateCheckout(c *gin.Context) {
	var req dto.CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	uid, _ := c.Get("user_id")
	userID := uint(uid.(float64))

	transaction, err := service.ProcessCheckout(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Checkout processed successfully",
		"invoice_code": transaction.InvoiceCode,
	})
}

func GetUserTransactions(c *gin.Context) {
	uid, _ := c.Get("user_id")
	userID := uint(uid.(float64))

	transactions, err := service.ListUserTransactions(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, transactions)
}

func GetInvoiceByCode(c *gin.Context) {
	// invoiceCode := c.Param("invoice_code")
	// transaction_controller.go - Kode Perbaikan
     invoiceCode := c.Param("invoiceCode")
	transaction, err := service.GetInvoiceDetails(invoiceCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invoice not found"})
		return
	}
	c.JSON(http.StatusOK, transaction)
}