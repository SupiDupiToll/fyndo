package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	rabattCDNBase = "https://dep.tcb-cdn.com/toolbarfeed/production"
	rabattTTL     = 5 * time.Minute
)

type slimMerchant struct {
	MerchantID     int    `json:"MerchantId"`
	Name           string `json:"Name"`
	MerchantDomain string `json:"MerchantDomain"`
	CashbackRate   string `json:"CashbackRate"`
	SquareLogoURL  string `json:"SquareLogoUrl"`
	LargeLogoURL   string `json:"LargeLogoUrl"`
}

type merchantDetail struct {
	MerchantID            int               `json:"MerchantId"`
	Name                  string            `json:"Name"`
	CashbackRate          string            `json:"CashbackRate"`
	MerchantDomain        string            `json:"MerchantDomain"`
	SquareLogoURL         string            `json:"SquareLogoUrl"`
	LargeLogoURL          string            `json:"LargeLogoUrl"`
	Offers                []json.RawMessage `json:"Offers"`
	Deals                 []json.RawMessage `json:"Deals"`
	DiscountCodes         []json.RawMessage `json:"DiscountCodes"`
	Terms                 []string          `json:"Terms"`
	Exclusions            []string          `json:"Exclusions"`
	AdditionalInformation *string           `json:"AdditionalInformation"`
}

// rabattCache haelt die (selten wechselnden) Cashback-Daten im Prozess, damit
// nicht jeder Request den CDN-Endpunkt parsen muss.
type rabattCache struct {
	client *http.Client

	mu          sync.Mutex
	merchants   []slimMerchant
	merchantsAt time.Time
	details     map[int]cachedDetail
}

type cachedDetail struct {
	data      merchantDetail
	fetchedAt time.Time
}

func newRabattCache() *rabattCache {
	return &rabattCache{
		client:  &http.Client{Timeout: 8 * time.Second},
		details: make(map[int]cachedDetail),
	}
}

func (c *rabattCache) all() ([]slimMerchant, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.merchants != nil && time.Since(c.merchantsAt) < rabattTTL {
		return c.merchants, nil
	}

	response, err := c.client.Get(rabattCDNBase + "/slimmerchants.json")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cdn status %d", response.StatusCode)
	}

	var merchants []slimMerchant
	if err := json.NewDecoder(response.Body).Decode(&merchants); err != nil {
		return nil, err
	}
	c.merchants = merchants
	c.merchantsAt = time.Now()
	return merchants, nil
}

func (c *rabattCache) detail(id int) (merchantDetail, error) {
	c.mu.Lock()
	if cached, ok := c.details[id]; ok && time.Since(cached.fetchedAt) < rabattTTL {
		c.mu.Unlock()
		return cached.data, nil
	}
	c.mu.Unlock()

	response, err := c.client.Get(fmt.Sprintf("%s/%d.json", rabattCDNBase, id))
	if err != nil {
		return merchantDetail{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return merchantDetail{}, fmt.Errorf("cdn status %d", response.StatusCode)
	}

	var detail merchantDetail
	if err := json.NewDecoder(response.Body).Decode(&detail); err != nil {
		return merchantDetail{}, err
	}

	c.mu.Lock()
	if len(c.details) >= 256 {
		var oldestKey int
		var oldest time.Time
		for key, entry := range c.details {
			if oldest.IsZero() || entry.fetchedAt.Before(oldest) {
				oldestKey, oldest = key, entry.fetchedAt
			}
		}
		delete(c.details, oldestKey)
	}
	c.details[id] = cachedDetail{data: detail, fetchedAt: time.Now()}
	c.mu.Unlock()
	return detail, nil
}

func parseRateNumber(rate string) float64 {
	cleaned := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(rate, "Bis zu"), "bis zu"))
	if fields := strings.Fields(cleaned); len(fields) > 0 {
		cleaned = fields[0]
	}
	cleaned = strings.TrimSuffix(cleaned, "%")
	cleaned = strings.ReplaceAll(cleaned, ",", ".")
	value, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0
	}
	return value
}

func (s *Server) handleMerchants(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit < 1 {
		limit = 24
	}
	if limit > 100 {
		limit = 100
	}
	search := strings.ToLower(strings.TrimSpace(query.Get("search")))
	sortMode := query.Get("sort")
	if sortMode == "" {
		sortMode = "rate-desc"
	}

	all, err := s.rabatt.all()
	if err != nil {
		slog.Error("rabatt-merchants laden", "err", err)
		writeError(w, http.StatusBadGateway, "Merchant-Daten konnten nicht geladen werden.")
		return
	}

	filtered := make([]slimMerchant, 0, len(all))
	for _, merchant := range all {
		if search != "" &&
			!strings.Contains(strings.ToLower(merchant.Name), search) &&
			!strings.Contains(strings.ToLower(merchant.MerchantDomain), search) {
			continue
		}
		filtered = append(filtered, merchant)
	}

	switch sortMode {
	case "rate-asc":
		sort.SliceStable(filtered, func(i, j int) bool {
			return parseRateNumber(filtered[i].CashbackRate) < parseRateNumber(filtered[j].CashbackRate)
		})
	case "name-asc":
		sort.SliceStable(filtered, func(i, j int) bool {
			return strings.ToLower(filtered[i].Name) < strings.ToLower(filtered[j].Name)
		})
	case "name-desc":
		sort.SliceStable(filtered, func(i, j int) bool {
			return strings.ToLower(filtered[i].Name) > strings.ToLower(filtered[j].Name)
		})
	default:
		sort.SliceStable(filtered, func(i, j int) bool {
			return parseRateNumber(filtered[i].CashbackRate) > parseRateNumber(filtered[j].CashbackRate)
		})
	}

	total := len(filtered)
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	start := (page - 1) * limit
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}

	items := make([]map[string]any, 0, end-start)
	for _, merchant := range filtered[start:end] {
		items = append(items, map[string]any{
			"merchantId":     merchant.MerchantID,
			"name":           merchant.Name,
			"merchantDomain": merchant.MerchantDomain,
			"cashbackRate":   merchant.CashbackRate,
			"squareLogoUrl":  merchant.SquareLogoURL,
			"largeLogoUrl":   merchant.LargeLogoURL,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":      items,
		"total":      total,
		"page":       page,
		"totalPages": totalPages,
	})
}

func (s *Server) handleMerchantDetail(w http.ResponseWriter, r *http.Request) {
	if !s.rabattDetailLimiter.allow(clientIP(r), 60, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "Zu viele Anfragen. Bitte kurz warten.")
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Merchant-ID.")
		return
	}

	detail, err := s.rabatt.detail(id)
	if err != nil {
		slog.Error("rabatt-detail laden", "err", err, "id", id)
		writeError(w, http.StatusBadGateway, "Merchant-Detail konnten nicht geladen werden.")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"merchantId":            detail.MerchantID,
		"name":                  detail.Name,
		"cashbackRate":          detail.CashbackRate,
		"merchantDomain":        detail.MerchantDomain,
		"squareLogoUrl":         detail.SquareLogoURL,
		"largeLogoUrl":          detail.LargeLogoURL,
		"offers":                detail.Offers,
		"deals":                 detail.Deals,
		"discountCodes":         detail.DiscountCodes,
		"terms":                 detail.Terms,
		"exclusions":            detail.Exclusions,
		"additionalInformation": detail.AdditionalInformation,
	})
}
