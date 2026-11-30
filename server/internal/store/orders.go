package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/jackc/pgx/v5"
)

const orderColumns = `id, "userId" AS user_id, "productId" AS product_id, "amountCents" AS amount_cents,
	"voucherFaceValueCents" AS voucher_face_value_cents, "buyerName" AS buyer_name, "buyerEmail" AS buyer_email,
	"giftCardLink" AS gift_card_link, "giftCardCodeUsed" AS gift_card_code_used,
	"giftCardDeduction" AS gift_card_deduction, status, "paymentToken" AS payment_token,
	"paymentMethod" AS payment_method, "posGroupId" AS pos_group_id, "posConfirmToken" AS pos_confirm_token,
	"posOrderNumber" AS pos_order_number, "posCardId" AS pos_card_id, "variantId" AS variant_id,
	"variantName" AS variant_name, "posContainerId" AS pos_container_id,
	"posContainerName" AS pos_container_name, quantity, "notificationSentAt" AS notification_sent_at,
	"fulfilledAt" AS fulfilled_at, "createdAt" AS created_at, "updatedAt" AS updated_at`

const orderColumnsJoined = `o.id, o."userId" AS user_id, o."productId" AS product_id,
	o."amountCents" AS amount_cents, o."voucherFaceValueCents" AS voucher_face_value_cents,
	o."buyerName" AS buyer_name, o."buyerEmail" AS buyer_email, o."giftCardLink" AS gift_card_link,
	o."giftCardCodeUsed" AS gift_card_code_used, o."giftCardDeduction" AS gift_card_deduction,
	o.status, o."paymentToken" AS payment_token, o."paymentMethod" AS payment_method,
	o."posGroupId" AS pos_group_id, o."posConfirmToken" AS pos_confirm_token,
	o."posOrderNumber" AS pos_order_number, o."posCardId" AS pos_card_id, o."variantId" AS variant_id,
	o."variantName" AS variant_name, o."posContainerId" AS pos_container_id,
	o."posContainerName" AS pos_container_name, o.quantity,
	o."notificationSentAt" AS notification_sent_at, o."fulfilledAt" AS fulfilled_at,
	o."createdAt" AS created_at, o."updatedAt" AS updated_at,
	p.title AS product_title, p.price AS product_price, p."imageUrl" AS product_image_url,
	s.id AS seller_id, s."sellerName" AS seller_name, s."displayName" AS seller_display_name`

type NewOrder struct {
	UserID                *string
	ProductID             string
	AmountCents           int
	VoucherFaceValueCents *int
	BuyerName             string
	BuyerEmail            string
	GiftCardLink          *string
	GiftCardCodeUsed      *string
	GiftCardDeduction     *int
	Status                string
	PaymentToken          *string
	PaymentMethod         *string
	PosGroupID            *string
	PosConfirmToken       *string
	PosOrderNumber        *int
	PosCardID             *string
	VariantID             *string
	VariantName           *string
	PosContainerID        *string
	PosContainerName      *string
	Quantity              int
}

// CreateOrder fuegt eine Bestellung ein.
func (s *Store) CreateOrder(ctx context.Context, order NewOrder) (model.Order, error) {
	orders, err := s.CreateOrders(ctx, []NewOrder{order})
	if err != nil {
		return model.Order{}, err
	}
	if len(orders) == 0 {
		return model.Order{}, errors.New("bestellung nicht angelegt")
	}
	return orders[0], nil
}

// CreateOrders fuegt mehrere Bestellungen in einem Statement ein (atomar).
func (s *Store) CreateOrders(ctx context.Context, orders []NewOrder) ([]model.Order, error) {
	if len(orders) == 0 {
		return nil, nil
	}

	placeholders := make([]string, 0, len(orders))
	args := make([]any, 0, len(orders)*24)
	param := 1
	for _, order := range orders {
		quantity := order.Quantity
		if quantity <= 0 {
			quantity = 1
		}
		row := make([]string, 0, 24)
		for i := 0; i < 24; i++ {
			row = append(row, fmt.Sprintf("$%d", param))
			param++
		}
		placeholders = append(placeholders, "("+strings.Join(row, ",")+")")
		args = append(args,
			newID(), order.UserID, order.ProductID, order.AmountCents, order.VoucherFaceValueCents,
			order.BuyerName, order.BuyerEmail, order.GiftCardLink, order.GiftCardCodeUsed,
			order.GiftCardDeduction, order.Status, order.PaymentToken, order.PaymentMethod,
			order.PosGroupID, order.PosConfirmToken, order.PosOrderNumber, order.PosCardID,
			order.VariantID, order.VariantName, order.PosContainerID, order.PosContainerName,
			quantity, time.Now().UTC(), time.Now().UTC(),
		)
	}

	query := `INSERT INTO "Order" (
		id, "userId", "productId", "amountCents", "voucherFaceValueCents", "buyerName", "buyerEmail",
		"giftCardLink", "giftCardCodeUsed", "giftCardDeduction", status, "paymentToken", "paymentMethod",
		"posGroupId", "posConfirmToken", "posOrderNumber", "posCardId", "variantId", "variantName",
		"posContainerId", "posContainerName", quantity, "createdAt", "updatedAt"
	) VALUES ` + strings.Join(placeholders, ",") + ` RETURNING ` + orderColumns

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.Order])
}

// FindPendingOrder bildet `findFirst({ status: "PENDING", ... })` nach.
func (s *Store) FindPendingOrder(ctx context.Context, userID, productID string, amountCents int, variantID *string) (model.Order, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+orderColumns+` FROM "Order"
		WHERE "userId" = $1 AND "productId" = $2 AND status = 'PENDING'
		  AND "amountCents" = $3 AND "variantId" IS NOT DISTINCT FROM $4
		LIMIT 1`, userID, productID, amountCents, variantID)
	if err != nil {
		return model.Order{}, err
	}
	defer rows.Close()
	order, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.Order])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrNotFound
	}
	return order, err
}

func (s *Store) SetOrderPaymentToken(ctx context.Context, id, token string) error {
	_, err := s.pool.Exec(ctx, `UPDATE "Order" SET "paymentToken" = $2, "updatedAt" = now() WHERE id = $1`, id, token)
	return err
}

func (s *Store) SetGroupPaymentToken(ctx context.Context, groupID, token string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE "Order" SET "paymentToken" = $2, "updatedAt" = now() WHERE "posGroupId" = $1`, groupID, token)
	return err
}

func (s *Store) SetGroupPaymentMethod(ctx context.Context, groupID, confirmToken, method string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE "Order" SET "paymentMethod" = $3, "updatedAt" = now()
		WHERE "posGroupId" = $1 AND "posConfirmToken" = $2`, groupID, confirmToken, method)
	return err
}

// GetGroupOrders laedt alle Orders einer POS-Gruppe inkl. Produkt/Verkaeufer.
func (s *Store) GetGroupOrders(ctx context.Context, groupID, confirmToken string, statuses []string) ([]model.Order, error) {
	query := `SELECT ` + orderColumnsJoined + `
		FROM "Order" o
		JOIN "Product" p ON p.id = o."productId"
		JOIN "User" s ON s.id = p."sellerId"
		WHERE o."posGroupId" = $1 AND o."posConfirmToken" = $2`
	args := []any{groupID, confirmToken}
	if len(statuses) > 0 {
		query += ` AND o.status = ANY($3)`
		args = append(args, statuses)
	}
	query += ` ORDER BY o."createdAt" ASC`

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.Order])
}

func (s *Store) CancelGroup(ctx context.Context, groupID, confirmToken string) (int, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE "Order" SET status = 'CANCELLED', "updatedAt" = now()
		WHERE "posGroupId" = $1 AND "posConfirmToken" = $2 AND status = 'PENDING'`, groupID, confirmToken)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (s *Store) FulfillGroup(ctx context.Context, groupID, confirmToken string) (int, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE "Order" SET status = 'DONE', "fulfilledAt" = now(), "updatedAt" = now()
		WHERE "posGroupId" = $1 AND "posConfirmToken" = $2 AND status IN ('PAID','DONE')`, groupID, confirmToken)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// ClaimGroupPaid setzt PENDING-Orders auf PAID (nur wenn noch nicht benachrichtigt).
func (s *Store) ClaimGroupPaid(ctx context.Context, groupID, confirmToken, method string) (int, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE "Order" SET status = 'PAID', "paymentMethod" = $3, "notificationSentAt" = now(), "updatedAt" = now()
		WHERE "posGroupId" = $1 AND "posConfirmToken" = $2 AND status = 'PENDING' AND "notificationSentAt" IS NULL`,
		groupID, confirmToken, method)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (s *Store) MaxPosOrderNumber(ctx context.Context, sellerID string) (int, error) {
	var max *int
	err := s.pool.QueryRow(ctx, `
		SELECT max(o."posOrderNumber")
		FROM "Order" o
		JOIN "Product" p ON p.id = o."productId"
		WHERE p."sellerId" = $1 AND o."posOrderNumber" IS NOT NULL`, sellerID).Scan(&max)
	if err != nil {
		return 0, err
	}
	if max == nil {
		return 0, nil
	}
	return *max, nil
}

// ListPosOrders liefert die Orders fuer die Gruppen-Ansicht.
func (s *Store) ListPosOrders(ctx context.Context, sellerID string, statuses []string, since *time.Time, limit int) ([]model.Order, error) {
	query := `SELECT ` + orderColumnsJoined + `
		FROM "Order" o
		JOIN "Product" p ON p.id = o."productId"
		JOIN "User" s ON s.id = p."sellerId"
		WHERE o."posGroupId" IS NOT NULL`
	args := []any{}
	param := 1
	if sellerID != "" {
		query += fmt.Sprintf(` AND p."sellerId" = $%d`, param)
		args = append(args, sellerID)
		param++
	}
	if len(statuses) > 0 {
		query += fmt.Sprintf(` AND o.status = ANY($%d)`, param)
		args = append(args, statuses)
		param++
	}
	if since != nil {
		query += fmt.Sprintf(` AND o."updatedAt" > $%d`, param)
		args = append(args, *since)
		param++
	}
	query += fmt.Sprintf(` ORDER BY o."createdAt" DESC LIMIT $%d`, param)
	args = append(args, limit)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.Order])
}

// HasGroupUpdatesSince prueft guenstig, ob sich seit `since` etwas geaendert hat.
func (s *Store) HasGroupUpdatesSince(ctx context.Context, sellerID string, statuses []string, since time.Time) (bool, error) {
	query := `SELECT 1 FROM "Order" o JOIN "Product" p ON p.id = o."productId"
		WHERE o."posGroupId" IS NOT NULL AND o."updatedAt" > $1`
	args := []any{since}
	param := 2
	if sellerID != "" {
		query += fmt.Sprintf(` AND p."sellerId" = $%d`, param)
		args = append(args, sellerID)
		param++
	}
	if len(statuses) > 0 {
		query += fmt.Sprintf(` AND o.status = ANY($%d)`, param)
		args = append(args, statuses)
		param++
	}
	query += ` LIMIT 1`

	var one int
	err := s.pool.QueryRow(ctx, query, args...).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// ListUserOrders liefert die Bestellungen eines Kunden inkl. Produkt.
func (s *Store) ListUserOrders(ctx context.Context, userID string) ([]model.Order, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+orderColumnsJoined+`
		FROM "Order" o
		JOIN "Product" p ON p.id = o."productId"
		JOIN "User" s ON s.id = p."sellerId"
		WHERE o."userId" = $1
		ORDER BY o."createdAt" DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.Order])
}

// GetOrdersByIDs laedt Bestellungen (Completion-Flow), optional auf einen Nutzer begrenzt.
func (s *Store) GetOrdersByIDs(ctx context.Context, ids []string, userID string) ([]model.Order, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query := `SELECT ` + orderColumnsJoined + `
		FROM "Order" o
		JOIN "Product" p ON p.id = o."productId"
		JOIN "User" s ON s.id = p."sellerId"
		WHERE o.id = ANY($1)`
	args := []any{ids}
	if userID != "" {
		query += ` AND o."userId" = $2`
		args = append(args, userID)
	}
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.Order])
}

// MarkOrdersPaid setzt PENDING-Orders auf PAID und liefert die Anzahl.
func (s *Store) MarkOrdersPaid(ctx context.Context, ids []string) (int, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE "Order" SET status = 'PAID', "notificationSentAt" = now(), "updatedAt" = now()
		WHERE id = ANY($1) AND status = 'PENDING' AND "notificationSentAt" IS NULL`, ids)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// UpdateOrderTotals aktualisiert Betrag/Gutschein einer einzelnen Bestellung.
func (s *Store) UpdateOrderTotals(ctx context.Context, id string, patch map[string]any) error {
	set := make([]string, 0, len(patch)+1)
	args := make([]any, 0, len(patch)+2)
	index := 1
	for column, value := range patch {
		quoted, ok := orderPatchColumns[column]
		if !ok {
			return fmt.Errorf("unbekannte spalte %q", column)
		}
		set = append(set, fmt.Sprintf("%s = $%d", quoted, index))
		args = append(args, value)
		index++
	}
	set = append(set, `"updatedAt" = now()`)
	args = append(args, id)
	_, err := s.pool.Exec(ctx,
		`UPDATE "Order" SET `+strings.Join(set, ", ")+` WHERE id = $`+fmt.Sprintf("%d", index), args...)
	return err
}

var orderPatchColumns = map[string]string{
	"amountCents":       `"amountCents"`,
	"giftCardDeduction": `"giftCardDeduction"`,
	"giftCardCodeUsed":  `"giftCardCodeUsed"`,
}
