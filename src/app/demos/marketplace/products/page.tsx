"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { getDemoProduct, demoPriceLabel } from "@/lib/demo-data";
import { DemoVariantPicker } from "@/components/demo/demo-variant-picker";
import { DemoProductCard } from "@/components/demo/demo-product-card";
import { getDemoMarketplaceProducts } from "@/lib/demo-data";

function useQueryParams() {
  const [params, setParams] = useState<URLSearchParams>(new URLSearchParams());
  useEffect(() => {
    setParams(new URLSearchParams(window.location.search));
  }, []);
  return params;
}

export default function DemoProductsPage() {
  const params = useQueryParams();
  const id = params.get("id");
  const query = (params.get("q") ?? "").trim();

  if (id === null) {
    return <DemoProductList query={query} />;
  }
  return <DemoProductDetail id={id} />;
}

function DemoProductList({ query }: { query: string }) {
  const products = getDemoMarketplaceProducts(query);

  return (
    <div className="max-w-[1440px] mx-auto px-4 sm:px-6 py-8 sm:py-10">
      <div className="flex items-center justify-between mb-6 sm:mb-8">
        <h1 className="text-xl sm:text-2xl font-bold">
          {query ? <>Suche: &ldquo;{query}&rdquo;</> : "Produkte"}
          <span className="text-mute font-normal text-sm ml-2">({products.length} Treffer)</span>
        </h1>
      </div>

      {products.length === 0 ? (
        <div className="text-center py-16">
          <p className="text-mute">Keine Produkte gefunden.</p>
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
          {products.map((product) => (
            <DemoProductCard key={product.id} product={product} />
          ))}
        </div>
      )}
    </div>
  );
}

function DemoProductDetail({ id }: { id: string }) {
  const product = getDemoProduct(id);

  if (!product) {
    return (
      <div className="flex flex-col items-center justify-center py-16 text-center">
        <h1 className="text-3xl font-bold">Produkt nicht gefunden</h1>
        <Link href="/demos/marketplace/products" className="mt-6 rounded-full bg-accent px-6 py-3 text-sm font-bold text-white hover:bg-blue-700 transition-all">
          Zurück
        </Link>
      </div>
    );
  }

  const priceLabel = demoPriceLabel(product);
  const variants = product.kind === "PRODUCT" ? (product.variants ?? []) : [];

  return (
    <div className="max-w-[1200px] mx-auto px-4 sm:px-6 py-8 sm:py-10">
      <div className="grid gap-8 md:gap-12 md:grid-cols-2 items-start">
        <div className="aspect-square overflow-hidden rounded-3xl bg-tile">
          {product.imageUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img src={product.imageUrl} alt={product.title} className="h-full w-full object-contain p-6 sm:p-8" />
          ) : (
            <div className="flex h-full items-center justify-center text-mute">
              {product.kind === "VOUCHER" ? "Gutschein" : "Kein Bild"}
            </div>
          )}
        </div>

        <div className="flex flex-col justify-center">
          <div className="mb-4 flex flex-wrap items-center gap-3">
            <span className="text-xs font-bold text-accent uppercase tracking-wider bg-accent/10 px-3 py-1 rounded-full">
              {product.kind === "VOUCHER" ? "Gutschein" : "Produkt"}
            </span>
            <Link
              href={`/demos/marketplace/vendor?name=${encodeURIComponent(product.seller.sellerName ?? product.seller.displayName ?? "")}`}
              className="text-xs text-mute hover:text-accent transition-colors"
            >
              von <strong className="text-ink">{product.seller.sellerName ?? product.seller.displayName ?? "Unbekannt"}</strong>
            </Link>
          </div>
          <h1 className="text-3xl sm:text-4xl font-bold tracking-tight">{product.title}</h1>
          <p className="mt-4 sm:mt-6 text-mute leading-relaxed">{product.description}</p>

          {variants.length > 0 ? (
            <DemoVariantPicker
              productId={product.id}
              variants={variants}
              basePriceCents={product.price}
            />
          ) : (
            <>
              <p className="mt-6 sm:mt-8 text-3xl font-black">{priceLabel}</p>
              <Link
                href={`/demos/marketplace/checkout?id=${encodeURIComponent(product.id)}`}
                className="mt-8 inline-flex items-center justify-center bg-accent text-white px-10 py-4 rounded-xl font-bold text-lg hover:bg-accent-hover transition-all w-full sm:w-auto"
              >
                Jetzt kaufen
              </Link>
            </>
          )}
        </div>
      </div>
    </div>
  );
}
