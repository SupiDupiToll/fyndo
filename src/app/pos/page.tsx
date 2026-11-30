"use client";

import { useEffect, useState } from "react";
import { useUser, useHexclaveApp } from "@hexclave/next";
import { PosKiosk, type PosProduct } from "@/components/pos/pos-kiosk";
import type { PosSettings } from "@/lib/pos-settings";
import { queryParam, useApi } from "@/lib/use-api";

type BootstrapVendor = {
  id: string;
  displayName: string;
  sellerName: string | null;
  email: string;
};

type BootstrapProduct = {
  id: string;
  title: string;
  description: string;
  imageUrl: string | null;
  price: number;
  kind?: string;
  isContainer: boolean;
  isTopping: boolean;
  variants?: { id: string; name: string; priceCents: number }[] | null;
};

type PosBootstrap = {
  vendor: BootstrapVendor;
  products: BootstrapProduct[];
  settings: PosSettings;
};

type Me = {
  id: string;
  role: string;
  sellerName: string | null;
  email: string;
  displayName: string;
};

// Der RBank-API-Host ist zur Build-Zeit öffentlich bekannt. Über
// NEXT_PUBLIC_RBANK_API_URL überschreibbar, sonst derselbe Default wie im Go-Server.
const RBANK_BASE_URL = process.env.NEXT_PUBLIC_RBANK_API_URL ?? "https://rbank.sdtoll.de";

function toPosProduct(p: BootstrapProduct): PosProduct {
  return {
    id: p.id,
    title: p.title,
    description: p.description,
    imageUrl: p.imageUrl,
    price: p.price,
    isContainer: p.isContainer,
    isTopping: p.isTopping,
    variants: Array.isArray(p.variants) ? p.variants : [],
  };
}

export default function PosPage() {
  const user = useUser();
  const app = useHexclaveApp();

  const [vendorParam, setVendorParam] = useState<string | null>(null);
  const [paramReady, setParamReady] = useState(false);

  useEffect(() => {
    setVendorParam(queryParam("vendor"));
    setParamReady(true);
  }, []);

  useEffect(() => {
    if (user === null) app.redirectToSignIn();
  }, [user, app]);

  const bootstrapUrl =
    paramReady && user && vendorParam
      ? `/api/pos/bootstrap?vendor=${encodeURIComponent(vendorParam)}`
      : null;
  const { data, error, loading } = useApi<PosBootstrap>(bootstrapUrl);
  const { data: me, loading: meLoading } = useApi<Me>(user ? "/api/user/me" : null);

  if (!user) return null;

  if (!paramReady || loading || meLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="h-10 w-10 animate-spin rounded-full border-4 border-line border-t-accent" />
      </div>
    );
  }

  if (!vendorParam) {
    return <p className="max-w-[1200px] mx-auto px-6 py-16 text-center text-mute">Verkäufer fehlt.</p>;
  }

  if (error || !data) {
    return <p className="max-w-[1200px] mx-auto px-6 py-16 text-center text-mute">{error ?? "Verkäufer nicht gefunden."}</p>;
  }

  const vendorName = vendorParam.trim().toLowerCase();
  const isSuperAdmin = me?.role === "SUPER_ADMIN";
  const isOwnVendor =
    me?.sellerName?.trim().toLowerCase() === vendorName ||
    me?.displayName?.trim().toLowerCase() === vendorName;

  if (!isSuperAdmin && !isOwnVendor) {
    return <p className="max-w-[1200px] mx-auto px-6 py-16 text-center text-mute">Kein Zugriff.</p>;
  }

  const products = data.products
    .filter((p) => p.kind === undefined || p.kind === "PRODUCT")
    .map(toPosProduct);
  const toppings = products.filter((p) => p.isTopping);
  const gridProducts = products.filter((p) => !p.isTopping);

  if (gridProducts.length === 0) {
    return <p className="max-w-[1200px] mx-auto px-6 py-16 text-center text-mute">Keine Produkte vorhanden.</p>;
  }

  const resolvedVendorName = data.vendor.sellerName?.trim() || data.vendor.displayName;

  return (
    <>
      <link rel="preconnect" href={RBANK_BASE_URL} crossOrigin="anonymous" />
      <link rel="dns-prefetch" href={RBANK_BASE_URL} />
      <PosKiosk
        vendorName={resolvedVendorName}
        settings={data.settings}
        products={gridProducts}
        toppings={toppings}
        rbankBaseUrl={RBANK_BASE_URL}
      />
    </>
  );
}
