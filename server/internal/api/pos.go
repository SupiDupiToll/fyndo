package api

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/SupiDupiToll/fyndo/server/internal/format"
	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/SupiDupiToll/fyndo/server/internal/possettings"
	"github.com/SupiDupiToll/fyndo/server/internal/rbank"
	"github.com/SupiDupiToll/fyndo/server/internal/store"
	"github.com/SupiDupiToll/fyndo/server/internal/variants"
)

const posMinDigitalPaymentCents = 50

var posPaymentMethods = []string{"RBANK", "TIPPIE", "TERMINAL", "CASH", "GUTSCHEIN"}

// ---------------------------------------------------------------- Bestellung anlegen

func (s *Server) handlePosCreateOrder(w http.ResponseWriter, r *http.Request) {
	if !s.posOrderLimiter.allow(clientIP(r), 30, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "Zu viele Bestellungen. Bitte kurz warten.")
		return
	}
	var body struct {
		Vendor string `json:"vendor"`
		Items  []struct {
			ProductID      string `json:"productId"`
			Qty            any    `json:"qty"`
			VariantID      string `json:"variantId"`
			ContainerKey   string `json:"containerKey"`
			ContainerLabel string `json:"containerLabel"`
		} `json:"items"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Eingabedaten.")
		return
	}
	if len(body.Items) > 50 {
		writeError(w, http.StatusBadRequest, "Zu viele Artikel im Warenkorb.")
		return
	}
	vendorName := strings.TrimSpace(body.Vendor)
	if vendorName == "" {
		writeError(w, http.StatusBadRequest, "Verkäufer fehlt.")
		return
	}

	type line struct {
		ProductID      string
		Qty            int
		VariantID      *string
		ContainerKey   *string
		ContainerLabel *string
	}
	lines := make([]line, 0, len(body.Items))
	for _, item := range body.Items {
		productID := strings.TrimSpace(item.ProductID)
		qty, _ := intValue(item.Qty)
		if productID == "" || qty <= 0 || qty > 100 {
			continue
		}
		var variantID *string
		if trimmed := strings.TrimSpace(item.VariantID); trimmed != "" {
			variantID = &trimmed
		}
		var containerKey *string
		if trimmed := strings.TrimSpace(item.ContainerKey); trimmed != "" {
			if len(trimmed) > 64 {
				trimmed = trimmed[:64]
			}
			containerKey = &trimmed
		}
		var containerLabel *string
		if trimmed := strings.TrimSpace(item.ContainerLabel); trimmed != "" {
			if len(trimmed) > 120 {
				trimmed = trimmed[:120]
			}
			containerLabel = &trimmed
		}

		merged := false
		for index := range lines {
			if lines[index].ProductID == productID &&
				stringOr(lines[index].VariantID, "") == stringOr(variantID, "") &&
				stringOr(lines[index].ContainerKey, "") == stringOr(containerKey, "") {
				lines[index].Qty += qty
				merged = true
				break
			}
		}
		if !merged {
			lines = append(lines, line{
				ProductID: productID, Qty: qty, VariantID: variantID,
				ContainerKey: containerKey, ContainerLabel: containerLabel,
			})
		}
	}
	if len(lines) == 0 {
		writeError(w, http.StatusBadRequest, "Keine Artikel im Warenkorb.")
		return
	}

	vendor, err := s.store.FindUserByVendorExact(r.Context(), vendorName)
	if err != nil {
		writeError(w, http.StatusNotFound, "Verkäufer nicht gefunden.")
		return
	}

	ids := make([]string, 0, len(lines))
	seen := map[string]bool{}
	for _, item := range lines {
		if !seen[item.ProductID] {
			seen[item.ProductID] = true
			ids = append(ids, item.ProductID)
		}
	}
	products, err := s.store.GetProductsByIDs(r.Context(), ids)
	if err != nil {
		slog.Error("pos produkte laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Bestellung konnte nicht angelegt werden.")
		return
	}
	if len(products) != len(ids) {
		writeError(w, http.StatusNotFound, "Einige Produkte wurden nicht gefunden.")
		return
	}
	byID := make(map[string]model.Product, len(products))
	for _, product := range products {
		if !product.IsActive || product.Kind != "PRODUCT" || !product.PosVisible || product.SellerID != vendor.ID {
			writeError(w, http.StatusBadRequest, `"`+product.Title+`" ist nicht mehr verfügbar.`)
			return
		}
		byID[product.ID] = product
	}

	for _, item := range lines {
		product := byID[item.ProductID]
		variant := variants.Find(product.Variants, stringOr(item.VariantID, ""))
		if item.VariantID != nil && variant == nil {
			writeError(w, http.StatusBadRequest, `"`+product.Title+`": Variante nicht gefunden.`)
			return
		}
		if item.VariantID == nil && len(variants.Parse(product.Variants)) > 0 {
			writeError(w, http.StatusBadRequest, `"`+product.Title+`": Bitte eine Variante wählen.`)
			return
		}
	}

	total := 0
	totalQty := 0
	for _, item := range lines {
		product := byID[item.ProductID]
		price := product.Price
		if variant := variants.Find(product.Variants, stringOr(item.VariantID, "")); variant != nil {
			price = variant.PriceCents
		}
		if price < 0 || item.Qty <= 0 || item.Qty > 100 {
			writeError(w, http.StatusBadRequest, "Ungültige Menge.")
			return
		}
		lineTotal := price * item.Qty
		if lineTotal > 100000000 || total > 100000000-lineTotal {
			writeError(w, http.StatusBadRequest, "Bestellsumme zu hoch.")
			return
		}
		total += lineTotal
		totalQty += item.Qty
		if totalQty > 200 {
			writeError(w, http.StatusBadRequest, "Zu viele Artikel im Warenkorb.")
			return
		}
	}

	groupID := randomUUID()
	confirmToken := randomUUID()

	// Keine RBank-Session bei der Bestell-Erstellung erzeugen: die Session wird
	// erst beim tatsaechlichen Zahlen (handlePosPay) angelegt.
	rbankToken := ""

	maxNumber, err := s.store.MaxPosOrderNumber(r.Context(), vendor.ID)
	if err != nil {
		slog.Error("pos nummer ermitteln", "err", err)
	}
	posOrderNumber := maxNumber + 1

	orders := make([]store.NewOrder, 0, len(lines))
	for _, item := range lines {
		product := byID[item.ProductID]
		variant := variants.Find(product.Variants, stringOr(item.VariantID, ""))
		price := product.Price
		var variantID, variantName *string
		if variant != nil {
			price = variant.PriceCents
			variantID = &variant.ID
			variantName = &variant.Name
		}
		var paymentToken *string
		if rbankToken != "" {
			token := rbankToken + "__" + randomUUID()
			paymentToken = &token
		}
		orders = append(orders, store.NewOrder{
			ProductID:        product.ID,
			AmountCents:      price * item.Qty,
			BuyerName:        "POS",
			BuyerEmail:       vendor.Email,
			Status:           "PENDING",
			PaymentToken:     paymentToken,
			PosGroupID:       &groupID,
			PosConfirmToken:  &confirmToken,
			PosOrderNumber:   &posOrderNumber,
			VariantID:        variantID,
			VariantName:      variantName,
			PosContainerID:   item.ContainerKey,
			PosContainerName: item.ContainerLabel,
			Quantity:         item.Qty,
		})
	}

	if _, err := s.store.CreateOrders(r.Context(), orders); err != nil {
		slog.Error("pos bestellungen anlegen", "err", err)
		writeError(w, http.StatusInternalServerError, "Bestellung konnte nicht angelegt werden.")
		return
	}

	itemCount := 0
	for _, item := range lines {
		itemCount += item.Qty
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"posGroupId":      groupID,
		"posConfirmToken": confirmToken,
		"posOrderNumber":  posOrderNumber,
		"totalCents":      total,
		"itemCount":       itemCount,
	})
}

// ---------------------------------------------------------------- Status

func (s *Server) handlePosStatus(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	groupID := query.Get("posGroupId")
	confirmToken := query.Get("posConfirmToken")
	if groupID == "" || confirmToken == "" {
		writeError(w, http.StatusBadRequest, "Bestellung fehlt.")
		return
	}

	orders, err := s.store.GetGroupOrders(r.Context(), groupID, confirmToken, nil)
	if err != nil {
		slog.Error("pos status laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Status konnte nicht geladen werden.")
		return
	}
	if len(orders) == 0 {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden.")
		return
	}

	status := groupStatus(orders)
	method := ""
	if orders[0].PaymentMethod != nil {
		method = *orders[0].PaymentMethod
	}
	total := 0
	for _, order := range orders {
		total += order.AmountCents
	}
	posOrderNumber := orders[0].PosOrderNumber

	if status == "PENDING" && method == "RBANK" && orders[0].PaymentToken != nil {
		token := strings.SplitN(*orders[0].PaymentToken, "__", 2)[0]
		verification, err := s.rbank.VerifyPayment(r.Context(), token)
		if err == nil {
			if verification.Status == "COMPLETED" && verification.Amount == total {
				s.finalizePosGroup(r, groupID, confirmToken, "RBANK")
				writeJSON(w, http.StatusOK, map[string]any{
					"status": "PAID", "method": "RBANK", "totalCents": total,
					"posOrderNumber": posOrderNumber, "auto": true,
				})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"status": "PENDING", "method": method, "totalCents": total,
				"posOrderNumber": posOrderNumber, "rbank": verification.Status,
			})
			return
		}
		slog.Warn("pos rbank verify fehlgeschlagen", "err", err)
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "PENDING", "method": method, "totalCents": total,
			"posOrderNumber": posOrderNumber, "rbank": "ERROR",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status": status, "method": nullableValue(method), "totalCents": total,
		"posOrderNumber": posOrderNumber,
	})
}

func groupStatus(orders []model.Order) string {
	hasPending, hasCancelled, hasDone := false, false, false
	for _, order := range orders {
		switch order.Status {
		case "PENDING":
			hasPending = true
		case "CANCELLED":
			hasCancelled = true
		case "DONE":
			hasDone = true
		}
	}
	switch {
	case hasPending:
		return "PENDING"
	case hasCancelled:
		return "CANCELLED"
	case hasDone:
		return "DONE"
	default:
		return "PAID"
	}
}

func nullableValue(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// ---------------------------------------------------------------- Gruppen (Bestellboard)

var groupScopes = map[string][]string{
	"open":   {"PENDING", "DONE"},
	"paid":   {"PAID", "DONE"},
	"active": {"PENDING", "PAID"},
	"board":  {"PAID", "DONE"},
}

type groupsCacheEntry struct {
	expires time.Time
	version string
	body    []byte
}

var (
	groupsCacheMu sync.Mutex
	groupsCache   = map[string]groupsCacheEntry{}
)

type groupItem struct {
	Title         string  `json:"title"`
	VariantName   *string `json:"variantName"`
	ContainerID   *string `json:"containerId"`
	ContainerName *string `json:"containerName"`
	AmountCents   int     `json:"amountCents"`
	Qty           int     `json:"qty"`
}

type groupView struct {
	PosGroupID      string              `json:"posGroupId"`
	PosConfirmToken *string             `json:"posConfirmToken"`
	PosOrderNumber  *int                `json:"posOrderNumber"`
	Method          *string             `json:"method"`
	Status          string              `json:"status"`
	TotalCents      int                 `json:"totalCents"`
	ItemCount       int                 `json:"itemCount"`
	Quantity        int                 `json:"quantity"`
	CreatedAt       model.Timestamp     `json:"createdAt"`
	FulfilledAt     model.NullTimestamp `json:"fulfilledAt"`
	Items           []groupItem         `json:"items"`
}

func (s *Server) handlePosGroups(w http.ResponseWriter, r *http.Request) {
	user := s.requireSeller(w, r)
	if user == nil {
		return
	}
	query := r.URL.Query()
	scope := query.Get("scope")
	if scope == "" {
		scope = "open"
	}
	sinceRaw := query.Get("since")
	var since *time.Time
	if sinceRaw != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, sinceRaw); err == nil {
			since = &parsed
		}
	}

	statuses := groupScopes[scope]
	limit := 100
	if scope == "all" {
		limit = 200
	}
	sellerID := ""
	if user.Role != "SUPER_ADMIN" {
		sellerID = user.ID
	}

	cacheKey := user.ID + ":" + scope
	groupsCacheMu.Lock()
	cached, hasCached := groupsCache[cacheKey]
	groupsCacheMu.Unlock()

	if hasCached && cached.expires.After(time.Now()) {
		if sinceRaw != "" && sinceRaw >= cached.version {
			w.Header().Set("x-pos-version", cached.version)
			w.WriteHeader(http.StatusNotModified)
			return
		}
		if since == nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("x-pos-version", cached.version)
			w.Header().Set("Cache-Control", "private, no-store")
			w.Write(cached.body)
			return
		}
	}

	if since != nil {
		changed, err := s.store.HasGroupUpdatesSince(r.Context(), sellerID, statuses, *since)
		if err != nil {
			slog.Error("pos gruppen change-check", "err", err)
		}
		if !changed {
			w.Header().Set("x-pos-version", sinceRaw)
			w.Header().Set("Cache-Control", "private, no-store")
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}

	orders, err := s.store.ListPosOrders(r.Context(), sellerID, statuses, nil, limit)
	if err != nil {
		slog.Error("pos gruppen laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Bestellungen konnten nicht geladen werden.")
		return
	}

	groups := make([]groupView, 0)
	index := map[string]int{}
	groupStatuses := map[string][]string{}
	for _, order := range orders {
		if order.PosGroupID == nil {
			continue
		}
		position, ok := index[*order.PosGroupID]
		if !ok {
			position = len(groups)
			index[*order.PosGroupID] = position
			groups = append(groups, groupView{
				PosGroupID:      *order.PosGroupID,
				PosConfirmToken: order.PosConfirmToken,
				PosOrderNumber:  order.PosOrderNumber,
				CreatedAt:       order.CreatedAt,
				Items:           []groupItem{},
			})
		}
		group := &groups[position]
		qty := order.Quantity
		if qty <= 0 {
			price := 0
			if order.ProductPrice != nil {
				price = *order.ProductPrice
			}
			qty = 1
			if price > 0 {
				qty = order.AmountCents / price
				if qty < 1 {
					qty = 1
				}
			}
		}
		group.Items = append(group.Items, groupItem{
			Title:         stringOr(order.ProductTitle, ""),
			VariantName:   order.VariantName,
			ContainerID:   order.PosContainerID,
			ContainerName: order.PosContainerName,
			AmountCents:   order.AmountCents,
			Qty:           qty,
		})
		group.TotalCents += order.AmountCents
		group.Quantity += qty
		group.ItemCount++
		if order.PaymentMethod != nil {
			group.Method = order.PaymentMethod
		}
		groupStatuses[group.PosGroupID] = append(groupStatuses[group.PosGroupID], order.Status)
		if order.FulfilledAt.Valid {
			if !group.FulfilledAt.Valid || order.FulfilledAt.Time.After(group.FulfilledAt.Time) {
				group.FulfilledAt = order.FulfilledAt
			}
		}
	}

	for index := range groups {
		groups[index].Status = statusFromList(groupStatuses[groups[index].PosGroupID])
	}

	version := sinceRaw
	if version == "" {
		version = time.Unix(0, 0).UTC().Format("2006-01-02T15:04:05.000Z")
	}
	for _, order := range orders {
		stamp := order.UpdatedAt.UTC().Format("2006-01-02T15:04:05.000Z")
		if stamp > version {
			version = stamp
		}
	}
	if len(orders) == 0 && sinceRaw == "" {
		version = time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	}

	payload, err := marshalNoEscape(groups)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Bestellungen konnten nicht geladen werden.")
		return
	}

	groupsCacheMu.Lock()
	groupsCache[cacheKey] = groupsCacheEntry{expires: time.Now().Add(5 * time.Second), version: version, body: payload}
	groupsCacheMu.Unlock()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("x-pos-version", version)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Write(payload)
}

// statusFromList bildet die Status-Aggregation der Gruppen-Ansicht ab.
func statusFromList(statuses []string) string {
	hasPending, hasCancelled, hasDone := false, false, false
	for _, status := range statuses {
		switch status {
		case "PENDING":
			hasPending = true
		case "CANCELLED":
			hasCancelled = true
		case "DONE":
			hasDone = true
		}
	}
	switch {
	case hasPending:
		return "PENDING"
	case hasCancelled:
		return "CANCELLED"
	case hasDone:
		return "DONE"
	default:
		return "PAID"
	}
}

// ---------------------------------------------------------------- Einstellungen

func (s *Server) handlePosGetSettings(w http.ResponseWriter, r *http.Request) {
	user := s.requireSeller(w, r)
	if user == nil {
		return
	}
	vendor := strings.TrimSpace(r.URL.Query().Get("vendor"))
	target := *user
	if user.Role == "SUPER_ADMIN" && vendor != "" {
		found, err := s.store.FindUserByVendor(r.Context(), vendor)
		if err != nil {
			writeError(w, http.StatusNotFound, "Verkäufer nicht gefunden.")
			return
		}
		target = found
	}
	settings := possettings.Parse(rawJSON(target.PosSettings))
	writeJSON(w, http.StatusOK, settings)
}

func (s *Server) handlePosPutSettings(w http.ResponseWriter, r *http.Request) {
	user := s.requireSeller(w, r)
	if user == nil {
		return
	}

	var body map[string]any
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Anfrage.")
		return
	}
	settings := possettings.Parse(body)

	adminCodeHash := settings.AdminCodeHash
	if code := strings.TrimSpace(stringValue(body["adminCode"])); code != "" {
		adminCodeHash = hashAdminCode(code)
	} else if boolValue(body["clearAdminCode"]) {
		adminCodeHash = ""
	}
	settings.AdminCodeHash = adminCodeHash
	settings = possettings.Clamp(settings)

	targetID := user.ID
	if user.Role == "SUPER_ADMIN" {
		if vendor := strings.TrimSpace(stringValue(body["vendor"])); vendor != "" {
			found, err := s.store.FindUserByVendor(r.Context(), vendor)
			if err != nil {
				writeError(w, http.StatusNotFound, "Verkäufer nicht gefunden.")
				return
			}
			targetID = found.ID
		}
	}

	if err := s.store.UpdatePosSettings(r.Context(), targetID, settings); err != nil {
		slog.Error("pos settings speichern", "err", err)
		writeError(w, http.StatusInternalServerError, "Einstellungen konnten nicht gespeichert werden.")
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

// ---------------------------------------------------------------- Zahlung

func (s *Server) handlePosPay(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PosGroupID      string `json:"posGroupId"`
		PosConfirmToken string `json:"posConfirmToken"`
		Method          string `json:"method"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Eingabedaten.")
		return
	}
	method := strings.ToUpper(strings.TrimSpace(body.Method))
	if body.PosGroupID == "" || body.PosConfirmToken == "" {
		writeError(w, http.StatusBadRequest, "Bestellung fehlt.")
		return
	}
	if !containsString(posPaymentMethods, method) {
		writeError(w, http.StatusBadRequest, "Unbekannte Zahlungsart.")
		return
	}
	if method == "GUTSCHEIN" {
		writeError(w, http.StatusBadRequest, "Gutschein wird direkt beim Auschecken eingelöst.")
		return
	}

	orders, err := s.store.GetGroupOrders(r.Context(), body.PosGroupID, body.PosConfirmToken, []string{"PENDING"})
	if err != nil || len(orders) == 0 {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden oder bereits abgeschlossen.")
		return
	}
	if !s.posStaffAuthorized(r, stringOr(orders[0].SellerID, "")) {
		writeError(w, http.StatusUnauthorized, "POS-Anmeldung erforderlich.")
		return
	}

	total := 0
	for _, order := range orders {
		total += order.AmountCents
	}
	productNames := make([]string, 0, len(orders))
	for _, order := range orders {
		productNames = append(productNames, stringOr(order.ProductTitle, ""))
	}

	sellerName := ""
	if orders[0].SellerName != nil {
		sellerName = *orders[0].SellerName
	}
	if sellerName == "" && orders[0].SellerDisplayName != nil {
		sellerName = *orders[0].SellerDisplayName
	}

	if (method == "TIPPIE" || method == "TERMINAL") && total < posMinDigitalPaymentCents {
		writeError(w, http.StatusBadRequest,
			"Für diese Zahlungsart sind mindestens "+format.Euro(posMinDigitalPaymentCents)+" nötig.")
		return
	}

	if method == "RBANK" {
		if orders[0].PaymentToken != nil {
			precreated := strings.SplitN(*orders[0].PaymentToken, "__", 2)[0]
			age := time.Since(orders[0].CreatedAt.Time)
			if precreated != "" && age < 10*time.Minute {
				_ = s.store.SetGroupPaymentMethod(r.Context(), body.PosGroupID, body.PosConfirmToken, "RBANK")
				writeJSON(w, http.StatusOK, map[string]any{
					"method":     method,
					"paymentUrl": s.rbank.CheckoutURL(precreated),
					"embedUrl":   s.rbank.EmbedCheckoutURL(precreated),
					"token":      precreated,
					"embedKey":   s.cfg.RbankEmbedKey,
					"totalCents": total,
				})
				return
			}
		}

		session, err := s.rbank.CreatePayment(r.Context(), rbank.CreatePaymentArgs{
			Amount:      total,
			Description: strings.Join(productNames, ", ") + " – POS " + sellerName,
			RedirectURL: s.cfg.AppURL + "/pos/" + sellerName + "?payed=1",
			CancelURL:   s.cfg.AppURL + "/pos/" + sellerName + "?cancelled=1",
			Metadata:    map[string]string{"posGroupId": body.PosGroupID, "pos": "1"},
		})
		if err != nil {
			slog.Error("rbank pos session", "err", err)
			writeError(w, http.StatusBadGateway, "Zahlung konnte nicht gestartet werden.")
			return
		}
		for _, order := range orders {
			_ = s.store.SetOrderPaymentToken(r.Context(), order.ID, session.Token+"__"+order.ID)
		}
		_ = s.store.SetGroupPaymentMethod(r.Context(), body.PosGroupID, body.PosConfirmToken, "RBANK")
		writeJSON(w, http.StatusOK, map[string]any{
			"method":     method,
			"paymentUrl": s.rbank.CheckoutURL(session.Token),
			"embedUrl":   s.rbank.EmbedCheckoutURL(session.Token),
			"token":      session.Token,
			"embedKey":   s.cfg.RbankEmbedKey,
			"totalCents": total,
		})
		return
	}

	if method == "TIPPIE" {
		_ = s.store.SetGroupPaymentMethod(r.Context(), body.PosGroupID, body.PosConfirmToken, "TIPPIE")
		reference := ""
		if orders[0].PosOrderNumber != nil {
			reference = "Bestellnummer" + itoa(*orders[0].PosOrderNumber)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"method":     method,
			"paymentUrl": buildTippieURL(s.cfg.TippiePayBase, total, reference),
			"totalCents": total,
		})
		return
	}

	_ = s.store.SetGroupPaymentMethod(r.Context(), body.PosGroupID, body.PosConfirmToken, method)
	writeJSON(w, http.StatusOK, map[string]any{"method": method, "totalCents": total})
}

func (s *Server) handlePosCancel(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PosGroupID      string `json:"posGroupId"`
		PosConfirmToken string `json:"posConfirmToken"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Eingabedaten.")
		return
	}
	if body.PosGroupID == "" || body.PosConfirmToken == "" {
		writeError(w, http.StatusBadRequest, "Bestellung fehlt.")
		return
	}
	orders, err := s.store.GetGroupOrders(r.Context(), body.PosGroupID, body.PosConfirmToken, nil)
	if err != nil || len(orders) == 0 {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden.")
		return
	}
	if !s.posStaffAuthorized(r, stringOr(orders[0].SellerID, "")) {
		writeError(w, http.StatusUnauthorized, "POS-Anmeldung erforderlich.")
		return
	}
	updated, err := s.store.CancelGroup(r.Context(), body.PosGroupID, body.PosConfirmToken)
	if err == nil {
		// Beim Stornieren reservierte Gutscheinbetraege zurueckbuchen.
		for _, order := range orders {
			if order.Status == "PENDING" && order.GiftCardCodeUsed != nil && order.GiftCardDeduction != nil {
				_ = s.store.RefundGiftCard(r.Context(), *order.GiftCardCodeUsed, *order.GiftCardDeduction)
			}
		}
	}
	if err != nil {
		slog.Error("pos stornieren", "err", err)
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": updated > 0})
}

func (s *Server) handlePosFulfill(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PosGroupID      string `json:"posGroupId"`
		PosConfirmToken string `json:"posConfirmToken"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Eingabedaten.")
		return
	}
	if body.PosGroupID == "" || body.PosConfirmToken == "" {
		writeError(w, http.StatusBadRequest, "Bestellung fehlt.")
		return
	}
	orders, err := s.store.GetGroupOrders(r.Context(), body.PosGroupID, body.PosConfirmToken, nil)
	if err != nil || len(orders) == 0 {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden.")
		return
	}
	if !s.posStaffAuthorized(r, stringOr(orders[0].SellerID, "")) {
		writeError(w, http.StatusUnauthorized, "POS-Anmeldung erforderlich.")
		return
	}
	updated, err := s.store.FulfillGroup(r.Context(), body.PosGroupID, body.PosConfirmToken)
	if err != nil {
		slog.Error("pos erledigen", "err", err)
	}
	if updated == 0 {
		writeError(w, http.StatusConflict, "Bestellung ist noch nicht bezahlt.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handlePosConfirm(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PosGroupID      string `json:"posGroupId"`
		PosConfirmToken string `json:"posConfirmToken"`
		Method          string `json:"method"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Eingabedaten.")
		return
	}
	method := strings.ToUpper(strings.TrimSpace(body.Method))
	if body.PosGroupID == "" || body.PosConfirmToken == "" {
		writeError(w, http.StatusBadRequest, "Bestellung fehlt.")
		return
	}
	if !containsString(posPaymentMethods, method) {
		writeError(w, http.StatusBadRequest, "Unbekannte Zahlungsart.")
		return
	}

	orders, err := s.store.GetGroupOrders(r.Context(), body.PosGroupID, body.PosConfirmToken, nil)
	if err != nil || len(orders) == 0 {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden.")
		return
	}
	if !s.posStaffAuthorized(r, stringOr(orders[0].SellerID, "")) {
		writeError(w, http.StatusUnauthorized, "POS-Anmeldung erforderlich.")
		return
	}

	total := 0
	for _, order := range orders {
		total += order.AmountCents
	}

	if method == "RBANK" {
		if orders[0].PaymentToken == nil {
			writeError(w, http.StatusConflict, "Keine RBank-Session vorhanden.")
			return
		}
		token := strings.SplitN(*orders[0].PaymentToken, "__", 2)[0]
		verification, err := s.rbank.VerifyPayment(r.Context(), token)
		if err != nil {
			writeError(w, http.StatusBadGateway, "Zahlung konnte nicht geprüft werden.")
			return
		}
		if verification.Status != "COMPLETED" || verification.Amount != total {
			writeJSON(w, http.StatusConflict, map[string]any{
				"error":  "Zahlung noch nicht bestätigt (Status: " + verification.Status + ").",
				"status": verification.Status,
			})
			return
		}
	}

	if method == "GUTSCHEIN" {
		covered := false
		for _, order := range orders {
			if order.GiftCardCodeUsed != nil && order.GiftCardDeduction != nil {
				covered = true
			}
		}
		if total > 0 || !covered {
			writeError(w, http.StatusConflict, "Gutschein deckt den Betrag nicht vollständig. Bitte Restzahlung wählen.")
			return
		}
	}

	groupTotal, itemCount, notFound, alreadyPaid := s.finalizePosGroup(r, body.PosGroupID, body.PosConfirmToken, method)
	if notFound {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden.")
		return
	}
	if alreadyPaid {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "alreadyPaid": true, "totalCents": groupTotal})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "totalCents": groupTotal, "itemCount": itemCount})
}

func (s *Server) handlePosGiftCard(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PosGroupID      string `json:"posGroupId"`
		PosConfirmToken string `json:"posConfirmToken"`
		Code            string `json:"code"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Eingabedaten.")
		return
	}
	if body.PosGroupID == "" || body.PosConfirmToken == "" {
		writeError(w, http.StatusBadRequest, "Bestellung fehlt.")
		return
	}
	rawCode := strings.TrimSpace(body.Code)
	if rawCode == "" {
		writeError(w, http.StatusBadRequest, "Bitte einen Gutscheincode eingeben.")
		return
	}

	orders, err := s.store.GetGroupOrders(r.Context(), body.PosGroupID, body.PosConfirmToken, []string{"PENDING"})
	if err != nil || len(orders) == 0 {
		writeError(w, http.StatusNotFound, "Bestellung nicht gefunden oder bereits abgeschlossen.")
		return
	}
	if !s.posStaffAuthorized(r, stringOr(orders[0].SellerID, "")) {
		writeError(w, http.StatusUnauthorized, "POS-Anmeldung erforderlich.")
		return
	}

	formatted := giftCardFormat(rawCode)
	card, err := s.store.GetGiftCardByCode(r.Context(), formatted)
	if err != nil || card.Status != "ACTIVE" || card.RemainingBalance <= 0 {
		writeError(w, http.StatusBadRequest, "Ungültiger oder aufgebrauchter Gutscheincode.")
		return
	}

	total := 0
	for _, order := range orders {
		total += order.AmountCents
	}
	deduction := card.RemainingBalance
	if deduction > total {
		deduction = total
	}
	if deduction <= 0 {
		writeError(w, http.StatusBadRequest, "Gutschein hat keinen einlösbaren Betrag.")
		return
	}

	if err := s.store.DecrementGiftCard(r.Context(), formatted, deduction); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültiger oder aufgebrauchter Gutscheincode.")
		return
	}

	remaining := deduction
	applied := 0
	for _, order := range orders {
		take := order.AmountCents
		if take > remaining {
			take = remaining
		}
		if take <= 0 {
			continue
		}
		newAmount := order.AmountCents - take
		newDeduction := take
		if order.GiftCardDeduction != nil {
			newDeduction += *order.GiftCardDeduction
		}
		patch := map[string]any{
			"amountCents":       newAmount,
			"giftCardDeduction": newDeduction,
			"giftCardCodeUsed":  formatted,
		}
		if err := s.store.UpdateOrderTotals(r.Context(), order.ID, patch); err != nil {
			slog.Error("pos gutschein anwenden", "err", err)
			_ = s.store.RefundGiftCard(r.Context(), formatted, deduction-applied)
			writeError(w, http.StatusInternalServerError, "Gutschein konnte nicht angewendet werden.")
			return
		}
		applied += take
		remaining -= take
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"deduction":    deduction,
		"remainder":    total - deduction,
		"giftCardCode": formatted,
	})
}

// ---------------------------------------------------------------- Admin-Code + Audio

func (s *Server) handlePosAdminVerify(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Vendor string `json:"vendor"`
		Code   string `json:"code"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Anfrage.")
		return
	}
	vendor := strings.TrimSpace(body.Vendor)
	code := strings.TrimSpace(body.Code)
	if vendor != "" && !s.adminVerifyLimiter.allow(clientIP(r)+":"+strings.ToLower(vendor), 10, 5*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "Zu viele Versuche. Bitte kurz warten.")
		return
	}
	if vendor == "" || code == "" {
		writeError(w, http.StatusBadRequest, "Verkäufer und Code fehlen.")
		return
	}

	seller, err := s.store.FindUserByVendor(r.Context(), vendor)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]bool{"valid": false})
		return
	}
	settings := possettings.Parse(rawJSON(seller.PosSettings))
	if !settings.AdminEnabled || settings.AdminCodeHash == "" {
		writeJSON(w, http.StatusOK, map[string]bool{"valid": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"valid": verifyAdminCode(code, settings.AdminCodeHash)})
}

var posAudioKeys = map[string]bool{
	"welcome": true, "product-added": true, "product-removed": true, "container": true,
	"cart": true, "checkout": true, "toppings": true, "select-payment": true,
	"card-scanned": true, "rbank-qr": true, "tippie-qr": true, "terminal-call": true,
	"cash": true, "processing": true, "payment-confirmed": true, "payment-error": true,
	"new-order": true, "order-sent": true, "idle-countdown": true,
}

func (s *Server) handlePosAudio(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSuffix(r.PathValue("key"), ".mp3")
	if !posAudioKeys[key] {
		http.NotFound(w, r)
		return
	}
	if s.requireSeller(w, r) == nil {
		return
	}

	path := filepath.Join(s.audioDir, key+".mp3")
	file, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Cache-Control", "private, max-age=60")
	http.ServeContent(w, r, key+".mp3", info.ModTime(), file)
}

var _ = errors.Is
var _ = store.ErrNotFound
