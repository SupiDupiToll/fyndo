package store

import (
	"context"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/jackc/pgx/v5"
)

// ListVendorProducts liefert die aktiven Shop-Produkte eines Verkaeufers.
func (s *Store) ListVendorProducts(ctx context.Context, vendorName string) ([]model.Product, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+productColumns+`
		FROM "Product" p
		JOIN "User" s ON s.id = p."sellerId"
		WHERE p."isActive" = true AND p."posOnly" = false
		  AND (s."sellerName" = $1 OR s."displayName" = $1)
		ORDER BY p."createdAt" DESC`, vendorName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.ProductRow])
	if err != nil {
		return nil, err
	}
	out := make([]model.Product, 0, len(records))
	for _, record := range records {
		out = append(out, record.ToProduct())
	}
	return out, nil
}

// ListSellerProducts liefert alle Produkte (auch inaktive) inkl. Bestellanzahl.
func (s *Store) ListSellerProducts(ctx context.Context, sellerID string) ([]AdminProduct, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+productColumns+`,
		       (SELECT count(*) FROM "Order" o WHERE o."productId" = p.id)::int AS orders_count
		FROM "Product" p
		JOIN "User" s ON s.id = p."sellerId"
		WHERE ($1 = '' OR p."sellerId" = $1)
		ORDER BY p."createdAt" DESC`, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[AdminProduct])
}

type AdminProduct struct {
	model.ProductRow
	OrdersCount int `json:"-" db:"orders_count"`
}

// Overview liefert die Kennzahlen des Admin-Dashboards.
type Overview struct {
	ProductCount     int           `json:"productCount"`
	OrderCount       int           `json:"orderCount"`
	PaidOrderCount   int           `json:"paidOrderCount"`
	CashRevenue      int           `json:"cashRevenueCents"`
	GiftCardRevenue  int           `json:"giftCardRevenueCents"`
	ThirdPartyCount  *int          `json:"thirdPartyCount"`
	RecentPaidOrders []RecentOrder `json:"recentPaidOrders"`
}

type RecentOrder struct {
	ID             string          `json:"id" db:"id"`
	Title          string          `json:"title" db:"title"`
	BuyerName      *string         `json:"buyerName" db:"buyer_name"`
	AmountCents    int             `json:"amountCents" db:"amount_cents"`
	GiftCardDeduct *int            `json:"giftCardDeduction" db:"gift_card_deduction"`
	CreatedAt      model.Timestamp `json:"createdAt" db:"created_at"`
}

func (s *Store) Overview(ctx context.Context, sellerID string, isAdmin bool) (Overview, error) {
	var overview Overview
	productWhere := ""
	orderWhere := ""
	args := []any{}
	if !isAdmin {
		productWhere = ` WHERE "sellerId" = $1`
		orderWhere = ` WHERE "productId" IN (SELECT id FROM "Product" WHERE "sellerId" = $1)`
		args = append(args, sellerID)
	}

	if err := s.pool.QueryRow(ctx, `SELECT count(*)::int FROM "Product"`+productWhere, args...).Scan(&overview.ProductCount); err != nil {
		return Overview{}, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*)::int FROM "Order"`+orderWhere, args...).Scan(&overview.OrderCount); err != nil {
		return Overview{}, err
	}

	paidWhere := ` WHERE status IN ('PAID','DONE')`
	if !isAdmin {
		paidWhere += ` AND "productId" IN (SELECT id FROM "Product" WHERE "sellerId" = $1)`
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*)::int FROM "Order"`+paidWhere, args...).Scan(&overview.PaidOrderCount); err != nil {
		return Overview{}, err
	}
	var cash, gift *int
	if err := s.pool.QueryRow(ctx,
		`SELECT sum("amountCents")::int, sum("giftCardDeduction")::int FROM "Order"`+paidWhere, args...,
	).Scan(&cash, &gift); err != nil {
		return Overview{}, err
	}
	if cash != nil {
		overview.CashRevenue = *cash
	}
	if gift != nil {
		overview.GiftCardRevenue = *gift
	}

	if isAdmin {
		var count int
		if err := s.pool.QueryRow(ctx, `SELECT count(*)::int FROM "ThirdPartyOrder"`).Scan(&count); err == nil {
			overview.ThirdPartyCount = &count
		}
	}

	rows, err := s.pool.Query(ctx, `
		SELECT o.id, p.title, u."displayName" AS buyer_name, o."amountCents" AS amount_cents,
		       o."giftCardDeduction" AS gift_card_deduction, o."createdAt" AS created_at
		FROM "Order" o
		JOIN "Product" p ON p.id = o."productId"
		LEFT JOIN "User" u ON u.id = o."userId"
		`+paidWhere+`
		ORDER BY o."createdAt" DESC
		LIMIT 10`, args...)
	if err != nil {
		return Overview{}, err
	}
	defer rows.Close()
	overview.RecentPaidOrders, err = pgx.CollectRows(rows, pgx.RowToStructByNameLax[RecentOrder])
	return overview, err
}

// ListPosProducts liefert die im Kiosk sichtbaren Produkte eines Verkaeufers.
func (s *Store) ListPosProducts(ctx context.Context, sellerID string) ([]model.Product, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+productColumns+`
		FROM "Product" p
		JOIN "User" s ON s.id = p."sellerId"
		WHERE p."isActive" = true AND p."posVisible" = true AND p."sellerId" = $1
		ORDER BY p."createdAt" ASC`, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[model.ProductRow])
	if err != nil {
		return nil, err
	}
	out := make([]model.Product, 0, len(records))
	for _, record := range records {
		out = append(out, record.ToProduct())
	}
	return out, nil
}
