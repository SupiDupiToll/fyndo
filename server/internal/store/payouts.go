package store

import (
	"context"
	"errors"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/jackc/pgx/v5"
)

const payoutColumns = `id, "sellerId" AS seller_id, "amountCents" AS amount_cents, "feeCents" AS fee_cents,
	note, "idempotencyKey" AS idempotency_key, status, "rbankPayoutId" AS rbank_payout_id, error,
	"createdAt" AS created_at, "completedAt" AS completed_at`

// CreatePendingPayout legt eine offene Auszahlung an; der partielle
// Unique-Index verhindert eine zweite offene Auszahlung pro Verkaeufer.
func (s *Store) CreatePendingPayout(ctx context.Context, sellerID string, amountCents, feeCents int, note, idempotencyKey string) (model.Payout, error) {
	var noteValue any
	if note != "" {
		noteValue = note
	}
	rows, err := s.pool.Query(ctx, `
		INSERT INTO "Payout" (id, "sellerId", "amountCents", "feeCents", note, "idempotencyKey", status, "createdAt")
		VALUES ($1, $2, $3, $4, $5, $6, 'PENDING', now())
		ON CONFLICT ("sellerId") WHERE status = 'PENDING' DO NOTHING
		RETURNING `+payoutColumns,
		newID(), sellerID, amountCents, feeCents, noteValue, idempotencyKey)
	if err != nil {
		return model.Payout{}, err
	}
	defer rows.Close()

	payout, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.Payout])
	if err == nil {
		return payout, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Payout{}, err
	}
	return s.FindPendingPayout(ctx, sellerID)
}

func (s *Store) FindPendingPayout(ctx context.Context, sellerID string) (model.Payout, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+payoutColumns+` FROM "Payout"
		WHERE "sellerId" = $1 AND status = 'PENDING'
		ORDER BY "createdAt" DESC LIMIT 1`, sellerID)
	if err != nil {
		return model.Payout{}, err
	}
	defer rows.Close()
	payout, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.Payout])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Payout{}, ErrNotFound
	}
	return payout, err
}

// CompletePayout markiert die Auszahlung als erledigt und zieht den Saldo ab
// (ein Statement, damit beides atomar ist).
func (s *Store) CompletePayout(ctx context.Context, payoutID, sellerID, rbankPayoutID string) error {
	tag, err := s.pool.Exec(ctx, `
		WITH payout AS (
			UPDATE "Payout"
			SET status = 'COMPLETED', "rbankPayoutId" = $2, error = NULL, "completedAt" = now()
			WHERE id = $1 AND status = 'PENDING'
			RETURNING "amountCents", "feeCents"
		)
		UPDATE "User"
		SET "sellerBalanceCents" = "sellerBalanceCents" - (SELECT "amountCents" + "feeCents" FROM payout)
		WHERE id = $3 AND EXISTS (SELECT 1 FROM payout)`, payoutID, rbankPayoutID, sellerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("Auszahlung konnte nicht verbucht werden.")
	}
	return nil
}

func (s *Store) FailPayout(ctx context.Context, payoutID, message string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE "Payout" SET status = 'FAILED', error = $2 WHERE id = $1`, payoutID, message)
	return err
}
