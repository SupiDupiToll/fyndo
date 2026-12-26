package api

import (
	"errors"
	"html"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/SupiDupiToll/fyndo/server/internal/format"
	"github.com/SupiDupiToll/fyndo/server/internal/giftcard"
	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/SupiDupiToll/fyndo/server/internal/rbank"
	"github.com/SupiDupiToll/fyndo/server/internal/store"
)

func (s *Server) handleGiftCardCreate(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	if s.isDemoUser(user) {
		writeError(w, http.StatusForbidden, "Demo-Nutzer duerfen nichts bestellen.")
		return
	}

	var body struct {
		AmountCents any    `json:"amountCents"`
		Message     string `json:"message"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Eingabedaten.")
		return
	}
	amountCents, ok := intValue(body.AmountCents)
	if !ok || amountCents < 100 || amountCents > 10000 {
		writeError(w, http.StatusBadRequest, "Ungültiger Betrag.")
		return
	}
	var message *string
	if trimmed := strings.TrimSpace(body.Message); trimmed != "" {
		message = &trimmed
	}

	card, err := s.store.CreateGiftCard(r.Context(), user.ID, user.Email, amountCents, message)
	if err != nil {
		slog.Error("gutschein anlegen", "err", err)
		writeError(w, http.StatusInternalServerError, "Gutschein konnte nicht erstellt werden.")
		return
	}

	session, err := s.rbank.CreatePayment(r.Context(), rbank.CreatePaymentArgs{
		Amount:      amountCents,
		Description: format.Euro(amountCents) + " Geschenkgutschein - " + user.DisplayName,
		RedirectURL: s.cfg.AppURL + "/gift-cards/complete?id=" + card.ID,
		CancelURL:   s.cfg.AppURL + "/gift-cards?cancelled=1",
		Metadata: map[string]string{
			"giftCardId": card.ID,
			"userId":     user.ID,
		},
	})
	if err != nil {
		slog.Error("rbank session", "err", err)
		writeError(w, http.StatusInternalServerError, "Gutschein konnte nicht erstellt werden.")
		return
	}
	if err := s.store.SetGiftCardToken(r.Context(), card.ID, session.Token); err != nil {
		slog.Error("gutschein token", "err", err)
	}
	writeJSON(w, http.StatusOK, map[string]string{"paymentUrl": session.PaymentURL})
}

func (s *Server) handleGiftCardValidate(w http.ResponseWriter, r *http.Request) {
	if !s.giftCardLimiter.allow(clientIP(r), 20, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "Zu viele Versuche. Bitte kurz warten.")
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Bitte einen Code eingeben.")
		return
	}
	raw := strings.TrimSpace(body.Code)
	if raw == "" {
		writeError(w, http.StatusBadRequest, "Bitte einen Code eingeben.")
		return
	}

	card, err := s.store.GetGiftCardByCode(r.Context(), giftcard.Format(raw))
	if err != nil {
		writeError(w, http.StatusNotFound, "Ungültiger Gutscheincode.")
		return
	}
	if card.Status != "ACTIVE" {
		writeError(w, http.StatusBadRequest, "Dieser Gutschein ist nicht aktiv.")
		return
	}
	if card.RemainingBalance <= 0 {
		writeError(w, http.StatusBadRequest, "Dieser Gutschein ist aufgebraucht.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"valid":            true,
		"remainingBalance": card.RemainingBalance,
		"originalAmount":   card.AmountCents,
	})
}

// handleGiftCardComplete aktiviert den Gutschein nach bestaetigter Zahlung.
func (s *Server) handleGiftCardComplete(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	query := r.URL.Query()
	id := query.Get("id")
	token := query.Get("token")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Kein Gutschein gefunden")
		return
	}

	card, err := s.store.GetGiftCard(r.Context(), id)
	if err != nil || card.BuyerID != user.ID {
		writeError(w, http.StatusNotFound, "Gutschein nicht gefunden")
		return
	}

	message := "Zahlung noch nicht bestätigt."
	success := false
	code := ""
	if card.Code != nil {
		code = *card.Code
	}

	if card.Status == "ACTIVE" && code != "" {
		message = "Gutschein ist bereits aktiviert."
		success = true
	} else if token != "" && card.PaymentToken != nil && *card.PaymentToken == token {
		verification, err := s.rbank.VerifyPayment(r.Context(), token)
		if err != nil {
			slog.Error("rbank verify", "err", err)
			writeError(w, http.StatusBadGateway, "Zahlung konnte nicht geprüft werden.")
			return
		}
		if verification.Status == "COMPLETED" && verification.Amount == card.AmountCents {
			generated := giftcard.Generate()
			updated, err := s.store.ActivateGiftCard(r.Context(), id, generated)
			if err != nil {
				slog.Error("gutschein aktivieren", "err", err)
			}
			if updated > 0 {
				s.notifyGiftCardPurchased(r, user, card, generated)
			}
			code = generated
			message = "Zahlung bestätigt. Dein Gutschein-Code:"
			success = true
		} else {
			message = "Status: " + verification.Status
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success":     success,
		"message":     message,
		"code":        code,
		"amountCents": card.AmountCents,
	})
}

func (s *Server) notifyGiftCardPurchased(r *http.Request, user *store.User, card model.GiftCard, code string) {
	ctx := r.Context()
	_ = s.notify.GiftCard(ctx, user.DisplayName, user.Email, card.AmountCents, code, card.Message)

	html := `<div style="font-family:sans-serif;max-width:480px;margin:0 auto;padding:24px">` +
		`<h2 style="margin:0 0 8px">Dein Geschenkgutschein</h2>` +
		`<p style="color:#475569;line-height:1.6">Hallo ` + html.EscapeString(user.DisplayName) + `,<br/><br/>` +
		`hier ist dein Gutschein-Code:<br/><br/>` +
		`<strong style="font-size:24px;letter-spacing:4px;color:#0066FF">` + code + `</strong><br/><br/>` +
		`Du kannst den Code beim Checkout eingeben, um ihn einzulösen.</p></div>`
	if err := s.hex.SendEmail(ctx, []string{user.StackUserID}, "Dein Geschenkgutschein", html); err != nil {
		slog.Warn("gutschein-email fehlgeschlagen", "err", err)
	}
}

// unused import guard
var _ = errors.Is
