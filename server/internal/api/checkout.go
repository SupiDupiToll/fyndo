package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/SupiDupiToll/fyndo/server/internal/format"
	"github.com/SupiDupiToll/fyndo/server/internal/giftcard"
	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/SupiDupiToll/fyndo/server/internal/rbank"
	"github.com/SupiDupiToll/fyndo/server/internal/shop"
	"github.com/SupiDupiToll/fyndo/server/internal/store"
	"github.com/SupiDupiToll/fyndo/server/internal/variants"
)

type checkoutItem struct {
	ProductID   string
	AmountCents int
	VariantID   string
	GiftCard    string
}

func (s *Server) handleCheckoutCreate(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	if s.isDemoUser(user) {
		writeError(w, http.StatusForbidden, "Demo-Nutzer duerfen nichts bestellen.")
		return
	}

	var body struct {
		ProductID    string `json:"productId"`
		AmountCents  any    `json:"amountCents"`
		VariantID    string `json:"variantId"`
		GiftCardCode string `json:"giftCardCode"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungueltige Eingabedaten.")
		return
	}

	product, err := s.store.GetProduct(r.Context(), body.ProductID)
	if err != nil || !product.IsActive || product.PosOnly {
		writeError(w, http.StatusNotFound, "Produkt nicht gefunden.")
		return
	}

	amountCents, _ := intValue(body.AmountCents)
	variantID := strings.TrimSpace(body.VariantID)
	giftCardCode := strings.TrimSpace(body.GiftCardCode)

	var selectedVariant *variants.Variant
	if product.Kind == "PRODUCT" {
		selectedVariant = variants.Find(product.Variants, variantID)
		if variantID != "" && selectedVariant == nil {
			writeError(w, http.StatusBadRequest, "Variante nicht gefunden.")
			return
		}
	}

	resolvedAmount := amountCents
	if product.Kind != "VOUCHER" {
		if selectedVariant != nil {
			resolvedAmount = selectedVariant.PriceCents
		} else {
			resolvedAmount = product.Price
		}
	}
	if resolvedAmount <= 0 {
		writeError(w, http.StatusBadRequest, "Ungueltiger Betrag.")
		return
	}

	if product.Kind == "VOUCHER" {
		allowed := shop.VoucherAmounts(product)
		discount := shop.DiscountAmountForConfig(resolvedAmount, shop.DiscountType(product), shop.DiscountValue(product))
		if !containsInt(allowed, resolvedAmount) {
			writeError(w, http.StatusBadRequest, "Dieser Gutschein-Betrag ist nicht verfuegbar.")
			return
		}
		if discount <= 0 || resolvedAmount <= discount {
			writeError(w, http.StatusBadRequest, "Der Gutschein-Rabatt ist fuer diesen Betrag zu hoch.")
			return
		}
	} else if selectedVariant != nil {
		if resolvedAmount != selectedVariant.PriceCents {
			writeError(w, http.StatusBadRequest, "Variantenpreis stimmt nicht.")
			return
		}
	} else if resolvedAmount != product.Price {
		writeError(w, http.StatusBadRequest, "Produktpreis stimmt nicht.")
		return
	}

	basePaymentAmount := resolvedAmount
	if product.Kind == "VOUCHER" {
		basePaymentAmount = shop.PaymentAmount(resolvedAmount, product)
	}

	giftCardDeduction := 0
	var giftCardUsed *string
	if giftCardCode != "" {
		formatted := giftcard.Format(giftCardCode)
		card, err := s.store.GetGiftCardByCode(r.Context(), formatted)
		if err != nil || card.Status != "ACTIVE" || card.RemainingBalance <= 0 {
			writeError(w, http.StatusBadRequest, "Ungültiger oder aufgebrauchter Gutscheincode.")
			return
		}
		if card.RemainingBalance < basePaymentAmount {
			giftCardDeduction = card.RemainingBalance
		} else {
			giftCardDeduction = basePaymentAmount
		}
		basePaymentAmount -= giftCardDeduction
		giftCardUsed = &formatted
		// Gutschein sofort atomar abbuchen, damit parallele Checkouts und
		// Teilzahlungen das Guthaben nicht mehrfach verwenden koennen.
		if err := s.store.DecrementGiftCard(r.Context(), formatted, giftCardDeduction); err != nil {
			writeError(w, http.StatusBadRequest, "Ungültiger oder aufgebrauchter Gutscheincode.")
			return
		}
	}

	var voucherFaceValue *int
	if product.Kind == "VOUCHER" {
		voucherFaceValue = &resolvedAmount
	}

	newOrder := store.NewOrder{
		UserID:                &user.ID,
		ProductID:             product.ID,
		AmountCents:           basePaymentAmount,
		VoucherFaceValueCents: voucherFaceValue,
		BuyerName:             user.DisplayName,
		BuyerEmail:            user.Email,
		GiftCardCodeUsed:      giftCardUsed,
		Status:                "PENDING",
	}
	if giftCardDeduction > 0 {
		newOrder.GiftCardDeduction = &giftCardDeduction
	}
	if selectedVariant != nil {
		newOrder.VariantID = &selectedVariant.ID
		newOrder.VariantName = &selectedVariant.Name
	}

	refundGiftCard := func() {
		if giftCardUsed != nil && giftCardDeduction > 0 {
			_ = s.store.RefundGiftCard(r.Context(), *giftCardUsed, giftCardDeduction)
		}
	}

	// Vollstaendig durch Gutschein gedeckt: sofort bezahlt.
	if basePaymentAmount <= 0 {
		newOrder.Status = "PAID"
		order, err := s.store.CreateOrder(r.Context(), newOrder)
		if err != nil {
			slog.Error("bestellung anlegen", "err", err)
			refundGiftCard()
			writeError(w, http.StatusInternalServerError, "Checkout konnte nicht gestartet werden.")
			return
		}
		_ = s.store.AddSellerBalance(r.Context(), product.SellerID, basePaymentAmount+giftCardDeduction)
		writeJSON(w, http.StatusOK, map[string]string{
			"redirectUrl": s.cfg.AppURL + "/checkout/complete?orderId=" + order.ID,
		})
		return
	}

	var order model.Order
	if giftCardUsed == nil {
		existing, findErr := s.store.FindPendingOrder(r.Context(), user.ID, product.ID, basePaymentAmount, newOrder.VariantID)
		if findErr == nil {
			order = existing
		} else if !errors.Is(findErr, store.ErrNotFound) {
			slog.Error("bestellung suchen", "err", findErr)
			writeError(w, http.StatusInternalServerError, "Checkout konnte nicht gestartet werden.")
			return
		}
	}
	if order.ID == "" {
		order, err = s.store.CreateOrder(r.Context(), newOrder)
		if err != nil {
			slog.Error("bestellung anlegen", "err", err)
			refundGiftCard()
			writeError(w, http.StatusInternalServerError, "Checkout konnte nicht gestartet werden.")
			return
		}
	}

	description := product.Title + " - " + user.DisplayName
	if product.Kind == "VOUCHER" {
		savings := "kein Rabatt"
		if label := shop.SavingsLabel(resolvedAmount, product); label != nil {
			savings = *label
		}
		description = format.Euro(resolvedAmount) + " " + product.Title + " (" + savings + ") - " + user.DisplayName
	} else if selectedVariant != nil {
		description = product.Title + " (" + selectedVariant.Name + ") - " + user.DisplayName
	}
	if giftCardDeduction > 0 {
		description += " (Gutschein: " + format.Euro(giftCardDeduction) + ")"
	}

	session, err := s.rbank.CreatePayment(r.Context(), rbank.CreatePaymentArgs{
		Amount:      basePaymentAmount,
		Description: description,
		RedirectURL: s.cfg.AppURL + "/checkout/complete?orderId=" + order.ID,
		CancelURL:   s.cfg.AppURL + "?cancelled=1",
		Metadata: map[string]string{
			"orderId":   order.ID,
			"productId": product.ID,
			"userId":    user.ID,
		},
	})
	if err != nil {
		slog.Error("rbank session", "err", err)
		refundGiftCard()
		writeError(w, http.StatusInternalServerError, "Checkout konnte nicht gestartet werden.")
		return
	}

	if err := s.store.SetOrderPaymentToken(r.Context(), order.ID, session.Token); err != nil {
		slog.Error("payment token speichern", "err", err)
	}
	writeJSON(w, http.StatusOK, map[string]string{"paymentUrl": session.PaymentURL})
}

func (s *Server) handleCheckoutBulk(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	if s.isDemoUser(user) {
		writeError(w, http.StatusForbidden, "Demo-Nutzer duerfen nichts bestellen.")
		return
	}

	var body struct {
		Items []struct {
			ProductID   string `json:"productId"`
			AmountCents any    `json:"amountCents"`
		} `json:"items"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungueltige Eingabedaten.")
		return
	}
	if len(body.Items) == 0 || len(body.Items) > 100 {
		writeError(w, http.StatusBadRequest, "Keine Artikel zum Bezahlen.")
		return
	}

	ids := make([]string, 0, len(body.Items))
	for _, item := range body.Items {
		ids = append(ids, item.ProductID)
	}
	products, err := s.store.GetProductsByIDs(r.Context(), ids)
	if err != nil {
		slog.Error("produkte laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Checkout konnte nicht gestartet werden.")
		return
	}
	if len(products) != len(ids) {
		writeError(w, http.StatusNotFound, "Einige Produkte wurden nicht gefunden.")
		return
	}
	byID := map[string]model.Product{}
	titles := make([]string, 0, len(products))
	for _, product := range products {
		if !product.IsActive || product.PosOnly {
			writeError(w, http.StatusBadRequest, `"`+product.Title+`" ist nicht mehr verfuegbar.`)
			return
		}
		byID[product.ID] = product
		titles = append(titles, product.Title)
	}

	orders := make([]store.NewOrder, 0, len(body.Items))
	total := 0
	for _, item := range body.Items {
		product, ok := byID[item.ProductID]
		if !ok || product.Kind != "PRODUCT" || product.Price <= 0 {
			writeError(w, http.StatusBadRequest, "Artikel kann nicht online gekauft werden.")
			return
		}
		amount := product.Price
		if provided, ok := intValue(item.AmountCents); ok && provided != amount {
			writeError(w, http.StatusBadRequest, "Produktpreis stimmt nicht.")
			return
		}
		if amount <= 0 || total > 100000000-amount {
			writeError(w, http.StatusBadRequest, "Ungueltiger Betrag.")
			return
		}
		total += amount
		orders = append(orders, store.NewOrder{
			UserID:      &user.ID,
			ProductID:   product.ID,
			AmountCents: amount,
			BuyerName:   user.DisplayName,
			BuyerEmail:  user.Email,
			Status:      "PENDING",
		})
	}

	created, err := s.store.CreateOrders(r.Context(), orders)
	if err != nil {
		slog.Error("bestellungen anlegen", "err", err)
		writeError(w, http.StatusInternalServerError, "Checkout konnte nicht gestartet werden.")
		return
	}

	orderIDs := make([]string, 0, len(created))
	for _, order := range created {
		orderIDs = append(orderIDs, order.ID)
	}
	orderIDsParam := strings.Join(orderIDs, ",")

	session, err := s.rbank.CreatePayment(r.Context(), rbank.CreatePaymentArgs{
		Amount:      total,
		Description: strings.Join(titles, ", ") + " - " + user.DisplayName,
		RedirectURL: s.cfg.AppURL + "/checkout/complete?orderIds=" + orderIDsParam,
		CancelURL:   s.cfg.AppURL + "?cancelled=1",
		Metadata: map[string]string{
			"bulkOrderIds": orderIDsParam,
			"userId":       user.ID,
		},
	})
	if err != nil {
		slog.Error("rbank session", "err", err)
		writeError(w, http.StatusInternalServerError, "Checkout konnte nicht gestartet werden.")
		return
	}

	for _, order := range created {
		if err := s.store.SetOrderPaymentToken(r.Context(), order.ID, session.Token+"__"+order.ID); err != nil {
			slog.Error("payment token speichern", "err", err)
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"paymentUrl": session.PaymentURL})
}

type orderSummary struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	VariantName *string `json:"variantName"`
	AmountCents int     `json:"amountCents"`
	Status      string  `json:"status"`
}

// handleMyOrders liefert die Bestellungen des eingeloggten Nutzers.
func (s *Server) handleMyOrders(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	orders, err := s.store.ListUserOrders(r.Context(), user.ID)
	if err != nil {
		slog.Error("bestellungen laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Bestellungen konnten nicht geladen werden.")
		return
	}
	thirdParty, err := s.store.ListThirdPartyOrdersForUser(r.Context(), user.ID)
	if err != nil {
		slog.Error("drittshop-bestellungen laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Bestellungen konnten nicht geladen werden.")
		return
	}

	items := make([]orderSummary, 0, len(orders))
	for _, order := range orders {
		title := ""
		if order.ProductTitle != nil {
			title = *order.ProductTitle
		}
		items = append(items, orderSummary{
			ID:          order.ID,
			Title:       title,
			VariantName: order.VariantName,
			AmountCents: order.AmountCents,
			Status:      order.Status,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"orders":     items,
		"thirdParty": thirdParty,
	})
}

// handleCheckoutComplete entspricht der frueheren Server-Page: Zahlung pruefen,
// Bestellungen auf PAID setzen, Gutschein abbuchen, Verkaeufer gutschreiben.
func (s *Server) handleCheckoutComplete(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}

	query := r.URL.Query()
	token := query.Get("token")
	idsParam := query.Get("orderIds")
	if idsParam == "" {
		idsParam = query.Get("orderId")
	}
	if idsParam == "" {
		writeError(w, http.StatusBadRequest, "Keine Bestellung gefunden")
		return
	}
	ids := []string{}
	for _, id := range strings.Split(idsParam, ",") {
		if strings.TrimSpace(id) != "" {
			ids = append(ids, strings.TrimSpace(id))
		}
	}

	orders, err := s.store.GetOrdersByIDs(r.Context(), ids, user.ID)
	if err != nil {
		slog.Error("bestellungen laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Bestellung konnte nicht geladen werden.")
		return
	}
	if len(orders) == 0 || len(orders) != len(ids) {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden")
		return
	}

	allPaid := true
	allPending := true
	for _, order := range orders {
		if order.Status != "PAID" && order.Status != "DONE" {
			allPaid = false
		}
		if order.Status != "PENDING" {
			allPending = false
		}
	}

	total := 0
	for _, order := range orders {
		total += order.AmountCents
	}

	message := "Zahlung noch nicht bestätigt."
	success := false

	switch {
	case allPaid:
		message = "Zahlung ist bestätigt."
		if len(orders) > 1 {
			message = "Alle Zahlungen bestätigt."
		}
		success = true
	case token != "" && allPending:
		matches := false
		for _, order := range orders {
			if order.PaymentToken != nil && (*order.PaymentToken == token || strings.HasPrefix(*order.PaymentToken, token+"__")) {
				matches = true
				break
			}
		}
		if matches {
			verification, err := s.rbank.VerifyPayment(r.Context(), token)
			if err != nil {
				slog.Error("rbank verify", "err", err)
				writeError(w, http.StatusBadGateway, "Zahlung konnte nicht geprüft werden.")
				return
			}
			if verification.Status == "COMPLETED" && verification.Amount == total {
				updated, err := s.store.MarkOrdersPaid(r.Context(), ids)
				if err != nil {
					slog.Error("bestellungen bezahlt setzen", "err", err)
				} else if updated > 0 {
					for _, order := range orders {
						s.afterOrderPaid(r, order)
					}
				}
				message = "Zahlung bestätigt. Vielen Dank!"
				if len(orders) > 1 {
					message = "Zahlung für alle Artikel bestätigt. Vielen Dank!"
				}
				success = true
			} else {
				message = "Checkout-Status: " + verification.Status
			}
		}
	default:
		message = "Zahlung noch nicht bestätigt."
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success":    success,
		"message":    message,
		"totalCents": total,
		"orders":     orderSummaries(orders),
	})
}

func orderSummaries(orders []model.Order) []orderSummary {
	items := make([]orderSummary, 0, len(orders))
	for _, order := range orders {
		title := ""
		if order.ProductTitle != nil {
			title = *order.ProductTitle
		}
		items = append(items, orderSummary{
			ID:          order.ID,
			Title:       title,
			VariantName: order.VariantName,
			AmountCents: order.AmountCents,
			Status:      order.Status,
		})
	}
	return items
}

func containsInt(values []int, needle int) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}
