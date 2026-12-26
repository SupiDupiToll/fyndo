import { NextRequest, NextResponse } from "next/server";
import { randomUUID } from "node:crypto";
import { requireUser } from "@/lib/auth";
import { getAppUrl } from "@/lib/env";
import { prisma } from "@/lib/db";
import { Prisma } from "@/generated/prisma/client";
import { createRbankPayment } from "@/lib/rbank";
import { isDemoUser } from "@/lib/demo";

export async function POST(request: NextRequest) {
  const appUrl = getAppUrl();
  const configuredRedirectBase = `${appUrl}/checkout/complete`;
  const configuredCancelUrl = `${appUrl}?cancelled=1`;

  try {
    const user = await requireUser();

    if (isDemoUser(user)) {
      return NextResponse.json({ error: "Demo-Nutzer duerfen nichts bestellen." }, { status: 403 });
    }

    const body = (await request.json()) as { items: { productId: string; amountCents?: number }[] };
    const items = body.items ?? [];

    if (items.length === 0 || items.length > 100) {
      return NextResponse.json({ error: "Keine Artikel zum Bezahlen." }, { status: 400 });
    }

    const products = await prisma.product.findMany({
      where: { id: { in: items.map((i) => i.productId) } },
    });

    if (products.length !== items.length) {
      return NextResponse.json({ error: "Einige Produkte wurden nicht gefunden." }, { status: 404 });
    }

    const productById = new Map(products.map((p) => [p.id, p]));
    const resolvedItems: { productId: string; amountCents: number }[] = [];
    let totalCents = 0;
    for (const item of items) {
      const product = productById.get(item.productId);
      if (!product || !product.isActive || product.posOnly || product.kind !== "PRODUCT") {
        return NextResponse.json({ error: `"${product?.title ?? item.productId}" ist nicht mehr verfuegbar.` }, { status: 400 });
      }
      const expected = product.price;
      if (item.amountCents !== undefined && item.amountCents !== expected) {
        return NextResponse.json({ error: "Produktpreis stimmt nicht." }, { status: 400 });
      }
      if (expected <= 0 || totalCents > 100000000 - expected) {
        return NextResponse.json({ error: "Ungueltiger Betrag." }, { status: 400 });
      }
      totalCents += expected;
      resolvedItems.push({ productId: product.id, amountCents: expected });
    }

    const description = products.map((p) => p.title).join(", ");

    // Alle Bestellungen in einem einzigen INSERT anlegen: Der Neon-HTTP-Treiber
    // auf Cloudflare Workers kann keine mehrstufigen Transaktionen ausführen,
    // ein einzelnes Statement ist aber von sich aus atomar.
    const now = new Date();
    const orders = await prisma.$queryRaw<{ id: string; amountCents: number }[]>`
      INSERT INTO "Order" (
        "id", "userId", "productId", "amountCents", "buyerName", "buyerEmail",
        "status", "createdAt", "updatedAt"
      )
      VALUES ${Prisma.join(
        resolvedItems.map(
          (item) => Prisma.sql`(
            ${randomUUID()},
            ${user.id},
            ${item.productId},
            ${item.amountCents},
            ${user.displayName},
            ${user.email},
            'PENDING',
            ${now},
            ${now}
          )`,
        ),
      )}
      RETURNING "id", "amountCents"
    `;

    const persistedTotal = orders.reduce((sum, o) => sum + o.amountCents, 0);

    const orderIds = orders.map((o) => o.id).sort().join(",");
    const redirectUrl = `${configuredRedirectBase}?orderIds=${encodeURIComponent(orderIds)}`;
    const cancelUrl = configuredCancelUrl;

    const session = await createRbankPayment({
      amount: persistedTotal,
      description: `${description} - ${user.displayName}`,
      redirectUrl,
      cancelUrl,
      metadata: {
        bulkOrderIds: orderIds,
        userId: user.id,
      },
    });

    for (const order of orders) {
      await prisma.order.update({
        where: { id: order.id },
        data: { paymentToken: `${session.token}__${order.id}` },
      });
    }

    return NextResponse.json({ paymentUrl: session.paymentUrl });
  } catch (error) {
    if (error instanceof Error && error.message === "UNAUTHORIZED") {
      return NextResponse.json({ error: "Bitte zuerst einloggen." }, { status: 401 });
    }
    if (error instanceof Error && error.message === "FORBIDDEN") {
      return NextResponse.json({ error: "Zugriff verweigert." }, { status: 403 });
    }
    console.error("Bulk checkout failed:", error);
    return NextResponse.json({ error: "Checkout konnte nicht gestartet werden." }, { status: 500 });
  }
}
