package store

import (
	"context"
	"errors"
	"time"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/jackc/pgx/v5"
)

const voucherColumns = `id, title, description, "merchantId" AS merchant_id, "shopName" AS shop_name,
	"shopDomain" AS shop_domain, "logoUrl" AS logo_url, benefit, "discountCents" AS discount_cents,
	"maxUses" AS max_uses, "perUserLimit" AS per_user_limit, "validUntil" AS valid_until,
	"isActive" AS is_active, "createdAt" AS created_at, "updatedAt" AS updated_at`

type voucherWithCount struct {
	model.ShippingVoucher
	ActivationCount int `db:"activation_count"`
}

// GetVoucherWithCount laedt einen Gutschein inkl. Gesamtzahl der Aktivierungen.
func (s *Store) GetVoucherWithCount(ctx context.Context, id string) (model.ShippingVoucher, int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+voucherColumns+`,
		       (SELECT count(*) FROM "ShippingVoucherActivation" a
		        WHERE a."voucherId" = v.id AND a.status <> 'CANCELLED')::int AS activation_count
		FROM "ShippingVoucher" v WHERE v.id = $1`, id)
	if err != nil {
		return model.ShippingVoucher{}, 0, err
	}
	defer rows.Close()
	record, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[voucherWithCount])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ShippingVoucher{}, 0, ErrNotFound
	}
	if err != nil {
		return model.ShippingVoucher{}, 0, err
	}
	return record.ShippingVoucher, record.ActivationCount, nil
}

func (s *Store) CountUserActivations(ctx context.Context, voucherID, userID string) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*)::int FROM "ShippingVoucherActivation"
		WHERE "voucherId" = $1 AND "userId" = $2 AND status = 'ACTIVE'`, voucherID, userID).Scan(&count)
	return count, err
}

func (s *Store) ActivationCodeExists(ctx context.Context, code string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM "ShippingVoucherActivation" WHERE code = $1)`, code).Scan(&exists)
	return exists, err
}

var ErrVoucherExpired = errors.New("voucher expired")

// ActivateVoucherAtomic locks the voucher row and checks all limits inside one
// transaction, so concurrent requests cannot exceed maxUses or perUserLimit.
func (s *Store) ActivateVoucherAtomic(ctx context.Context, voucherID, userID, code string) (model.Activation, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.Activation{}, err
	}
	defer tx.Rollback(ctx)

	var isActive bool
	var maxUses *int
	var perUserLimit int
	var validUntil *time.Time
	err = tx.QueryRow(ctx, `
		SELECT "isActive", "maxUses", "perUserLimit", "validUntil"
		FROM "ShippingVoucher" WHERE id = $1 FOR UPDATE`, voucherID).
		Scan(&isActive, &maxUses, &perUserLimit, &validUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Activation{}, ErrNotFound
	}
	if err != nil {
		return model.Activation{}, err
	}
	if !isActive {
		return model.Activation{}, ErrNotFound
	}
	if validUntil != nil && validUntil.Before(time.Now()) {
		return model.Activation{}, ErrVoucherExpired
	}
	if maxUses != nil {
		var total int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)::int FROM "ShippingVoucherActivation"
			WHERE "voucherId" = $1 AND status <> 'CANCELLED'`, voucherID).Scan(&total); err != nil {
			return model.Activation{}, err
		}
		if total >= *maxUses {
			return model.Activation{}, ErrVoucherUnavailable
		}
	}
	if perUserLimit > 0 {
		var mine int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)::int FROM "ShippingVoucherActivation"
			WHERE "voucherId" = $1 AND "userId" = $2 AND status = 'ACTIVE'`, voucherID, userID).Scan(&mine); err != nil {
			return model.Activation{}, err
		}
		if mine >= perUserLimit {
			return model.Activation{}, ErrVoucherUnavailable
		}
	}

	rows, err := tx.Query(ctx, `
		INSERT INTO "ShippingVoucherActivation" (id, "voucherId", "userId", code)
		VALUES ($1, $2, $3, $4)
		RETURNING id, "voucherId" AS voucher_id, "userId" AS user_id, code, status,
		          "activatedAt" AS activated_at, "usedAt" AS used_at, "createdAt" AS created_at`,
		newID(), voucherID, userID, code)
	if err != nil {
		return model.Activation{}, err
	}
	activation, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.Activation])
	rows.Close()
	if err != nil {
		return model.Activation{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return model.Activation{}, err
	}
	return activation, nil
}

func (s *Store) CreateActivation(ctx context.Context, voucherID, userID, code string) (model.Activation, error) {
	rows, err := s.pool.Query(ctx, `
		INSERT INTO "ShippingVoucherActivation" (id, "voucherId", "userId", code)
		VALUES ($1, $2, $3, $4)
		RETURNING id, "voucherId" AS voucher_id, "userId" AS user_id, code, status,
		          "activatedAt" AS activated_at, "usedAt" AS used_at, "createdAt" AS created_at`,
		newID(), voucherID, userID, code)
	if err != nil {
		return model.Activation{}, err
	}
	defer rows.Close()
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.Activation])
}

// AdminVoucherEntry ist ein Gutschein inkl. Aktivierungen fuer die Admin-Liste.
type AdminVoucherEntry struct {
	model.ShippingVoucher
	ActivationCount int                  `json:"-" db:"activation_count"`
	Activations     []AdminActivationRow `json:"activations"`
	Count           CountActivations     `json:"_count"`
}

// CountActivations bildet die Prisma-Relation `_count.activations` ab.
type CountActivations struct {
	Activations int `json:"activations"`
}

type AdminActivationRow struct {
	model.Activation
	UserDisplayName string   `db:"user_display_name"`
	UserEmail       string   `db:"user_email"`
	User            *UserRef `json:"user"`
}

type UserRef struct {
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
}

func (s *Store) ListVouchersAdmin(ctx context.Context) ([]AdminVoucherEntry, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+voucherColumns+`,
		(SELECT count(*) FROM "ShippingVoucherActivation" a
		 WHERE a."voucherId" = v.id AND a.status <> 'CANCELLED')::int AS activation_count
		FROM "ShippingVoucher" v ORDER BY v."createdAt" DESC`)
	if err != nil {
		return nil, err
	}
	vouchers, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[voucherWithCount])
	rows.Close()
	if err != nil {
		return nil, err
	}

	activationRows, err := s.pool.Query(ctx, `
		SELECT a.id, a."voucherId" AS voucher_id, a."userId" AS user_id, a.code, a.status,
		       a."activatedAt" AS activated_at, a."usedAt" AS used_at, a."createdAt" AS created_at,
		       u."displayName" AS user_display_name, u.email AS user_email
		FROM "ShippingVoucherActivation" a
		JOIN "User" u ON u.id = a."userId"
		ORDER BY a."activatedAt" DESC`)
	if err != nil {
		return nil, err
	}
	defer activationRows.Close()
	activations, err := pgx.CollectRows(activationRows, pgx.RowToStructByNameLax[AdminActivationRow])
	if err != nil {
		return nil, err
	}

	byVoucher := make(map[string][]AdminActivationRow, len(activations))
	for _, activation := range activations {
		byVoucher[activation.VoucherID] = append(byVoucher[activation.VoucherID], activation)
	}

	out := make([]AdminVoucherEntry, 0, len(vouchers))
	for _, voucher := range vouchers {
		entry := AdminVoucherEntry{
			ShippingVoucher: voucher.ShippingVoucher,
			ActivationCount: voucher.ActivationCount,
			Activations:     byVoucher[voucher.ID],
			Count:           CountActivations{Activations: voucher.ActivationCount},
		}
		if entry.Activations == nil {
			entry.Activations = []AdminActivationRow{}
		}
		for index := range entry.Activations {
			entry.Activations[index].User = &UserRef{
				DisplayName: entry.Activations[index].UserDisplayName,
				Email:       entry.Activations[index].UserEmail,
			}
		}
		out = append(out, entry)
	}
	return out, nil
}

type VoucherInput struct {
	Title         string
	Description   *string
	MerchantID    *int
	ShopName      string
	ShopDomain    *string
	LogoURL       *string
	Benefit       string
	DiscountCents *int
	MaxUses       *int
	PerUserLimit  int
	ValidUntil    *model.Timestamp
	IsActive      bool
}

func (s *Store) CreateVoucher(ctx context.Context, in VoucherInput) (model.ShippingVoucher, error) {
	var validUntil any
	if in.ValidUntil != nil {
		validUntil = in.ValidUntil.Time
	}
	rows, err := s.pool.Query(ctx, `
		INSERT INTO "ShippingVoucher" (
			id, title, description, "merchantId", "shopName", "shopDomain", "logoUrl", benefit,
			"discountCents", "maxUses", "perUserLimit", "validUntil", "isActive", "updatedAt"
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,now())
		RETURNING `+voucherColumns,
		newID(), in.Title, in.Description, in.MerchantID, in.ShopName, in.ShopDomain, in.LogoURL, in.Benefit,
		in.DiscountCents, in.MaxUses, in.PerUserLimit, validUntil, in.IsActive)
	if err != nil {
		return model.ShippingVoucher{}, err
	}
	defer rows.Close()
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.ShippingVoucher])
}

func (s *Store) UpdateVoucher(ctx context.Context, id string, in VoucherInput) (model.ShippingVoucher, error) {
	var validUntil any
	if in.ValidUntil != nil {
		validUntil = in.ValidUntil.Time
	}
	rows, err := s.pool.Query(ctx, `
		UPDATE "ShippingVoucher" SET
			title = $2, description = $3, "merchantId" = $4, "shopName" = $5, "shopDomain" = $6,
			"logoUrl" = $7, benefit = $8, "discountCents" = $9, "maxUses" = $10,
			"perUserLimit" = $11, "validUntil" = $12, "isActive" = $13, "updatedAt" = now()
		WHERE id = $1
		RETURNING `+voucherColumns,
		id, in.Title, in.Description, in.MerchantID, in.ShopName, in.ShopDomain, in.LogoURL, in.Benefit,
		in.DiscountCents, in.MaxUses, in.PerUserLimit, validUntil, in.IsActive)
	if err != nil {
		return model.ShippingVoucher{}, err
	}
	defer rows.Close()
	voucher, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.ShippingVoucher])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ShippingVoucher{}, ErrNotFound
	}
	return voucher, err
}

func (s *Store) DeleteVoucher(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM "ShippingVoucher" WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
