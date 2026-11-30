package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("nicht gefunden")

const productColumns = `
	p.id, p."sellerId" AS seller_id, p.title, p.description, p."imageUrl" AS image_url,
	p.price, p.kind, p."voucherMode" AS voucher_mode, p."voucherMinCents" AS voucher_min_cents,
	p."voucherMaxCents" AS voucher_max_cents, p."voucherStepCents" AS voucher_step_cents,
	p."voucherAmounts" AS voucher_amounts, p."voucherDiscountType" AS voucher_discount_type,
	p."voucherDiscountValue" AS voucher_discount_value, p."voucherNoticeText" AS voucher_notice_text,
	p."isActive" AS is_active, p."posVisible" AS pos_visible, p."posOnly" AS pos_only,
	p.variants, p."isContainer" AS is_container, p."isTopping" AS is_topping,
	p."createdAt" AS created_at, p."updatedAt" AS updated_at,
	s."sellerName" AS seller_name, s."displayName" AS seller_display_name`

// ListProducts entspricht GET /api/products (aktiv, nicht POS-only, optional Suche).
func (s *Store) ListProducts(ctx context.Context, search string) ([]model.Product, error) {
	query := `
		SELECT ` + productColumns + `
		FROM "Product" p
		JOIN "User" s ON s.id = p."sellerId"
		WHERE p."isActive" = true AND p."posOnly" = false`
	args := []any{}
	if search != "" {
		query += ` AND p.title ILIKE $1`
		args = append(args, "%"+search+"%")
	}
	query += ` ORDER BY p."createdAt" DESC`

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.ProductRow])
	if err != nil {
		return nil, err
	}
	products := make([]model.Product, 0, len(records))
	for _, record := range records {
		products = append(products, record.ToProduct())
	}
	return products, nil
}

// GetProduct entspricht GET /api/products/[id].
func (s *Store) GetProduct(ctx context.Context, id string) (model.Product, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+productColumns+`
		FROM "Product" p
		JOIN "User" s ON s.id = p."sellerId"
		WHERE p.id = $1`, id)
	if err != nil {
		return model.Product{}, err
	}
	defer rows.Close()

	record, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.ProductRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Product{}, ErrNotFound
		}
		return model.Product{}, err
	}
	return record.ToProduct(), nil
}

type ProductInput struct {
	SellerID             string
	Title                string
	Description          string
	ImageURL             *string
	Price                int
	Kind                 string
	VariantJSON          model.JSON
	PosOnly              bool
	PosVisible           bool
	IsContainer          bool
	IsTopping            bool
	VoucherMode          *string
	VoucherMinCents      *int
	VoucherMaxCents      *int
	VoucherStepCents     *int
	VoucherAmounts       model.JSON
	VoucherDiscountType  *string
	VoucherDiscountValue *float64
	VoucherNoticeText    *string
}

func (s *Store) CreateProduct(ctx context.Context, in ProductInput) (model.Product, error) {
	var variants any
	if len(in.VariantJSON) > 0 {
		variants = string(in.VariantJSON)
	}
	var amounts any
	if len(in.VoucherAmounts) > 0 {
		amounts = string(in.VoucherAmounts)
	}

	rows, err := s.pool.Query(ctx, `
		WITH inserted AS (
			INSERT INTO "Product" (
				id, "sellerId", title, description, "imageUrl", price, kind, variants,
				"posOnly", "posVisible", "isContainer", "isTopping",
				"voucherMode", "voucherMinCents", "voucherMaxCents", "voucherStepCents",
				"voucherAmounts", "voucherDiscountType", "voucherDiscountValue", "voucherNoticeText",
				"isActive", "updatedAt"
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,true,now())
			RETURNING *
		)
		SELECT `+productColumns+`
		FROM inserted p
		JOIN "User" s ON s.id = p."sellerId"`,
		newID(), in.SellerID, in.Title, in.Description, in.ImageURL, in.Price, in.Kind, variants,
		in.PosOnly, in.PosVisible, in.IsContainer, in.IsTopping,
		in.VoucherMode, in.VoucherMinCents, in.VoucherMaxCents, in.VoucherStepCents,
		amounts, in.VoucherDiscountType, in.VoucherDiscountValue, in.VoucherNoticeText,
	)
	if err != nil {
		return model.Product{}, err
	}
	defer rows.Close()
	record, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.ProductRow])
	if err != nil {
		return model.Product{}, err
	}
	return record.ToProduct(), nil
}

// UpdateProduct schreibt nur die uebergebenen Spalten (whitelisted).
func (s *Store) UpdateProduct(ctx context.Context, id string, patch map[string]any) (model.Product, error) {
	if len(patch) == 0 {
		return s.GetProduct(ctx, id)
	}
	set := make([]string, 0, len(patch)+1)
	args := make([]any, 0, len(patch)+2)
	index := 1
	for column, value := range patch {
		quoted, ok := productPatchColumns[column]
		if !ok {
			return model.Product{}, fmt.Errorf("unbekannte spalte %q", column)
		}
		set = append(set, fmt.Sprintf("%s = $%d", quoted, index))
		args = append(args, value)
		index++
	}
	set = append(set, `"updatedAt" = now()`)
	args = append(args, id)

	query := fmt.Sprintf(`
		WITH updated AS (
			UPDATE "Product" SET %s WHERE id = $%d RETURNING *
		)
		SELECT %s FROM updated p JOIN "User" s ON s.id = p."sellerId"`,
		strings.Join(set, ", "), index, productColumns)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return model.Product{}, err
	}
	defer rows.Close()
	record, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[model.ProductRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Product{}, ErrNotFound
	}
	if err != nil {
		return model.Product{}, err
	}
	return record.ToProduct(), nil
}

// DeleteProduct loescht erst die Bestellungen, dann das Produkt (wie die Route).
func (s *Store) DeleteProduct(ctx context.Context, id string) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM "Order" WHERE "productId" = $1`, id); err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM "Product" WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) GetProductsByIDs(ctx context.Context, ids []string) ([]model.Product, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+productColumns+`
		FROM "Product" p
		JOIN "User" s ON s.id = p."sellerId"
		WHERE p.id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.ProductRow])
	if err != nil {
		return nil, err
	}
	products := make([]model.Product, 0, len(records))
	for _, record := range records {
		products = append(products, record.ToProduct())
	}
	return products, nil
}

// productPatchColumns bildet JSON-Feldnamen auf die gequoteten DB-Spalten ab.
var productPatchColumns = map[string]string{
	"title":                `title`,
	"description":          `description`,
	"imageUrl":             `"imageUrl"`,
	"price":                `price`,
	"kind":                 `kind`,
	"variants":             `variants`,
	"isActive":             `"isActive"`,
	"posVisible":           `"posVisible"`,
	"posOnly":              `"posOnly"`,
	"isContainer":          `"isContainer"`,
	"isTopping":            `"isTopping"`,
	"voucherMode":          `"voucherMode"`,
	"voucherMinCents":      `"voucherMinCents"`,
	"voucherMaxCents":      `"voucherMaxCents"`,
	"voucherStepCents":     `"voucherStepCents"`,
	"voucherAmounts":       `"voucherAmounts"`,
	"voucherDiscountType":  `"voucherDiscountType"`,
	"voucherDiscountValue": `"voucherDiscountValue"`,
	"voucherNoticeText":    `"voucherNoticeText"`,
}
