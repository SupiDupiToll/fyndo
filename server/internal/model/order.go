package model

// Order entspricht der JSON-Form des Prisma-Modells (ohne Relationen).
type Order struct {
	ID                    string        `json:"id" db:"id"`
	UserID                *string       `json:"userId" db:"user_id"`
	ProductID             string        `json:"productId" db:"product_id"`
	AmountCents           int           `json:"amountCents" db:"amount_cents"`
	VoucherFaceValueCents *int          `json:"voucherFaceValueCents" db:"voucher_face_value_cents"`
	BuyerName             string        `json:"buyerName" db:"buyer_name"`
	BuyerEmail            string        `json:"buyerEmail" db:"buyer_email"`
	GiftCardLink          *string       `json:"giftCardLink" db:"gift_card_link"`
	GiftCardCodeUsed      *string       `json:"giftCardCodeUsed" db:"gift_card_code_used"`
	GiftCardDeduction     *int          `json:"giftCardDeduction" db:"gift_card_deduction"`
	Status                string        `json:"status" db:"status"`
	PaymentToken          *string       `json:"paymentToken" db:"payment_token"`
	PaymentMethod         *string       `json:"paymentMethod" db:"payment_method"`
	PosGroupID            *string       `json:"posGroupId" db:"pos_group_id"`
	PosConfirmToken       *string       `json:"posConfirmToken" db:"pos_confirm_token"`
	PosOrderNumber        *int          `json:"posOrderNumber" db:"pos_order_number"`
	PosCardID             *string       `json:"posCardId" db:"pos_card_id"`
	VariantID             *string       `json:"variantId" db:"variant_id"`
	VariantName           *string       `json:"variantName" db:"variant_name"`
	PosContainerID        *string       `json:"posContainerId" db:"pos_container_id"`
	PosContainerName      *string       `json:"posContainerName" db:"pos_container_name"`
	Quantity              int           `json:"quantity" db:"quantity"`
	NotificationSentAt    NullTimestamp `json:"notificationSentAt" db:"notification_sent_at"`
	FulfilledAt           NullTimestamp `json:"fulfilledAt" db:"fulfilled_at"`
	CreatedAt             Timestamp     `json:"createdAt" db:"created_at"`
	UpdatedAt             Timestamp     `json:"updatedAt" db:"updated_at"`

	// Nur bei Joins gefuellt.
	ProductTitle      *string `json:"-" db:"product_title"`
	ProductPrice      *int    `json:"-" db:"product_price"`
	ProductImageURL   *string `json:"-" db:"product_image_url"`
	SellerID          *string `json:"-" db:"seller_id"`
	SellerName        *string `json:"-" db:"seller_name"`
	SellerDisplayName *string `json:"-" db:"seller_display_name"`
}

// GiftCard entspricht der JSON-Form des Prisma-Modells.
type GiftCard struct {
	ID               string        `json:"id" db:"id"`
	Code             *string       `json:"code" db:"code"`
	AmountCents      int           `json:"amountCents" db:"amount_cents"`
	RemainingBalance int           `json:"remainingBalance" db:"remaining_balance"`
	BuyerID          string        `json:"buyerId" db:"buyer_id"`
	BuyerEmail       string        `json:"buyerEmail" db:"buyer_email"`
	Message          *string       `json:"message" db:"message"`
	Status           string        `json:"status" db:"status"`
	PaymentToken     *string       `json:"paymentToken" db:"payment_token"`
	CreatedAt        Timestamp     `json:"createdAt" db:"created_at"`
	ActivatedAt      NullTimestamp `json:"activatedAt" db:"activated_at"`
}

// ThirdPartyOrder entspricht der JSON-Form inkl. `user`-Relation.
type ThirdPartyOrder struct {
	ID                 string        `json:"id" db:"id"`
	UserID             string        `json:"userId" db:"user_id"`
	ProductURL         string        `json:"productUrl" db:"product_url"`
	ShopName           string        `json:"shopName" db:"shop_name"`
	ShopHost           string        `json:"shopHost" db:"shop_host"`
	ShopFaviconURL     *string       `json:"shopFaviconUrl" db:"shop_favicon_url"`
	CustomerNote       *string       `json:"customerNote" db:"customer_note"`
	AmountCents        *int          `json:"amountCents" db:"amount_cents"`
	PaymentToken       *string       `json:"paymentToken" db:"payment_token"`
	AdminNote          *string       `json:"adminNote" db:"admin_note"`
	GiftCardCodeUsed   *string       `json:"giftCardCodeUsed" db:"gift_card_code_used"`
	GiftCardDeduction  *int          `json:"giftCardDeduction" db:"gift_card_deduction"`
	Status             string        `json:"status" db:"status"`
	NotificationSentAt NullTimestamp `json:"notificationSentAt" db:"notification_sent_at"`
	QuotedAt           NullTimestamp `json:"quotedAt" db:"quoted_at"`
	OrderedAt          NullTimestamp `json:"orderedAt" db:"ordered_at"`
	FulfilledAt        NullTimestamp `json:"fulfilledAt" db:"fulfilled_at"`
	CreatedAt          Timestamp     `json:"createdAt" db:"created_at"`
	UpdatedAt          Timestamp     `json:"updatedAt" db:"updated_at"`

	User *ThirdPartyUser `json:"user,omitempty"`

	// ShippingVoucher ist gesetzt, wenn in der Bestellung ein Versandgutschein
	// angegeben wurde. Der Code steht zusaetzlich in CustomerNote.
	ShippingVoucher *ShippingVoucherRef `json:"shippingVoucher,omitempty"`
}

// ShippingVoucherRef beschreibt den zu einer Bestellung gehoerenden
// Versandgutschein-Code inkl. lesbarem Label fuer den Admin.
type ShippingVoucherRef struct {
	ActivationID  string        `json:"activationId"`
	Code          string        `json:"code"`
	Status        string        `json:"status"`
	VoucherID     string        `json:"voucherId"`
	Title         string        `json:"title"`
	ShopName      string        `json:"shopName"`
	Benefit       string        `json:"benefit"`
	DiscountCents *int          `json:"discountCents"`
	ActivatedAt   Timestamp     `json:"activatedAt"`
	UsedAt        NullTimestamp `json:"usedAt"`
}

type ThirdPartyUser struct {
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	StackUserID string `json:"-" db:"stack_user_id"`
}

// Payout entspricht der JSON-Form des Prisma-Modells.
type Payout struct {
	ID             string        `json:"id" db:"id"`
	SellerID       string        `json:"sellerId" db:"seller_id"`
	AmountCents    int           `json:"amountCents" db:"amount_cents"`
	FeeCents       int           `json:"feeCents" db:"fee_cents"`
	Note           *string       `json:"note" db:"note"`
	IdempotencyKey string        `json:"idempotencyKey" db:"idempotency_key"`
	Status         string        `json:"status" db:"status"`
	RbankPayoutID  *string       `json:"rbankPayoutId" db:"rbank_payout_id"`
	Error          *string       `json:"error" db:"error"`
	CreatedAt      Timestamp     `json:"createdAt" db:"created_at"`
	CompletedAt    NullTimestamp `json:"completedAt" db:"completed_at"`
}
