package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"yule/backend/internal/auth"
	"yule/backend/internal/db"
	"yule/backend/internal/draw"
	"yule/backend/internal/edition"
	"yule/backend/internal/incompatibility"
	"yule/backend/internal/logger"
	"yule/backend/internal/mailer"
	"yule/backend/internal/member"
	"yule/backend/internal/shared"
	"yule/backend/internal/upload"
	"yule/backend/internal/wishlist"

	"github.com/gin-gonic/gin"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	conn, err := db.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Printf("⚠️ Avís: No s'ha pogut connectar a PostgreSQL (%v).", err)
		log.Printf("💡 Pots engegar postgres amb Docker: docker run --name yule-pg -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=yule -p 5432:5432 -d postgres:16-alpine")
	} else {
		log.Println("✅ Connexió establerta amb PostgreSQL.")
		// Executar automigració
		migrationPath := filepath.Join("internal", "db", "migrations", "000001_init_schema.up.sql")
		if err := db.AutoMigrate(conn, migrationPath); err != nil {
			log.Printf("⚠️ Error aplicant migració: %v", err)
		} else {
			log.Println("✅ Esquema de base de dades sincronitzat.")
			_ = db.SeedInitialData(conn)
		}
	}

	// Instanciació de serveis i repositoris
	appMailer := mailer.NewMailerFromEnv()
	drawEngine := draw.NewEngine()

	authRepo := auth.NewRepository(conn)
	authService := auth.NewService(authRepo, appMailer)
	authHandler := auth.NewHandler(authService)

	editionRepo := edition.NewRepository(conn)
	editionService := edition.NewService(editionRepo)
	editionHandler := edition.NewHandler(editionService)

	memberRepo := member.NewRepository(conn)
	memberService := member.NewService(memberRepo, editionService)
	memberHandler := member.NewHandler(memberService)

	wishlistRepo := wishlist.NewRepository(conn)
	wishlistService := wishlist.NewService(wishlistRepo, editionService, appMailer)
	wishlistHandler := wishlist.NewHandler(wishlistService)

	incompRepo := incompatibility.NewRepository(conn)
	incompService := incompatibility.NewService(incompRepo, editionService, drawEngine)
	incompHandler := incompatibility.NewHandler(incompService)

	drawRepo := draw.NewRepository(conn)
	drawService := draw.NewService(drawRepo, editionService, drawEngine, appMailer)
	drawHandler := draw.NewHandler(drawService)

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = filepath.Join(".", "uploads", "photos")
	}
	uploadHandler := upload.NewHandler(uploadDir)

	router := gin.New()
	router.Use(logger.Middleware())
	router.Use(logger.Recovery())
	router.Use(shared.CORSMiddleware())

	// Fitxers estàtics per fotos
	router.Static("/uploads/photos", uploadDir)

	// Health check handlers
	healthHandler := func(c *gin.Context) {
		dbStatus := "connected"
		if conn == nil || conn.Ping() != nil {
			dbStatus = "disconnected"
		}
		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"app":      "yule-backend",
			"database": dbStatus,
		})
	}

	router.GET("/health", healthHandler)

	api := router.Group("/api/v1")
	{
		// Health check a nivell d'API v1
		api.GET("/health", healthHandler)

		// Rutes públiques
		api.POST("/auth/magic-link", authHandler.RequestMagicLink)
		api.POST("/auth/verify", authHandler.VerifyMagicLink)
		api.POST("/auth/register", authHandler.Register)

		// Rutes públiques de llista de desitjos compartida (amb enllaç màgic)
		api.GET("/shared-wishlist/:token", wishlistHandler.GetSharedWishlist)
		api.POST("/shared-wishlist/:token/send-email", wishlistHandler.SendSharedWishlistEmail)
		api.POST("/shared-wishlist/:token/items/:item_id/reserve", wishlistHandler.ReserveSharedItem)

		// Rutes autenticades per a qualsevol membre
		authGroup := api.Group("")
		authGroup.Use(shared.AuthMiddleware())
		{
			authGroup.GET("/auth/me", authHandler.GetMe)
			authGroup.GET("/editions/current", editionHandler.GetCurrentEdition)

			authGroup.GET("/wishlist", wishlistHandler.GetMyWishlist)
			authGroup.POST("/wishlist", wishlistHandler.AddWishlistItem)
			authGroup.PUT("/wishlist/:item_id", wishlistHandler.UpdateWishlistItem)
			authGroup.DELETE("/wishlist/:item_id", wishlistHandler.DeleteWishlistItem)
			authGroup.POST("/wishlist/copy-previous", wishlistHandler.CopyPreviousWishlist)

			// Gestió d'enllaços màgics per compartir la llista
			authGroup.GET("/wishlist/share-links", wishlistHandler.ListMyShareLinks)
			authGroup.POST("/wishlist/share-links", wishlistHandler.CreateShareLink)
			authGroup.DELETE("/wishlist/share-links/:id", wishlistHandler.DeleteShareLink)

			authGroup.POST("/upload", uploadHandler.UploadPhoto)

			authGroup.GET("/assignment", drawHandler.GetMyAssignment)
			authGroup.POST("/assignment/items/:item_id/mark-purchased", drawHandler.MarkItemPurchased)

			// Rutes d'Administrador
			adminGroup := authGroup.Group("")
			adminGroup.Use(shared.RequireAdmin())
			{
				adminGroup.GET("/editions", editionHandler.ListEditions)
				adminGroup.POST("/editions", editionHandler.CreateEdition)
				adminGroup.PUT("/editions/current", editionHandler.UpdateCurrentEdition)
				adminGroup.DELETE("/editions/:id", editionHandler.DeleteEdition)

				adminGroup.GET("/members", memberHandler.ListMembers)
				adminGroup.POST("/members", memberHandler.CreateMember)
				adminGroup.PUT("/members/:id", memberHandler.UpdateMember)
				adminGroup.DELETE("/members/:id", memberHandler.DeleteMember)
				adminGroup.DELETE("/members/:id/wishlist", memberHandler.ClearMemberWishlist)

				adminGroup.GET("/incompatibilities", incompHandler.ListIncompatibilities)
				adminGroup.POST("/incompatibilities", incompHandler.CreateIncompatibility)
				adminGroup.DELETE("/incompatibilities/:id", incompHandler.DeleteIncompatibility)
				adminGroup.GET("/incompatibilities/check-viability", incompHandler.CheckViability)

				adminGroup.POST("/draw", drawHandler.ExecuteDraw)
				adminGroup.POST("/draw/simulate", drawHandler.SimulateDraw)
				adminGroup.DELETE("/draw", drawHandler.ResetDraw)
				adminGroup.POST("/draw/notify", drawHandler.NotifyAssignments)

				// Logs de diagnòstic del sistema en memòria
				adminGroup.GET("/logs", func(c *gin.Context) {
					logs := logger.GetRecentLogs(100)
					c.JSON(http.StatusOK, gin.H{
						"logs": logs,
					})
				})
			}
		}
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("🎄 Servidor Yule Backend escoltant a http://localhost%s\n", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Error engegant el servidor: %v", err)
	}
}
