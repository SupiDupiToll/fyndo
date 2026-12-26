import { NextRequest, NextResponse } from "next/server";
import { requireUser, requireSuperAdmin } from "@/lib/auth";
import { prisma } from "@/lib/db";
import { sendThirdPartyOrderNotification } from "@/lib/ntfy";
import { extractVoucherCode } from "@/lib/shipping-voucher";

export async function GET() {
  try {
    await requireSuperAdmin();
  } catch {
    return NextResponse.json({ error: "Nicht autorisiert" }, { status: 403 });
  }

  const orders = await prisma.thirdPartyOrder.findMany({
    include: { user: { select: { displayName: true, email: true } } },
    orderBy: { createdAt: "desc" },
  });

  // Versandgutschein-Codes aufloesen, damit der Admin ein lesbares Label
  // (Shop + Vorteil) statt nur "VERSAND-ABC123XY" sieht.
  const codes = Array.from(
    new Set(orders.map((order) => extractVoucherCode(order.customerNote)).filter(Boolean)),
  );
  const activations = codes.length
    ? await prisma.shippingVoucherActivation.findMany({
        where: { code: { in: codes } },
        include: { voucher: true },
      })
    : [];
  const byCode = new Map(activations.map((activation) => [activation.code, activation]));

  return NextResponse.json(
    orders.map((order) => {
      const code = extractVoucherCode(order.customerNote);
      const activation = code ? byCode.get(code) : undefined;
      return {
        ...order,
        shippingVoucher: activation
          ? {
              activationId: activation.id,
              code: activation.code,
              status: activation.status,
              voucherId: activation.voucherId,
              title: activation.voucher.title,
              shopName: activation.voucher.shopName,
              benefit: activation.voucher.benefit,
              discountCents: activation.voucher.discountCents,
              activatedAt: activation.activatedAt,
              usedAt: activation.usedAt,
            }
          : null,
      };
    }),
  );
}

export async function POST(request: NextRequest) {
  let activationId: string | null = null;
  try {
    const user = await requireUser();

    const body = (await request.json()) as {
      productUrl?: string;
      customerNote?: string;
      shippingVoucherCode?: string;
    };
    const { productUrl, customerNote } = body;

    if (!productUrl) {
      return NextResponse.json({ error: "Produkt-URL ist erforderlich." }, { status: 400 });
    }

    let parsedUrl: URL;
    try {
      parsedUrl = new URL(productUrl.trim());
    } catch {
      return NextResponse.json({ error: "Ungueltige URL." }, { status: 400 });
    }
    if ((parsedUrl.protocol !== "http:" && parsedUrl.protocol !== "https:") || !parsedUrl.hostname) {
      return NextResponse.json({ error: "Ungueltige URL. Nur http und https sind erlaubt." }, { status: 400 });
    }

    const shopName = parsedUrl.hostname.replace(/^www\./i, "");
    const shopHost = parsedUrl.hostname;

    const explicitCode = body.shippingVoucherCode?.trim().toUpperCase() || "";
    const noteCode = extractVoucherCode(customerNote);
    const voucherCode = explicitCode || noteCode;
    let noteText = customerNote?.trim() || "";
    if (voucherCode && noteCode !== voucherCode) {
      if (!noteCode) {
        noteText = noteText
          ? `${noteText} | Versandgutschein: ${voucherCode}`
          : `Versandgutschein: ${voucherCode}`;
      } else {
        noteText = noteText.replace(
          /versandgutschein:\s*[a-z0-9-]+/gi,
          `Versandgutschein: ${voucherCode}`,
        );
      }
    }

    if (voucherCode) {
      const activation = await prisma.shippingVoucherActivation.findUnique({
        where: { code: voucherCode },
        include: { voucher: true },
      });
      if (
        !activation ||
        activation.userId !== user.id ||
        activation.status !== "ACTIVE" ||
        !activation.voucher.isActive ||
        (activation.voucher.validUntil && activation.voucher.validUntil.getTime() < Date.now())
      ) {
        return NextResponse.json(
          { error: "Der Versandgutschein-Code ist ungültig, bereits eingelöst oder abgelaufen." },
          { status: 400 },
        );
      }

      const marked = await prisma.shippingVoucherActivation.updateMany({
        where: { id: activation.id, status: "ACTIVE" },
        data: { status: "USED", usedAt: new Date() },
      });
      if (marked.count !== 1) {
        return NextResponse.json(
          { error: "Der Versandgutschein-Code ist ungültig, bereits eingelöst oder abgelaufen." },
          { status: 400 },
        );
      }
      activationId = activation.id;
    }

    const order = await prisma.thirdPartyOrder.create({
      data: {
        userId: user.id,
        productUrl: productUrl.trim(),
        shopName,
        shopHost,
        shopFaviconUrl: `${parsedUrl.origin}/favicon.ico`,
        customerNote: noteText || null,
        status: "REQUESTED",
      },
    });
    activationId = null;

    await sendThirdPartyOrderNotification({
      buyerEmail: user.email,
      productUrl: order.productUrl,
      shopName: order.shopName,
      shopHost: order.shopHost,
      customerNote: order.customerNote,
    }).catch((err) => console.error("NTFY failed:", err));

    return NextResponse.json({ message: "Drittshop-Bestellung wurde erstellt.", id: order.id }, { status: 201 });
  } catch (error) {
    // Konnte die Bestellung nicht angelegt werden, den Code wieder freigeben.
    if (activationId) {
      await prisma.shippingVoucherActivation
        .update({ where: { id: activationId }, data: { status: "ACTIVE", usedAt: null } })
        .catch(() => undefined);
    }
    if (error instanceof Error && error.message === "UNAUTHORIZED") {
      return NextResponse.json({ error: "Bitte zuerst einloggen." }, { status: 401 });
    }
    return NextResponse.json({ error: "Bestellung konnte nicht erstellt werden." }, { status: 500 });
  }
}
