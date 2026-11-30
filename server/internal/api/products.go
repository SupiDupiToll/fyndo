package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/SupiDupiToll/fyndo/server/internal/store"
	"github.com/SupiDupiToll/fyndo/server/internal/variants"
)

func (s *Server) handleListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := s.store.ListProducts(r.Context(), strings.TrimSpace(r.URL.Query().Get("q")))
	if err != nil {
		slog.Error("produkte laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Produkte konnten nicht geladen werden.")
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func (s *Server) handleGetProduct(w http.ResponseWriter, r *http.Request) {
	product, err := s.store.GetProduct(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Produkt nicht gefunden")
			return
		}
		slog.Error("produkt laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Produkt konnte nicht geladen werden.")
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func (s *Server) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	user := s.requireSeller(w, r)
	if user == nil {
		return
	}

	var body map[string]any
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Eingabedaten.")
		return
	}

	title := stringValue(body["title"])
	description := stringValue(body["description"])
	priceRaw, ok := body["price"]
	if !ok || title == "" || description == "" {
		writeError(w, http.StatusBadRequest, "Titel, Beschreibung und Preis sind erforderlich")
		return
	}
	price, ok := intValue(floatOrInt(priceRaw))
	if !ok || price <= 0 {
		writeError(w, http.StatusBadRequest, "Titel, Beschreibung und Preis sind erforderlich")
		return
	}

	canCreateVouchers := user.Role == "SUPER_ADMIN" || (user.SellerName != nil && *user.SellerName == "RundiShop")
	finalKind := "PRODUCT"
	if stringValue(body["kind"]) == "VOUCHER" && canCreateVouchers {
		finalKind = "VOUCHER"
	}

	input := store.ProductInput{
		SellerID:    user.ID,
		Title:       title,
		Description: description,
		ImageURL:    nullableString(body["imageUrl"]),
		Price:       price,
		Kind:        finalKind,
		PosOnly:     boolValue(body["posOnly"]),
		PosVisible:  true,
		IsContainer: boolValue(body["isContainer"]),
		IsTopping:   boolValue(body["isTopping"]),
	}
	if finalKind == "PRODUCT" {
		if parsed := parseVariantsBody(body["variants"]); len(parsed) > 0 {
			input.VariantJSON = toJSON(parsed)
		}
	}
	if finalKind == "VOUCHER" {
		mode := stringValue(body["voucherMode"])
		input.VoucherMode = &mode
		input.VoucherMinCents = optionalInt(body["voucherMinCents"])
		input.VoucherMaxCents = optionalInt(body["voucherMaxCents"])
		step := 100
		if parsed := optionalInt(body["voucherStepCents"]); parsed != nil {
			step = *parsed
		}
		input.VoucherStepCents = &step
		if amounts := stringValue(body["voucherAmounts"]); amounts != "" {
			input.VoucherAmounts = model.JSON(amounts)
		}
		if discountType := stringValue(body["voucherDiscountType"]); discountType != "" {
			input.VoucherDiscountType = &discountType
		}
		value := 10.0
		if parsed, ok := floatValue(body["voucherDiscountValue"]); ok {
			value = parsed
		}
		input.VoucherDiscountValue = &value
		input.VoucherNoticeText = nullableString(body["voucherNoticeText"])
	}

	product, err := s.store.CreateProduct(r.Context(), input)
	if err != nil {
		slog.Error("produkt anlegen", "err", err)
		writeError(w, http.StatusInternalServerError, "Produkt konnte nicht erstellt werden.")
		return
	}
	writeJSON(w, http.StatusCreated, product)
}

func (s *Server) handleUpdateProduct(w http.ResponseWriter, r *http.Request) {
	user := s.requireSeller(w, r)
	if user == nil {
		return
	}
	id := r.PathValue("id")

	product, err := s.store.GetProduct(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Produkt nicht gefunden")
		return
	}
	if product.SellerID != user.ID && user.Role != "SUPER_ADMIN" {
		writeError(w, http.StatusForbidden, "Nicht autorisiert")
		return
	}

	var body map[string]any
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Eingabedaten.")
		return
	}

	canCreateVouchers := user.Role == "SUPER_ADMIN" || (user.SellerName != nil && *user.SellerName == "RundiShop")
	finalKind := "PRODUCT"
	if stringValue(body["kind"]) == "VOUCHER" && canCreateVouchers {
		finalKind = "VOUCHER"
	}

	patch := map[string]any{}
	if value, ok := body["title"]; ok {
		patch["title"] = stringValue(value)
	}
	if value, ok := body["description"]; ok {
		patch["description"] = stringValue(value)
	}
	if value, ok := body["imageUrl"]; ok {
		patch["imageUrl"] = nullableString(value)
	}
	if value, ok := body["price"]; ok {
		if cents, ok := intValue(floatOrInt(value)); ok {
			patch["price"] = cents
		}
	}
	if value, ok := body["isActive"]; ok {
		patch["isActive"] = boolValue(value)
	}
	if value, ok := body["posVisible"]; ok {
		patch["posVisible"] = boolValue(value)
	}
	if value, ok := body["posOnly"]; ok {
		patch["posOnly"] = boolValue(value)
	}
	if value, ok := body["isContainer"]; ok {
		patch["isContainer"] = boolValue(value)
	}
	if value, ok := body["isTopping"]; ok {
		patch["isTopping"] = boolValue(value)
	}
	if value, ok := body["variants"]; ok {
		parsed := parseVariantsBody(value)
		if finalKind == "PRODUCT" && len(parsed) > 0 {
			patch["variants"] = string(toJSON(parsed))
		} else {
			patch["variants"] = nil
		}
	}

	patch["kind"] = finalKind
	if finalKind == "VOUCHER" {
		patch["voucherMode"] = nullableString(body["voucherMode"])
		patch["voucherMinCents"] = optionalInt(body["voucherMinCents"])
		patch["voucherMaxCents"] = optionalInt(body["voucherMaxCents"])
		if step := optionalInt(body["voucherStepCents"]); step != nil {
			patch["voucherStepCents"] = *step
		} else {
			patch["voucherStepCents"] = 100
		}
		if amounts := stringValue(body["voucherAmounts"]); amounts != "" {
			patch["voucherAmounts"] = amounts
		} else {
			patch["voucherAmounts"] = nil
		}
		discountType := stringValue(body["voucherDiscountType"])
		if discountType == "" {
			discountType = "FIXED"
		}
		patch["voucherDiscountType"] = discountType
		value := 10.0
		if parsed, ok := floatValue(body["voucherDiscountValue"]); ok {
			value = parsed
		}
		patch["voucherDiscountValue"] = value
		patch["voucherNoticeText"] = nullableString(body["voucherNoticeText"])
	} else {
		patch["voucherMode"] = nil
		patch["voucherMinCents"] = nil
		patch["voucherMaxCents"] = nil
		patch["voucherStepCents"] = nil
		patch["voucherAmounts"] = nil
		patch["voucherDiscountType"] = nil
		patch["voucherDiscountValue"] = nil
		patch["voucherNoticeText"] = nil
	}

	updated, err := s.store.UpdateProduct(r.Context(), id, patch)
	if err != nil {
		slog.Error("produkt aktualisieren", "err", err)
		writeError(w, http.StatusInternalServerError, "Produkt konnte nicht gespeichert werden.")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteProduct(w http.ResponseWriter, r *http.Request) {
	user := s.requireSeller(w, r)
	if user == nil {
		return
	}
	id := r.PathValue("id")

	product, err := s.store.GetProduct(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Produkt nicht gefunden")
		return
	}
	if product.SellerID != user.ID && user.Role != "SUPER_ADMIN" {
		writeError(w, http.StatusForbidden, "Nicht autorisiert")
		return
	}
	if err := s.store.DeleteProduct(r.Context(), id); err != nil {
		slog.Error("produkt loeschen", "err", err)
		writeError(w, http.StatusInternalServerError, "Produkt konnte nicht gelöscht werden.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"success": true})
}

// parseVariantsBody normalisiert die Varianten aus einem Formular-Body.
func parseVariantsBody(raw any) []variants.Variant {
	entries, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]variants.Variant, 0, len(entries))
	for _, entry := range entries {
		item, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		id := stringValue(item["id"])
		if id == "" {
			id = "v" + randomToken(6)
		}
		name := stringValue(item["name"])
		price, ok := floatValue(item["price"])
		if name == "" || !ok || price < 0 {
			continue
		}
		out = append(out, variants.Variant{ID: id, Name: name, PriceCents: int(price*100 + 0.5)})
	}
	return out
}

func optionalInt(value any) *int {
	parsed, ok := nullableInt(value)
	if !ok {
		return nil
	}
	return parsed
}

func floatValue(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case int:
		return float64(typed), true
	case string:
		trimmed := strings.TrimSpace(strings.ReplaceAll(typed, ",", "."))
		if trimmed == "" {
			return 0, false
		}
		parsed, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

// floatOrInt normalisiert Preise, die als Zahl oder String kommen koennen.
func floatOrInt(value any) any {
	parsed, ok := floatValue(value)
	if !ok {
		return nil
	}
	return int(parsed*100 + 0.5)
}
