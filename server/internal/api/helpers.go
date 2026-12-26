package api

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SupiDupiToll/fyndo/server/internal/format"
	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/SupiDupiToll/fyndo/server/internal/possettings"
	"github.com/SupiDupiToll/fyndo/server/internal/store"
)

// readJSON liest den Body; bei leerem Body wird `target` nicht veraendert.
func readJSON(r *http.Request, target any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}
	return json.Unmarshal(body, target)
}

func stringValue(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	default:
		return ""
	}
}

func intValue(value any) (int, bool) {
	switch typed := value.(type) {
	case float64:
		if typed != float64(int(typed)) {
			return 0, false
		}
		return int(typed), true
	case int:
		return typed, true
	case string:
		var parsed float64
		if err := json.Unmarshal([]byte(typed), &parsed); err != nil {
			return 0, false
		}
		if parsed != float64(int(parsed)) {
			return 0, false
		}
		return int(parsed), true
	default:
		return 0, false
	}
}

func nullableString(value any) *string {
	text := stringValue(value)
	if text == "" {
		return nil
	}
	return &text
}

func nullableInt(value any) (*int, bool) {
	if value == nil {
		return nil, true
	}
	if text, ok := value.(string); ok && strings.TrimSpace(text) == "" {
		return nil, true
	}
	parsed, ok := intValue(value)
	if !ok {
		return nil, false
	}
	return &parsed, true
}

func boolValue(value any) bool {
	typed, ok := value.(bool)
	return ok && typed
}

// isDemoUser bildet `isDemoUser` aus src/lib/demo.ts nach.
func (s *Server) isDemoUser(user *store.User) bool {
	if user == nil || user.Email == "" {
		return false
	}
	email := strings.ToLower(strings.TrimSpace(user.Email))
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 {
		return false
	}
	local := email[:at]
	domain := email[at+1:]
	return strings.HasSuffix(local, "-demo") || domain == s.cfg.DemoEmailDomain
}

const adminCodeIterations = 120000

// hashAdminCodeLegacy ist das alte Format (Pepper + SHA-256) und wird nur noch
// zur Pruefung bestehender Hashes verwendet.
func hashAdminCodeLegacy(input string) string {
	sum := sha256.Sum256([]byte("fyndo::pos::admin::v1::" + input))
	return hex.EncodeToString(sum[:])
}

func pbkdf2SHA256(password, salt []byte, iterations, keyLen int) []byte {
	blocks := (keyLen + sha256.Size - 1) / sha256.Size
	out := make([]byte, 0, blocks*sha256.Size)
	for block := 1; block <= blocks; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iterations; i++ {
			mac.Reset()
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

// hashAdminCode erzeugt einen gesalzenen PBKDF2-Hash des POS-Admin-Codes.
func hashAdminCode(input string) string {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		panic("zufallsquelle nicht verfuegbar: " + err.Error())
	}
	derived := pbkdf2SHA256([]byte(input), salt, adminCodeIterations, 32)
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", adminCodeIterations, hex.EncodeToString(salt), hex.EncodeToString(derived))
}

// verifyAdminCode prueft sowohl neue PBKDF2-Hashes als auch alte Legacy-Hashes.
func verifyAdminCode(input, stored string) bool {
	if strings.HasPrefix(stored, "pbkdf2-sha256$") {
		parts := strings.Split(stored, "$")
		if len(parts) != 4 {
			return false
		}
		iterations, err := strconv.Atoi(parts[1])
		if err != nil || iterations < 10000 || iterations > 2000000 {
			return false
		}
		salt, err := hex.DecodeString(parts[2])
		if err != nil {
			return false
		}
		derived := pbkdf2SHA256([]byte(input), salt, iterations, 32)
		return subtle.ConstantTimeCompare(derived, mustHex(parts[3])) == 1
	}
	return safeEqual(hashAdminCodeLegacy(input), stored)
}

func mustHex(value string) []byte {
	decoded, err := hex.DecodeString(value)
	if err != nil {
		return nil
	}
	return decoded
}

func safeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// rateLimiter ist ein einfacher In-Memory-Limiter pro Schluessel (IP, Vendor).
type rateLimiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{hits: make(map[string][]time.Time)}
}

func (l *rateLimiter) allow(key string, limit int, window time.Duration) bool {
	now := time.Now()
	cutoff := now.Add(-window)
	l.mu.Lock()
	defer l.mu.Unlock()
	recent := l.hits[key][:0]
	for _, stamp := range l.hits[key] {
		if stamp.After(cutoff) {
			recent = append(recent, stamp)
		}
	}
	if len(recent) >= limit {
		l.hits[key] = recent
		return false
	}
	l.hits[key] = append(recent, now)
	if len(l.hits) > 10000 {
		for k := range l.hits {
			if k != key {
				delete(l.hits, k)
				break
			}
		}
	}
	return true
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

// posStaffAuthorized akzeptiert eine angemeldete Verkaeufer-Sitzung oder den
// korrekten POS-Admin-Code im Header X-POS-Admin-Code (vom entsperrten Kiosk).
func (s *Server) posStaffAuthorized(r *http.Request, sellerID string) bool {
	user := s.currentUser(r)
	if user != nil && (user.Role == "SUPER_ADMIN" || user.Role == "SELLER") {
		if user.Role == "SUPER_ADMIN" || user.ID == sellerID {
			return true
		}
	}
	code := strings.TrimSpace(r.Header.Get("X-POS-Admin-Code"))
	if code == "" || sellerID == "" {
		return false
	}
	seller, err := s.store.GetUser(r.Context(), sellerID)
	if err != nil {
		return false
	}
	settings := possettings.Parse(rawJSON(seller.PosSettings))
	if !settings.AdminEnabled || settings.AdminCodeHash == "" {
		return false
	}
	return verifyAdminCode(code, settings.AdminCodeHash)
}

func euro(cents int) string { return format.Euro(cents) }

func toJSON(value any) model.JSON {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return model.JSON(encoded)
}

var errUnauthorized = errors.New("UNAUTHORIZED")
var errForbidden = errors.New("FORBIDDEN")

// randomToken erzeugt einen kurzen zufaelligen Hex-Token (z. B. fuer Varianten-IDs).
func randomToken(bytes int) string {
	raw := make([]byte, bytes)
	if _, err := rand.Read(raw); err != nil {
		panic("zufallsquelle nicht verfuegbar: " + err.Error())
	}
	return hex.EncodeToString(raw)
}

// randomUUID erzeugt eine RFC-4122-v4-UUID (wie `crypto.randomUUID()`).
func randomUUID() string {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		panic("zufallsquelle nicht verfuegbar: " + err.Error())
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	hexValue := hex.EncodeToString(raw)
	return hexValue[0:8] + "-" + hexValue[8:12] + "-" + hexValue[12:16] + "-" +
		hexValue[16:20] + "-" + hexValue[20:32]
}

func itoa(value int) string { return strconv.Itoa(value) }

func containsString(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

// marshalNoEscape kodiert JSON ohne HTML-Escaping (wie JSON.stringify).
func marshalNoEscape(payload any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(payload); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buffer.Bytes(), "\n"), nil
}

// rawJSON dekodiert einen jsonb-Inhalt fuer possettings.Parse.
func rawJSON(raw model.JSON) any {
	if len(raw) == 0 {
		return nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil
	}
	return value
}

// buildTippieURL bildet `buildTippieUrl` aus src/lib/pos.ts nach.
func buildTippieURL(base string, amountCents int, reference string) string {
	if amountCents < 0 {
		amountCents = 0
	}
	target := base + strconv.Itoa(amountCents)
	if reference != "" {
		target += "?reference=" + url.QueryEscape(reference)
	}
	return target
}
