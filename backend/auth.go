package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type user struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}
type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func validCredentials(c credentials) bool {
	address, err := mail.ParseAddress(c.Email)
	return err == nil && address.Address == c.Email && len(c.Email) <= 254 && len(c.Password) >= 8 && len(c.Password) <= 72
}
func authenticate(database *sql.DB, secret []byte, register bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input credentials
		if c.ShouldBindJSON(&input) != nil {
			badRequest(c, "invalid request")
			return
		}
		input.Email = strings.ToLower(strings.TrimSpace(input.Email))
		if !validCredentials(input) {
			badRequest(c, "enter a valid email and a password of 8 to 72 bytes")
			return
		}
		var u user
		var hash string
		if register {
			hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
			if err != nil {
				serverError(c)
				return
			}
			result, err := database.Exec(`INSERT INTO users (email,password_hash) VALUES (?,?) ON CONFLICT(email) DO NOTHING`, input.Email, string(hashed))
			if err != nil {
				serverError(c)
				return
			}
			count, err := result.RowsAffected()
			if err != nil {
				serverError(c)
				return
			}
			if count == 0 {
				c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
				return
			}
			u.ID, err = result.LastInsertId()
			if err != nil {
				serverError(c)
				return
			}
			u.Email = input.Email
			hash = string(hashed)
		} else {
			err := database.QueryRow(`SELECT id,email,password_hash FROM users WHERE email=?`, input.Email).Scan(&u.ID, &u.Email, &hash)
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
				return
			}
			if err != nil {
				serverError(c)
				return
			}
			if bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.Password)) != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
				return
			}
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: strconv.FormatInt(u.ID, 10), ID: identityBinding(secret, hash), IssuedAt: jwt.NewNumericDate(time.Now()), ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour))})
		signed, err := token.SignedString(secret)
		if err != nil {
			serverError(c)
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": u, "token": signed})
	}
}
func requireAuth(database *sql.DB, secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		value := strings.Split(c.GetHeader("Authorization"), " ")
		if len(value) != 2 || !strings.EqualFold(value[0], "Bearer") || value[1] == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		claims := &jwt.RegisteredClaims{}
		token, err := jwt.ParseWithClaims(value[1], claims, func(token *jwt.Token) (any, error) { return secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}
		id, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || id <= 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		var u user
		var passwordHash string
		err = database.QueryRow(`SELECT id,email,password_hash FROM users WHERE id=?`, id).Scan(&u.ID, &u.Email, &passwordHash)
		if errors.Is(err, sql.ErrNoRows) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		if err != nil {
			c.Abort()
			serverError(c)
			return
		}
		if !hmac.Equal([]byte(claims.ID), []byte(identityBinding(secret, passwordHash))) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set("user", u)
		c.Next()
	}
}
func currentUser(c *gin.Context) user { return c.MustGet("user").(user) }

// Bind a token to the account's salted password hash, so a recycled SQLite ID
// cannot make an old token valid for a different account after a database reset.
func identityBinding(secret []byte, passwordHash string) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("account-identity:"))
	mac.Write([]byte(passwordHash))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
