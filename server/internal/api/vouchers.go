package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/SupiDupiToll/fyndo/server/internal/giftcard"
	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/SupiDupiToll/fyndo/server/internal/store"
)

const voucherCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func generateVoucherCode() string {
	raw := randomToken(8)
	// Hex -> Alphabet, damit der Code wie bisher aussieht.
	out := make([]byte, 8)
	for index := 0; index < 8; index++ {
		out[index] = voucherCodeAlphabet[int(raw[index])%len(voucherCodeAlphabet)]
	}
	return "VERSAND-" + string(out)
}

func (s *Server) handleActivateVoucher(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	id := r.PathValue("id")

	voucher, activationCount, err := s.store.GetVoucherWithCount(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Dieser Gutschein ist nicht verfügbar.")
		return
	}
	if !voucher.IsActive {
		writeError(w, http.StatusNotFound, "Dieser Gutschein ist nicht verfügbar.")
		return
	}
	if voucher.ValidUntil.Valid && voucher.ValidUntil.Time.Before(time.Now()) {
		writeError(w, http.StatusGone, "Dieser Gutschein ist abgelaufen.")
		return
	}
	if voucher.MaxUses != nil && activationCount >= *voucher.MaxUses {
		writeError(w, http.StatusConflict, "Dieser Gutschein ist leider schon vergriffen.")
		return
	}
	if voucher.PerUserLimit > 0 {
		count, err := s.store.CountUserActivations(r.Context(), voucher.ID, user.ID)
		if err != nil {
			slog.Error("aktivierungen zaehlen", "err", err)
		} else if count >= voucher.PerUserLimit {
			writeError(w, http.StatusConflict, "Du hast für diesen Gutschein bereits einen aktiven Code.")
			return
		}
	}

	code := generateVoucherCode()
	for attempt := 0; attempt < 5; attempt++ {
		exists, err := s.store.ActivationCodeExists(r.Context(), code)
		if err != nil {
			slog.Error("code pruefen", "err", err)
			break
		}
		if !exists {
			break
		}
		code = generateVoucherCode()
	}

	activation, err := s.store.CreateActivation(r.Context(), voucher.ID, user.ID, code)
	if err != nil {
		slog.Error("gutschein aktivieren", "err", err)
		writeError(w, http.StatusInternalServerError, "Gutschein konnte nicht aktiviert werden.")
		return
	}
	writeJSON(w, http.StatusCreated, activation)
}

func (s *Server) handleAdminListVouchers(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	vouchers, err := s.store.ListVouchersAdmin(r.Context())
	if err != nil {
		slog.Error("gutscheine laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Gutscheine konnten nicht geladen werden.")
		return
	}
	writeJSON(w, http.StatusOK, vouchers)
}

func (s *Server) handleAdminCreateVoucher(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	var body map[string]any
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Anfrage.")
		return
	}
	input, message := parseVoucherPayload(body)
	if message != "" {
		writeError(w, http.StatusBadRequest, message)
		return
	}
	voucher, err := s.store.CreateVoucher(r.Context(), input)
	if err != nil {
		slog.Error("gutschein anlegen", "err", err)
		writeError(w, http.StatusInternalServerError, "Gutschein konnte nicht erstellt werden.")
		return
	}
	writeJSON(w, http.StatusCreated, voucher)
}

func (s *Server) handleAdminUpdateVoucher(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	var body map[string]any
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Anfrage.")
		return
	}
	input, message := parseVoucherPayload(body)
	if message != "" {
		writeError(w, http.StatusBadRequest, message)
		return
	}
	voucher, err := s.store.UpdateVoucher(r.Context(), r.PathValue("id"), input)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Gutschein nicht gefunden.")
			return
		}
		slog.Error("gutschein aktualisieren", "err", err)
		writeError(w, http.StatusInternalServerError, "Gutschein konnte nicht gespeichert werden.")
		return
	}
	writeJSON(w, http.StatusOK, voucher)
}

func (s *Server) handleAdminDeleteVoucher(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	if err := s.store.DeleteVoucher(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, http.StatusNotFound, "Gutschein nicht gefunden.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// parseVoucherPayload bildet src/lib/shipping-voucher.ts nach.
func parseVoucherPayload(body map[string]any) (store.VoucherInput, string) {
	title := stringValue(body["title"])
	shopName := stringValue(body["shopName"])
	if title == "" {
		return store.VoucherInput{}, "Bitte einen Titel angeben."
	}
	if shopName == "" {
		return store.VoucherInput{}, "Bitte einen Shop angeben."
	}

	benefit := "FREE_SHIPPING"
	if stringValue(body["benefit"]) == "SHIPPING_DISCOUNT" {
		benefit = "SHIPPING_DISCOUNT"
	}

	var discountCents *int
	if benefit == "SHIPPING_DISCOUNT" {
		parsed := optionalInt(body["discountCents"])
		if parsed == nil || *parsed <= 0 {
			return store.VoucherInput{}, "Bitte einen Versandrabatt größer als 0 angeben."
		}
		discountCents = parsed
	}

	maxUses := optionalInt(body["maxUses"])
	if maxUses != nil && *maxUses <= 0 {
		return store.VoucherInput{}, "Die Gesamtzahl muss größer als 0 sein (oder leer bleiben)."
	}

	perUserLimit := 1
	if parsed := optionalInt(body["perUserLimit"]); parsed != nil {
		perUserLimit = *parsed
	}
	if perUserLimit < 0 {
		return store.VoucherInput{}, "Die Anzahl pro Person darf nicht negativ sein."
	}

	var validUntil *model.Timestamp
	rawDate := stringValue(body["validUntil"])
	if rawDate != "" {
		parsed, err := parseValidUntil(rawDate)
		if err != nil {
			return store.VoucherInput{}, "Das Gültigkeitsdatum ist ungültig."
		}
		validUntil = parsed
	}

	isActive := true
	if value, ok := body["isActive"]; ok {
		isActive = boolValue(value)
	}

	return store.VoucherInput{
		Title:         title,
		Description:   nullableString(body["description"]),
		MerchantID:    optionalInt(body["merchantId"]),
		ShopName:      shopName,
		ShopDomain:    nullableString(body["shopDomain"]),
		LogoURL:       nullableString(body["logoUrl"]),
		Benefit:       benefit,
		DiscountCents: discountCents,
		MaxUses:       maxUses,
		PerUserLimit:  perUserLimit,
		ValidUntil:    validUntil,
		IsActive:      isActive,
	}, ""
}

func parseValidUntil(raw string) (*model.Timestamp, error) {
	if len(raw) == 10 && strings.Count(raw, "-") == 2 {
		parsed, err := time.ParseInLocation("2006-01-02", raw, time.UTC)
		if err != nil {
			return nil, err
		}
		end := parsed.Add(24*time.Hour - time.Millisecond)
		return &model.Timestamp{Time: end}, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, err
	}
	return &model.Timestamp{Time: parsed.UTC()}, nil
}

// giftCardFormat re-exportiert die Formatierung fuer die Handler.
func giftCardFormat(code string) string { return giftcard.Format(code) }
