import { NextResponse } from "next/server";
import { getCurrentUser } from "@/lib/auth";
import { prisma } from "@/lib/db";

export const dynamic = "force-dynamic";

export async function GET() {
  const user = await getCurrentUser();
  const now = new Date();

  const vouchers = await prisma.shippingVoucher.findMany({
    where: {
      isActive: true,
      OR: [{ validUntil: null }, { validUntil: { gte: now } }],
    },
    include: { _count: { select: { activations: true } } },
    orderBy: { createdAt: "desc" },
  });

  const myActivations = user
    ? await prisma.shippingVoucherActivation.findMany({
        where: { userId: user.id },
        orderBy: { activatedAt: "desc" },
      })
    : [];

  const items = vouchers.map((voucher) => {
    const myVoucherActivations = myActivations.filter((a) => a.voucherId === voucher.id);
    const usedForUser = myVoucherActivations.length;
    const remainingUses =
      voucher.maxUses === null ? null : Math.max(0, voucher.maxUses - voucher._count.activations);
    const userLimitReached = voucher.perUserLimit > 0 && usedForUser >= voucher.perUserLimit;
    const soldOut = remainingUses !== null && remainingUses <= 0;

    return {
      id: voucher.id,
      title: voucher.title,
      description: voucher.description,
      merchantId: voucher.merchantId,
      shopName: voucher.shopName,
      shopDomain: voucher.shopDomain,
      logoUrl: voucher.logoUrl,
      benefit: voucher.benefit,
      discountCents: voucher.discountCents,
      maxUses: voucher.maxUses,
      perUserLimit: voucher.perUserLimit,
      validUntil: voucher.validUntil,
      remainingUses,
      canActivate: !soldOut && !userLimitReached,
      soldOut,
      userLimitReached,
      myActivationCount: usedForUser,
      activation:
        myVoucherActivations.find((a) => a.status === "ACTIVE") ?? myVoucherActivations[0] ?? null,
    };
  });

  return NextResponse.json({ items, signedIn: Boolean(user) });
}
