// Package format enthaelt die Formatierungen, die die API-Texte braucht.
package format

import (
	"fmt"
	"strings"
)

// Euro bildet `Intl.NumberFormat("de-DE", { currency: "EUR" })` nach:
// 150 -> "1,50 €" (mit geschuetztem Leerzeichen wie im Original).
func Euro(cents int) string {
	negative := cents < 0
	if negative {
		cents = -cents
	}
	whole := cents / 100
	frac := cents % 100
	out := fmt.Sprintf("%d,%02d\u00a0€", whole, frac)
	if negative {
		out = "-" + out
	}
	return out
}

// MaskEmail bildet `maskEmail` aus der Next-App nach.
func MaskEmail(email string) string {
	runes := []rune(email)
	if len(runes) <= 5 {
		return email
	}
	return string(runes[:5]) + "..."
}

// Upper trimmt und schreibt in Grossbuchstaben (fuer Zahlungsarten).
func Upper(value string) string { return strings.ToUpper(strings.TrimSpace(value)) }
