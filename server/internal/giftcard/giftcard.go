// Package giftcard erzeugt und normalisiert Geschenkgutschein-Codes.
package giftcard

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

// Format bildet `formatGiftCardCode` nach.
func Format(code string) string {
	var cleaned strings.Builder
	for _, r := range strings.ToUpper(code) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			cleaned.WriteRune(r)
		}
	}
	value := cleaned.String()
	if len(value) == 12 {
		return "FYNDO-" + value[:4] + "-" + value[4:8] + "-" + value[8:12]
	}
	if len(value) == 8 {
		return "FYNDO-" + value[:4] + "-" + value[4:8]
	}
	return strings.ToUpper(code)
}

// Generate erzeugt einen neuen Code im Format FYNDO-XXXX-XXXX-XXXX (48 Bit).
func Generate() string {
	var raw [6]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic("zufallsquelle nicht verfuegbar: " + err.Error())
	}
	value := strings.ToUpper(hex.EncodeToString(raw[:])) // 12 Hex-Zeichen
	return "FYNDO-" + value[:4] + "-" + value[4:8] + "-" + value[8:12]
}
