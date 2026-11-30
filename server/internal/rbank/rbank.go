// Package rbank bildet src/lib/rbank.ts ab.
package rbank

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Config struct {
	APIURL         string
	MerchantID     string
	MerchantSecret string
	EmbedKey       string
}

type Client struct {
	cfg  Config
	http *http.Client
}

func New(cfg Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: 20 * time.Second}}
}

type CreatePaymentArgs struct {
	Amount      int               `json:"amount"`
	Description string            `json:"description"`
	RedirectURL string            `json:"redirectUrl"`
	CancelURL   string            `json:"cancelUrl"`
	Metadata    map[string]string `json:"metadata"`
}

type CreatePaymentResult struct {
	Token      string `json:"token"`
	PaymentURL string `json:"paymentUrl"`
	ExpiresAt  string `json:"expiresAt"`
}

type VerifyResult struct {
	Status     string            `json:"status"`
	Amount     int               `json:"amount"`
	Currency   string            `json:"currency"`
	PaidAt     *string           `json:"paidAt"`
	CustomerID string            `json:"customerId"`
	Metadata   map[string]string `json:"metadata"`
}

func (c *Client) credentials() string {
	return c.cfg.MerchantID + ":" + c.cfg.MerchantSecret
}

func (c *Client) CreatePayment(ctx context.Context, args CreatePaymentArgs) (CreatePaymentResult, error) {
	body, err := json.Marshal(args)
	if err != nil {
		return CreatePaymentResult{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.APIURL+"/api/pay/create", bytes.NewReader(body))
	if err != nil {
		return CreatePaymentResult{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+c.credentials())

	response, err := c.http.Do(request)
	if err != nil {
		return CreatePaymentResult{}, err
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusUnauthorized:
		return CreatePaymentResult{}, fmt.Errorf("RBank Merchant-Anmeldedaten sind ungültig. Bitte RBANK_MERCHANT_ID und RBANK_MERCHANT_SECRET prüfen.")
	case http.StatusForbidden:
		return CreatePaymentResult{}, fmt.Errorf("RBank lehnt die Redirect-URL ab. Bitte APP_URL und die erlaubten Redirect-Origins prüfen.")
	}
	if response.StatusCode >= 300 {
		return CreatePaymentResult{}, fmt.Errorf("Zahlungsdienst konnte nicht gestartet werden. (RBank %d)", response.StatusCode)
	}

	var result CreatePaymentResult
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return CreatePaymentResult{}, err
	}
	return result, nil
}

func (c *Client) VerifyPayment(ctx context.Context, token string) (VerifyResult, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.cfg.APIURL+"/api/pay/verify/"+url.PathEscape(token), nil)
	if err != nil {
		return VerifyResult{}, err
	}
	request.Header.Set("Authorization", "Bearer "+c.credentials())

	response, err := c.http.Do(request)
	if err != nil {
		return VerifyResult{}, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return VerifyResult{}, fmt.Errorf("Zahlungsverifikation fehlgeschlagen. (RBank %d)", response.StatusCode)
	}

	var result VerifyResult
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return VerifyResult{}, err
	}
	return result, nil
}

func (c *Client) EmbedCheckoutURL(token string) string {
	return c.cfg.APIURL + "/embed/pay/" + url.PathEscape(token) + "?key=" + url.QueryEscape(c.cfg.EmbedKey)
}

func (c *Client) CheckoutURL(token string) string {
	return c.cfg.APIURL + "/pay/" + url.PathEscape(token)
}

type PayoutError struct {
	Message string
	Status  int
}

func (e *PayoutError) Error() string { return e.Message }

type CreatePayoutArgs struct {
	Amount         int               `json:"amount"`
	Currency       string            `json:"currency,omitempty"`
	CustomerID     string            `json:"customerId,omitempty"`
	Email          string            `json:"email,omitempty"`
	Description    string            `json:"description,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	IdempotencyKey string            `json:"idempotencyKey,omitempty"`
}

type CreatePayoutResult struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func (c *Client) CreatePayout(ctx context.Context, args CreatePayoutArgs) (CreatePayoutResult, error) {
	body, err := json.Marshal(args)
	if err != nil {
		return CreatePayoutResult{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.APIURL+"/api/payouts", bytes.NewReader(body))
	if err != nil {
		return CreatePayoutResult{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+c.credentials())

	response, err := c.http.Do(request)
	if err != nil {
		return CreatePayoutResult{}, err
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusUnauthorized:
		return CreatePayoutResult{}, &PayoutError{Status: 401, Message: "RBank Merchant-Anmeldedaten sind ungültig. Bitte RBANK_MERCHANT_ID und RBANK_MERCHANT_SECRET prüfen."}
	case http.StatusBadRequest:
		return CreatePayoutResult{}, &PayoutError{Status: 400, Message: "Die Auszahlung ist ungültig (z. B. Auszahlung auf das eigene Konto)."}
	case http.StatusNotFound:
		return CreatePayoutResult{}, &PayoutError{Status: 404, Message: "Der Empfänger wurde bei RBank nicht gefunden. Bitte prüfen, ob die E-Mail-Adresse mit einem RBank-Konto verknüpft ist."}
	case http.StatusUnprocessableEntity:
		return CreatePayoutResult{}, &PayoutError{Status: 422, Message: "Die Auszahlung konnte nicht ausgeführt werden: Kein Besitzer-Konto zugewiesen oder nicht genügend Deckung auf dem Besitzer-Konto."}
	}
	if response.StatusCode >= 300 {
		raw, _ := io.ReadAll(response.Body)
		return CreatePayoutResult{}, &PayoutError{Status: response.StatusCode, Message: fmt.Sprintf("Auszahlung fehlgeschlagen. (RBank %d) %s", response.StatusCode, string(raw))}
	}

	var result CreatePayoutResult
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return CreatePayoutResult{}, err
	}
	return result, nil
}
