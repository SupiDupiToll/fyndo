package store

import (
	"context"
	"errors"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/jackc/pgx/v5"
)

const giftCardColumns = `id, code, "amountCents" AS amount_cents, "remainingBalance" AS remaining_balance,
	"buyerId" AS buyer_id, "buyerEmail" AS buyer_email, message, status, "paymentToken" AS payment_token,
	"createdAt" AS created_at, "activatedAt" AS activated_at`

func (s *Store) CreateGiftCard(ctx context.Context, buyerID, buyerEmail string, amountCents int, message *string) (model.GiftCard, error) {
	rows, err := s.pool.Query(ctx, `
		INSERT INTO "GiftCard" (id, "amountCents", "remainingBalance", "buyerId", "buyerEmail", message, status)
		VALUES ($1, $2, $2, $3, $4, $5, 'PENDING')
		RETURNING `+giftCardColumns,
		newID(), amountCents, buyerID, buyerEmail, message)
	if err != nil {
		return model.GiftCard{}, err
	}
	defer rows.Close()
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.GiftCard])
}

func (s *Store) GetGiftCardByCode(ctx context.Context, code string) (model.GiftCard, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+giftCardColumns+` FROM "GiftCard" WHERE code = $1`, code)
	if err != nil {
		return model.GiftCard{}, err
	}
	defer rows.Close()
	card, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.GiftCard])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.GiftCard{}, ErrNotFound
	}
	return card, err
}

func (s *Store) GetGiftCard(ctx context.Context, id string) (model.GiftCard, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+giftCardColumns+` FROM "GiftCard" WHERE id = $1`, id)
	if err != nil {
		return model.GiftCard{}, err
	}
	defer rows.Close()
	card, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.GiftCard])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.GiftCard{}, ErrNotFound
	}
	return card, err
}

func (s *Store) SetGiftCardToken(ctx context.Context, id, token string) error {
	_, err := s.pool.Exec(ctx, `UPDATE "GiftCard" SET "paymentToken" = $2 WHERE id = $1`, id, token)
	return err
}

// ActivateGiftCard setzt einen PENDING-Gutschein auf ACTIVE und liefert die Trefferzahl.
func (s *Store) ActivateGiftCard(ctx context.Context, id, code string) (int, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE "GiftCard" SET status = 'ACTIVE', code = $2, "activatedAt" = now()
		WHERE id = $1 AND status = 'PENDING'`, id, code)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

var ErrGiftCardUnavailable = errors.New("gift card unavailable")

// DecrementGiftCard debit a gift card atomically and only when it is active and
// has enough balance. Concurrent redemptions cannot drive the balance negative.
func (s *Store) DecrementGiftCard(ctx context.Context, code string, cents int) error {
	if cents <= 0 {
		return nil
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE "GiftCard" SET "remainingBalance" = "remainingBalance" - $2
		 WHERE code = $1 AND status = 'ACTIVE' AND "remainingBalance" >= $2`, code, cents)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrGiftCardUnavailable
	}
	return nil
}

// RefundGiftCard restores a previously reserved/debited amount (for failed
// checkouts or cancelled orders).
func (s *Store) RefundGiftCard(ctx context.Context, code string, cents int) error {
	if cents <= 0 {
		return nil
	}
	_, err := s.pool.Exec(ctx,
		`UPDATE "GiftCard" SET "remainingBalance" = "remainingBalance" + $2 WHERE code = $1`, code, cents)
	return err
}
