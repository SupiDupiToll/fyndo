// Package variants liest die JSON-Varianten eines Produkts.
package variants

import (
	"encoding/json"
	"math"
	"strings"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
)

type Variant struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PriceCents int    `json:"priceCents"`
}

type rawVariant struct {
	ID         any `json:"id"`
	Name       any `json:"name"`
	PriceCents any `json:"priceCents"`
}

// Parse bildet `parseVariants` nach: ungueltige Eintraege werden verworfen,
// ein leeres Ergebnis wird zu nil.
func Parse(raw model.JSON) []Variant {
	if len(raw) == 0 {
		return nil
	}
	var entries []rawVariant
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil
	}

	out := make([]Variant, 0, len(entries))
	for _, entry := range entries {
		id := asString(entry.ID)
		name := strings.TrimSpace(asString(entry.Name))
		price, ok := asNumber(entry.PriceCents)
		if id == "" || name == "" || !ok || price < 0 || math.IsInf(price, 0) || math.IsNaN(price) {
			continue
		}
		out = append(out, Variant{ID: id, Name: name, PriceCents: int(math.Round(price))})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Find liefert die Variante mit der ID oder nil.
func Find(raw model.JSON, id string) *Variant {
	if id == "" {
		return nil
	}
	for _, variant := range Parse(raw) {
		if variant.ID == id {
			found := variant
			return &found
		}
	}
	return nil
}

func asString(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

func asNumber(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case json.Number:
		parsed, err := typed.Float64()
		return parsed, err == nil
	default:
		return 0, false
	}
}
