"use client";

import { useEffect, useState } from "react";
import { useHexclaveApp } from "@hexclave/next";
import { formatEuro } from "@/lib/format";
import { ThirdPartyOrderPayButton } from "@/components/third-party-order-pay-button";

type OrderSummary = {
  id: string;
  title: string;
  variantName: string | null;
  amountCents: number;
  status: string;
};

type ThirdPartyOrder = {
  id: string;
  shopName: string;
  shopHost: string;
  productUrl: string;
  customerNote: string | null;
  adminNote: string | null;
  amountCents: number | null;
  giftCardDeduction: number | null;
  status: string;
  createdAt: string;
};

type OrdersResponse = {
  orders: OrderSummary[];
  thirdParty: ThirdPartyOrder[];
};

const orderStatusLabels: Record<string, string> = {
  PENDING: "Ausstehend",
  PAID: "Bezahlt",
  DONE: "Erledigt",
  CANCELLED: "Storniert",
};

const orderStatusColors: Record<string, string> = {
  PENDING: "text-yellow-600 bg-yellow-50",
  PAID: "text-green-600 bg-green-50",
  DONE: "text-blue-600 bg-blue-50",
  CANCELLED: "text-gray-600 bg-gray-50",
};

const thirdPartyStatusLabels: Record<string, string> = {
  REQUESTED: "Anfrage",
  QUOTED: "Preis gesetzt",
  ORDERED: "Bestellt",
  DONE: "Erledigt",
  CANCELLED: "Storniert",
};

export default function BestellungenPage() {
  const app = useHexclaveApp();
  const [data, setData] = useState<OrdersResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [unauthorized, setUnauthorized] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);

    fetch("/api/orders", { cache: "no-store" })
      .then(async (response) => {
        const payload = (await response.json().catch(() => null)) as
          | (OrdersResponse & { error?: string })
          | null;
        if (cancelled) return;
        if (response.status === 401) {
          setUnauthorized(true);
          return;
        }
        if (!response.ok || !payload) {
          setError(payload?.error ?? "Bestellungen konnten nicht geladen werden.");
          return;
        }
        setData(payload);
      })
      .catch(() => {
        if (!cancelled) setError("Verbindung fehlgeschlagen.");
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, []);

  if (unauthorized) {
    return (
      <div className="max-w-[1200px] mx-auto px-4 sm:px-6 py-8 sm:py-10">
        <h1 className="text-2xl sm:text-3xl font-bold tracking-tight">Bestellungen</h1>
        <p className="mt-4 text-mute">
          <button
            type="button"
            onClick={() => app.redirectToSignIn()}
            className="text-accent hover:underline"
          >
            Einloggen
          </button>
          , um deine Bestellungen zu sehen.
        </p>
      </div>
    );
  }

  if (loading) {
    return (
      <div className="flex flex-col items-center justify-center py-16">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-accent" />
      </div>
    );
  }

  if (error || !data) {
    return (
      <div className="max-w-[1200px] mx-auto px-4 sm:px-6 py-8 sm:py-10">
        <h1 className="text-2xl sm:text-3xl font-bold tracking-tight">Bestellungen</h1>
        <p className="mt-4 text-mute">{error ?? "Bestellungen konnten nicht geladen werden."}</p>
      </div>
    );
  }

  const orders = data.orders;
  const thirdPartyOrders = data.thirdParty;

  return (
    <div className="max-w-[1200px] mx-auto px-4 sm:px-6 py-8 sm:py-10 space-y-8 sm:space-y-10">
      <section>
        <h1 className="text-3xl font-bold tracking-tight">Meine Bestellungen</h1>
        <p className="mt-1 text-sm text-mute">
          Hier siehst du deine Käufe und Drittshop-Bestellungen.
        </p>
      </section>

      {orders.length > 0 ? (
        <section>
          <h2 className="text-lg font-bold mb-4">Shop-Bestellungen</h2>
          <div className="space-y-3">
            {orders.map((order) => (
              <div key={order.id} className="flex flex-col sm:flex-row sm:items-center gap-3 sm:gap-4 rounded-2xl border border-line bg-white p-4">
                <div className="flex-1 min-w-0">
                  <p className="font-medium truncate">
                    {order.title}
                    {order.variantName ? ` (${order.variantName})` : ""}
                  </p>
                  <p className="text-sm text-mute">
                    {formatEuro(order.amountCents)}
                  </p>
                </div>
                <div className="flex items-center gap-3 sm:flex-col sm:text-right ml-0 sm:ml-auto">
                  <span className={`inline-block rounded-full px-3 py-1 text-xs font-bold ${orderStatusColors[order.status] ?? "text-mute bg-tile"}`}>
                    {orderStatusLabels[order.status] ?? order.status}
                  </span>
                </div>
              </div>
            ))}
          </div>
        </section>
      ) : null}

      {thirdPartyOrders.length > 0 ? (
        <section>
          <h2 className="text-lg font-semibold mb-4">Drittshop-Vorgänge</h2>
          <div className="space-y-3">
            {thirdPartyOrders.map((tpo) => (
              <div key={tpo.id} className="rounded-2xl border border-line bg-white p-4">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="font-medium">{tpo.shopName}</p>
                    <p className="text-sm text-mute">{tpo.shopHost}</p>
                  </div>
                  <span className="text-xs font-bold rounded-full px-3 py-1 bg-tile text-mute">
                    {thirdPartyStatusLabels[tpo.status] ?? tpo.status}
                  </span>
                </div>
                <div className="mt-2">
                  <a href={tpo.productUrl} target="_blank" rel="noreferrer" className="text-sm text-accent hover:underline truncate block">
                    {tpo.productUrl}
                  </a>
                </div>
                {tpo.customerNote && (
                  <p className="mt-1 text-sm text-mute">Hinweis: {tpo.customerNote}</p>
                )}
                {tpo.adminNote && (
                  <p className="mt-1 text-sm text-mute">Admin: {tpo.adminNote}</p>
                )}
                <div className="mt-3 flex items-center justify-between">
                  <div>
                    <span className="text-sm font-semibold">
                      {typeof tpo.amountCents === "number" ? formatEuro(tpo.amountCents) : "Preis offen"}
                    </span>
                    {tpo.giftCardDeduction ? (
                      <p className="text-xs text-green-600">davon {formatEuro(tpo.giftCardDeduction)} mit Gutschein bezahlt</p>
                    ) : null}
                  </div>
                  {tpo.status === "QUOTED" && tpo.amountCents ? (
                    <ThirdPartyOrderPayButton thirdPartyOrderId={tpo.id} />
                  ) : null}
                </div>
                <p className="mt-1 text-xs text-mute">
                  {new Date(tpo.createdAt).toLocaleDateString("de-DE")}
                </p>
              </div>
            ))}
          </div>
        </section>
      ) : null}
    </div>
  );
}
