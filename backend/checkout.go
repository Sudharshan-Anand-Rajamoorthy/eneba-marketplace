package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type cartLine struct {
	OfferID        int64  `json:"offer_id"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents *int64 `json:"unit_price_cents,omitempty"`
}
type cartRequest struct {
	Items []cartLine `json:"items"`
}
type quoteLine struct {
	OfferID        int64  `json:"offer_id"`
	ProductName    string `json:"product_name"`
	SellerName     string `json:"seller_name"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
	Stock          int    `json:"stock"`
}
type quoteResult struct {
	Items      []quoteLine `json:"items"`
	TotalCents int64       `json:"total_cents"`
}
type orderItem struct {
	ID             int64    `json:"id"`
	ProductName    string   `json:"product_name"`
	SellerName     string   `json:"seller_name"`
	UnitPriceCents int64    `json:"unit_price_cents"`
	Quantity       int      `json:"quantity"`
	Keys           []string `json:"keys"`
}
type order struct {
	ID         int64       `json:"id"`
	Status     string      `json:"status"`
	TotalCents int64       `json:"total_cents"`
	CreatedAt  string      `json:"created_at"`
	Items      []orderItem `json:"items,omitempty"`
}

var errUnavailable = errors.New("offer unavailable or insufficient stock")
var errPriceChanged = errors.New("offer price changed; refresh your cart")

type queryer interface{ QueryRow(string, ...any) *sql.Row }

func validateCart(items []cartLine, priced bool) bool {
	if len(items) == 0 || len(items) > 50 {
		return false
	}
	seen := map[int64]bool{}
	for _, item := range items {
		if item.OfferID <= 0 || item.Quantity < 1 || item.Quantity > 100 || seen[item.OfferID] || (priced && (item.UnitPriceCents == nil || *item.UnitPriceCents < 0)) {
			return false
		}
		seen[item.OfferID] = true
	}
	return true
}
func quote(q queryer, items []cartLine, checkPrice bool) (quoteResult, error) {
	result := quoteResult{Items: make([]quoteLine, 0, len(items))}
	for _, item := range items {
		line := quoteLine{OfferID: item.OfferID, Quantity: item.Quantity}
		var active int
		err := q.QueryRow(`SELECT p.name,s.name,o.price_cents,o.stock,o.active FROM offers o JOIN products p ON p.id=o.product_id JOIN sellers s ON s.id=o.seller_id WHERE o.id=? AND p.platform IN ('PC','PlayStation 4','Xbox One','Nintendo Switch')`, item.OfferID).Scan(&line.ProductName, &line.SellerName, &line.UnitPriceCents, &line.Stock, &active)
		if errors.Is(err, sql.ErrNoRows) {
			return result, errUnavailable
		}
		if err != nil {
			return result, err
		}
		if active != 1 || line.Stock < item.Quantity {
			return result, errUnavailable
		}
		if checkPrice && *item.UnitPriceCents != line.UnitPriceCents {
			return result, errPriceChanged
		}
		if line.UnitPriceCents < 0 || line.UnitPriceCents > math.MaxInt64/int64(item.Quantity) || result.TotalCents > math.MaxInt64-line.UnitPriceCents*int64(item.Quantity) {
			return result, errors.New("price overflow")
		}
		result.TotalCents += line.UnitPriceCents * int64(item.Quantity)
		result.Items = append(result.Items, line)
	}
	return result, nil
}
func quoteCart(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input cartRequest
		if c.ShouldBindJSON(&input) != nil || !validateCart(input.Items, false) {
			badRequest(c, "invalid cart items")
			return
		}
		result, err := quote(database, input.Items, false)
		if errors.Is(err, errUnavailable) {
			c.JSON(409, gin.H{"error": err.Error()})
			return
		}
		if err != nil {
			serverError(c)
			return
		}
		c.JSON(200, result)
	}
}
func fingerprint(items []cartLine) string {
	copied := append([]cartLine(nil), items...)
	sort.Slice(copied, func(i, j int) bool { return copied[i].OfferID < copied[j].OfferID })
	data, _ := json.Marshal(copied)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
func checkout(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input cartRequest
		key := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
		if c.ShouldBindJSON(&input) != nil || !validateCart(input.Items, true) || len(key) < 16 || len(key) > 128 {
			badRequest(c, "invalid cart or idempotency key")
			return
		}
		userID := currentUser(c).ID
		fp := fingerprint(input.Items)
		tx, err := database.Begin()
		if err != nil {
			serverError(c)
			return
		}
		defer tx.Rollback()
		var existingID int64
		var existingFP string
		err = tx.QueryRow(`SELECT id,request_fingerprint FROM orders WHERE user_id=? AND idempotency_key=?`, userID, key).Scan(&existingID, &existingFP)
		if err == nil {
			if fp != existingFP {
				c.JSON(409, gin.H{"error": "idempotency key already used for a different cart"})
				return
			}
			if err := tx.Commit(); err != nil {
				serverError(c)
				return
			}
			result, err := loadOrder(database, userID, existingID)
			if err != nil {
				serverError(c)
				return
			}
			c.JSON(200, result)
			return
		}
		if !errors.Is(err, sql.ErrNoRows) {
			serverError(c)
			return
		}
		quoted, err := quote(tx, input.Items, true)
		if errors.Is(err, errUnavailable) || errors.Is(err, errPriceChanged) {
			c.JSON(409, gin.H{"error": err.Error()})
			return
		}
		if err != nil {
			serverError(c)
			return
		}
		res, err := tx.Exec(`INSERT INTO orders (user_id,status,total_cents,idempotency_key,request_fingerprint) VALUES (?,'paid',?,?,?)`, userID, quoted.TotalCents, key, fp)
		if err != nil {
			serverError(c)
			return
		}
		orderID, err := res.LastInsertId()
		if err != nil {
			serverError(c)
			return
		}
		for _, line := range quoted.Items {
			res, err := tx.Exec(`UPDATE offers SET stock=stock-? WHERE id=? AND active=1 AND stock>=? AND price_cents=?`, line.Quantity, line.OfferID, line.Quantity, line.UnitPriceCents)
			if err != nil {
				serverError(c)
				return
			}
			affected, err := res.RowsAffected()
			if err != nil {
				serverError(c)
				return
			}
			if affected != 1 {
				c.JSON(409, gin.H{"error": "offer changed; refresh your cart"})
				return
			}
			res, err = tx.Exec(`INSERT INTO order_items (order_id,offer_id,product_name,seller_name,unit_price_cents,quantity) VALUES (?,?,?,?,?,?)`, orderID, line.OfferID, line.ProductName, line.SellerName, line.UnitPriceCents, line.Quantity)
			if err != nil {
				serverError(c)
				return
			}
			itemID, err := res.LastInsertId()
			if err != nil {
				serverError(c)
				return
			}
			for i := 0; i < line.Quantity; i++ {
				inserted := false
				for attempt := 0; attempt < 3; attempt++ {
					var randomBytes [16]byte
					if _, err = rand.Read(randomBytes[:]); err != nil {
						serverError(c)
						return
					}
					keyValue := strings.ToUpper(hex.EncodeToString(randomBytes[:]))
					result, insertErr := tx.Exec(`INSERT INTO digital_keys (order_item_id,key_value) VALUES (?,?) ON CONFLICT(key_value) DO NOTHING`, itemID, keyValue)
					if insertErr != nil {
						serverError(c)
						return
					}
					affected, insertErr := result.RowsAffected()
					if insertErr != nil {
						serverError(c)
						return
					}
					if affected == 1 {
						inserted = true
						break
					}
				}
				if !inserted {
					serverError(c)
					return
				}
			}
		}
		if err = tx.Commit(); err != nil {
			serverError(c)
			return
		}
		result, err := loadOrder(database, userID, orderID)
		if err != nil {
			serverError(c)
			return
		}
		c.JSON(http.StatusCreated, result)
	}
}
func loadOrder(database *sql.DB, userID, id int64) (order, error) {
	var o order
	err := database.QueryRow(`SELECT id,status,total_cents,created_at FROM orders WHERE id=? AND user_id=?`, id, userID).Scan(&o.ID, &o.Status, &o.TotalCents, &o.CreatedAt)
	if err != nil {
		return o, err
	}
	rows, err := database.Query(`SELECT id,product_name,seller_name,unit_price_cents,quantity FROM order_items WHERE order_id=? ORDER BY id`, id)
	if err != nil {
		return o, err
	}
	o.Items = []orderItem{}
	for rows.Next() {
		var item orderItem
		if err = rows.Scan(&item.ID, &item.ProductName, &item.SellerName, &item.UnitPriceCents, &item.Quantity); err != nil {
			rows.Close()
			return o, err
		}
		item.Keys = []string{}
		o.Items = append(o.Items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return o, err
	}
	for i := range o.Items {
		rows, err = database.Query(`SELECT key_value FROM digital_keys WHERE order_item_id=? ORDER BY id`, o.Items[i].ID)
		if err != nil {
			return o, err
		}
		for rows.Next() {
			var key string
			if err = rows.Scan(&key); err != nil {
				rows.Close()
				return o, err
			}
			o.Items[i].Keys = append(o.Items[i].Keys, key)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return o, err
		}
	}
	return o, nil
}
func orderDetails(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			badRequest(c, "invalid order id")
			return
		}
		result, err := loadOrder(database, currentUser(c).ID, id)
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(404, gin.H{"error": "order not found"})
			return
		}
		if err != nil {
			serverError(c)
			return
		}
		c.JSON(200, result)
	}
}
func listOrders(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := database.Query(`SELECT id,status,total_cents,created_at FROM orders WHERE user_id=? ORDER BY id DESC`, currentUser(c).ID)
		if err != nil {
			serverError(c)
			return
		}
		defer rows.Close()
		orders := []order{}
		for rows.Next() {
			var o order
			if err := rows.Scan(&o.ID, &o.Status, &o.TotalCents, &o.CreatedAt); err != nil {
				serverError(c)
				return
			}
			orders = append(orders, o)
		}
		if rows.Err() != nil {
			serverError(c)
			return
		}
		c.JSON(200, gin.H{"items": orders})
	}
}
