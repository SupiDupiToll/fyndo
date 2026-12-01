import { NextResponse } from "next/server";
import { requireUser } from "@/lib/auth";
import { prisma } from "@/lib/db";

const CODE_ALPHABET = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789";

function generateCode(): string {
  const bytes = new Uint8Array(8);
  crypto.getRandomValues(bytes);
  const token = Array.from(bytes, (byte) => CODE_ALPHABET[byte % CODE_ALPHABET.length]).join("");
  return `VERSAND-${token}`;
}

export async function POST(_request: Request, { params }: { params: Promise<{ id: string }> }) {
  let user;
  try {
    user = await requireUser();
  } catch (error) {
    if (error instanceof Error && error.message === "UNAUTHORIZED") {
      return NextResponse.json({ error: "Bitte zuerst einloggen." }, { status: 401 });
    }
    return NextResponse.json({ error: "Nicht autorisiert." }, { status: 403 });
  }

  const { id } = await params;
  const voucher = await prisma.shippingVoucher.findUnique({
    where: { id },
    include: {
      _count: {
        select: { activations: { where: { status: { not: "CANCELLED" } } } },
      },
    },
  });

  if (!voucher || !voucher.isActive) {
    return NextResponse.json({ error: "Dieser Gutschein ist nicht verfügbar." }, { status: 404 });
  }

  if (voucher.validUntil && voucher.validUntil.getTime() < Date.now()) {
    return NextResponse.json({ error: "Dieser Gutschein ist abgelaufen." }, { status: 410 });
  }

  if (voucher.maxUses !== null && voucher._count.activations >= voucher.maxUses) {
    return NextResponse.json({ error: "Dieser Gutschein ist leider schon vergriffen." }, { status: 409 });
  }

  if (voucher.perUserLimit > 0) {
    const userActivations = await prisma.shippingVoucherActivation.count({
      where: { voucherId: voucher.id, userId: user.id, status: "ACTIVE" },
    });
    if (userActivations >= voucher.perUserLimit) {
      return NextResponse.json(
        { error: "Du hast für diesen Gutschein bereits einen aktiven Code." },
        { status: 409 },
      );
    }
  }

  let code = generateCode();
  for (let attempt = 0; attempt < 5; attempt += 1) {
    const existing = await prisma.shippingVoucherActivation.findUnique({ where: { code } });
    if (!existing) break;
    code = generateCode();
  }

  const activation = await prisma.shippingVoucherActivation.create({
    data: { voucherId: voucher.id, userId: user.id, code },
  });

  return NextResponse.json(activation, { status: 201 });
}
