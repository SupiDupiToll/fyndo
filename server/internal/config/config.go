// Package config liest die Laufzeitkonfiguration aus Umgebungsvariablen.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Addr              string
	DatabaseURL       string
	HexclaveProjectID string
	HexclaveSecretKey string
	AdminEmails       map[string]bool
	AllowedOrigins    []string

	AppURL          string
	NtfyWebhookURL  string
	TippiePayBase   string
	PosAudioDir     string
	RbankAPIURL     string
	RbankMerchantID string
	RbankSecret     string
	RbankEmbedKey   string
	DemoEmailDomain string
}

// Load liest die Konfiguration. Es werden bewusst dieselben Variablennamen wie
// bei der bisherigen Next.js-App unterstuetzt, damit im Betrieb nichts doppelt
// gepflegt werden muss.
func Load() (Config, error) {
	cfg := Config{
		Addr:              resolveAddr(),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		HexclaveProjectID: firstNonEmpty(os.Getenv("HEXCLAVE_PROJECT_ID"), os.Getenv("NEXT_PUBLIC_HEXCLAVE_PROJECT_ID")),
		HexclaveSecretKey: os.Getenv("HEXCLAVE_SECRET_SERVER_KEY"),
		AdminEmails:       splitSet(firstNonEmpty(os.Getenv("HEXCLAVE_ADMIN_EMAILS"), os.Getenv("NEXT_PUBLIC_ADMIN_EMAIL"))),
		AllowedOrigins:    splitList(firstNonEmpty(os.Getenv("CORS_ORIGINS"), "https://fyndo.sdtoll.de,http://localhost:3000")),

		AppURL:          firstNonEmpty(os.Getenv("APP_URL"), "http://localhost:3000"),
		NtfyWebhookURL:  os.Getenv("NTFY_WEBHOOK_URL"),
		TippiePayBase:   firstNonEmpty(os.Getenv("TIPPIE_PAY_BASE"), "https://pay.tippie.de/business-pay/3763235/EUR/"),
		PosAudioDir:     firstNonEmpty(os.Getenv("POS_AUDIO_DIR"), "assets/pos-audio"),
		RbankAPIURL:     firstNonEmpty(os.Getenv("RBANK_API_URL"), "https://rbank.sdtoll.de"),
		RbankMerchantID: os.Getenv("RBANK_MERCHANT_ID"),
		RbankSecret:     os.Getenv("RBANK_MERCHANT_SECRET"),
		RbankEmbedKey:   os.Getenv("RBANK_EMBED_CHECKOUT_KEY"),
		DemoEmailDomain: firstNonEmpty(os.Getenv("DEMO_EMAIL_DOMAIN"), "rundishop.sdtoll.de"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL fehlt")
	}
	if cfg.HexclaveProjectID == "" {
		return Config{}, errors.New("HEXCLAVE_PROJECT_ID fehlt")
	}
	return cfg, nil
}

func (c Config) IsAdminEmail(email string) bool {
	return c.AdminEmails[strings.ToLower(strings.TrimSpace(email))]
}

func (c Config) OriginAllowed(origin string) bool {
	if origin == "" {
		return false
	}
	for _, allowed := range c.AllowedOrigins {
		if allowed == "*" || strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}

func (c Config) String() string {
	return fmt.Sprintf("addr=%s project=%s origins=%v", c.Addr, c.HexclaveProjectID, c.AllowedOrigins)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func splitList(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func splitSet(raw string) map[string]bool {
	set := make(map[string]bool)
	for _, value := range splitList(raw) {
		set[strings.ToLower(value)] = true
	}
	return set
}

// resolveAddr baut die Listen-Adresse. Standard ist 127.0.0.1, damit die API
// nur ueber den Cloudflare-Tunnel erreichbar ist und nicht im lokalen Netz.
// `PORT` darf auch eine komplette Adresse ("127.0.0.1:9000") enthalten.
func resolveAddr() string {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8081"
	}
	if strings.Contains(port, ":") {
		return port
	}
	host := firstNonEmpty(os.Getenv("HOST"), "127.0.0.1")
	if strings.HasPrefix(port, ":") {
		port = strings.TrimPrefix(port, ":")
	}
	return host + ":" + port
}
