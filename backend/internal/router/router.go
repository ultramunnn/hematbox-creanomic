package router

import (
	"github.com/gin-contrib/cors" // <-- 1. TAMBAHKAN IMPORT INI
	"creanomic/backend/internal/controller"
	"creanomic/backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()


	// 2. TAMBAHKAN BLOK KONFIGURASI CORS DI SINI
	// ==========================================================
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:5173"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	r.Use(cors.New(config))
	// ==========================================================
 // ▼▼▼ TAMBAHKAN BARIS INI ▼▼▼
    // Baris ini membuat folder 'uploads' bisa diakses dari URL
    // Contoh: http://localhost:8080/uploads/business/namafile.jpg
    r.Static("/uploads", "./uploads")
    // ▲▲▲ TAMBAHKAN BARIS INI ▲▲▲
	// Prefix API v1
	// ----------------------------
	api := r.Group("/api/v1")
	{
		// Group Auth
		auth := api.Group("/auth")
		{
			auth.POST("/register", controller.Register)
			auth.POST("/login", controller.Login)
			auth.POST("/refresh", controller.Refresh)
			auth.GET("/profile", middleware.AuthRequired(), controller.GetProfile)
			auth.PUT("/profile", middleware.AuthRequired(), controller.UpdateProfile)
			auth.POST("/forgot-password", controller.ForgotPassword)
			// auth.POST("/reset-password", controller.ResetPassword)
			// --- [PERBAIKAN UTAMA] ---
			// Middleware ditambahkan di sini agar controller bisa menerima user_id
			// untuk skenario "ganti password" saat user sudah login.
			auth.POST("/reset-password", middleware.AuthRequired(), controller.ResetPassword)

		}

		// --- Business ---
	// 	business := api.Group("/businesses", middleware.AuthRequired())
	// 	{
	// 		business.POST("", controller.CreateBusiness)       // create
	// 		business.GET("", controller.ListBusinesses)        // list all

	// 		  // ▼▼▼ TAMBAHKAN BARIS INI ▼▼▼
    // business.GET("/me", controller.GetMyBusinessProfile) 
    // // ▲▲▲ TAMBAHKAN BARIS INI ▲▲▲
	//  // ▼▼▼ TAMBAHKAN BARIS INI SESUAI INSTRUKSI ▼▼▼
    // business.GET("/me/offers", controller.GetMyBusinessOffers)
    // // ▲▲▲ TAMBAHKAN BARIS INI SESUAI INSTRUKSI ▲▲▲
	
	// 		business.GET("/:id", controller.GetBusinessByID)   // detail
	// 		business.PUT("/:id", controller.UpdateBusiness)    // update
	// 		business.DELETE("/:id", controller.DeleteBusiness) // delete
	// 	}

		// --- Business ---
		// offers := api.Group("/offers", middleware.AuthRequired())
		// {
		// 	offers.POST("", controller.CreateOffer)
		// 	offers.GET("", controller.GetOffers)
		// 	offers.GET("/:id", controller.GetOfferByID)
		// 	offers.PUT("/:id", controller.UpdateOffer)
		// 	offers.DELETE("/:id", controller.DeleteOffer)
		// }

		 // --- Businesses ---
        // Rute-rute ini bersifat PUBLIK (tidak perlu login)
        api.GET("/businesses", controller.ListBusinesses)      // Melihat daftar semua bisnis
        api.GET("/businesses/:id", controller.GetBusinessByID) // Melihat detail satu bisnis

        // Grup ini berisi rute bisnis yang PRIVAT (perlu login)
        businessProtected := api.Group("/businesses", middleware.AuthRequired())
        {
            businessProtected.POST("", controller.CreateBusiness)               // Membuat bisnis baru
            businessProtected.GET("/me", controller.GetMyBusinessProfile)        // Melihat profil bisnis milik sendiri
            businessProtected.GET("/me/offers", controller.GetMyBusinessOffers)  // Melihat penawaran dari bisnis milik sendiri
			 // ▼▼▼ TAMBAHKAN RUTE BARU DI SINI ▼▼▼
			businessProtected.GET("/me/reservations", controller.GetMyBusinessReservations)
            // ▲▲▲ PENAMBAHAN SELESAI ▲▲▲

            businessProtected.PUT("/:id", controller.UpdateBusiness)             // Mengubah bisnis (perlu cek kepemilikan di controller)
            businessProtected.DELETE("/:id", controller.DeleteBusiness)          // Menghapus bisnis (perlu cek kepemilikan di controller)

			// ▼▼▼ TAMBAHKAN RUTE BARU DI SINI ▼▼▼
            // 
			businessProtected.DELETE("/:id/offers/:offerId", controller.DeleteOffer)
           // ▲▲▲ PENAMBAHAN SELESAI ▲▲▲
        }

        // --- Offers ---
        // Rute-rute ini bersifat PUBLIK (tidak perlu login)
        api.GET("/offers", controller.GetOffers)       // ✅ INI SOLUSINYA: Melihat semua penawaran
        api.GET("/offers/:id", controller.GetOfferByID) // Melihat detail satu penawaran

        // Grup ini berisi rute penawaran yang PRIVAT (perlu login)
        offersProtected := api.Group("/offers", middleware.AuthRequired())
        {
            offersProtected.POST("", controller.CreateOffer)         // Membuat penawaran baru
            offersProtected.PUT("/:id", controller.UpdateOffer)      // Mengubah penawaran
            // offersProtected.DELETE("/:id", controller.DeleteOffer)   // Menghapus penawaran
        }

			// ▼▼▼ TAMBAHKAN GRUP ROUTE BARU INI UNTUK TRANSAKSI & INVOICE ▼▼▼
		// Grup ini berisi rute yang memerlukan login (bisa customer atau business)
		protected := api.Group("", middleware.AuthRequired())
		{
			// Endpoint untuk proses checkout (hanya bisa oleh customer)
			protected.POST("/checkout", controller.CreateCheckout)

			// Endpoint untuk riwayat transaksi (hanya bisa oleh customer)
			protected.GET("/customer/transactions", controller.GetUserTransactions)

			// Endpoint untuk melihat detail invoice (bisa diakses siapa saja yang login dan punya kodenya)
			// protected.GET("/invoices/:invoice_code", controller.GetInvoiceByCode)
			// router.go - Kode Perbaikan
            protected.GET("/transactions/:invoiceCode", controller.GetInvoiceByCode)
		}
		// ▲▲▲ PENAMBAHAN SELESAI ▲▲▲


		reserv := api.Group("/reservations", middleware.AuthRequired())
		{
			// reserv.POST("", controller.CreateReservation)
			reserv.GET("", controller.ListReservations)
			reserv.GET("/filter", controller.FilterReservations)
			reserv.GET("/history", controller.GetUserReservationHistory)
			reserv.GET("/:id", controller.GetReservationByID)
			// ▼▼▼ UBAH DAN TAMBAHKAN RUTE DI SINI ▼▼▼
            reserv.PUT("/:id", controller.UpdateReservation)    // Ganti UpdateReservationStatus
            reserv.DELETE("/:id", controller.DeleteReservation) // Ganti CancelReservation
// ▲▲▲ PENAMBAHAN SELESAI ▲▲▲
			// reserv.PUT("/:id/status", controller.UpdateReservationStatus)
			// reserv.DELETE("/:id", controller.CancelReservation)
		}

	}
	return r
}
