// Package notify bildet src/lib/ntfy.ts ab (Push via ntfy-Webhook).
package notify

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/SupiDupiToll/fyndo/server/internal/format"
)

type Client struct {
	WebhookURL string
	HTTP       *http.Client
}

func New(webhookURL string) *Client {
	return &Client{WebhookURL: webhookURL, HTTP: &http.Client{Timeout: 8 * time.Second}}
}

func (c *Client) post(ctx context.Context, title, tags, body string) error {
	if c == nil || c.WebhookURL == "" {
		return nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.WebhookURL, strings.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Title", title)
	request.Header.Set("Priority", "default")
	request.Header.Set("Tags", tags)
	response, err := c.HTTP.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("NTFY_FAILED_%d", response.StatusCode)
	}
	return nil
}

func (c *Client) ThirdPartyOrder(ctx context.Context, buyerEmail, productURL, shopName, shopHost, customerNote string) error {
	parts := []string{
		format.MaskEmail(buyerEmail) + " hat eine Drittshop-Bestellung angefragt",
		"Shop: " + shopName + " (" + shopHost + ")",
		"Link: " + productURL,
	}
	if customerNote != "" {
		parts = append(parts, "Hinweis: "+customerNote)
	}
	return c.post(ctx, "Neue Drittshop-Bestellung", "shopping_bags", strings.Join(parts, "\n"))
}

type PosItem struct {
	ProductName   string
	ContainerName *string
	AmountCents   int
}

var posMethodLabels = map[string]string{
	"RBANK":     "RBank",
	"TIPPIE":    "QR (PayPal/Apple Pay/Karte)",
	"TERMINAL":  "Kartenterminal",
	"CASH":      "Bar",
	"GUTSCHEIN": "Fyndo-Gutschein",
}

func (c *Client) PosOrder(ctx context.Context, sellerName string, items []PosItem, totalCents int, method string) error {
	label := posMethodLabels[method]
	if label == "" {
		label = method
	}
	lines := []string{
		"POS-Bestellung bei " + sellerName,
		"Zahlungsart: " + label,
	}
	for _, item := range items {
		prefix := ""
		if item.ContainerName != nil && *item.ContainerName != "" {
			prefix = "[" + *item.ContainerName + "] "
		}
		lines = append(lines, prefix+item.ProductName+": "+format.Euro(item.AmountCents))
	}
	lines = append(lines, "Summe: "+format.Euro(totalCents))
	return c.post(ctx, "POS-Bestellung bezahlt", "shopping_bags", strings.Join(lines, "\n"))
}

// OrderPaid meldet eine bezahlte Shop-Bestellung.
func (c *Client) OrderPaid(ctx context.Context, buyerEmail, productName string, amountCents int, voucherFaceValueCents *int, sellerName *string) error {
	parts := []string{format.MaskEmail(buyerEmail) + " hat bestellt: " + productName}
	if voucherFaceValueCents != nil {
		savings := *voucherFaceValueCents - amountCents
		if savings < 0 {
			savings = 0
		}
		parts = append(parts, "Gutscheinwert: "+format.Euro(*voucherFaceValueCents)+
			" | gespart: "+format.Euro(savings)+" | bezahlt: "+format.Euro(amountCents))
	} else {
		parts = append(parts, "Betrag: "+format.Euro(amountCents))
	}
	if sellerName != nil && *sellerName != "" {
		parts = append(parts, "Verkäufer: "+*sellerName)
	}
	return c.post(ctx, "Neue bezahlte Bestellung", "shopping_bags", strings.Join(parts, "\n"))
}

// GiftCard meldet den Kauf eines Geschenkgutscheins.
func (c *Client) GiftCard(ctx context.Context, displayName, email string, amountCents int, code string, message *string) error {
	lines := []string{
		displayName + " (" + email + ") hat einen Geschenkgutschein gekauft:",
		"Betrag: " + format.Euro(amountCents),
		"Code: " + code,
	}
	if message != nil && *message != "" {
		lines = append(lines, "Nachricht: "+*message)
	}
	return c.post(ctx, "Geschenkgutschein gekauft", "gift", strings.Join(lines, "\n"))
}

// ThirdPartyOrderPaid meldet eine bezahlte Drittshop-Bestellung.
func (c *Client) ThirdPartyOrderPaid(ctx context.Context, buyerEmail, productURL, shopName, shopHost string, amountCents int) error {
	lines := []string{
		format.MaskEmail(buyerEmail) + " hat die Drittshop-Bestellung bezahlt",
		"Shop: " + shopName + " (" + shopHost + ")",
		"Link: " + productURL,
		"Betrag: " + format.Euro(amountCents),
	}
	return c.post(ctx, "Drittshop bezahlt", "money_with_wings", strings.Join(lines, "\n"))
}
