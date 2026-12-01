"use client";

import { useEffect, useRef, useState } from "react";
import {
  SHIPPING_VOUCHER_BENEFIT_LABELS,
  voucherBenefitLabel,
  voucherUsageLabel,
  type ShippingVoucherBenefit,
} from "@/lib/shipping-voucher";

type Activation = {
  id: string;
  code: string;
  status: "ACTIVE" | "USED" | "CANCELLED";
  activatedAt: string;
  usedAt?: string | null;
  user: { displayName: string; email: string };
};

type AdminVoucher = {
  id: string;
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
  validUntil: string | null;
  isActive: boolean;
  createdAt: string;
  _count?: { activations: number };
  activations?: Activation[];
};

function activationCount(voucher: AdminVoucher): number {
  if (voucher.activations) {
    return voucher.activations.filter((activation) => activation.status !== "CANCELLED").length;
  }
  return voucher._count?.activations ?? 0;
}

function activationTotal(voucher: AdminVoucher): number {
  return voucher.activations?.length ?? voucher._count?.activations ?? 0;
}

type MerchantResult = {
  merchantId: number;
  name: string;
  merchantDomain: string;
  cashbackRate: string;
  squareLogoUrl: string;
};

type Draft = {
  title: string;
  description: string;
  merchantId: number | null;
  shopName: string;
  shopDomain: string;
  logoUrl: string;
  benefit: ShippingVoucherBenefit;
  discount: string;
  maxUses: string;
  perUserLimit: string;
  validUntil: string;
  isActive: boolean;
};

const EMPTY_DRAFT: Draft = {
  title: "",
  description: "",
  merchantId: null,
  shopName: "",
  shopDomain: "",
  logoUrl: "",
  benefit: "FREE_SHIPPING",
  discount: "",
  maxUses: "",
  perUserLimit: "1",
  validUntil: "",
  isActive: true,
};

const LOGO_BASE = "https://dep.tcb-cdn.com";

function logoUrlFromMerchant(path: string): string {
  if (!path) return "";
  return path.startsWith("http") ? path : `${LOGO_BASE}${path}`;
}

function toDateInput(value: string | null): string {
  if (!value) return "";
  const date = new Date(value);
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

function parseAmount(value: string): number {
  return Math.round(parseFloat(value.replace(",", ".")) * 100);
}

const ACTIVATION_STATUS_LABELS: Record<Activation["status"], string> = {
  ACTIVE: "Aktiv",
  USED: "Eingelöst",
  CANCELLED: "Storniert",
};

export function AdminShippingVouchers() {
  const [vouchers, setVouchers] = useState<AdminVoucher[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [formOpen, setFormOpen] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [shopMode, setShopMode] = useState<"search" | "manual">("search");
  const [draft, setDraft] = useState<Draft>(EMPTY_DRAFT);
  const [merchantSearch, setMerchantSearch] = useState("");
  const [merchantResults, setMerchantResults] = useState<MerchantResult[]>([]);
  const [searchingMerchants, setSearchingMerchants] = useState(false);
  const requestRef = useRef<AbortController | null>(null);

  function load() {
    setLoading(true);
    fetch("/api/admin/shipping-vouchers", { cache: "no-store" })
      .then((response) => response.json())
      .then((data) => {
        if (Array.isArray(data)) setVouchers(data);
        else setError(data?.error ?? "Gutscheine konnten nicht geladen werden.");
      })
      .catch(() => setError("Gutscheine konnten nicht geladen werden."))
      .finally(() => setLoading(false));
  }

  useEffect(() => {
    load();
  }, []);

  useEffect(() => {
    const query = merchantSearch.trim();
    if (query.length < 2) {
      setMerchantResults([]);
      setSearchingMerchants(false);
      return;
    }

    const timer = window.setTimeout(async () => {
      requestRef.current?.abort();
      const controller = new AbortController();
      requestRef.current = controller;
      setSearchingMerchants(true);
      try {
        const response = await fetch(
          `/api/rabatt/merchants?limit=8&sort=name-asc&search=${encodeURIComponent(query)}`,
          { signal: controller.signal },
        );
        const data = (await response.json()) as { items?: MerchantResult[] };
        setMerchantResults(data.items ?? []);
      } catch (err) {
        if (!(err instanceof DOMException && err.name === "AbortError")) {
          setMerchantResults([]);
        }
      } finally {
        setSearchingMerchants(false);
      }
    }, 250);

    return () => {
      window.clearTimeout(timer);
      requestRef.current?.abort();
    };
  }, [merchantSearch]);

  function updateDraft<K extends keyof Draft>(key: K, value: Draft[K]) {
    setDraft((current) => ({ ...current, [key]: value }));
  }

  function selectMerchant(merchant: MerchantResult) {
    setShopMode("search");
    setDraft((current) => ({
      ...current,
      merchantId: merchant.merchantId,
      shopName: merchant.name,
      shopDomain: merchant.merchantDomain,
      logoUrl: logoUrlFromMerchant(merchant.squareLogoUrl),
    }));
    setMerchantSearch("");
    setMerchantResults([]);
  }

  function resetForm() {
    setDraft(EMPTY_DRAFT);
    setEditingId(null);
    setShopMode("search");
    setMerchantSearch("");
    setMerchantResults([]);
    setError("");
  }

  function switchToManualShop() {
    setShopMode("manual");
    setMerchantSearch("");
    setMerchantResults([]);
    setDraft((current) => ({ ...current, merchantId: null }));
  }

  function startCreate() {
    resetForm();
    setFormOpen(true);
  }

  function startEdit(voucher: AdminVoucher) {
    setEditingId(voucher.id);
    setShopMode(voucher.merchantId === null ? "manual" : "search");
    setMerchantSearch("");
    setMerchantResults([]);
    setDraft({
      title: voucher.title,
      description: voucher.description ?? "",
      merchantId: voucher.merchantId,
      shopName: voucher.shopName,
      shopDomain: voucher.shopDomain ?? "",
      logoUrl: voucher.logoUrl ?? "",
      benefit: voucher.benefit,
      discount:
        voucher.discountCents !== null
          ? (voucher.discountCents / 100).toFixed(2).replace(".", ",")
          : "",
      maxUses: voucher.maxUses !== null ? String(voucher.maxUses) : "",
      perUserLimit: String(voucher.perUserLimit),
      validUntil: toDateInput(voucher.validUntil),
      isActive: voucher.isActive,
    });
    setFormOpen(true);
    setError("");
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  async function handleSave() {
    setSaving(true);
    setError("");

    const payload = {
      title: draft.title,
      description: draft.description,
      merchantId: draft.merchantId,
      shopName: draft.shopName,
      shopDomain: draft.shopDomain,
      logoUrl: draft.logoUrl,
      benefit: draft.benefit,
      discountCents:
        draft.benefit === "SHIPPING_DISCOUNT" && draft.discount.trim()
          ? parseAmount(draft.discount)
          : null,
      maxUses: draft.maxUses.trim() ? Number(draft.maxUses) : null,
      perUserLimit: draft.perUserLimit.trim() ? Number(draft.perUserLimit) : 1,
      validUntil: draft.validUntil || null,
      isActive: draft.isActive,
    };

    try {
      const response = await fetch(
        editingId ? `/api/admin/shipping-vouchers/${editingId}` : "/api/admin/shipping-vouchers",
        {
          method: editingId ? "PATCH" : "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        },
      );
      const data = (await response.json()) as { error?: string };
      if (!response.ok) {
        setError(data.error ?? "Gutschein konnte nicht gespeichert werden.");
        return;
      }
      resetForm();
      setFormOpen(false);
      load();
    } catch {
      setError("Gutschein konnte nicht gespeichert werden.");
    } finally {
      setSaving(false);
    }
  }

  async function handleDelete(voucher: AdminVoucher) {
    if (!window.confirm(`Versandgutschein „${voucher.title}“ wirklich löschen?`)) return;
    setError("");
    try {
      const response = await fetch(`/api/admin/shipping-vouchers/${voucher.id}`, {
        method: "DELETE",
      });
      if (!response.ok) {
        const data = (await response.json()) as { error?: string };
        setError(data.error ?? "Gutschein konnte nicht gelöscht werden.");
        return;
      }
      if (editingId === voucher.id) {
        resetForm();
        setFormOpen(false);
      }
      load();
    } catch {
      setError("Gutschein konnte nicht gelöscht werden.");
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Versandgutscheine</h2>
          <p className="text-mute text-sm mt-1">
            Aktiviere Gutscheine für Shops, lege Logo, Rabatt und Nutzung fest.
          </p>
        </div>
        <button
          type="button"
          onClick={startCreate}
          className="shrink-0 rounded-xl bg-accent px-5 py-2.5 text-sm font-bold text-white hover:bg-blue-700 transition-colors"
        >
          + Neuer Gutschein
        </button>
      </div>

      {error ? <p className="text-sm text-red-600">{error}</p> : null}

      {formOpen ? (
        <div className="rounded-2xl border border-line bg-white p-5 sm:p-6">
          <div className="flex items-center justify-between gap-3 mb-5">
            <h3 className="text-lg font-bold">
              {editingId ? "Gutschein bearbeiten" : "Neuen Gutschein anlegen"}
            </h3>
            <button
              type="button"
              onClick={() => {
                setFormOpen(false);
                resetForm();
              }}
              className="text-mute hover:text-ink text-xl leading-none"
              aria-label="Schließen"
            >
              &times;
            </button>
          </div>

          <div className="space-y-5">
            <div>
              <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
                <label className="block text-sm font-bold text-ink">Shop</label>
                <div className="flex gap-1 rounded-lg bg-tile p-1">
                  <button
                    type="button"
                    onClick={() => setShopMode("search")}
                    className={`rounded-md px-3 py-1.5 text-xs font-bold transition-colors ${
                      shopMode === "search" ? "bg-white text-ink shadow-sm" : "text-mute hover:text-ink"
                    }`}
                  >
                    Cashback-Shop
                  </button>
                  <button
                    type="button"
                    onClick={switchToManualShop}
                    className={`rounded-md px-3 py-1.5 text-xs font-bold transition-colors ${
                      shopMode === "manual" ? "bg-white text-ink shadow-sm" : "text-mute hover:text-ink"
                    }`}
                  >
                    Manuell
                  </button>
                </div>
              </div>

              {shopMode === "search" ? (
                <>
                  <div className="relative">
                    <input
                      value={merchantSearch}
                      onChange={(event) => setMerchantSearch(event.target.value)}
                      placeholder="Cashback-Shop suchen (Name oder Domain)..."
                      className="w-full rounded-xl border border-line px-4 py-3 text-sm outline-none focus:border-accent"
                    />
                    {merchantResults.length > 0 || searchingMerchants ? (
                      <div className="absolute left-0 right-0 top-full z-20 mt-2 overflow-hidden rounded-xl border border-line bg-white shadow-xl">
                        {searchingMerchants ? (
                          <p className="px-4 py-3 text-sm text-mute">Suche...</p>
                        ) : (
                          merchantResults.map((merchant) => (
                            <button
                              key={merchant.merchantId}
                              type="button"
                              onClick={() => selectMerchant(merchant)}
                              className="flex w-full items-center gap-3 px-4 py-3 text-left hover:bg-surf transition-colors"
                            >
                              {/* eslint-disable-next-line @next/next/no-img-element */}
                              <img
                                src={logoUrlFromMerchant(merchant.squareLogoUrl)}
                                alt=""
                                className="h-8 w-8 rounded object-contain"
                              />
                              <span className="min-w-0">
                                <span className="block truncate text-sm font-bold">{merchant.name}</span>
                                <span className="block truncate text-xs text-mute">
                                  {merchant.merchantDomain}
                                </span>
                              </span>
                              <span className="ml-auto shrink-0 rounded-full bg-tile px-2.5 py-1 text-xs font-bold text-accent">
                                {merchant.cashbackRate}
                              </span>
                            </button>
                          ))
                        )}
                      </div>
                    ) : null}
                  </div>
                  <div className="mt-1.5 flex flex-wrap items-center justify-between gap-2">
                    <p className="text-xs text-mute">
                      Auswahl füllt Shop-Name, Domain und Logo automatisch.
                    </p>
                    <button
                      type="button"
                      onClick={switchToManualShop}
                      className="text-xs font-bold text-accent hover:underline"
                    >
                      Shop nicht dabei? Manuell eintragen
                    </button>
                  </div>
                </>
              ) : (
                <div className="rounded-xl border border-dashed border-line bg-surf px-4 py-3">
                  <p className="text-sm font-semibold text-ink">Shop manuell eintragen</p>
                  <p className="mt-0.5 text-xs text-mute">
                    Für Shops, die nicht im Cashback-Programm sind. Name ist Pflicht, Domain und
                    Logo-URL sind optional – einfach die Felder unten ausfüllen.
                  </p>
                </div>
              )}
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-sm font-bold text-ink mb-2">Titel *</label>
                <input
                  value={draft.title}
                  onChange={(event) => updateDraft("title", event.target.value)}
                  placeholder="z.B. Versandkostenfrei bei RundiShop"
                  className="w-full rounded-xl border border-line px-4 py-3 text-sm outline-none focus:border-accent"
                />
              </div>
              <div>
                <label className="block text-sm font-bold text-ink mb-2">Shop-Name *</label>
                <input
                  value={draft.shopName}
                  onChange={(event) => updateDraft("shopName", event.target.value)}
                  placeholder="z.B. RundiShop"
                  className="w-full rounded-xl border border-line px-4 py-3 text-sm outline-none focus:border-accent"
                />
              </div>
            </div>

            <div>
              <label className="block text-sm font-bold text-ink mb-2">Beschreibung</label>
              <textarea
                value={draft.description}
                onChange={(event) => updateDraft("description", event.target.value)}
                rows={2}
                placeholder="Kurzer Hinweis, der auf der Gutschein-Karte erscheint."
                className="w-full resize-none rounded-xl border border-line px-4 py-3 text-sm outline-none focus:border-accent"
              />
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-sm font-bold text-ink mb-2">Shop-Domain</label>
                <input
                  value={draft.shopDomain}
                  onChange={(event) => updateDraft("shopDomain", event.target.value)}
                  placeholder="https://www.shop.de"
                  className="w-full rounded-xl border border-line px-4 py-3 text-sm outline-none focus:border-accent"
                />
              </div>
              <div>
                <label className="block text-sm font-bold text-ink mb-2">Logo-URL</label>
                <div className="flex items-center gap-3">
                  {draft.logoUrl ? (
                    // eslint-disable-next-line @next/next/no-img-element
                    <img
                      src={draft.logoUrl}
                      alt=""
                      className="h-11 w-11 shrink-0 rounded-lg border border-line object-contain p-1"
                    />
                  ) : null}
                  <input
                    value={draft.logoUrl}
                    onChange={(event) => updateDraft("logoUrl", event.target.value)}
                    placeholder="https://.../logo.png"
                    className="w-full rounded-xl border border-line px-4 py-3 text-sm outline-none focus:border-accent"
                  />
                </div>
              </div>
            </div>

            <div>
              <span className="block text-sm font-bold text-ink mb-2">Versand-Vorteil</span>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                {(["FREE_SHIPPING", "SHIPPING_DISCOUNT"] as const).map((benefit) => (
                  <button
                    key={benefit}
                    type="button"
                    onClick={() => updateDraft("benefit", benefit)}
                    className={`rounded-xl border px-4 py-3 text-left transition-colors ${
                      draft.benefit === benefit
                        ? "border-accent bg-accent/5"
                        : "border-line hover:bg-surf"
                    }`}
                  >
                    <span className="block text-sm font-bold">
                      {SHIPPING_VOUCHER_BENEFIT_LABELS[benefit]}
                    </span>
                    <span className="mt-0.5 block text-xs text-mute">
                      {benefit === "FREE_SHIPPING"
                        ? "Der Kunde zahlt keine Versandkosten."
                        : "Ein fester Betrag wird von den Versandkosten abgezogen."}
                    </span>
                  </button>
                ))}
              </div>
            </div>

            {draft.benefit === "SHIPPING_DISCOUNT" ? (
              <div className="max-w-xs">
                <label className="block text-sm font-bold text-ink mb-2">Versandrabatt (€) *</label>
                <input
                  value={draft.discount}
                  onChange={(event) => updateDraft("discount", event.target.value)}
                  inputMode="decimal"
                  placeholder="z.B. 2,50"
                  className="w-full rounded-xl border border-line px-4 py-3 text-sm outline-none focus:border-accent"
                />
              </div>
            ) : null}

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              <div>
                <label className="block text-sm font-bold text-ink mb-2">Codes pro Person</label>
                <input
                  type="number"
                  min={0}
                  value={draft.perUserLimit}
                  onChange={(event) => updateDraft("perUserLimit", event.target.value)}
                  className="w-full rounded-xl border border-line px-4 py-3 text-sm outline-none focus:border-accent"
                />
                <p className="mt-1 text-xs text-mute">0 = unbegrenzt, 1 = ein aktiver Code gleichzeitig</p>
              </div>
              <div>
                <label className="block text-sm font-bold text-ink mb-2">Max. gesamt</label>
                <input
                  type="number"
                  min={1}
                  value={draft.maxUses}
                  onChange={(event) => updateDraft("maxUses", event.target.value)}
                  placeholder="Unbegrenzt"
                  className="w-full rounded-xl border border-line px-4 py-3 text-sm outline-none focus:border-accent"
                />
                <p className="mt-1 text-xs text-mute">Leer = unbegrenzt</p>
              </div>
              <div>
                <label className="block text-sm font-bold text-ink mb-2">Gültig bis</label>
                <input
                  type="date"
                  value={draft.validUntil}
                  onChange={(event) => updateDraft("validUntil", event.target.value)}
                  className="w-full rounded-xl border border-line px-4 py-3 text-sm outline-none focus:border-accent"
                />
              </div>
            </div>

            <label className="flex items-center gap-2.5 text-sm font-medium">
              <input
                type="checkbox"
                checked={draft.isActive}
                onChange={(event) => updateDraft("isActive", event.target.checked)}
                className="h-4 w-4 accent-[var(--color-accent)]"
              />
              Gutschein ist für Kunden sichtbar und aktivierbar
            </label>

            <div className="flex gap-2 border-t border-line pt-4">
              <button
                type="button"
                onClick={() => void handleSave()}
                disabled={saving}
                className="rounded-xl bg-accent px-6 py-2.5 text-sm font-bold text-white hover:bg-blue-700 transition-colors disabled:opacity-50"
              >
                {saving ? "Speichern..." : editingId ? "Änderungen speichern" : "Gutschein anlegen"}
              </button>
              <button
                type="button"
                onClick={() => {
                  setFormOpen(false);
                  resetForm();
                }}
                className="rounded-xl border border-line px-5 py-2.5 text-sm font-bold hover:bg-surf transition-colors"
              >
                Abbrechen
              </button>
            </div>
          </div>
        </div>
      ) : null}

      {loading ? (
        <p className="text-mute">Lade...</p>
      ) : vouchers.length === 0 ? (
        <p className="text-mute">Noch keine Versandgutscheine angelegt.</p>
      ) : (
        <div className="space-y-3">
          {vouchers.map((voucher) => (
            <div key={voucher.id} className="rounded-2xl border border-line bg-white p-5">
              <div className="flex flex-col sm:flex-row sm:items-start justify-between gap-3">
                <div className="flex items-start gap-3 min-w-0">
                  {voucher.logoUrl ? (
                    // eslint-disable-next-line @next/next/no-img-element
                    <img
                      src={voucher.logoUrl}
                      alt=""
                      className="h-11 w-11 shrink-0 rounded-lg border border-line object-contain p-1"
                    />
                  ) : (
                    <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg bg-tile font-bold text-accent">
                      {voucher.shopName.slice(0, 1).toUpperCase()}
                    </div>
                  )}
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <p className="font-bold">{voucher.title}</p>
                      <span
                        className={`rounded-full px-2.5 py-0.5 text-[11px] font-bold ${
                          voucher.isActive
                            ? "bg-green-50 text-green-700"
                            : "bg-gray-100 text-gray-500"
                        }`}
                      >
                        {voucher.isActive ? "Aktiv" : "Inaktiv"}
                      </span>
                      {voucher.merchantId === null ? (
                        <span className="rounded-full bg-tile px-2.5 py-0.5 text-[11px] font-bold text-mute">
                          Manueller Shop
                        </span>
                      ) : null}
                    </div>
                    <p className="text-sm text-mute">
                      {voucher.shopName}
                      {voucher.shopDomain ? ` · ${voucher.shopDomain}` : ""}
                    </p>
                    <p className="mt-1 text-sm font-semibold text-accent">
                      {voucherBenefitLabel(voucher.benefit, voucher.discountCents)}
                      <span className="text-mute font-normal"> · {voucherUsageLabel(voucher.perUserLimit)}</span>
                    </p>
                    <p className="mt-1 text-xs text-mute">
                      {activationCount(voucher)}
                      {voucher.maxUses !== null ? ` / ${voucher.maxUses}` : ""} belegt
                      {voucher.validUntil
                        ? ` · gültig bis ${new Date(voucher.validUntil).toLocaleDateString("de-DE")}`
                        : ""}
                    </p>
                  </div>
                </div>

                <div className="flex shrink-0 gap-2">
                  <button
                    type="button"
                    onClick={() => startEdit(voucher)}
                    className="rounded-lg border border-line px-4 py-2 text-sm font-bold hover:bg-surf transition-colors"
                  >
                    Bearbeiten
                  </button>
                  <button
                    type="button"
                    onClick={() => void handleDelete(voucher)}
                    className="rounded-lg border border-red-200 bg-red-50 px-4 py-2 text-sm font-bold text-red-600 hover:bg-red-100 transition-colors"
                  >
                    Löschen
                  </button>
                </div>
              </div>

              {activationTotal(voucher) > 0 ? (
                <details className="mt-4 border-t border-line pt-3">
                  <summary className="cursor-pointer text-sm font-bold text-mute">
                    {activationTotal(voucher)} Aktivierung
                    {activationTotal(voucher) === 1 ? "" : "en"} anzeigen
                  </summary>
                  <div className="mt-3 space-y-2">
                    {(voucher.activations ?? []).map((activation) => (
                      <div
                        key={activation.id}
                        className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-surf px-3 py-2 text-xs"
                      >
                        <span className="min-w-0">
                          <span className="block font-semibold text-ink">
                            {voucher.title || voucher.shopName}
                          </span>
                          <span className="block text-[11px] text-mute">
                            {voucher.shopName} ·{" "}
                            {voucherBenefitLabel(voucher.benefit, voucher.discountCents)}
                          </span>
                        </span>
                        <code className="font-mono font-bold text-ink">{activation.code}</code>
                        <span className="text-mute">
                          {activation.user.displayName} ({activation.user.email})
                        </span>
                        <span className="text-mute">
                          {new Date(activation.activatedAt).toLocaleDateString("de-DE")}
                          {activation.usedAt
                            ? ` · eingelöst ${new Date(activation.usedAt).toLocaleDateString("de-DE")}`
                            : ""}
                        </span>
                        <span className="rounded-full bg-white px-2 py-0.5 font-bold">
                          {ACTIVATION_STATUS_LABELS[activation.status]}
                        </span>
                      </div>
                    ))}
                  </div>
                </details>
              ) : null}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
