import { NextRequest, NextResponse } from "next/server";
import { prisma } from "@/lib/db";
import { parsePosSettings } from "@/lib/pos-settings";
import { verifyAdminCode } from "@/lib/admin-code";
import { allowRateLimit, clientIp } from "@/lib/rate-limit";

export const dynamic = "force-dynamic";

export async function POST(request: NextRequest) {
  let body: { vendor?: string; code?: string };
  try {
    body = await request.json();
  } catch {
    return NextResponse.json({ error: "Ungültige Anfrage." }, { status: 400 });
  }

  const vendorName = (body.vendor ?? "").trim();
  const code = (body.code ?? "").trim();
  if (!vendorName || !code) {
    return NextResponse.json({ error: "Verkäufer und Code fehlen." }, { status: 400 });
  }
  if (!allowRateLimit(`pos-admin-verify:${clientIp(request)}:${vendorName.toLowerCase()}`, 10, 5 * 60_000)) {
    return NextResponse.json({ error: "Zu viele Versuche. Bitte kurz warten." }, { status: 429 });
  }

  const seller = await prisma.user.findFirst({
    where: {
      OR: [
        { sellerName: { equals: vendorName, mode: "insensitive" } },
        { displayName: { equals: vendorName, mode: "insensitive" } },
      ],
    },
    select: { posSettings: true },
  });

  const settings = parsePosSettings(seller?.posSettings);

  if (!settings.adminEnabled || !settings.adminCodeHash) {
    return NextResponse.json({ valid: false });
  }

  return NextResponse.json({ valid: await verifyAdminCode(code, settings.adminCodeHash) });
}
