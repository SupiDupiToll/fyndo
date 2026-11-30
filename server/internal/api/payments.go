package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/SupiDupiToll/fyndo/server/internal/notify"
)

// afterOrderPaid bildet den Nachlauf der Checkout-Complete-Page ab:
// Benachrichtigung, Gutschein abbuchen, Verkaeufer gutschreiben.
func (s *Server) afterOrderPaid(r *http.Request, order model.Order) {
	ctx := context.WithoutCancel(r.Context())

	_ = s.notify.OrderPaid(ctx, order.BuyerEmail, stringOr(order.ProductTitle, ""),
		order.AmountCents, order.VoucherFaceValueCents, order.SellerName)

	if order.GiftCardCodeUsed != nil && order.GiftCardDeduction != nil {
		if err := s.store.DecrementGiftCard(ctx, *order.GiftCardCodeUsed, *order.GiftCardDeduction); err != nil {
			slog.Warn("gutschein abbuchen", "err", err)
		}
	}

	if order.SellerID != nil {
		credit := order.AmountCents
		if order.GiftCardDeduction != nil {
			credit += *order.GiftCardDeduction
		}
		if err := s.store.AddSellerBalance(ctx, *order.SellerID, credit); err != nil {
			slog.Warn("verkaeufer-saldo", "err", err)
		}
	}
}

// finalizePosGroup bildet src/lib/pos-finalize.ts nach.
func (s *Server) finalizePosGroup(r *http.Request, groupID, confirmToken, method string) (totalCents int, itemCount int, notFound bool, alreadyPaid bool) {
	ctx := r.Context()
	orders, err := s.store.GetGroupOrders(ctx, groupID, confirmToken, nil)
	if err != nil {
		slog.Error("pos orders laden", "err", err)
	}
	if len(orders) == 0 {
		return 0, 0, true, false
	}

	for _, order := range orders {
		totalCents += order.AmountCents
	}
	gross := 0
	for _, order := range orders {
		gross += order.AmountCents
		if order.GiftCardDeduction != nil {
			gross += *order.GiftCardDeduction
		}
	}

	updated, err := s.store.ClaimGroupPaid(ctx, groupID, confirmToken, method)
	if err != nil {
		slog.Error("pos gruppe bezahlt setzen", "err", err)
	}
	if updated == 0 {
		return totalCents, len(orders), false, true
	}

	items := make([]notifyPosItem, 0, len(orders))
	for _, order := range orders {
		deduction := 0
		if order.GiftCardDeduction != nil {
			deduction = *order.GiftCardDeduction
		}
		if order.GiftCardCodeUsed != nil && deduction > 0 {
			if err := s.store.DecrementGiftCard(ctx, *order.GiftCardCodeUsed, deduction); err != nil {
				slog.Warn("pos gutschein abbuchen", "err", err)
			}
		}
		credit := order.AmountCents + deduction
		if method == "CASH" {
			credit = deduction
		}
		if credit > 0 && order.SellerID != nil {
			if err := s.store.AddSellerBalance(ctx, *order.SellerID, credit); err != nil {
				slog.Warn("pos verkaeufer-saldo", "err", err)
			}
		}
		items = append(items, notifyPosItem{
			ProductName:   stringOr(order.ProductTitle, ""),
			ContainerName: order.PosContainerName,
			AmountCents:   order.AmountCents + deduction,
		})
	}

	sellerName := ""
	if orders[0].SellerName != nil && *orders[0].SellerName != "" {
		sellerName = *orders[0].SellerName
	} else if orders[0].SellerDisplayName != nil {
		sellerName = *orders[0].SellerDisplayName
	}
	_ = s.notify.PosOrder(ctx, sellerName, toNotifyItems(items), gross, method)

	return totalCents, len(orders), false, false
}

type notifyPosItem struct {
	ProductName   string
	ContainerName *string
	AmountCents   int
}

func toNotifyItems(items []notifyPosItem) []notify.PosItem {
	out := make([]notify.PosItem, 0, len(items))
	for _, item := range items {
		out = append(out, notify.PosItem{
			ProductName:   item.ProductName,
			ContainerName: item.ContainerName,
			AmountCents:   item.AmountCents,
		})
	}
	return out
}

func stringOr(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}
	return *value
}
