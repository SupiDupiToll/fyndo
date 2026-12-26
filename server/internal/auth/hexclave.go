// Package auth verifiziert Hexclave-Zugriffstoken (ES256-JWT) lokal gegen die
// JWKS des Projekts. Kein Node, kein Roundtrip pro Request.
package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Claims struct {
	Subject      string
	Email        string
	Name         string
	IsAnonymous  bool
	IsRestricted bool
	ExpiresAt    time.Time
}

type Verifier struct {
	projectID string
	issuer    string
	jwksURL   string
	client    *http.Client

	mu          sync.RWMutex
	keys        map[string]*ecdsa.PublicKey
	fetchedAt   time.Time
	lastAttempt time.Time
	refreshMu   sync.Mutex
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}

type jwtPayload struct {
	Sub          string          `json:"sub"`
	Iss          string          `json:"iss"`
	Aud          json.RawMessage `json:"aud"`
	Exp          int64           `json:"exp"`
	Email        string          `json:"email"`
	Name         string          `json:"name"`
	DisplayName  string          `json:"display_name"`
	IsAnonymous  bool            `json:"is_anonymous"`
	IsRestricted bool            `json:"is_restricted"`
}

type jwksDocument struct {
	Keys []jwk `json:"keys"`
}

type jwk struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	Kid string `json:"kid"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

func NewVerifier(projectID string) *Verifier {
	issuer := "https://api.hexclave.com/api/v1/projects/" + projectID
	return &Verifier{
		projectID: projectID,
		issuer:    issuer,
		jwksURL:   issuer + "/.well-known/jwks.json",
		client:    &http.Client{Timeout: 5 * time.Second},
	}
}

// TokenFromRequest liest das Token aus den unterstuetzten Headern.
// Der Header ist der dokumentierte Weg fuer Nicht-JS-Backends; das Cookie des
// Next-SDK wird bewusst nicht geparst.
func TokenFromRequest(r *http.Request) string {
	for _, header := range []string{"X-Hexclave-Access-Token", "X-Stack-Access-Token"} {
		if value := strings.TrimSpace(r.Header.Get(header)); value != "" {
			return value
		}
	}
	raw := strings.TrimSpace(r.Header.Get("Authorization"))
	raw = strings.TrimPrefix(raw, "Bearer ")
	raw = strings.TrimPrefix(raw, "stackauth_")
	return strings.TrimSpace(raw)
}

func (v *Verifier) Verify(token string) (Claims, error) {
	if token == "" {
		return Claims{}, errors.New("kein token")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, errors.New("token hat kein jwt-format")
	}

	headerBytes, err := decodeSegment(parts[0])
	if err != nil {
		return Claims{}, fmt.Errorf("header: %w", err)
	}
	var header jwtHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return Claims{}, fmt.Errorf("header: %w", err)
	}
	if header.Alg != "ES256" {
		return Claims{}, fmt.Errorf("unerwarteter algorithmus %q", header.Alg)
	}

	key, err := v.key(header.Kid)
	if err != nil {
		return Claims{}, err
	}

	signature, err := decodeSegment(parts[2])
	if err != nil {
		return Claims{}, fmt.Errorf("signatur: %w", err)
	}
	if len(signature) != 64 {
		return Claims{}, errors.New("signatur hat falsche laenge")
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r := new(big.Int).SetBytes(signature[:32])
	s := new(big.Int).SetBytes(signature[32:])
	if !ecdsa.Verify(key, digest[:], r, s) {
		return Claims{}, errors.New("signatur ungueltig")
	}

	payloadBytes, err := decodeSegment(parts[1])
	if err != nil {
		return Claims{}, fmt.Errorf("payload: %w", err)
	}
	var payload jwtPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return Claims{}, fmt.Errorf("payload: %w", err)
	}

	if payload.Iss != v.issuer {
		return Claims{}, fmt.Errorf("falscher issuer %q", payload.Iss)
	}
	if !audienceMatches(payload.Aud, v.projectID) {
		return Claims{}, errors.New("falsche audience")
	}
	expires := time.Unix(payload.Exp, 0)
	if payload.Exp == 0 || time.Now().After(expires) {
		return Claims{}, errors.New("token abgelaufen")
	}
	if payload.IsRestricted {
		return Claims{}, errors.New("nutzer ist eingeschraenkt")
	}
	if payload.Sub == "" {
		return Claims{}, errors.New("token ohne sub")
	}

	name := payload.Name
	if name == "" {
		name = payload.DisplayName
	}
	return Claims{
		Subject:      payload.Sub,
		Email:        payload.Email,
		Name:         name,
		IsAnonymous:  payload.IsAnonymous,
		IsRestricted: payload.IsRestricted,
		ExpiresAt:    expires,
	}, nil
}

func (v *Verifier) key(kid string) (*ecdsa.PublicKey, error) {
	v.mu.RLock()
	key, ok := v.keys[kid]
	stale := time.Since(v.fetchedAt) > time.Hour
	lastAttempt := v.lastAttempt
	v.mu.RUnlock()
	if ok && !stale {
		return key, nil
	}

	// Unbekannte kids und haeufige Fehlversuche duerfen keine JWKS-Abfrage
	// pro Request ausloesen (Schutz vor Ressourcen-Erschoepfung).
	cooldown := 30 * time.Second
	if ok {
		cooldown = 5 * time.Second
	}
	if !lastAttempt.IsZero() && time.Since(lastAttempt) < cooldown {
		if ok {
			return key, nil
		}
		return nil, fmt.Errorf("jwks-abfrage abgekuehlt fuer kid %q", kid)
	}

	if err := v.refresh(); err != nil {
		if ok {
			return key, nil // alter Schluessel ist besser als gar keiner
		}
		return nil, err
	}

	v.mu.RLock()
	defer v.mu.RUnlock()
	key, ok = v.keys[kid]
	if !ok {
		return nil, fmt.Errorf("kein passender schluessel fuer kid %q", kid)
	}
	return key, nil
}

func (v *Verifier) refresh() error {
	v.refreshMu.Lock()
	defer v.refreshMu.Unlock()
	v.mu.Lock()
	v.lastAttempt = time.Now()
	v.mu.Unlock()

	response, err := v.client.Get(v.jwksURL)
	if err != nil {
		return fmt.Errorf("jwks: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks: status %d", response.StatusCode)
	}

	var document jwksDocument
	if err := json.NewDecoder(response.Body).Decode(&document); err != nil {
		return fmt.Errorf("jwks: %w", err)
	}

	keys := make(map[string]*ecdsa.PublicKey, len(document.Keys))
	for _, key := range document.Keys {
		if key.Kty != "EC" || key.Crv != "P-256" {
			continue
		}
		x, err := decodeSegment(key.X)
		if err != nil {
			continue
		}
		y, err := decodeSegment(key.Y)
		if err != nil {
			continue
		}
		keys[key.Kid] = &ecdsa.PublicKey{
			Curve: elliptic.P256(),
			X:     new(big.Int).SetBytes(x),
			Y:     new(big.Int).SetBytes(y),
		}
	}
	if len(keys) == 0 {
		return errors.New("jwks: keine passenden schluessel")
	}

	v.mu.Lock()
	v.keys = keys
	v.fetchedAt = time.Now()
	v.mu.Unlock()
	return nil
}

func decodeSegment(segment string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(segment, "="))
}

func audienceMatches(raw json.RawMessage, projectID string) bool {
	if len(raw) == 0 {
		return false
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		return single == projectID
	}
	var many []string
	if err := json.Unmarshal(raw, &many); err == nil {
		for _, value := range many {
			if value == projectID {
				return true
			}
		}
	}
	return false
}
