import { NextRequest, NextResponse } from "next/server";
import { requireSuperAdmin } from "@/lib/auth";
import { prisma } from "@/lib/db";
import { parseVoucherPayload } from "@/lib/shipping-voucher";

export async function GET() {
  try {
    await requireSuperAdmin();
  } catch {
    return NextResponse.json({ error: "Nicht autorisiert" }, { status: 403 });
  }

  const vouchers = await prisma.shippingVoucher.findMany({
    include: {
      _count: {
        select: { activations: { where: { status: { not: "CANCELLED" } } } },
      },
      activations: {
        include: { user: { select: { displayName: true, email: true } } },
        orderBy: { activatedAt: "desc" },
      },
    },
    orderBy: { createdAt: "desc" },
  });

  return NextResponse.json(vouchers);
}

export async function POST(request: NextRequest) {
  try {
    await requireSuperAdmin();
  } catch {
    return NextResponse.json({ error: "Nicht autorisiert" }, { status: 403 });
  }

  const body = (await request.json()) as Record<string, unknown>;
  const parsed = parseVoucherPayload(body);
  if (!parsed.ok) {
    return NextResponse.json({ error: parsed.error }, { status: 400 });
  }

  const voucher = await prisma.shippingVoucher.create({ data: parsed.data });
  return NextResponse.json(voucher, { status: 201 });
}
