import { NextRequest, NextResponse } from "next/server";
import { prisma } from "@/lib/db";
import { isPosStaffAuthorized } from "@/lib/pos-auth";

export const dynamic = "force-dynamic";

export async function POST(request: NextRequest) {
  let body: { posGroupId?: string; posConfirmToken?: string };
  try {
    body = await request.json();
  } catch {
    return NextResponse.json({ error: "Ungültige Eingabedaten." }, { status: 400 });
  }

  const posGroupId = String(body.posGroupId ?? "");
  const posConfirmToken = String(body.posConfirmToken ?? "");

  if (!posGroupId || !posConfirmToken) {
    return NextResponse.json({ error: "Bestellung fehlt." }, { status: 400 });
  }

  const orders = await prisma.order.findMany({
    where: { posGroupId, posConfirmToken },
    include: { product: { select: { sellerId: true } } },
  });

  if (orders.length === 0) {
    return NextResponse.json({ error: "Bestellung nicht gefunden." }, { status: 404 });
  }
  if (!(await isPosStaffAuthorized(request, orders[0].product.sellerId))) {
    return NextResponse.json({ error: "POS-Anmeldung erforderlich." }, { status: 401 });
  }

  const updated = await prisma.order.updateMany({
    where: { posGroupId, posConfirmToken, status: { in: ["PAID", "DONE"] } },
    data: { status: "DONE", fulfilledAt: new Date() },
  });

  if (updated.count === 0) {
    return NextResponse.json(
      { error: "Bestellung ist noch nicht bezahlt." },
      { status: 409 },
    );
  }

  return NextResponse.json({ ok: true });
}
