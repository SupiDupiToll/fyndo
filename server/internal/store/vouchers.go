package store

import (
	"context"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/jackc/pgx/v5"
)

type voucherRow struct {
	model.ShippingVoucher
	ActivationCount int `db:"activation_count"`
}

// ListVouchers bildet GET /api/shipping-vouchers ab. `userID` ist leer, wenn
// niemand eingeloggt ist.
func (s *Store) ListVouchers(ctx context.Context, userID string) (model.VoucherResponse, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT v.id, v.title, v.description, v."merchantId" AS merchant_id,
		       v."shopName" AS shop_name, v."shopDomain" AS shop_domain, v."logoUrl" AS logo_url,
		       v.benefit, v."discountCents" AS discount_cents, v."maxUses" AS max_uses,
		       v."perUserLimit" AS per_user_limit, v."validUntil" AS valid_until,
		       v."isActive" AS is_active, v."createdAt" AS created_at, v."updatedAt" AS updated_at,
		       (SELECT count(*) FROM "ShippingVoucherActivation" a
		        WHERE a."voucherId" = v.id AND a.status <> 'CANCELLED')::int AS activation_count
		FROM "ShippingVoucher" v
		WHERE v."isActive" = true AND (v."validUntil" IS NULL OR v."validUntil" >= now())
		ORDER BY v."createdAt" DESC`)
	if err != nil {
		return model.VoucherResponse{}, err
	}
	defer rows.Close()

	vouchers, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[voucherRow])
	if err != nil {
		return model.VoucherResponse{}, err
	}

	myActivations := make([]model.Activation, 0)
	if userID != "" {
		rows, err = s.pool.Query(ctx, `
			SELECT id, "voucherId" AS voucher_id, "userId" AS user_id, code, status,
			       "activatedAt" AS activated_at, "usedAt" AS used_at, "createdAt" AS created_at
			FROM "ShippingVoucherActivation"
			WHERE "userId" = $1
			ORDER BY "activatedAt" DESC`, userID)
		if err != nil {
			return model.VoucherResponse{}, err
		}
		myActivations, err = pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.Activation])
		rows.Close()
		if err != nil {
			return model.VoucherResponse{}, err
		}
	}

	byVoucher := make(map[string][]model.Activation, len(myActivations))
	for _, activation := range myActivations {
		byVoucher[activation.VoucherID] = append(byVoucher[activation.VoucherID], activation)
	}

	items := make([]model.VoucherItem, 0, len(vouchers))
	for _, voucher := range vouchers {
		mine := byVoucher[voucher.ID]

		// Nur aktive Codes zaehlen gegen das Nutzer-Limit. Sobald ein Code
		// eingeloest (USED) oder storniert (CANCELLED) ist, darf derselbe
		// Nutzer wieder einen neuen Code aktivieren.
		activeForUser := 0
		for _, candidate := range mine {
			if candidate.Status == "ACTIVE" {
				activeForUser++
			}
		}

		var remainingUses *int
		if voucher.MaxUses != nil {
			remaining := *voucher.MaxUses - voucher.ActivationCount
			if remaining < 0 {
				remaining = 0
			}
			remainingUses = &remaining
		}
		userLimitReached := voucher.PerUserLimit > 0 && activeForUser >= voucher.PerUserLimit
		soldOut := remainingUses != nil && *remainingUses <= 0

		// Aktiv vor eingeloest; stornierte Codes werden gar nicht angezeigt.
		var activation *model.Activation
		for index := range mine {
			if mine[index].Status == "ACTIVE" {
				activation = &mine[index]
				break
			}
		}
		if activation == nil {
			for index := range mine {
				if mine[index].Status == "USED" {
					activation = &mine[index]
					break
				}
			}
		}

		items = append(items, model.VoucherItem{
			ID:                voucher.ID,
			Title:             voucher.Title,
			Description:       voucher.Description,
			MerchantID:        voucher.MerchantID,
			ShopName:          voucher.ShopName,
			ShopDomain:        voucher.ShopDomain,
			LogoURL:           voucher.LogoURL,
			Benefit:           voucher.Benefit,
			DiscountCents:     voucher.DiscountCents,
			MaxUses:           voucher.MaxUses,
			PerUserLimit:      voucher.PerUserLimit,
			ValidUntil:        voucher.ValidUntil,
			RemainingUses:     remainingUses,
			CanActivate:       !soldOut && !userLimitReached,
			SoldOut:           soldOut,
			UserLimitReached:  userLimitReached,
			MyActivationCount: activeForUser,
			Activation:        activation,
		})
	}

	return model.VoucherResponse{Items: items, SignedIn: userID != ""}, nil
}
