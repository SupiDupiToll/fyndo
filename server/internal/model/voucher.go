package model

// ShippingVoucher entspricht der JSON-Form des Prisma-Modells.
type ShippingVoucher struct {
	ID            string        `json:"id" db:"id"`
	Title         string        `json:"title" db:"title"`
	Description   *string       `json:"description" db:"description"`
	MerchantID    *int          `json:"merchantId" db:"merchant_id"`
	ShopName      string        `json:"shopName" db:"shop_name"`
	ShopDomain    *string       `json:"shopDomain" db:"shop_domain"`
	LogoURL       *string       `json:"logoUrl" db:"logo_url"`
	Benefit       string        `json:"benefit" db:"benefit"`
	DiscountCents *int          `json:"discountCents" db:"discount_cents"`
	MaxUses       *int          `json:"maxUses" db:"max_uses"`
	PerUserLimit  int           `json:"perUserLimit" db:"per_user_limit"`
	ValidUntil    NullTimestamp `json:"validUntil" db:"valid_until"`
	IsActive      bool          `json:"isActive" db:"is_active"`
	CreatedAt     Timestamp     `json:"createdAt" db:"created_at"`
	UpdatedAt     Timestamp     `json:"updatedAt" db:"updated_at"`
}

// Activation entspricht der JSON-Form von ShippingVoucherActivation.
type Activation struct {
	ID          string        `json:"id" db:"id"`
	VoucherID   string        `json:"voucherId" db:"voucher_id"`
	UserID      string        `json:"userId" db:"user_id"`
	Code        string        `json:"code" db:"code"`
	Status      string        `json:"status" db:"status"`
	ActivatedAt Timestamp     `json:"activatedAt" db:"activated_at"`
	UsedAt      NullTimestamp `json:"usedAt" db:"used_at"`
	CreatedAt   Timestamp     `json:"createdAt" db:"created_at"`
}

// VoucherItem ist ein Gutschein aus Sicht eines (optionalen) Nutzers.
type VoucherItem struct {
	ID                string        `json:"id"`
	Title             string        `json:"title"`
	Description       *string       `json:"description"`
	MerchantID        *int          `json:"merchantId"`
	ShopName          string        `json:"shopName"`
	ShopDomain        *string       `json:"shopDomain"`
	LogoURL           *string       `json:"logoUrl"`
	Benefit           string        `json:"benefit"`
	DiscountCents     *int          `json:"discountCents"`
	MaxUses           *int          `json:"maxUses"`
	PerUserLimit      int           `json:"perUserLimit"`
	ValidUntil        NullTimestamp `json:"validUntil"`
	RemainingUses     *int          `json:"remainingUses"`
	CanActivate       bool          `json:"canActivate"`
	SoldOut           bool          `json:"soldOut"`
	UserLimitReached  bool          `json:"userLimitReached"`
	MyActivationCount int           `json:"myActivationCount"`
	Activation        *Activation   `json:"activation"`
}

// VoucherResponse ist der Body von GET /api/shipping-vouchers.
type VoucherResponse struct {
	Items    []VoucherItem `json:"items"`
	SignedIn bool          `json:"signedIn"`
}
