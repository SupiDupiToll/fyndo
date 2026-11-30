"use client";

import { useEffect, useState } from "react";
import { PosAdminDashboard } from "@/components/pos/pos-admin-dashboard";

type Me = {
  sellerName: string | null;
  displayName: string;
};

export default function AdminPosPage() {
  const [vendorName, setVendorName] = useState<string | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    fetch("/api/user/me", { cache: "no-store" })
      .then(async (response) => {
        if (!response.ok) {
          throw new Error("Nicht eingeloggt");
        }
        const me = (await response.json()) as Me;
        setVendorName(me.sellerName?.trim() || me.displayName);
      })
      .catch(() => setError("Kein Zugriff."));
  }, []);

  if (error) {
    return <p className="py-16 text-center text-mute">{error}</p>;
  }
  if (!vendorName) {
    return <p className="py-16 text-center text-mute">Lade…</p>;
  }
  return <PosAdminDashboard vendorName={vendorName} />;
}
