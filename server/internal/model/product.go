package model

// SellerRef ist die eingebettete Verkaeufer-Info, die die API bei Produkten
// mitliefert (Prisma `include: { seller: { select: ... } }`).
type SellerRef struct {
	SellerName  *string `json:"sellerName" db:"seller_name"`
	DisplayName string  `json:"displayName" db:"seller_display_name"`
}

// Product entspricht der JSON-Form eines Prisma-Product inkl. `seller`.
type Product struct {
	ID                   string    `json:"id" db:"id"`
	SellerID             string    `json:"sellerId" db:"seller_id"`
	Title                string    `json:"title" db:"title"`
	Description          string    `json:"description" db:"description"`
	ImageURL             *string   `json:"imageUrl" db:"image_url"`
	Price                int       `json:"price" db:"price"`
	Kind                 string    `json:"kind" db:"kind"`
	VoucherMode          *string   `json:"voucherMode" db:"voucher_mode"`
	VoucherMinCents      *int      `json:"voucherMinCents" db:"voucher_min_cents"`
	VoucherMaxCents      *int      `json:"voucherMaxCents" db:"voucher_max_cents"`
	VoucherStepCents     *int      `json:"voucherStepCents" db:"voucher_step_cents"`
	VoucherAmounts       JSON      `json:"voucherAmounts" db:"voucher_amounts"`
	VoucherDiscountType  *string   `json:"voucherDiscountType" db:"voucher_discount_type"`
	VoucherDiscountValue *float64  `json:"voucherDiscountValue" db:"voucher_discount_value"`
	VoucherNoticeText    *string   `json:"voucherNoticeText" db:"voucher_notice_text"`
	IsActive             bool      `json:"isActive" db:"is_active"`
	PosVisible           bool      `json:"posVisible" db:"pos_visible"`
	PosOnly              bool      `json:"posOnly" db:"pos_only"`
	Variants             JSON      `json:"variants" db:"variants"`
	IsContainer          bool      `json:"isContainer" db:"is_container"`
	IsTopping            bool      `json:"isTopping" db:"is_topping"`
	CreatedAt            Timestamp `json:"createdAt" db:"created_at"`
	UpdatedAt            Timestamp `json:"updatedAt" db:"updated_at"`
	Seller               SellerRef `json:"seller" db:"-"`
}

// ProductRow ist die flache DB-Zeile (Produkt + Verkaeufer-Spalten).
type ProductRow struct {
	Product
	SellerNameRow        *string `db:"seller_name"`
	SellerDisplayNameRow string  `db:"seller_display_name"`
}

func (row ProductRow) ToProduct() Product {
	product := row.Product
	product.Seller = SellerRef{SellerName: row.SellerNameRow, DisplayName: row.SellerDisplayNameRow}
	return product
}
