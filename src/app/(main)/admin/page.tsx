"use client";

import { formatEuro } from "@/lib/format";
import { useApi } from "@/lib/use-api";
import { VendorPayoutRequestButton } from "@/components/vendor-payout-request-button";

type RecentPaidOrder = {
  id: string;
  title: string;
  buyerName: string | null;
  amountCents: number;
  giftCardDeduction: number | null;
  createdAt: string;
};

type Overview = {
  productCount: number;
  orderCount: number;
  paidOrderCount: number;
  cashRevenueCents: number;
  giftCardRevenueCents: number;
  thirdPartyCount: number | null;
  recentPaidOrders: RecentPaidOrder[];
};

type AdminOverviewResponse = {
  overview: Overview;
  sellerName: string | null;
  balance: number;
  user: {
    id: string;
    displayName: string;
    role: string;
    sellerName: string | null;
  };
};

export default function AdminDashboardPage() {
  const { data, error, loading } = useApi<AdminOverviewResponse>("/api/admin/overview");

  if (loading) {
    return (
      <div className="flex items-center justify-center py-16">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-line border-t-accent" />
      </div>
    );
  }

  if (error || !data) {
    return <p className="text-red-600">{error ?? "Kennzahlen konnten nicht geladen werden."}</p>;
  }

  const { overview, balance, user } = data;
  const isSuperAdmin = user.role === "SUPER_ADMIN";

  const cashRevenue = overview.cashRevenueCents;
  const giftCardRevenue = overview.giftCardRevenueCents;
  const grossRevenue = cashRevenue + giftCardRevenue;
  const tpoCount = overview.thirdPartyCount;
  const recentPaidOrders = overview.recentPaidOrders ?? [];

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Dashboard</h1>
        <p className="text-mute mt-1">Willkommen, {user.displayName}.</p>
      </div>

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="rounded-2xl border border-line bg-white p-5">
          <p className="text-sm text-mute font-medium">Produkte</p>
          <p className="text-3xl font-bold mt-1">{overview.productCount}</p>
        </div>
        <div className="rounded-2xl border border-line bg-white p-5">
          <p className="text-sm text-mute font-medium">Bestellungen</p>
          <p className="text-3xl font-bold mt-1">{overview.orderCount}</p>
        </div>
        <div className="rounded-2xl border border-line bg-white p-5">
          <p className="text-sm text-mute font-medium">Bezahlte Bestellungen</p>
          <p className="text-3xl font-bold mt-1">{overview.paidOrderCount}</p>
        </div>
        <div className="rounded-2xl border border-line bg-white p-5">
          <p className="text-sm text-mute font-medium">Umsatz</p>
          <p className="text-3xl font-bold mt-1">{formatEuro(grossRevenue)}</p>
          <p className="mt-1 text-xs text-mute">Cash {formatEuro(cashRevenue)} · Gutschein {formatEuro(giftCardRevenue)}</p>
        </div>
        {!isSuperAdmin && (
          <div className="rounded-2xl border-2 border-accent bg-accent/5 p-5">
            <p className="text-sm text-accent font-semibold">Geldbeutel</p>
            <p className="text-3xl font-black mt-1 text-accent">{formatEuro(balance)}</p>
            <p className="mt-1 text-xs text-mute">Verfügbar für Auszahlung</p>
          </div>
        )}
        {tpoCount !== null && (
          <div className="rounded-2xl border border-line bg-white p-5">
            <p className="text-sm text-mute font-medium">Concierge-Anfragen</p>
            <p className="text-3xl font-bold mt-1">{tpoCount}</p>
          </div>
        )}
      </div>

      {!isSuperAdmin && (
        <section className="rounded-3xl border border-line bg-white p-6 sm:p-7">
          <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
            <div className="max-w-2xl">
              <h2 className="text-xl font-bold">Auszahlung</h2>
              <p className="mt-2 text-sm text-mute">
                Dein Guthaben beträgt <strong>{formatEuro(balance)}</strong>.
                Bei einer Auszahlung wird eine Gebühr von 5% + 55&nbsp;Cent erhoben.
                Der Betrag wird direkt auf dein RBank-Konto überwiesen (E-Mail-Adresse wird dafür aufgelöst).
              </p>
            </div>
            <VendorPayoutRequestButton />
          </div>
        </section>
      )}

      <section>
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-bold">Letzte bezahlte Bestellungen</h2>
          <a href="/admin/products" className="text-sm text-accent hover:underline font-medium">Alle Produkte</a>
        </div>
        {recentPaidOrders.length === 0 ? (
          <p className="text-mute text-sm">Noch keine Bestellungen.</p>
        ) : (
          <div className="space-y-2">
            {recentPaidOrders.map((o) => (
              <div key={o.id} className="flex items-center justify-between rounded-xl border border-line bg-white px-5 py-3">
                <div>
                  <p className="font-medium text-sm">{o.title}</p>
                  <p className="text-xs text-mute">
                    {o.buyerName ?? "POS"} &middot; {new Date(o.createdAt).toLocaleDateString("de-DE")}
                    {o.giftCardDeduction ? ` · Gutschein ${formatEuro(o.giftCardDeduction)}` : ""}
                  </p>
                </div>
                <div className="text-right">
                  <span className="text-sm font-bold">{formatEuro(o.amountCents + (o.giftCardDeduction ?? 0))}</span>
                  {o.giftCardDeduction ? <p className="text-[11px] text-mute">Mit Gutschein bezahlt</p> : <p className="text-[11px] text-mute">Direkt bezahlt</p>}
                </div>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
