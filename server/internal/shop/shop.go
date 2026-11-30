// Package shop enthaelt die Gutschein-Berechnungen aus src/lib/shop.ts.
package shop

import (
	"encoding/json"
	"math"
	"strconv"

	"github.com/SupiDupiToll/fyndo/server/internal/format"
	"github.com/SupiDupiToll/fyndo/server/internal/model"
)

const DefaultVoucherStepCents = 100

// VoucherAmounts bildet `getVoucherAmounts` nach.
func VoucherAmounts(product model.Product) []int {
	if product.VoucherMode != nil && *product.VoucherMode == "FIXED" {
		amounts := []int{}
		for _, value := range decodeIntArray(product.VoucherAmounts) {
			if !contains(amounts, value) {
				amounts = append(amounts, value)
			}
		}
		return amounts
	}

	if product.VoucherMinCents == nil || product.VoucherMaxCents == nil {
		return nil
	}
	step := DefaultVoucherStepCents
	if product.VoucherStepCents != nil {
		step = *product.VoucherStepCents
	}
	if step <= 0 {
		return nil
	}

	amounts := []int{}
	for current := *product.VoucherMinCents; current <= *product.VoucherMaxCents; current += step {
		amounts = append(amounts, current)
	}
	return amounts
}

// DiscountAmountForConfig bildet `getVoucherDiscountAmountForConfig` nach.
func DiscountAmountForConfig(faceValueCents int, discountType string, discountValue float64) int {
	if discountType == "PERCENT" {
		if math.IsNaN(discountValue) || discountValue <= 0 || discountValue >= 100 {
			return 0
		}
		return int(math.Max(math.Round(float64(faceValueCents)*discountValue/100), 0))
	}
	if discountValue > 0 && discountValue == math.Trunc(discountValue) {
		return int(discountValue)
	}
	return 0
}

// PaymentAmount bildet `getVoucherPaymentAmount` nach.
func PaymentAmount(faceValueCents int, product model.Product) int {
	discount := DiscountAmountForConfig(faceValueCents, DiscountType(product), DiscountValue(product))
	return int(math.Max(float64(faceValueCents-discount), 1))
}

func DiscountType(product model.Product) string {
	if product.VoucherDiscountType != nil && *product.VoucherDiscountType != "" {
		return *product.VoucherDiscountType
	}
	return "FIXED"
}

func DiscountValue(product model.Product) float64 {
	if product.VoucherDiscountValue != nil {
		return *product.VoucherDiscountValue
	}
	return 10
}

// SavingsLabel bildet `getVoucherSavingsLabel` nach (nil = kein Rabatt).
func SavingsLabel(faceValueCents int, product model.Product) *string {
	discountType := DiscountType(product)
	discountValue := DiscountValue(product)
	discount := DiscountAmountForConfig(faceValueCents, discountType, discountValue)
	if discount <= 0 {
		return nil
	}
	var label string
	if discountType == "PERCENT" {
		label = "spare " + trimFloat(discountValue) + "% = " + format.Euro(discount)
	} else {
		label = "spare " + format.Euro(discount)
	}
	return &label
}

func decodeIntArray(raw model.JSON) []int {
	if len(raw) == 0 {
		return nil
	}
	var values []any
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil
	}
	out := make([]int, 0, len(values))
	for _, value := range values {
		switch typed := value.(type) {
		case float64:
			if typed == math.Trunc(typed) {
				out = append(out, int(typed))
			}
		}
	}
	return out
}

func contains(values []int, needle int) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

func trimFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}
