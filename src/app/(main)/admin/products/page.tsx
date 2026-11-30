"use client";

import Link from "next/link";
import { ProductListAdmin } from "@/components/pos/admin-product-list";
import { useApi } from "@/lib/use-api";

type AdminProduct = {
  id: string;
  title: string;
  price: number;
  imageUrl: string | null;
  isActive: boolean;
  posVisible: boolean;
  posOnly: boolean;
  isContainer: boolean;
  isTopping: boolean;
  ordersCount: number;
  sellerLabel: string;
};

type Me = {
  id: string;
  role: string;
  sellerName: string | null;
  email: string;
  displayName: string;
};

export default function AdminProductsPage() {
  const { data: products, error, loading } = useApi<AdminProduct[]>("/api/admin/products");
  const { data: user } = useApi<Me>("/api/user/me");

  if (loading) {
    return (
      <div className="flex items-center justify-center py-16">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-line border-t-accent" />
      </div>
    );
  }

  if (error || !products) {
    return <p className="text-red-600">{error ?? "Produkte konnten nicht geladen werden."}</p>;
  }

  const isSuperAdmin = user?.role === "SUPER_ADMIN";
  const vendorName = user?.sellerName?.trim() || user?.displayName || "";

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Produkte</h1>
          <p className="text-sm text-mute mt-1">
            Mit dem POS-Schalter legst du fest, welche Produkte im Kiosk auf{" "}
            <a href={`/pos?vendor=${encodeURIComponent(vendorName)}`} target="_blank" className="text-accent hover:underline">
              /pos?vendor={vendorName}
            </a>{" "}
            angezeigt werden.
          </p>
        </div>
        <Link href="/admin/products/create" className="rounded-xl bg-accent px-5 py-2.5 text-sm font-bold text-white hover:bg-blue-700 transition-colors">
          + Neu
        </Link>
      </div>

      {products.length === 0 ? (
        <p className="text-mute">Noch keine Produkte.</p>
      ) : (
        <ProductListAdmin
          showSeller={isSuperAdmin}
          products={products.map((p) => ({
            id: p.id,
            title: p.title,
            price: p.price,
            imageUrl: p.imageUrl,
            isActive: p.isActive,
            posVisible: p.posVisible,
            posOnly: p.posOnly,
            isContainer: p.isContainer,
            isTopping: p.isTopping,
            ordersCount: p.ordersCount,
            sellerLabel: p.sellerLabel,
          }))}
        />
      )}
    </div>
  );
}
