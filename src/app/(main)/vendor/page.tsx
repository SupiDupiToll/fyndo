"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { formatEuro } from "@/lib/format";
import { getProductPriceLabel } from "@/lib/shop";
import { parseVariants } from "@/lib/product-variants";
import { useApi } from "@/lib/use-api";

type Product = {
  id: string;
  title: string;
  imageUrl: string | null;
  price: number;
  kind: "PRODUCT" | "VOUCHER";
  variants: unknown;
};

type VendorResponse = {
  sellerName: string;
  products: Product[];
};

// `getProductPriceLabel` erwartet den generierten Prisma-Typ; die API liefert
// dieselbe Form zur Laufzeit.
function toShopProduct(product: Product) {
  return product as unknown as Parameters<typeof getProductPriceLabel>[0];
}

export default function VendorPage() {
  const [params, setParams] = useState<URLSearchParams | null>(null);

  useEffect(() => {
    setParams(new URLSearchParams(window.location.search));
  }, []);

  const name = params?.get("name")?.trim() ?? "";
  const { data, error, loading } = useApi<VendorResponse>(
    params && name ? `/api/vendor/${encodeURIComponent(name)}` : null,
  );

  if (!params) {
    return (
      <div className="flex flex-col items-center justify-center py-16">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-accent" />
      </div>
    );
  }

  if (name && (loading || (!data && !error))) {
    return (
      <div className="flex flex-col items-center justify-center py-16">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-accent" />
      </div>
    );
  }

  if (!name || error || !data) {
    return (
      <div className="max-w-[1440px] mx-auto px-4 sm:px-6 py-16 text-center">
        <h1 className="text-3xl font-bold">Verkäufer nicht gefunden</h1>
        <p className="mt-2 text-mute">{error ?? "Dieser Verkäufer hat keine Produkte."}</p>
        <Link href="/" className="mt-6 inline-flex rounded-full bg-accent px-8 py-3 text-sm font-bold text-white hover:bg-blue-700 transition-all">
          Zurück zum Shop
        </Link>
      </div>
    );
  }

  const products = data.products;
  const resolvedVendorName = data.sellerName || name;

  return (
    <div className="max-w-[1440px] mx-auto px-4 sm:px-6 py-8 sm:py-10">
      <div className="mb-6 sm:mb-10">
        <h1 className="text-3xl sm:text-4xl font-bold tracking-tight">{resolvedVendorName}</h1>
        <p className="text-mute mt-2">Alle Produkte von {resolvedVendorName}.</p>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        {products.map((product) => {
          const cardVariants = product.kind === "PRODUCT" ? (parseVariants(product.variants) ?? []) : [];
          return (
          <div key={product.id} className="border border-line rounded-2xl p-4 hover:shadow-lg transition-all bg-white flex flex-col">
            <Link href={`/products?id=${encodeURIComponent(product.id)}`} className="block">
              <div className="aspect-square rounded-xl overflow-hidden bg-surf mb-4">
                {product.imageUrl ? (
                  <img className="w-full h-full object-contain p-4" src={product.imageUrl} alt={product.title} />
                ) : (
                  <div className="w-full h-full flex items-center justify-center text-mute text-sm">Kein Bild</div>
                )}
              </div>
              <h3 className="font-bold">{product.title}</h3>
            </Link>
            <p className="text-lg font-black mt-2">{getProductPriceLabel(toShopProduct(product))}</p>
            {cardVariants.length > 0 && (
              <div className="mt-2 flex flex-wrap gap-1">
                {cardVariants.slice(0, 3).map((v) => (
                  <span key={v.id} className="rounded-full border border-line bg-surf px-2 py-0.5 text-[11px] font-medium text-mute">
                    {v.name} · {formatEuro(v.priceCents)}
                  </span>
                ))}
                {cardVariants.length > 3 && (
                  <span className="rounded-full border border-line bg-white px-2 py-0.5 text-[11px] font-medium text-mute">
                    +{cardVariants.length - 3}
                  </span>
                )}
              </div>
            )}
            <Link href={`/checkout?productId=${encodeURIComponent(product.id)}`} className="mt-4 block w-full text-center bg-accent text-white py-3 rounded-xl font-bold hover:bg-blue-700 transition-colors">
              Jetzt kaufen
            </Link>
          </div>
          );
        })}
      </div>
    </div>
  );
}
