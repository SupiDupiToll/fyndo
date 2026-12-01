"use client";

import { PosAdminDashboard } from "@/components/pos/pos-admin-dashboard";
import { useMe } from "@/lib/me";

export default function AdminPosPage() {
  const { data: me, loading } = useMe();

  if (loading) {
    return <p className="py-16 text-center text-mute">Lade…</p>;
  }

  const vendorName = me ? (me.sellerName?.trim() || me.displayName) : null;
  if (!vendorName) {
    return <p className="py-16 text-center text-mute">Kein Zugriff.</p>;
  }

  return <PosAdminDashboard vendorName={vendorName} />;
}
