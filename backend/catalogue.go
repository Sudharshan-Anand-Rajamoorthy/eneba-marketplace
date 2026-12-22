package main

import (
	"database/sql"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type product struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	Slug               string `json:"slug"`
	Description        string `json:"description"`
	ImageURL           string `json:"image_url"`
	Platform           string `json:"platform"`
	Region             string `json:"region"`
	PriceCents         *int64 `json:"price_cents"`
	OriginalPriceCents *int64 `json:"original_price_cents"`
}
type offer struct {
	ID         int64  `json:"id"`
	SellerID   int64  `json:"seller_id"`
	SellerName string `json:"seller_name"`
	PriceCents int64  `json:"price_cents"`
	Stock      int    `json:"stock"`
}
type homeBlock struct {
	ID       int64     `json:"id"`
	Type     string    `json:"type"`
	Title    string    `json:"title"`
	Position int       `json:"position"`
	ImageURL *string   `json:"image_url"`
	LinkURL  *string   `json:"link_url"`
	Products []product `json:"products"`
}

const productQuery = `SELECT p.id,p.name,p.slug,p.description,p.image_url,p.platform,p.region,p.original_price_cents,
 (SELECT MIN(o.price_cents) FROM offers o WHERE o.product_id=p.id AND o.active=1 AND o.stock>0)
 FROM products p`

type scanner interface{ Scan(...any) error }

func scanProduct(row scanner) (product, error) {
	var p product
	var price, original sql.NullInt64
	err := row.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.ImageURL, &p.Platform, &p.Region, &original, &price)
	if original.Valid {
		p.OriginalPriceCents = &original.Int64
	}
	if price.Valid {
		p.PriceCents = &price.Int64
	}
	return p, err
}
func serverError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
func badRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{"error": message})
}

func numberParam(c *gin.Context, name string, fallback, min, max int) (int, error) {
	value := c.Query(name)
	if value == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < min || n > max {
		return 0, errors.New("invalid " + name)
	}
	return n, nil
}

func listProducts(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, err := numberParam(c, "page", 1, 1, 1000000)
		if err != nil {
			badRequest(c, err.Error())
			return
		}
		size, err := numberParam(c, "page_size", 20, 1, 100)
		if err != nil {
			badRequest(c, err.Error())
			return
		}
		min, err := numberParam(c, "min_price", 0, 0, 1000000000)
		if err != nil {
			badRequest(c, err.Error())
			return
		}
		max, err := numberParam(c, "max_price", 1000000000, 0, 1000000000)
		if err != nil {
			badRequest(c, err.Error())
			return
		}
		if min > max {
			badRequest(c, "min_price must not exceed max_price")
			return
		}
		order := c.DefaultQuery("sort", "name_asc")
		if order != "name_asc" && order != "price_asc" && order != "price_desc" {
			badRequest(c, "invalid sort")
			return
		}
		query := strings.ToLower(strings.TrimSpace(c.Query("q")))
		platform := strings.TrimSpace(c.Query("platform"))
		region := strings.TrimSpace(c.Query("region"))
		if !utf8.ValidString(query) || utf8.RuneCountInString(query) > 64 || len(platform) > 100 || len(region) > 100 {
			badRequest(c, "search or filter is too long")
			return
		}
		rows, err := database.Query(productQuery)
		if err != nil {
			serverError(c)
			return
		}
		defer rows.Close()
		products := make([]product, 0)
		for rows.Next() {
			p, err := scanProduct(rows)
			if err != nil {
				serverError(c)
				return
			}
			if platform != "" && !strings.EqualFold(platform, p.Platform) || region != "" && !strings.EqualFold(region, p.Region) {
				continue
			}
			priceRequired := c.Query("min_price") != "" || c.Query("max_price") != "" || order != "name_asc"
			if priceRequired && (p.PriceCents == nil || *p.PriceCents < int64(min) || *p.PriceCents > int64(max)) {
				continue
			}
			products = append(products, p)
		}
		if rows.Err() != nil {
			serverError(c)
			return
		}
		matches := make([]product, 0)
		for _, p := range products {
			if query == "" || strings.Contains(strings.ToLower(p.Name), query) {
				matches = append(matches, p)
			}
		}
		// Only use approximate matching when no literal matches remain after filters.
		if query != "" && len(matches) == 0 {
			for _, p := range products {
				if typoMatch(query, p.Name) {
					matches = append(matches, p)
				}
			}
		}
		sort.Slice(matches, func(i, j int) bool {
			a, b := matches[i], matches[j]
			if order != "name_asc" && *a.PriceCents != *b.PriceCents {
				if order == "price_desc" {
					return *a.PriceCents > *b.PriceCents
				}
				return *a.PriceCents < *b.PriceCents
			}
			if strings.ToLower(a.Name) != strings.ToLower(b.Name) {
				return strings.ToLower(a.Name) < strings.ToLower(b.Name)
			}
			return a.ID < b.ID
		})
		total := len(matches)
		start := (page - 1) * size
		if start > total {
			start = total
		}
		end := start + size
		if end > total {
			end = total
		}
		c.JSON(http.StatusOK, gin.H{"items": matches[start:end], "total": total, "page": page, "page_size": size})
	}
}

// A small bounded edit-distance fallback for a full name or one word.
func typoMatch(query, name string) bool {
	q := []rune(strings.ToLower(query))
	if len(q) < 4 || len(q) > 64 {
		return false
	}
	limit := 1
	if len(q) >= 7 {
		limit = 2
	}
	name = strings.ToLower(name)
	candidates := append(strings.FieldsFunc(name, func(r rune) bool { return r == ' ' || r == ':' || r == '-' || r == '&' }), name)
	for _, candidate := range candidates {
		target := []rune(candidate)
		if len(target) > 128 || len(target) < len(q)-limit || len(target) > len(q)+limit {
			continue
		}
		if editDistance(q, target) <= limit {
			return true
		}
	}
	return false
}
func editDistance(a, b []rune) int {
	previous := make([]int, len(b)+1)
	for j := range previous {
		previous[j] = j
	}
	for i, ra := range a {
		current := make([]int, len(b)+1)
		current[0] = i + 1
		for j, rb := range b {
			cost := 0
			if ra != rb {
				cost = 1
			}
			current[j+1] = minInt(current[j]+1, previous[j+1]+1, previous[j]+cost)
		}
		previous = current
	}
	return previous[len(b)]
}
func minInt(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

func productDetails(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			badRequest(c, "invalid product id")
			return
		}
		p, err := scanProduct(database.QueryRow(productQuery+" WHERE p.id=?", id))
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		if err != nil {
			serverError(c)
			return
		}
		rows, err := database.Query(`SELECT o.id,s.id,s.name,o.price_cents,o.stock FROM offers o JOIN sellers s ON s.id=o.seller_id WHERE o.product_id=? AND o.active=1 ORDER BY o.price_cents,o.id`, id)
		if err != nil {
			serverError(c)
			return
		}
		defer rows.Close()
		offers := make([]offer, 0)
		for rows.Next() {
			var o offer
			if err := rows.Scan(&o.ID, &o.SellerID, &o.SellerName, &o.PriceCents, &o.Stock); err != nil {
				serverError(c)
				return
			}
			offers = append(offers, o)
		}
		if rows.Err() != nil {
			serverError(c)
			return
		}
		c.JSON(http.StatusOK, gin.H{"product": p, "offers": offers})
	}
}

func homepage(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := database.Query(`SELECT id,type,title,position,image_url,link_url FROM homepage_blocks ORDER BY position,id`)
		if err != nil {
			serverError(c)
			return
		}
		blocks := make([]homeBlock, 0)
		for rows.Next() {
			var b homeBlock
			if err := rows.Scan(&b.ID, &b.Type, &b.Title, &b.Position, &b.ImageURL, &b.LinkURL); err != nil {
				rows.Close()
				serverError(c)
				return
			}
			b.Products = make([]product, 0)
			blocks = append(blocks, b)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			serverError(c)
			return
		}
		for i := range blocks {
			rows, err := database.Query(productQuery+` JOIN homepage_block_products bp ON bp.product_id=p.id WHERE bp.block_id=? ORDER BY bp.position,p.id`, blocks[i].ID)
			if err != nil {
				serverError(c)
				return
			}
			for rows.Next() {
				p, err := scanProduct(rows)
				if err != nil {
					rows.Close()
					serverError(c)
					return
				}
				blocks[i].Products = append(blocks[i].Products, p)
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				serverError(c)
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"items": blocks})
	}
}
