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

  const created = await prisma.$queryRaw<
    { id: string; voucherId: string; userId: string; code: string; status: string; activatedAt: Date }[]
  >`
    WITH locked AS (
      UPDATE "ShippingVoucher" SET "updatedAt" = now() WHERE id = ${voucher.id}
      RETURNING id, "isActive", "maxUses", "perUserLimit", "validUntil"
    ), inserted AS (
      INSERT INTO "ShippingVoucherActivation" (id, "voucherId", "userId", code, status, "activatedAt", "createdAt")
      SELECT ${crypto.randomUUID()}, locked.id, ${user.id}, ${code}, 'ACTIVE', now(), now()
      FROM locked
      WHERE locked."isActive"
        AND (locked."validUntil" IS NULL OR locked."validUntil" >= now())
        AND (locked."maxUses" IS NULL OR (
          SELECT count(*) FROM "ShippingVoucherActivation" a
          WHERE a."voucherId" = locked.id AND a.status <> 'CANCELLED'
        ) < locked."maxUses")
        AND (locked."perUserLimit" <= 0 OR (
          SELECT count(*) FROM "ShippingVoucherActivation" a
          WHERE a."voucherId" = locked.id AND a."userId" = ${user.id} AND a.status = 'ACTIVE'
        ) < locked."perUserLimit")
      RETURNING id, "voucherId", "userId", code, status, "activatedAt"
    )
    SELECT * FROM inserted
  `;

  if (!created[0]) {
    return NextResponse.json(
      { error: "Dieser Gutschein ist leider schon vergriffen oder du hast bereits einen aktiven Code." },
      { status: 409 },
    );
  }

  return NextResponse.json(created[0], { status: 201 });
}
