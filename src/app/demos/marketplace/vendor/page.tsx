"use client";

import { useEffect, useState } from "react";
import { getDemoVendorProducts } from "@/lib/demo-data";
import { DemoProductCard } from "@/components/demo/demo-product-card";

export default function DemoVendorPage() {
  const [name, setName] = useState<string | null>(null);

  useEffect(() => {
    setName(new URLSearchParams(window.location.search).get("name") ?? "");
  }, []);

  if (name === null) {
    return <p className="max-w-[1440px] mx-auto px-4 sm:px-6 py-8 sm:py-10 text-mute">Lade…</p>;
  }

  const vendorName = name.trim();
  const products = vendorName ? getDemoVendorProducts(vendorName) : [];

  if (products.length === 0) {
    return (
      <div className="max-w-[1440px] mx-auto px-4 sm:px-6 py-8 sm:py-10">
        <h1 className="text-3xl font-bold tracking-tight">Verkäufer nicht gefunden</h1>
        <p className="text-mute mt-2">Für diesen Verkäufer gibt es in der Demo keine Produkte.</p>
      </div>
    );
  }

  const resolvedVendorName =
    products[0].seller.sellerName ?? products[0].seller.displayName ?? vendorName;

  return (
    <div className="max-w-[1440px] mx-auto px-4 sm:px-6 py-8 sm:py-10">
      <div className="mb-6 sm:mb-10">
        <h1 className="text-3xl sm:text-4xl font-bold tracking-tight">{resolvedVendorName}</h1>
        <p className="text-mute mt-2">Alle Produkte von {resolvedVendorName}.</p>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        {products.map((product) => (
          <DemoProductCard key={product.id} product={product} />
        ))}
      </div>
    </div>
  );
}
