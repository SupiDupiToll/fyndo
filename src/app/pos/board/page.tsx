"use client";

import { useEffect, useState } from "react";
import { useUser, useHexclaveApp } from "@hexclave/next";
import { PosOrderBoard } from "@/components/pos/pos-order-board";
import { queryParam, useApi } from "@/lib/use-api";

type BootstrapVendor = {
  id: string;
  displayName: string;
  sellerName: string | null;
  email: string;
};

type PosBootstrap = {
  vendor: BootstrapVendor;
  products: unknown[];
  settings: unknown;
};

type Me = {
  id: string;
  role: string;
  sellerName: string | null;
  email: string;
  displayName: string;
};

export default function PosBoardPage() {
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

  const resolvedVendorName = data.vendor.sellerName?.trim() || data.vendor.displayName;

  return <PosOrderBoard vendorName={resolvedVendorName} />;
}
