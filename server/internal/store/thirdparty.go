package store

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/jackc/pgx/v5"
)

const thirdPartyColumns = `t.id, t."userId" AS user_id, t."productUrl" AS product_url, t."shopName" AS shop_name,
	t."shopHost" AS shop_host, t."shopFaviconUrl" AS shop_favicon_url, t."customerNote" AS customer_note,
	t."amountCents" AS amount_cents, t."paymentToken" AS payment_token, t."adminNote" AS admin_note,
	t."giftCardCodeUsed" AS gift_card_code_used, t."giftCardDeduction" AS gift_card_deduction,
	t.status, t."notificationSentAt" AS notification_sent_at, t."quotedAt" AS quoted_at,
	t."orderedAt" AS ordered_at, t."fulfilledAt" AS fulfilled_at, t."createdAt" AS created_at,
	t."updatedAt" AS updated_at`

func (s *Store) CreateThirdPartyOrder(ctx context.Context, userID, productURL, shopName, shopHost string, favicon *string, note *string) (model.ThirdPartyOrder, error) {
	rows, err := s.pool.Query(ctx, `
		INSERT INTO "ThirdPartyOrder" AS t (id, "userId", "productUrl", "shopName", "shopHost", "shopFaviconUrl", "customerNote", status, "createdAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'REQUESTED', now(), now())
		RETURNING `+thirdPartyColumns,
		newID(), userID, productURL, shopName, shopHost, favicon, note)
	if err != nil {
		return model.ThirdPartyOrder{}, err
	}
	defer rows.Close()
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.ThirdPartyOrder])
}

// ListThirdPartyOrders liefert alle Vorgaenge inkl. Nutzer (Admin).
func (s *Store) ListThirdPartyOrders(ctx context.Context) ([]model.ThirdPartyOrder, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+thirdPartyColumns+`, u."displayName" AS user_display_name, u.email AS user_email, u."stackUserId" AS user_stack_user_id
		FROM "ThirdPartyOrder" t
		JOIN "User" u ON u.id = t."userId"
		ORDER BY t."createdAt" DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type row struct {
		model.ThirdPartyOrder
		UserDisplayName string `db:"user_display_name"`
		UserEmail       string `db:"user_email"`
		UserStackUserID string `db:"user_stack_user_id"`
	}
	records, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[row])
	if err != nil {
		return nil, err
	}

	out := make([]model.ThirdPartyOrder, 0, len(records))
	for _, record := range records {
		order := record.ThirdPartyOrder
		order.User = &model.ThirdPartyUser{
			DisplayName: record.UserDisplayName,
			Email:       record.UserEmail,
			StackUserID: record.UserStackUserID,
		}
		out = append(out, order)
	}
	return out, nil
}

func (s *Store) GetThirdPartyOrder(ctx context.Context, id string) (model.ThirdPartyOrder, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+thirdPartyColumns+` FROM "ThirdPartyOrder" t WHERE t.id = $1`, id)
	if err != nil {
		return model.ThirdPartyOrder{}, err
	}
	defer rows.Close()
	order, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.ThirdPartyOrder])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ThirdPartyOrder{}, ErrNotFound
	}
	return order, err
}

// GetThirdPartyOrderWithUser laedt einen Vorgang inkl. Nutzerdaten.
func (s *Store) GetThirdPartyOrderWithUser(ctx context.Context, id string) (model.ThirdPartyOrder, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+thirdPartyColumns+`, u."displayName" AS user_display_name, u.email AS user_email, u."stackUserId" AS user_stack_user_id
		FROM "ThirdPartyOrder" t
		JOIN "User" u ON u.id = t."userId"
		WHERE t.id = $1`, id)
	if err != nil {
		return model.ThirdPartyOrder{}, err
	}
	defer rows.Close()

	type row struct {
		model.ThirdPartyOrder
		UserDisplayName string `db:"user_display_name"`
		UserEmail       string `db:"user_email"`
		UserStackUserID string `db:"user_stack_user_id"`
	}
	record, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[row])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ThirdPartyOrder{}, ErrNotFound
	}
	if err != nil {
		return model.ThirdPartyOrder{}, err
	}
	order := record.ThirdPartyOrder
	order.User = &model.ThirdPartyUser{
		DisplayName: record.UserDisplayName,
		Email:       record.UserEmail,
		StackUserID: record.UserStackUserID,
	}
	return order, nil
}

func (s *Store) ListThirdPartyOrdersForUser(ctx context.Context, userID string) ([]model.ThirdPartyOrder, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+thirdPartyColumns+` FROM "ThirdPartyOrder" t
		WHERE t."userId" = $1 ORDER BY t."createdAt" DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.ThirdPartyOrder])
}

// UpdateThirdPartyOrder schreibt die Admin-Aenderungen (whitelisted).
func (s *Store) UpdateThirdPartyOrder(ctx context.Context, id string, patch map[string]any) (model.ThirdPartyOrder, error) {
	set := make([]string, 0, len(patch)+1)
	args := make([]any, 0, len(patch)+2)
	index := 1
	for column, value := range patch {
		quoted, ok := thirdPartyPatchColumns[column]
		if !ok {
			return model.ThirdPartyOrder{}, errors.New("unbekannte spalte " + column)
		}
		set = append(set, quoted+" = $"+strconv.Itoa(index))
		args = append(args, value)
		index++
	}
	set = append(set, `"updatedAt" = now()`)
	args = append(args, id)

	query := `UPDATE "ThirdPartyOrder" t SET ` + strings.Join(set, ", ") + ` WHERE t.id = $` + strconv.Itoa(index) + ` RETURNING ` + thirdPartyColumns
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return model.ThirdPartyOrder{}, err
	}
	defer rows.Close()
	order, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.ThirdPartyOrder])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ThirdPartyOrder{}, ErrNotFound
	}
	return order, err
}

var ErrOrderConflict = errors.New("order conflict")

// PayThirdPartyOrderWithGiftCard debits the gift card and marks the order paid
// in one database transaction, guarded against concurrent requests.
func (s *Store) PayThirdPartyOrderWithGiftCard(ctx context.Context, orderID, userID, code string, deduction int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE "GiftCard" SET "remainingBalance" = "remainingBalance" - $2
		WHERE code = $1 AND status = 'ACTIVE' AND "remainingBalance" >= $2`,
		code, deduction)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrGiftCardUnavailable
	}

	tag, err = tx.Exec(ctx, `
		UPDATE "ThirdPartyOrder"
		SET status = 'ORDERED', "orderedAt" = now(), "giftCardCodeUsed" = $2,
		    "giftCardDeduction" = $3, "updatedAt" = now()
		WHERE id = $1 AND "userId" = $4 AND status = 'QUOTED'`,
		orderID, code, deduction, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrOrderConflict
	}
	return tx.Commit(ctx)
}

// MarkThirdPartyOrderOrdered setzt QUOTED -> ORDERED (Completion-Flow).
func (s *Store) MarkThirdPartyOrderOrdered(ctx context.Context, id, paymentToken string) (int, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE "ThirdPartyOrder" SET status = 'ORDERED', "orderedAt" = now(), "updatedAt" = now()
		WHERE id = $1 AND status = 'QUOTED' AND "paymentToken" = $2`, id, paymentToken)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

var thirdPartyPatchColumns = map[string]string{
	"amountCents":        `"amountCents"`,
	"adminNote":          `"adminNote"`,
	"status":             `status`,
	"quotedAt":           `"quotedAt"`,
	"orderedAt":          `"orderedAt"`,
	"fulfilledAt":        `"fulfilledAt"`,
	"paymentToken":       `"paymentToken"`,
	"giftCardCodeUsed":   `"giftCardCodeUsed"`,
	"giftCardDeduction":  `"giftCardDeduction"`,
	"notificationSentAt": `"notificationSentAt"`,
}
