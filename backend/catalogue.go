package main

import (
	"database/sql"
	"encoding/json"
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
	Launcher           string `json:"launcher"`
	Region             string `json:"region"`
	PriceCents         *int64 `json:"price_cents"`
	OriginalPriceCents *int64 `json:"original_price_cents"`
	Genres             string `json:"genres"`
	DiscountPercent    int64  `json:"discount_percent"`
}
type offer struct {
	ID         int64  `json:"id"`
	SellerID   int64  `json:"seller_id"`
	SellerName string `json:"seller_name"`
	PriceCents int64  `json:"price_cents"`
	Stock      int    `json:"stock"`
}
type homeBlock struct {
	ID          int64     `json:"id"`
	Type        string    `json:"type"`
	Title       string    `json:"title"`
	Position    int       `json:"position"`
	ImageURL    *string   `json:"image_url"`
	LinkURL     *string   `json:"link_url"`
	Description string    `json:"description"`
	Products    []product `json:"products"`
}

const productQuery = `SELECT p.id,p.name,p.slug,p.description,p.image_url,p.platform,p.launcher,p.region,p.original_price_cents,
 (SELECT MIN(o.price_cents) FROM offers o WHERE o.product_id=p.id AND o.active=1 AND o.stock>0),
 COALESCE((SELECT genres FROM catalogue_metadata WHERE product_id=p.id), (SELECT genres FROM original_genres WHERE slug=p.slug),'[]')
 FROM (SELECT * FROM products WHERE platform IN ('PC','PlayStation 4','Xbox One','Nintendo Switch')) p`

type scanner interface{ Scan(...any) error }

func scanProduct(row scanner) (product, error) {
	var p product
	var price, original sql.NullInt64
	err := row.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.ImageURL, &p.Platform, &p.Launcher, &p.Region, &original, &price, &p.Genres)
	if original.Valid {
		p.OriginalPriceCents = &original.Int64
	}
	if price.Valid {
		p.PriceCents = &price.Int64
	}
	if original.Valid && price.Valid && original.Int64 > 0 && price.Int64 < original.Int64 {
		p.DiscountPercent = ((original.Int64-price.Int64)*100 + original.Int64/2) / original.Int64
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
		defaultSort := "name_asc"
		if strings.TrimSpace(c.Query("q")) != "" {
			defaultSort = "relevance"
		}
		order := c.DefaultQuery("sort", defaultSort)
		if order != "relevance" && order != "name_asc" && order != "price_asc" && order != "price_desc" {
			badRequest(c, "invalid sort")
			return
		}
		query := strings.ToLower(strings.TrimSpace(c.Query("q")))
		priceSort := order == "price_asc" || order == "price_desc"
		platform := strings.TrimSpace(c.Query("platform"))
		region := strings.TrimSpace(c.Query("region"))
		category := strings.ToLower(strings.TrimSpace(c.Query("category")))
		if !utf8.ValidString(query) || utf8.RuneCountInString(query) > 64 || len(platform) > 300 || len(region) > 300 || len(category) > 300 {
			badRequest(c, "search or filter is too long")
			return
		}
		platformFilters := splitFilterValues(platform)
		for i, value := range platformFilters {
			if value == "ps4" || value == "playstation4" {
				platformFilters[i] = "playstation 4"
			}
		}
		regionFilters := splitFilterValues(region)
		categoryFilters := splitFilterValues(category)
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
			if len(platformFilters) > 0 && !matchesAnyExact(p.Platform, platformFilters) {
				continue
			}
			if len(regionFilters) > 0 && !matchesAnyExact(p.Region, regionFilters) {
				continue
			}
			if len(categoryFilters) > 0 && !matchesGenre(p.Genres, categoryFilters) {
				continue
			}
			priceRequired := c.Query("min_price") != "" || c.Query("max_price") != "" || priceSort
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
		scores := make(map[int64]int)
		for _, p := range products {
			if query == "" {
				matches = append(matches, p)
				continue
			}
			if s := searchScore(query, p); s > 0 {
				matches = append(matches, p)
				scores[p.ID] = s
			}
		}
		sort.Slice(matches, func(i, j int) bool {
			a, b := matches[i], matches[j]
			if priceSort && *a.PriceCents != *b.PriceCents {
				if order == "price_desc" {
					return *a.PriceCents > *b.PriceCents
				}
				return *a.PriceCents < *b.PriceCents
			}
			if order == "relevance" && scores[a.ID] != scores[b.ID] {
				return scores[a.ID] > scores[b.ID]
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

func splitFilterValues(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, strings.ToLower(v))
		}
	}
	return out
}

func matchesAnyExact(value string, filters []string) bool {
	lv := strings.ToLower(value)
	for _, f := range filters {
		if lv == f {
			return true
		}
	}
	return false
}

func matchesGenre(raw string, filters []string) bool {
	var genres []string
	if json.Unmarshal([]byte(raw), &genres) != nil {
		return false
	}
	for _, genre := range genres {
		if matchesAnyExact(strings.TrimSpace(genre), filters) {
			return true
		}
	}
	return false
}

type filterOption struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

func listFilters(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := database.Query(`SELECT p.platform, p.region, COALESCE((SELECT genres FROM catalogue_metadata WHERE product_id=p.id), (SELECT genres FROM original_genres WHERE slug=p.slug),'[]') FROM (SELECT * FROM products WHERE platform IN ('PC','PlayStation 4','Xbox One','Nintendo Switch')) p`)
		if err != nil {
			serverError(c)
			return
		}
		defer rows.Close()
		platCounts := map[string]int{}
		regCounts := map[string]int{}
		catCounts := map[string]int{}
		for rows.Next() {
			var plat, reg, genresRaw string
			if err := rows.Scan(&plat, &reg, &genresRaw); err != nil {
				serverError(c)
				return
			}
			if plat != "" {
				platCounts[plat]++
			}
			if reg != "" {
				regCounts[reg]++
			}
			var genres []string
			if json.Unmarshal([]byte(genresRaw), &genres) == nil {
				seen := map[string]bool{}
				for _, g := range genres {
					g = strings.TrimSpace(g)
					if g != "" && !seen[g] {
						seen[g] = true
						catCounts[g]++
					}
				}
			}
		}
		if rows.Err() != nil {
			serverError(c)
			return
		}
		toSorted := func(m map[string]int) []filterOption {
			out := make([]filterOption, 0, len(m))
			for k, v := range m {
				out = append(out, filterOption{Value: k, Count: v})
			}
			sort.Slice(out, func(i, j int) bool {
				if out[i].Count != out[j].Count {
					return out[i].Count > out[j].Count
				}
				return strings.ToLower(out[i].Value) < strings.ToLower(out[j].Value)
			})
			return out
		}
		c.JSON(http.StatusOK, gin.H{
			"platforms":  toSorted(platCounts),
			"regions":    toSorted(regCounts),
			"categories": toSorted(catCounts),
		})
	}
}

func normalizeSearch(s string) string {
	var b strings.Builder
	lastSpace := true
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func expandAliases(norm string) string {
	replacements := [][2]string{
		{"gta", "grand theft auto"},
		{"rdr", "red dead redemption"},
		{"tlou", "the last of us"},
		{"botw", "breath of the wild"},
	}
	words := strings.Fields(norm)
	out := make([]string, 0, len(words))
	for _, w := range words {
		replaced := w
		for _, pair := range replacements {
			if w == pair[0] {
				replaced = pair[1]
				break
			}
		}
		out = append(out, replaced)
	}
	return strings.Join(out, " ")
}

func normalizeNumeral(token string) string {
	switch token {
	case "2":
		return "ii"
	case "3":
		return "iii"
	case "4":
		return "iv"
	case "5":
		return "v"
	case "6":
		return "vi"
	default:
		return token
	}
}

func searchScore(rawQuery string, p product) int {
	qNorm := normalizeSearch(rawQuery)
	nameNorm := normalizeSearch(p.Name)
	if qNorm == "" || nameNorm == "" {
		return 0
	}
	// Consume platform phrases before checking title numbers. A bare 4 is still a sequel.
	words := strings.Fields(qNorm)
	title := make([]string, 0, len(words))
	for i := 0; i < len(words); i++ {
		word := words[i]
		if (word == "playstation" || word == "ps") && i+1 < len(words) && words[i+1] == "4" {
			word = "ps4"
			i++
		}
		if word == "ps4" || word == "playstation4" {
			if p.Platform != "PlayStation 4" {
				return 0
			}
			continue
		}
		title = append(title, word)
	}
	if len(title) == 0 {
		return 70
	}
	qNorm = strings.Join(title, " ")
	nameNoThe := strings.TrimPrefix(nameNorm, "the ")
	qNoThe := strings.TrimPrefix(qNorm, "the ")
	qExpanded := expandAliases(qNorm)
	qExpandedNoThe := strings.TrimPrefix(qExpanded, "the ")
	// Reject unrelated sequels before literal and fuzzy matching.
	for _, word := range strings.Fields(qExpanded) {
		if isSearchNumber(word) {
			found := false
			for _, candidate := range strings.Fields(nameNorm) {
				if numberMatches(word, candidate) {
					found = true
					break
				}
			}
			if !found {
				return 0
			}
		}
	}

	// 1. Exact match (including after stripping leading "the" or expanding alias)
	if nameNorm == qNorm || nameNoThe == qNoThe || nameNorm == qExpanded || nameNoThe == qExpandedNoThe {
		return 100
	}
	// 2. Strong prefix match
	if strings.HasPrefix(nameNorm, qNorm) || strings.HasPrefix(nameNoThe, qNoThe) || strings.HasPrefix(nameNorm, qExpanded) || strings.HasPrefix(nameNoThe, qExpandedNoThe) {
		return 90
	}
	// 3. Literal substring match in product name
	if strings.Contains(nameNorm, qNorm) || strings.Contains(nameNorm, qExpanded) {
		return 80
	}
	// 4. Token match with Roman/Arabic numeral equivalence and optional platform token
	qTokens := strings.Fields(qExpanded)
	nameTokens := strings.Fields(nameNorm)
	platTokens := strings.Fields(normalizeSearch(p.Platform))
	nameSet := make(map[string]bool, len(nameTokens))
	platSet := make(map[string]bool, len(platTokens))
	for _, t := range nameTokens {
		nameSet[normalizeNumeral(t)] = true
	}
	for _, t := range platTokens {
		platSet[normalizeNumeral(t)] = true
	}
	allInName := true
	allInNameOrPlat := true
	matchedPlat := false
	for _, qt := range qTokens {
		nq := normalizeNumeral(qt)
		if nameSet[nq] {
			continue
		}
		allInName = false
		if platSet[nq] {
			matchedPlat = true
			continue
		}
		allInNameOrPlat = false
	}
	if allInName && len(qTokens) > 0 {
		return 75
	}
	if allInNameOrPlat && matchedPlat && len(qTokens) > 0 {
		return 70
	}
	if wordSearchMatch(qExpanded, nameNorm) {
		return 40
	}
	return 0
}

func numberMatches(query, title string) bool {
	if !isSearchNumber(title) {
		return false
	}
	if normalizeNumeral(query) == normalizeNumeral(title) {
		return true
	}
	// Multi-digit fragments can identify a year-like number, never a short sequel.
	return len(query) >= 2 && len(title) >= 4 && title[0] >= '0' && title[0] <= '9' && strings.Contains(title, query)
}

func isSearchNumber(s string) bool {
	if s == "ii" || s == "iii" || s == "iv" || s == "v" || s == "vi" {
		return true
	}
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Match every query word against title words; adjoining title words can also
// be joined, so "spiderman" matches "spider-man". Digits are never fuzzy.
func wordSearchMatch(query, name string) bool {
	words := strings.Fields(name)
	queryWords := strings.Fields(query)
	for _, q := range queryWords {
		matched := false
		for i, w := range words {
			if isSearchNumber(q) || isSearchNumber(w) {
				if isSearchNumber(q) && numberMatches(q, w) {
					matched = true
				}
				if matched {
					break
				}
				continue
			}
			candidates := []string{w}
			if i+1 < len(words) && !isSearchNumber(words[i+1]) {
				candidates = append(candidates, w+words[i+1])
			}
			for _, candidate := range candidates {
				if strings.Contains(candidate, q) {
					matched = true
					break
				}
				limit := 0
				// A three-letter typo is allowed only with other query words,
				// and only when its first letter agrees with the title word.
				if len(q) == 3 && len(queryWords) > 1 && len(candidate) == 4 && q[0] == candidate[0] {
					limit = 1
				}
				if len(q) >= 4 {
					limit = 1
				}
				if len(q) >= 7 {
					limit = 2
				}
				if limit > 0 && len(candidate) >= len(q)-limit && len(candidate) <= len(q)+limit && editDistance([]rune(q), []rune(candidate)) <= limit {
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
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
		rows, err := database.Query(`SELECT b.id,b.type,b.title,b.position,b.image_url,b.link_url,COALESCE(c.description,'') FROM homepage_blocks b LEFT JOIN homepage_banner_content c ON c.block_id=b.id ORDER BY b.position,b.id`)
		if err != nil {
			serverError(c)
			return
		}
		blocks := make([]homeBlock, 0)
		for rows.Next() {
			var b homeBlock
			if err := rows.Scan(&b.ID, &b.Type, &b.Title, &b.Position, &b.ImageURL, &b.LinkURL, &b.Description); err != nil {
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
		// When the catalogue has been expanded beyond the original 6-product fixture,
		// enrich the database-driven homepage blocks with up to 10 distinct in-stock
		// products per section without inventing sales figures or duplicating items.
		var allRows *sql.Rows
		allRows, err = database.Query(productQuery)
		if err != nil {
			serverError(c)
			return
		}
		allProducts := make([]product, 0)
		for allRows.Next() {
			p, err := scanProduct(allRows)
			if err != nil {
				allRows.Close()
				serverError(c)
				return
			}
			if p.PriceCents != nil {
				allProducts = append(allProducts, p)
			}
		}
		err = allRows.Err()
		allRows.Close()
		if err != nil {
			serverError(c)
			return
		}
		if len(allProducts) >= 20 {
			const targetPerSection = 10
			used := make(map[int64]bool)

			// Block 2 (Popular games): keep DB-pinned products first, then fill up to 10.
			for i := range blocks {
				if blocks[i].ID == 2 && blocks[i].Type == "products" {
					for _, p := range blocks[i].Products {
						used[p.ID] = true
					}
					for _, p := range allProducts {
						if len(blocks[i].Products) >= targetPerSection {
							break
						}
						if !used[p.ID] {
							blocks[i].Products = append(blocks[i].Products, p)
							used[p.ID] = true
						}
					}
				}
			}

			// Block 3 (Great deals): order up to 10 distinct products by actual calculated discount DESC.
			byDiscount := append([]product(nil), allProducts...)
			sort.Slice(byDiscount, func(i, j int) bool {
				a, b := byDiscount[i], byDiscount[j]
				if a.DiscountPercent != b.DiscountPercent {
					return a.DiscountPercent > b.DiscountPercent
				}
				if *a.PriceCents != *b.PriceCents {
					return *a.PriceCents < *b.PriceCents
				}
				return strings.ToLower(a.Name) < strings.ToLower(b.Name)
			})
			dealsLink := "/store?sort=price_asc"
			for i := range blocks {
				if blocks[i].ID == 3 && blocks[i].Type == "products" {
					deals := make([]product, 0, targetPerSection)
					for _, p := range byDiscount {
						if len(deals) >= targetPerSection {
							break
						}
						if !used[p.ID] {
							deals = append(deals, p)
							used[p.ID] = true
						}
					}
					blocks[i].Products = deals
					blocks[i].LinkURL = &dealsLink
				}
			}

			// Add a Featured games section with up to 10 distinct remaining products.
			featured := make([]product, 0, targetPerSection)
			for _, p := range allProducts {
				if len(featured) >= targetPerSection {
					break
				}
				if !used[p.ID] {
					featured = append(featured, p)
					used[p.ID] = true
				}
			}
			if len(featured) > 0 {
				storeLink := "/store"
				blocks = append(blocks, homeBlock{
					ID:       4,
					Type:     "products",
					Title:    "Featured games",
					Position: 4,
					LinkURL:  &storeLink,
					Products: featured,
				})
			}
		}
		type platformTile struct {
			Platform    string `json:"platform"`
			Label       string `json:"label"`
			Description string `json:"description"`
		}
		tiles := make([]platformTile, 0)
		tileRows, err := database.Query(`SELECT platform,label,description FROM homepage_platform_tiles ORDER BY position,platform`)
		if err != nil {
			serverError(c)
			return
		}
		for tileRows.Next() {
			var tile platformTile
			if err = tileRows.Scan(&tile.Platform, &tile.Label, &tile.Description); err != nil {
				tileRows.Close()
				serverError(c)
				return
			}
			tiles = append(tiles, tile)
		}
		err = tileRows.Err()
		tileRows.Close()
		if err != nil {
			serverError(c)
			return
		}
		var tagline, primary, secondary, link string
		err = database.QueryRow("SELECT tagline,primary_label,secondary_label,secondary_url FROM homepage_promotion WHERE id=1").Scan(&tagline, &primary, &secondary, &link)
		if err != nil && err != sql.ErrNoRows {
			serverError(c)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": blocks, "platforms": tiles, "promotion": gin.H{"tagline": tagline, "primary_label": primary, "secondary_label": secondary, "secondary_url": link}})
	}
}

func trendingSearches(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := database.Query("SELECT term FROM trending_searches ORDER BY position LIMIT 6")
		if err != nil {
			serverError(c)
			return
		}
		defer rows.Close()
		terms := make([]string, 0, 6)
		for rows.Next() {
			var term string
			if err := rows.Scan(&term); err != nil {
				serverError(c)
				return
			}
			terms = append(terms, term)
		}
		if rows.Err() != nil {
			serverError(c)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": terms})
	}
}
