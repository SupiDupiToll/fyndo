import { formatEuro } from "@/lib/format";

export type ShippingVoucherBenefit = "FREE_SHIPPING" | "SHIPPING_DISCOUNT";

export type ShippingVoucherRef = {
  activationId: string;
  code: string;
  status: "ACTIVE" | "USED" | "CANCELLED";
  voucherId: string;
  title: string;
  shopName: string;
  benefit: ShippingVoucherBenefit;
  discountCents: number | null;
  activatedAt: string;
  usedAt: string | null;
};

/** Liest den Versandgutschein-Code aus der Kundennotiz einer Bestellung. */
export function extractVoucherCode(note: string | null | undefined): string {
  if (!note) return "";
  const match = note.match(/versandgutschein:\s*([a-z0-9-]+)/i);
  return match ? match[1].toUpperCase() : "";
}

export type ShippingVoucherInput = {
  title: string;
  description: string | null;
  merchantId: number | null;
  shopName: string;
  shopDomain: string | null;
  logoUrl: string | null;
  benefit: ShippingVoucherBenefit;
  discountCents: number | null;
  maxUses: number | null;
  perUserLimit: number;
  validUntil: Date | null;
  isActive: boolean;
};

export const SHIPPING_VOUCHER_BENEFIT_LABELS: Record<ShippingVoucherBenefit, string> = {
  FREE_SHIPPING: "Komplett versandkostenfrei",
  SHIPPING_DISCOUNT: "Versandrabatt",
};

function cleanString(value: unknown): string {
  return typeof value === "string" ? value.trim() : "";
}

function nullableString(value: unknown): string | null {
  const text = cleanString(value);
  return text ? text : null;
}

function nullableInt(value: unknown): number | null {
  if (value === null || value === undefined || value === "") return null;
  const parsed = Number(value);
  if (!Number.isInteger(parsed)) return null;
  return parsed;
}

export function parseVoucherPayload(
  body: Record<string, unknown>,
): { ok: true; data: ShippingVoucherInput } | { ok: false; error: string } {
  const title = cleanString(body.title);
  const shopName = cleanString(body.shopName);
  if (!title) return { ok: false, error: "Bitte einen Titel angeben." };
  if (!shopName) return { ok: false, error: "Bitte einen Shop angeben." };

  const benefit: ShippingVoucherBenefit =
    body.benefit === "SHIPPING_DISCOUNT" ? "SHIPPING_DISCOUNT" : "FREE_SHIPPING";

  let discountCents: number | null = null;
  if (benefit === "SHIPPING_DISCOUNT") {
    const parsed = nullableInt(body.discountCents);
    if (parsed === null || parsed <= 0) {
      return { ok: false, error: "Bitte einen Versandrabatt größer als 0 angeben." };
    }
    discountCents = parsed;
  }

  const maxUses = nullableInt(body.maxUses);
  if (maxUses !== null && maxUses <= 0) {
    return { ok: false, error: "Die Gesamtzahl muss größer als 0 sein (oder leer bleiben)." };
  }

  const perUserLimit = nullableInt(body.perUserLimit) ?? 1;
  if (perUserLimit < 0) {
    return { ok: false, error: "Die Anzahl pro Person darf nicht negativ sein." };
  }

  let validUntil: Date | null = null;
  const validUntilRaw = cleanString(body.validUntil);
  if (validUntilRaw) {
    const parsed = new Date(validUntilRaw);
    if (Number.isNaN(parsed.getTime())) {
      return { ok: false, error: "Das Gültigkeitsdatum ist ungültig." };
    }
    // Ein reines Datum gilt bis zum Ende des Tages.
    if (/^\d{4}-\d{2}-\d{2}$/.test(validUntilRaw)) parsed.setHours(23, 59, 59, 999);
    validUntil = parsed;
  }

  const merchantId = nullableInt(body.merchantId);
  const isActive = body.isActive === undefined ? true : Boolean(body.isActive);

  return {
    ok: true,
    data: {
      title,
      description: nullableString(body.description),
      merchantId,
      shopName,
      shopDomain: nullableString(body.shopDomain),
      logoUrl: nullableString(body.logoUrl),
      benefit,
      discountCents,
      maxUses,
      perUserLimit,
      validUntil,
      isActive,
    },
  };
}

export function voucherBenefitLabel(benefit: string, discountCents: number | null): string {
  if (benefit === "SHIPPING_DISCOUNT" && discountCents) {
    return `${formatEuro(discountCents)} Versandrabatt`;
  }
  return "Versandkostenfrei";
}

export function voucherBadgeLabel(benefit: string, discountCents: number | null): string {
  if (benefit === "SHIPPING_DISCOUNT" && discountCents) {
    return `${formatEuro(discountCents).replace(/\s*€/, "")} €`;
  }
  return "GRATIS";
}

export function voucherUsageLabel(perUserLimit: number): string {
  if (perUserLimit === 1) return "1 Code gleichzeitig";
  if (perUserLimit > 1) return `Bis zu ${perUserLimit} Codes gleichzeitig`;
  return "Beliebig viele Codes";
}
