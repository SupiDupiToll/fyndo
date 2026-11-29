import { NextRequest, NextResponse } from "next/server";
import { requireSuperAdmin } from "@/lib/auth";
import { prisma } from "@/lib/db";
import { parseVoucherPayload } from "@/lib/shipping-voucher";

export async function PATCH(
  request: NextRequest,
  { params }: { params: Promise<{ id: string }> },
) {
  try {
    await requireSuperAdmin();
  } catch {
    return NextResponse.json({ error: "Nicht autorisiert" }, { status: 403 });
  }

  const { id } = await params;
  const body = (await request.json()) as Record<string, unknown>;
  const parsed = parseVoucherPayload(body);
  if (!parsed.ok) {
    return NextResponse.json({ error: parsed.error }, { status: 400 });
  }

  const existing = await prisma.shippingVoucher.findUnique({ where: { id } });
  if (!existing) {
    return NextResponse.json({ error: "Gutschein nicht gefunden." }, { status: 404 });
  }

  const voucher = await prisma.shippingVoucher.update({
    where: { id },
    data: parsed.data,
  });

  return NextResponse.json(voucher);
}

export async function DELETE(
  _request: Request,
  { params }: { params: Promise<{ id: string }> },
) {
  try {
    await requireSuperAdmin();
  } catch {
    return NextResponse.json({ error: "Nicht autorisiert" }, { status: 403 });
  }

  const { id } = await params;
  try {
    await prisma.shippingVoucher.delete({ where: { id } });
  } catch {
    return NextResponse.json({ error: "Gutschein nicht gefunden." }, { status: 404 });
  }

  return NextResponse.json({ ok: true });
}
