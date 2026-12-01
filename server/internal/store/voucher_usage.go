package store

import (
	"context"
	"errors"
	"time"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/jackc/pgx/v5"
)

// ErrVoucherUnavailable bedeutet, dass ein Versandgutschein-Code nicht (mehr)
// eingeloest werden kann: unbekannt, fremd, bereits benutzt, storniert oder
// abgelaufen.
var ErrVoucherUnavailable = errors.New("versandgutschein nicht verfuegbar")

type ActivationWithVoucher struct {
	model.Activation
	VoucherTitle      string              `db:"voucher_title"`
	ShopName          string              `db:"shop_name"`
	Benefit           string              `db:"benefit"`
	DiscountCents     *int                `db:"discount_cents"`
	VoucherIsActive   bool                `db:"voucher_is_active"`
	VoucherValidUntil model.NullTimestamp `db:"voucher_valid_until"`
}

const activationWithVoucherColumns = `a.id, a."voucherId" AS voucher_id, a."userId" AS user_id,
	a.code, a.status, a."activatedAt" AS activated_at, a."usedAt" AS used_at,
	a."createdAt" AS created_at, v.title AS voucher_title, v."shopName" AS shop_name,
	v.benefit, v."discountCents" AS discount_cents, v."isActive" AS voucher_is_active,
	v."validUntil" AS voucher_valid_until`

// GetActivationByCode laedt einen aktivierten Code inkl. Gutschein-Daten.
func (s *Store) GetActivationByCode(ctx context.Context, code string) (ActivationWithVoucher, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+activationWithVoucherColumns+`
		FROM "ShippingVoucherActivation" a
		JOIN "ShippingVoucher" v ON v.id = a."voucherId"
		WHERE a.code = $1`, code)
	if err != nil {
		return ActivationWithVoucher{}, err
	}
	defer rows.Close()
	record, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[ActivationWithVoucher])
	if errors.Is(err, pgx.ErrNoRows) {
		return ActivationWithVoucher{}, ErrNotFound
	}
	return record, err
}

// ListActivationsByCodes laedt mehrere Aktivierungen auf einmal (Admin-Liste).
func (s *Store) ListActivationsByCodes(ctx context.Context, codes []string) (map[string]ActivationWithVoucher, error) {
	out := make(map[string]ActivationWithVoucher, len(codes))
	if len(codes) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+activationWithVoucherColumns+`
		FROM "ShippingVoucherActivation" a
		JOIN "ShippingVoucher" v ON v.id = a."voucherId"
		WHERE a.code = ANY($1)`, codes)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[ActivationWithVoucher])
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		out[record.Code] = record
	}
	return out, nil
}

// MarkActivationUsed markiert einen aktiven Code als eingeloest. false bedeutet,
// dass der Code nicht dem Nutzer gehoert oder nicht mehr aktiv war.
func (s *Store) MarkActivationUsed(ctx context.Context, code, userID string) (bool, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE "ShippingVoucherActivation"
		SET status = 'USED', "usedAt" = now()
		WHERE code = $1 AND "userId" = $2 AND status = 'ACTIVE'`, code, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// CancelActivationByCode gibt das durch einen Code belegte Shop-Limit wieder
// frei (Status CANCELLED zaehlt nicht mehr gegen maxUses). Auch noch aktive
// Codes werden storniert, damit alte Bestellungen ohne USED-Markierung das
// Limit nicht dauerhaft blockieren.
func (s *Store) CancelActivationByCode(ctx context.Context, code, userID string) (bool, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE "ShippingVoucherActivation"
		SET status = 'CANCELLED', "usedAt" = NULL
		WHERE code = $1 AND "userId" = $2 AND status IN ('ACTIVE', 'USED')`, code, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// CreateThirdPartyOrderWithVoucher legt die Bestellung an und markiert den Code
// in derselben Transaktion als eingeloest, damit Limit und Bestellung nicht
// auseinanderlaufen.
func (s *Store) CreateThirdPartyOrderWithVoucher(
	ctx context.Context,
	userID, productURL, shopName, shopHost string,
	favicon *string,
	note *string,
	voucherCode string,
) (model.ThirdPartyOrder, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.ThirdPartyOrder{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var activationID, status string
	var voucherActive bool
	var validUntil model.NullTimestamp
	err = tx.QueryRow(ctx, `
		SELECT a.id, a.status, v."isActive", v."validUntil"
		FROM "ShippingVoucherActivation" a
		JOIN "ShippingVoucher" v ON v.id = a."voucherId"
		WHERE a.code = $1 AND a."userId" = $2
		FOR UPDATE OF a`, voucherCode, userID).Scan(&activationID, &status, &voucherActive, &validUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ThirdPartyOrder{}, ErrVoucherUnavailable
	}
	if err != nil {
		return model.ThirdPartyOrder{}, err
	}
	if status != "ACTIVE" || !voucherActive ||
		(validUntil.Valid && validUntil.Time.Before(time.Now())) {
		return model.ThirdPartyOrder{}, ErrVoucherUnavailable
	}

	rows, err := tx.Query(ctx, `
		INSERT INTO "ThirdPartyOrder" AS t (id, "userId", "productUrl", "shopName", "shopHost", "shopFaviconUrl", "customerNote", status, "createdAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'REQUESTED', now(), now())
		RETURNING `+thirdPartyColumns,
		newID(), userID, productURL, shopName, shopHost, favicon, note)
	if err != nil {
		return model.ThirdPartyOrder{}, err
	}
	order, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.ThirdPartyOrder])
	rows.Close()
	if err != nil {
		return model.ThirdPartyOrder{}, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE "ShippingVoucherActivation"
		SET status = 'USED', "usedAt" = now()
		WHERE id = $1`, activationID); err != nil {
		return model.ThirdPartyOrder{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return model.ThirdPartyOrder{}, err
	}
	return order, nil
}
