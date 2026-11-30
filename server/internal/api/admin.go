package api

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/SupiDupiToll/fyndo/server/internal/format"
	"github.com/SupiDupiToll/fyndo/server/internal/rbank"
	"github.com/SupiDupiToll/fyndo/server/internal/store"
)

type sellerJSON struct {
	store.User
	Count struct {
		Products int `json:"products"`
	} `json:"_count"`
}

func (s *Server) handleListSellers(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	sellers, err := s.store.ListSellers(r.Context())
	if err != nil {
		slog.Error("verkaeufer laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Verkäufer konnten nicht geladen werden.")
		return
	}
	out := make([]sellerJSON, 0, len(sellers))
	for _, seller := range sellers {
		entry := sellerJSON{User: seller.User}
		entry.Count.Products = seller.ProductCount
		out = append(out, entry)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateSeller(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	var body struct {
		Email      string `json:"email"`
		SellerName string `json:"sellerName"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Anfrage.")
		return
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))
	sellerName := strings.TrimSpace(body.SellerName)
	if email == "" || sellerName == "" {
		writeError(w, http.StatusBadRequest, "E-Mail und Verkäufername sind erforderlich")
		return
	}

	existing, err := s.store.FindUserByEmail(r.Context(), email)
	if err == nil {
		if existing.Role == "SELLER" {
			writeError(w, http.StatusConflict, "User ist bereits ein Verkäufer")
			return
		}
		updated, err := s.store.PromoteSeller(r.Context(), existing.ID, sellerName)
		if err != nil {
			slog.Error("verkaeufer befoerdern", "err", err)
			writeError(w, http.StatusInternalServerError, "Verkäufer konnte nicht angelegt werden.")
			return
		}
		writeJSON(w, http.StatusOK, updated)
		return
	}

	users, err := s.hex.ListUsers(r.Context(), email, 1)
	if err != nil || len(users) == 0 {
		writeError(w, http.StatusNotFound, "User nicht in Hexclave gefunden. Der User muss sich zuerst registrieren.")
		return
	}
	stackUser := users[0]
	displayName := stackUser.DisplayName
	if displayName == "" {
		displayName = email
	}
	created, err := s.store.CreateSeller(r.Context(), stackUser.ID, email, displayName, sellerName)
	if err != nil {
		slog.Error("verkaeufer anlegen", "err", err)
		writeError(w, http.StatusNotFound, "User konnte nicht in Hexclave gefunden werden")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handlePayoutRequest(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	if user.Role != "SELLER" {
		writeError(w, http.StatusForbidden, "Nur Verkäufer können eine Auszahlung beantragen.")
		return
	}
	if s.isDemoUser(user) {
		writeError(w, http.StatusForbidden, "Demo-Nutzer können keine Auszahlung anfordern.")
		return
	}

	var body struct {
		Note string `json:"note"`
	}
	_ = readJSON(r, &body)
	note := strings.TrimSpace(body.Note)

	balance := user.SellerBalanceCents
	if balance <= 0 {
		writeError(w, http.StatusBadRequest, "Dein Guthaben beträgt 0 €.")
		return
	}
	fee := balance*5/100 + 55
	net := balance - fee
	if net <= 0 {
		writeError(w, http.StatusBadRequest, "Nach Abzug der Gebühr bleibt kein Auszahlungsbetrag übrig.")
		return
	}

	sellerName := user.DisplayName
	if user.SellerName != nil && strings.TrimSpace(*user.SellerName) != "" {
		sellerName = *user.SellerName
	}
	description := "Fyndo Auszahlung " + sellerName
	if note != "" {
		description += " – " + note
	}
	if len(description) > 120 {
		description = description[:120]
	}

	payout, err := s.store.CreatePendingPayout(r.Context(), user.ID, net, fee, note, "fyndo-payout-"+user.ID+"-"+randomToken(16))
	if err != nil {
		slog.Error("payout anlegen", "err", err)
		writeError(w, http.StatusInternalServerError, "Offene Auszahlung konnte nicht ermittelt werden.")
		return
	}

	result, err := s.rbank.CreatePayout(r.Context(), rbank.CreatePayoutArgs{
		Amount:         payout.AmountCents,
		Currency:       "EUR",
		Email:          user.Email,
		Description:    description,
		IdempotencyKey: payout.IdempotencyKey,
		Metadata: map[string]string{
			"sellerId":    user.ID,
			"sellerEmail": user.Email,
			"payoutId":    payout.ID,
		},
	})
	if err != nil {
		var payoutErr *rbank.PayoutError
		if errorsAs(err, &payoutErr) {
			switch payoutErr.Status {
			case 400, 401, 404, 422:
				_ = s.store.FailPayout(r.Context(), payout.ID, payoutErr.Message)
				status := payoutErr.Status
				if status != 400 && status != 404 && status != 422 {
					status = 500
				}
				writeError(w, status, payoutErr.Message)
				return
			}
		}
		slog.Error("payout ausfuehren", "err", err)
		writeError(w, http.StatusInternalServerError, "Auszahlung konnte nicht ausgeführt werden.")
		return
	}

	if err := s.store.CompletePayout(r.Context(), payout.ID, user.ID, result.ID); err != nil {
		slog.Error("payout verbuchen", "err", err)
		writeError(w, http.StatusInternalServerError, "Auszahlung konnte nicht verbucht werden.")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message":  "Auszahlung von " + format.Euro(payout.AmountCents) + " wurde auf dein RBank-Konto überwiesen.",
		"payoutId": result.ID,
	})
}

// errorsAs ist ein winziger Wrapper, damit der Import lokal bleibt.
func errorsAs(err error, target **rbank.PayoutError) bool {
	for err != nil {
		if typed, ok := err.(*rbank.PayoutError); ok {
			*target = typed
			return true
		}
		type unwrapper interface{ Unwrap() error }
		wrapped, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = wrapped.Unwrap()
	}
	return false
}
