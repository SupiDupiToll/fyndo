"use client";

import { useHexclaveApp, useUser } from "@hexclave/next";
import { useCallback, useEffect, useState, type CSSProperties } from "react";
import { voucherBadgeLabel, voucherUsageLabel } from "@/lib/shipping-voucher";

type Activation = {
  id: string;
  code: string;
  status: "ACTIVE" | "USED" | "CANCELLED";
  activatedAt: string;
};

type Voucher = {
  id: string;
  title: string;
  description: string | null;
  shopName: string;
  shopDomain: string | null;
  logoUrl: string | null;
  benefit: "FREE_SHIPPING" | "SHIPPING_DISCOUNT";
  discountCents: number | null;
  maxUses: number | null;
  perUserLimit: number;
  validUntil: string | null;
  remainingUses: number | null;
  canActivate: boolean;
  soldOut: boolean;
  userLimitReached: boolean;
  myActivationCount: number;
  activation: Activation | null;
};

function daysUntil(value: string): number {
  const diff = new Date(value).getTime() - Date.now();
  return Math.max(0, Math.ceil(diff / (24 * 60 * 60 * 1000)));
}

function shopHref(domain: string | null): string | null {
  if (!domain) return null;
  return /^https?:\/\//i.test(domain) ? domain : `https://${domain}`;
}

export function ShippingVoucherSection({
  onUseCode,
  refreshKey = 0,
}: {
  onUseCode?: (code: string) => void;
  refreshKey?: number;
}) {
  const user = useUser();
  const app = useHexclaveApp();
  const [vouchers, setVouchers] = useState<Voucher[]>([]);
  const [loading, setLoading] = useState(true);
  const [activatingId, setActivatingId] = useState<string | null>(null);
  const [copiedId, setCopiedId] = useState<string | null>(null);
  const [error, setError] = useState("");

  const load = useCallback(async (showSpinner = false) => {
    if (showSpinner) setLoading(true);
    try {
      const response = await fetch("/api/shipping-vouchers", { cache: "no-store" });
      const data = (await response.json()) as { items?: Voucher[]; error?: string };
      if (!response.ok) {
        setError(data.error ?? "Versandgutscheine konnten nicht geladen werden.");
        return;
      }
      setVouchers(data.items ?? []);
      setError("");
    } catch {
      setError("Versandgutscheine konnten nicht geladen werden.");
    } finally {
      if (showSpinner) setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load(true);
  }, [load]);

  // Nach dem Absenden einer Bestellung neu laden: Der eben benutzte Code ist
  // dann USED und der Aktivieren-Button erscheint wieder.
  useEffect(() => {
    if (refreshKey > 0) void load();
  }, [refreshKey, load]);

  async function activate(voucher: Voucher) {
    if (!user) {
      app.redirectToSignIn();
      return;
    }

    setActivatingId(voucher.id);
    setError("");
    try {
      const response = await fetch(`/api/shipping-vouchers/${voucher.id}/activate`, {
        method: "POST",
      });
      const data = (await response.json()) as Activation & { error?: string };

      if (!response.ok) {
        setError(data.error ?? "Gutschein konnte nicht aktiviert werden.");
        await load();
        return;
      }

      setVouchers((prev) =>
        prev.map((item) =>
          item.id === voucher.id
            ? {
                ...item,
                activation: data,
                myActivationCount: item.myActivationCount + 1,
                canActivate:
                  item.perUserLimit === 0 || item.myActivationCount + 1 < item.perUserLimit,
              }
            : item,
        ),
      );
    } catch {
      setError("Gutschein konnte nicht aktiviert werden.");
    } finally {
      setActivatingId(null);
    }
  }

  async function copyCode(voucher: Voucher) {
    if (!voucher.activation) return;
    try {
      await navigator.clipboard.writeText(voucher.activation.code);
      setCopiedId(voucher.id);
      window.setTimeout(() => setCopiedId((current) => (current === voucher.id ? null : current)), 1800);
    } catch {
      setError("Code konnte nicht kopiert werden.");
    }
  }

  if (loading) {
    return (
      <section className="sv-shell sv-shell--loading" aria-busy="true">
        <div className="sv-loading">
          <div className="rabatt-spinner" />
          <p>Versandgutscheine werden geladen...</p>
        </div>
      </section>
    );
  }

  if (vouchers.length === 0) return null;

  return (
    <section className="sv-shell" aria-labelledby="sv-heading">
      <div className="sv-cloud sv-cloud--one" aria-hidden="true" />
      <div className="sv-cloud sv-cloud--two" aria-hidden="true" />
      <div className="sv-cloud sv-cloud--three" aria-hidden="true" />

      <header className="sv-header">
        <div>
          <span className="sv-eyebrow">Concierge-Bonus</span>
          <h2 id="sv-heading">Versandgutscheine</h2>
          <p>Aktivieren, Code beim Bestellen angeben und Versandkosten sparen.</p>
        </div>
        <span className="sv-header-badge">
          <i className="fa-solid fa-ticket" aria-hidden="true" /> Gratis aktivieren
        </span>
      </header>

      {error ? <p className="sv-error">{error}</p> : null}

      <div className="sv-stack">
        {vouchers.map((voucher, index) => {
          const href = shopHref(voucher.shopDomain);
          const remainingDays = voucher.validUntil ? daysUntil(voucher.validUntil) : null;
          const inactive = voucher.soldOut || voucher.userLimitReached;
          const activation = voucher.activation;
          const activationActive = activation?.status === "ACTIVE";
          const activationUsed = activation?.status === "USED";

          return (
            <article
              key={voucher.id}
              className={`sv-card${inactive && !activation ? " sv-card--muted" : ""}`}
              style={{ "--sv-tilt": `${index % 2 === 0 ? -0.7 : 0.7}deg` } as CSSProperties}
            >
              <div className="sv-card-main">
                <div className="sv-shop">
                  <div className="sv-logo">
                    {voucher.logoUrl ? (
                      // eslint-disable-next-line @next/next/no-img-element
                      <img src={voucher.logoUrl} alt="" loading="lazy" />
                    ) : (
                      <span>{voucher.shopName.slice(0, 1).toUpperCase()}</span>
                    )}
                  </div>
                  <div className="sv-shop-text">
                    {href ? (
                      <a href={href} target="_blank" rel="noopener noreferrer" className="sv-shop-name">
                        {voucher.shopName}
                      </a>
                    ) : (
                      <span className="sv-shop-name">{voucher.shopName}</span>
                    )}
                    {voucher.shopDomain ? <span className="sv-shop-domain">{voucher.shopDomain}</span> : null}
                  </div>
                  <span className="sv-benefit">
                    <i className="fa-solid fa-truck-fast" aria-hidden="true" />
                    {voucherBadgeLabel(voucher.benefit, voucher.discountCents)}
                  </span>
                </div>

                <span className="sv-kind">
                  {voucher.benefit === "FREE_SHIPPING" ? "Versandkostenfrei" : "Versandrabatt"}
                </span>
                <h3 className="sv-title">{voucher.title}</h3>
                {voucher.description ? <p className="sv-description">{voucher.description}</p> : null}

                <div className="sv-meta">
                  <span>
                    <i className="fa-solid fa-repeat" aria-hidden="true" />
                    {voucherUsageLabel(voucher.perUserLimit)}
                  </span>
                  {remainingDays !== null ? (
                    <span>
                      <i className="fa-regular fa-clock" aria-hidden="true" />
                      {remainingDays === 0
                        ? "Läuft heute ab"
                        : `Noch ${remainingDays} ${remainingDays === 1 ? "Tag" : "Tage"} gültig`}
                    </span>
                  ) : null}
                  {voucher.remainingUses !== null ? (
                    <span>
                      <i className="fa-solid fa-ticket" aria-hidden="true" />
                      {voucher.remainingUses} von {voucher.maxUses} übrig
                    </span>
                  ) : null}
                </div>
              </div>

              <div className="sv-card-side">
                {activationActive && activation ? (
                  <div className="sv-code">
                    <span className="sv-code-label">Dein Gutscheincode</span>
                    <code className="sv-code-value">{activation.code}</code>
                    <button type="button" className="sv-copy" onClick={() => void copyCode(voucher)}>
                      {copiedId === voucher.id ? "Kopiert!" : "Code kopieren"}
                    </button>
                    {onUseCode ? (
                      <button
                        type="button"
                        className="sv-use"
                        onClick={() => onUseCode(activation.code)}
                      >
                        Für Bestellung übernehmen
                      </button>
                    ) : null}
                    {voucher.canActivate ? (
                      <button
                        type="button"
                        className="sv-use sv-use--secondary"
                        onClick={() => void activate(voucher)}
                        disabled={activatingId === voucher.id}
                      >
                        {activatingId === voucher.id ? "Wird aktiviert..." : "Weiteren Code aktivieren"}
                      </button>
                    ) : null}
                  </div>
                ) : activationUsed && activation ? (
                  <div className="sv-code">
                    <span className="sv-code-label">Code eingelöst</span>
                    <code className="sv-code-value">{activation.code}</code>
                    <p className="mt-1 text-xs text-mute">
                      Dieser Code wurde bereits für eine Bestellung verwendet.
                    </p>
                    {voucher.canActivate ? (
                      <button
                        type="button"
                        className="sv-activate mt-2"
                        onClick={() => void activate(voucher)}
                        disabled={activatingId === voucher.id}
                      >
                        {activatingId === voucher.id ? "Wird aktiviert..." : "Neuen Code aktivieren"}
                      </button>
                    ) : (
                      <span className="sv-status mt-2 inline-flex">
                        {voucher.soldOut ? "Vergriffen" : "Kein weiterer Code verfügbar"}
                      </span>
                    )}
                  </div>
                ) : voucher.canActivate ? (
                  <button
                    type="button"
                    className="sv-activate"
                    onClick={() => void activate(voucher)}
                    disabled={activatingId === voucher.id}
                  >
                    {activatingId === voucher.id ? "Wird aktiviert..." : "Aktivieren"}
                  </button>
                ) : (
                  <span className="sv-status">
                    {voucher.soldOut ? "Vergriffen" : "Bereits aktiviert"}
                  </span>
                )}
              </div>
            </article>
          );
        })}
      </div>
    </section>
  );
}
