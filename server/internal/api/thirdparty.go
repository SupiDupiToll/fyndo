package api

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/SupiDupiToll/fyndo/server/internal/format"
	"github.com/SupiDupiToll/fyndo/server/internal/giftcard"
	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/SupiDupiToll/fyndo/server/internal/rbank"
	"github.com/SupiDupiToll/fyndo/server/internal/store"
)

func (s *Server) handleListThirdPartyOrders(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	orders, err := s.store.ListThirdPartyOrders(r.Context())
	if err != nil {
		slog.Error("drittshop-bestellungen laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Bestellungen konnten nicht geladen werden.")
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

func (s *Server) handleCreateThirdPartyOrder(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}

	var body struct {
		ProductURL   string `json:"productUrl"`
		CustomerNote string `json:"customerNote"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungueltige Eingabedaten.")
		return
	}
	if strings.TrimSpace(body.ProductURL) == "" {
		writeError(w, http.StatusBadRequest, "Produkt-URL ist erforderlich.")
		return
	}

	parsed, err := url.Parse(strings.TrimSpace(body.ProductURL))
	if err != nil {
		writeError(w, http.StatusBadRequest, "Ungueltige URL.")
		return
	}

	shopHost := parsed.Hostname()
	shopName := strings.TrimPrefix(shopHost, "www.")
	favicon := parsed.Scheme + "://" + parsed.Host + "/favicon.ico"
	var note *string
	if trimmed := strings.TrimSpace(body.CustomerNote); trimmed != "" {
		note = &trimmed
	}

	order, err := s.store.CreateThirdPartyOrder(r.Context(), user.ID, strings.TrimSpace(body.ProductURL),
		shopName, shopHost, &favicon, note)
	if err != nil {
		slog.Error("drittshop-bestellung anlegen", "err", err)
		writeError(w, http.StatusInternalServerError, "Bestellung konnte nicht erstellt werden.")
		return
	}

	_ = s.notify.ThirdPartyOrder(r.Context(), user.Email, order.ProductURL, order.ShopName, order.ShopHost, stringOr(order.CustomerNote, ""))

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Drittshop-Bestellung wurde erstellt.",
		"id":      order.ID,
	})
}

func (s *Server) handlePatchThirdPartyOrder(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	id := r.PathValue("id")

	order, err := s.store.GetThirdPartyOrderWithUser(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden.")
		return
	}

	var body map[string]any
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Anfrage.")
		return
	}

	patch := map[string]any{}
	if value, ok := body["amountCents"]; ok {
		if value == nil {
			patch["amountCents"] = nil
		} else if cents, ok := intValue(value); ok {
			patch["amountCents"] = cents
		}
	}
	if value, ok := body["adminNote"]; ok {
		patch["adminNote"] = nullableString(value)
	}
	if value, ok := body["status"]; ok {
		status := strings.ToUpper(stringValue(value))
		switch status {
		case "REQUESTED", "QUOTED", "ORDERED", "DONE", "CANCELLED":
			patch["status"] = status
			now := time.Now().UTC()
			switch status {
			case "QUOTED":
				patch["quotedAt"] = now
			case "ORDERED":
				patch["orderedAt"] = now
			case "DONE":
				patch["fulfilledAt"] = now
			}
		}
	}

	updated, err := s.store.UpdateThirdPartyOrder(r.Context(), id, patch)
	if err != nil {
		slog.Error("drittshop-bestellung aktualisieren", "err", err)
		writeError(w, http.StatusInternalServerError, "Bestellung konnte nicht gespeichert werden.")
		return
	}

	if status, ok := patch["status"].(string); ok {
		amount := order.AmountCents
		if value, ok := patch["amountCents"].(int); ok {
			amount = &value
		}
		s.sendThirdPartyStatusEmail(r, updated, status, amount)
	}

	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handlePayThirdPartyOrder(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	order, err := s.store.GetThirdPartyOrder(r.Context(), r.PathValue("id"))
	if err != nil || order.UserID != user.ID {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden.")
		return
	}
	if order.AmountCents == nil || *order.AmountCents <= 0 {
		writeError(w, http.StatusBadRequest, "Kein Preis gesetzt.")
		return
	}
	if order.Status != "QUOTED" {
		writeError(w, http.StatusBadRequest, "Bestellung kann nicht bezahlt werden.")
		return
	}

	var giftCardDeduction int
	var giftCardUsed *string
	var body struct {
		GiftCardCode string `json:"giftCardCode"`
	}
	if err := readJSON(r, &body); err == nil && strings.TrimSpace(body.GiftCardCode) != "" {
		formatted := giftcard.Format(body.GiftCardCode)
		card, err := s.store.GetGiftCardByCode(r.Context(), formatted)
		if err != nil || card.Status != "ACTIVE" || card.RemainingBalance <= 0 {
			writeError(w, http.StatusBadRequest, "Ungültiger oder aufgebrauchter Gutscheincode.")
			return
		}
		if card.BuyerID != user.ID {
			writeError(w, http.StatusBadRequest, "Dieser Gutscheincode gehört dir nicht.")
			return
		}
		giftCardDeduction = card.RemainingBalance
		if giftCardDeduction > *order.AmountCents {
			giftCardDeduction = *order.AmountCents
		}
		giftCardUsed = &formatted
	}

	paymentAmount := *order.AmountCents - giftCardDeduction

	if paymentAmount <= 0 {
		patch := map[string]any{
			"status":            "ORDERED",
			"orderedAt":         time.Now().UTC(),
			"giftCardCodeUsed":  giftCardUsed,
			"giftCardDeduction": giftCardDeduction,
		}
		if _, err := s.store.UpdateThirdPartyOrder(r.Context(), order.ID, patch); err != nil {
			slog.Error("drittshop bezahlt setzen", "err", err)
		}
		if giftCardUsed != nil && giftCardDeduction > 0 {
			_ = s.store.DecrementGiftCard(r.Context(), *giftCardUsed, giftCardDeduction)
		}
		writeJSON(w, http.StatusOK, map[string]any{"paid": true, "message": "Mit Gutschein bezahlt."})
		return
	}

	description := "Drittshop: " + order.ShopName + " - " + user.DisplayName
	if giftCardDeduction > 0 {
		description += " (Gutschein " + format.Euro(giftCardDeduction) + ")"
	}

	session, err := s.rbank.CreatePayment(r.Context(), rbank.CreatePaymentArgs{
		Amount:      paymentAmount,
		Description: description,
		RedirectURL: s.cfg.AppURL + "/bestellungen/complete?thirdPartyOrderId=" + order.ID,
		CancelURL:   s.cfg.AppURL + "/bestellungen?cancelled=1",
		Metadata: map[string]string{
			"thirdPartyOrderId": order.ID,
			"userId":            user.ID,
		},
	})
	if err != nil {
		slog.Error("rbank session", "err", err)
		writeError(w, http.StatusInternalServerError, "Zahlung konnte nicht gestartet werden.")
		return
	}

	patch := map[string]any{"paymentToken": session.Token}
	if giftCardUsed != nil {
		patch["giftCardCodeUsed"] = *giftCardUsed
		patch["giftCardDeduction"] = giftCardDeduction
	}
	if _, err := s.store.UpdateThirdPartyOrder(r.Context(), order.ID, patch); err != nil {
		slog.Error("drittshop token speichern", "err", err)
	}
	writeJSON(w, http.StatusOK, map[string]string{"paymentUrl": session.PaymentURL})
}

// handleThirdPartyComplete prueft die Zahlung und setzt QUOTED -> ORDERED.
func (s *Server) handleThirdPartyComplete(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	query := r.URL.Query()
	id := query.Get("thirdPartyOrderId")
	token := query.Get("token")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Keine Bestellung gefunden")
		return
	}

	order, err := s.store.GetThirdPartyOrder(r.Context(), id)
	if err != nil || order.UserID != user.ID {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden")
		return
	}

	message := "Zahlung noch nicht bestätigt."
	success := false

	switch {
	case order.Status == "DONE":
		message = "Die Bestellung wurde bereits erledigt."
		success = true
	case order.Status == "ORDERED" && order.AmountCents != nil:
		message = "Zahlung ist bestätigt."
		success = true
	case token != "" && order.PaymentToken != nil && *order.PaymentToken == token:
		verification, err := s.rbank.VerifyPayment(r.Context(), token)
		if err != nil {
			slog.Error("rbank verify", "err", err)
			writeError(w, http.StatusBadGateway, "Zahlung konnte nicht geprüft werden.")
			return
		}
		expected := 0
		if order.AmountCents != nil {
			expected = *order.AmountCents
		}
		if order.GiftCardDeduction != nil {
			expected -= *order.GiftCardDeduction
		}
		if verification.Status == "COMPLETED" && verification.Amount == expected &&
			verification.Metadata["thirdPartyOrderId"] == order.ID {
			updated, err := s.store.MarkThirdPartyOrderOrdered(r.Context(), order.ID, token)
			if err != nil {
				slog.Error("drittshop bestellt setzen", "err", err)
			}
			if updated == 1 {
				amount := 0
				if order.AmountCents != nil {
					amount = *order.AmountCents
				}
				if amount == 0 {
					amount = verification.Amount
				}
				_ = s.notify.ThirdPartyOrderPaid(r.Context(), user.Email, order.ProductURL, order.ShopName, order.ShopHost, amount)
				if order.GiftCardCodeUsed != nil && order.GiftCardDeduction != nil {
					_ = s.store.DecrementGiftCard(r.Context(), *order.GiftCardCodeUsed, *order.GiftCardDeduction)
				}
				// Admin-Benachrichtigung wie zuvor.
				_ = s.notify.ThirdPartyOrder(r.Context(), user.Email, order.ProductURL, order.ShopName, order.ShopHost, "")
			}
			message = "Zahlung bestätigt. Vielen Dank!"
			success = true
		} else {
			message = "Checkout-Status: " + verification.Status
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success":     success,
		"message":     message,
		"shopName":    order.ShopName,
		"amountCents": order.AmountCents,
		"deduction":   order.GiftCardDeduction,
	})
}

func (s *Server) sendThirdPartyStatusEmail(r *http.Request, order model.ThirdPartyOrder, status string, amountCents *int) {
	type message struct{ subject, body string }
	messages := map[string]message{
		"QUOTED": {"Preis für deine Concierge-Bestellung steht fest",
			"für deine Anfrage bei <strong>" + order.ShopName + "</strong> wurde ein Preis festgelegt: <strong>" + priceLabel(amountCents) + "</strong>.<br/><br/>Gehe zu deinen Bestellungen, um zu bezahlen."},
		"ORDERED": {"Deine Concierge-Bestellung wurde ausgelöst",
			"deine Bestellung bei <strong>" + order.ShopName + "</strong> wurde vom Team bestellt. Du bekommst Bescheid, sobald sie da ist."},
		"DONE": {"Deine Concierge-Bestellung ist da",
			"deine Bestellung bei <strong>" + order.ShopName + "</strong> ist eingetroffen und kann abgeholt werden."},
		"CANCELLED": {"Concierge-Bestellung storniert",
			"deine Anfrage bei <strong>" + order.ShopName + "</strong> wurde storniert."},
	}
	msg, ok := messages[status]
	if !ok || order.User == nil || order.User.StackUserID == "" {
		return
	}

	link := order.ProductURL
	if len(link) > 60 {
		link = link[:60] + "..."
	}
	html := `<div style="font-family:sans-serif;max-width:480px;margin:0 auto;padding:24px">` +
		`<h2 style="margin:0 0 8px">` + msg.subject + `</h2>` +
		`<p style="color:#475569;line-height:1.6">Hallo ` + order.User.DisplayName + `,<br/><br/>` + msg.body + `</p>` +
		`<p style="color:#94a3b8;font-size:13px;margin-top:24px"><a href="` + order.ProductURL + `" style="color:#0066FF">` + link + `</a></p></div>`

	if err := s.hex.SendEmail(r.Context(), []string{order.User.StackUserID}, msg.subject, html); err != nil {
		slog.Warn("drittshop-email fehlgeschlagen", "err", err)
	}
}

func priceLabel(amountCents *int) string {
	if amountCents == nil {
		return "?"
	}
	return format.Euro(*amountCents)
}

var _ = errors.Is
var _ = store.ErrNotFound
var _ = regexp.MustCompile
