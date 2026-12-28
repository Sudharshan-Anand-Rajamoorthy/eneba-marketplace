package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"eneba-assignment/backend/db"
	"github.com/gin-gonic/gin"
)

func router(database *sql.DB, secret []byte, allowedOrigin string) *gin.Engine {
	r := gin.Default()
	r.Use(cors(allowedOrigin))
	r.Use(func(c *gin.Context) { c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10); c.Next() })
	r.GET("/api/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/api/products", listProducts(database))
	r.GET("/api/filters", listFilters(database))
	r.GET("/api/products/:id", productDetails(database))
	r.GET("/api/home", homepage(database))
	r.GET("/api/trending-searches", trendingSearches(database))
	if database != nil {
		igdb := newIGDB(database)
		r.GET("/api/games", igdb.games)
		r.GET("/api/game-genres", igdb.genres)
		r.GET("/api/games/:id", igdb.details)
	}
	r.POST("/api/auth/register", authenticate(database, secret, true))
	r.POST("/api/auth/login", authenticate(database, secret, false))
	r.POST("/api/auth/google", googleAuth(database, secret, os.Getenv("GOOGLE_CLIENT_ID")))
	r.POST("/api/cart/quote", quoteCart(database))
	protected := r.Group("/api")
	protected.Use(requireAuth(database, secret))
	protected.GET("/auth/me", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"user": currentUser(c)}) })
	protected.POST("/checkout", checkout(database))
	protected.GET("/orders", listOrders(database))
	protected.GET("/orders/:id", orderDetails(database))
	return r
}

func main() {
	if err := loadIGDBEnv(".env"); err != nil {
		log.Fatal(err)
	}
	path := os.Getenv("DATABASE_PATH")
	if path == "" {
		path = "marketplace.db"
	}
	database, err := db.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 bytes")
	}
	allowedOrigin := os.Getenv("CORS_ALLOWED_ORIGIN")
	if err := validateAllowedOrigin(allowedOrigin); err != nil {
		log.Fatal(err)
	}
	if err := router(database, []byte(secret), allowedOrigin).Run("0.0.0.0:" + port); err != nil {
		log.Fatal(err)
	}
}
