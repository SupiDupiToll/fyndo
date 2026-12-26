package api

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/SupiDupiToll/fyndo/server/internal/possettings"
)

// handleVendorProducts liefert die Produkte eines Verkaeufers (Vendor-Page).
func (s *Server) handleVendorProducts(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	if name == "" {
		writeError(w, http.StatusBadRequest, "Verkäufer fehlt.")
		return
	}
	products, err := s.store.ListVendorProducts(r.Context(), name)
	if err != nil {
		slog.Error("vendor produkte laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Produkte konnten nicht geladen werden.")
		return
	}
	if len(products) == 0 {
		writeError(w, http.StatusNotFound, "Verkäufer nicht gefunden.")
		return
	}

	sellerName := name
	if len(products) > 0 {
		if products[0].Seller.SellerName != nil && *products[0].Seller.SellerName != "" {
			sellerName = *products[0].Seller.SellerName
		} else if products[0].Seller.DisplayName != "" {
			sellerName = products[0].Seller.DisplayName
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"sellerName": sellerName, "products": products})
}

// handleAdminOverview liefert die Dashboard-Kennzahlen.
func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	user := s.requireSeller(w, r)
	if user == nil {
		return
	}
	sellerID := ""
	if user.Role != "SUPER_ADMIN" {
		sellerID = user.ID
	}
	overview, err := s.store.Overview(r.Context(), sellerID, user.Role == "SUPER_ADMIN")
	if err != nil {
		slog.Error("overview laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Kennzahlen konnten nicht geladen werden.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"overview":   overview,
		"sellerName": user.SellerName,
		"balance":    user.SellerBalanceCents,
		"user": map[string]any{
			"id":          user.ID,
			"displayName": user.DisplayName,
			"role":        user.Role,
			"sellerName":  user.SellerName,
		},
	})
}

type adminProductJSON struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Price       int     `json:"price"`
	ImageURL    *string `json:"imageUrl"`
	IsActive    bool    `json:"isActive"`
	PosVisible  bool    `json:"posVisible"`
	PosOnly     bool    `json:"posOnly"`
	IsContainer bool    `json:"isContainer"`
	IsTopping   bool    `json:"isTopping"`
	OrdersCount int     `json:"ordersCount"`
	SellerLabel string  `json:"sellerLabel"`
}

// handleAdminProducts liefert alle Produkte des Verkaeufers (auch inaktive).
func (s *Server) handleAdminProducts(w http.ResponseWriter, r *http.Request) {
	user := s.requireSeller(w, r)
	if user == nil {
		return
	}
	sellerID := ""
	if user.Role != "SUPER_ADMIN" {
		sellerID = user.ID
	}
	products, err := s.store.ListSellerProducts(r.Context(), sellerID)
	if err != nil {
		slog.Error("admin produkte laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Produkte konnten nicht geladen werden.")
		return
	}
	out := make([]adminProductJSON, 0, len(products))
	for _, record := range products {
		product := record.ToProduct()
		label := product.Seller.DisplayName
		if product.Seller.SellerName != nil && *product.Seller.SellerName != "" {
			label = *product.Seller.SellerName
		}
		out = append(out, adminProductJSON{
			ID:          product.ID,
			Title:       product.Title,
			Price:       product.Price,
			ImageURL:    product.ImageURL,
			IsActive:    product.IsActive,
			PosVisible:  product.PosVisible,
			PosOnly:     product.PosOnly,
			IsContainer: product.IsContainer,
			IsTopping:   product.IsTopping,
			OrdersCount: record.OrdersCount,
			SellerLabel: label,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// handlePosBootstrap liefert Verkaeufer, Kiosk-Produkte und Einstellungen.
func (s *Server) handlePosBootstrap(w http.ResponseWriter, r *http.Request) {
	vendorName := strings.TrimSpace(r.URL.Query().Get("vendor"))
	if vendorName == "" {
		writeError(w, http.StatusBadRequest, "Verkäufer fehlt.")
		return
	}
	vendor, err := s.store.FindUserByVendor(r.Context(), vendorName)
	if err != nil {
		writeError(w, http.StatusNotFound, "Verkäufer nicht gefunden.")
		return
	}
	products, err := s.store.ListPosProducts(r.Context(), vendor.ID)
	if err != nil {
		slog.Error("pos produkte laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Produkte konnten nicht geladen werden.")
		return
	}
	settings := possettings.Parse(rawJSON(vendor.PosSettings))
	// Der Admin-Code-Hash ist ein Geheimnis-Verifier und darf nie an den
	// oeffentlichen Kiosk ausgeliefert werden.
	settings.AdminCodeHash = ""
	writeJSON(w, http.StatusOK, map[string]any{
		"vendor": map[string]any{
			"id":          vendor.ID,
			"displayName": vendor.DisplayName,
			"sellerName":  vendor.SellerName,
		},
		"products": products,
		"settings": settings,
	})
}
