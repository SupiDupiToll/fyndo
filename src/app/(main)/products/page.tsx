"use client";

import Link from "next/link";
import { Suspense } from "react";
import { useSearchParams } from "next/navigation";
import { useUser, useHexclaveApp } from "@hexclave/next";
import { formatEuro } from "@/lib/format";
import { getProductPriceLabel } from "@/lib/shop";
import { getVendorName } from "@/lib/vendor";
import { parseVariants, type ProductVariant } from "@/lib/product-variants";
import { ProductVariantPicker } from "@/components/product-variant-picker";
import { useApi } from "@/lib/use-api";

type Seller = {
  sellerName: string | null;
  displayName: string;
};

type Product = {
  id: string;
  title: string;
  description: string;
  imageUrl: string | null;
  price: number;
  kind: "PRODUCT" | "VOUCHER";
  variants: unknown;
  isActive: boolean;
  posOnly: boolean;
  seller: Seller;
};

// Die Go-API liefert die Produkte in der Prisma-Form; `getProductPriceLabel`
// erwartet den generierten Prisma-Typ (nur Typ-Ebene, keine Laufzeit-Abhängigkeit).
function toShopProduct(product: Product) {
  return product as unknown as Parameters<typeof getProductPriceLabel>[0];
}

function vendorHref(seller: Seller) {
  return `/vendor?name=${encodeURIComponent(getVendorName(seller))}`;
}

function Spinner() {
  return (
    <div className="flex flex-col items-center justify-center py-16">
      <div className="h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-accent" />
    </div>
  );
}

function ProductNotFound({ message }: { message: string }) {
  return (
    <div className="max-w-[1200px] mx-auto px-6 py-16 flex flex-col items-center justify-center text-center">
      <h1 className="text-3xl font-bold">Produkt nicht gefunden</h1>
      <p className="mt-2 text-mute">{message}</p>
      <Link href="/" className="mt-6 rounded-full bg-accent px-8 py-3 text-sm font-bold text-white hover:bg-blue-700 transition-all">
        Zurück zum Shop
      </Link>
    </div>
  );
}

function ProductsContent() {
  const user = useUser();
  const app = useHexclaveApp();
  const searchParams = useSearchParams();

  const id = searchParams.get("id");
  const query = searchParams.get("q")?.trim() ?? "";

  const detail = useApi<Product>(
    id ? `/api/products/${encodeURIComponent(id)}` : null,
  );
  const list = useApi<Product[]>(
    !id ? `/api/products${query ? `?q=${encodeURIComponent(query)}` : ""}` : null,
  );

  if (id) {
    if (detail.loading || (!detail.data && !detail.error)) return <Spinner />;

    const product = detail.data;
    if (detail.error || !product || !product.isActive || product.posOnly) {
      return <ProductNotFound message={detail.error ?? "Dieses Produkt ist nicht verfügbar."} />;
    }

    const priceLabel = getProductPriceLabel(toShopProduct(product));
    const variants: ProductVariant[] =
      product.kind === "PRODUCT" ? (parseVariants(product.variants) ?? []) : [];

    return (
      <div className="max-w-[1200px] mx-auto px-4 sm:px-6 py-8 sm:py-10">
        <div className="grid gap-8 md:gap-12 md:grid-cols-2 items-start">
          <div className="aspect-square overflow-hidden rounded-3xl bg-tile">
            {product.imageUrl ? (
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
              <Link href={vendorHref(product.seller)} className="text-xs text-mute hover:text-accent transition-colors">
                von <strong className="text-ink">{getVendorName(product.seller)}</strong>
              </Link>
            </div>
            <h1 className="text-3xl sm:text-4xl font-bold tracking-tight">{product.title}</h1>
            <p className="mt-4 sm:mt-6 text-mute leading-relaxed">{product.description}</p>

            {variants.length > 0 ? (
              <ProductVariantPicker
                productId={product.id}
                variants={variants}
                basePriceCents={product.price}
                loggedIn={!!user}
              />
            ) : (
              <>
                <p className="mt-6 sm:mt-8 text-3xl font-black">{priceLabel}</p>
                {user ? (
                  <Link
                    href={`/checkout?productId=${encodeURIComponent(product.id)}`}
                    className="mt-8 inline-flex items-center justify-center bg-accent text-white px-10 py-4 rounded-xl font-bold text-lg hover:bg-accent-hover transition-all w-full sm:w-auto"
                  >
                    Jetzt kaufen
                  </Link>
                ) : (
                  <button
                    type="button"
                    onClick={() => app.redirectToSignIn()}
                    className="mt-8 inline-flex items-center justify-center bg-accent text-white px-10 py-4 rounded-xl font-bold text-lg hover:bg-accent-hover transition-all w-full sm:w-auto"
                  >
                    Einloggen und kaufen
                  </button>
                )}
              </>
            )}
          </div>
        </div>
      </div>
    );
  }

  if (list.loading || (!list.data && !list.error)) return <Spinner />;

  if (list.error) {
    return (
      <div className="text-center py-16">
        <p className="text-mute">{list.error}</p>
      </div>
    );
  }

  const products = list.data ?? [];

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
            <div key={product.id} className="group border border-line rounded-2xl p-4 hover:shadow-lg transition-all bg-white flex flex-col">
              <Link href={`/products?id=${encodeURIComponent(product.id)}`} className="block">
                <div className="aspect-square rounded-xl overflow-hidden bg-surf mb-4">
                  {product.imageUrl ? (
                    <img className="w-full h-full object-contain p-4 transition-transform group-hover:scale-105" src={product.imageUrl} alt={product.title} />
                  ) : (
                    <div className="w-full h-full flex items-center justify-center text-mute text-sm">Kein Bild</div>
                  )}
                </div>
                <h3 className="font-bold group-hover:text-accent transition-colors line-clamp-2">{product.title}</h3>
              </Link>
              <p className="text-xl font-black mt-2">{formatEuro(product.price)}</p>
              <Link href={vendorHref(product.seller)} className="text-xs text-mute hover:text-accent mt-1 block transition-colors">
                {getVendorName(product.seller)}
              </Link>
              <div className="mt-4">
                <Link
                  href={`/checkout?productId=${encodeURIComponent(product.id)}`}
                  className="block w-full text-center bg-accent text-white py-3 rounded-xl font-bold hover:bg-accent-hover transition-colors"
                >
                  Jetzt kaufen
                </Link>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export default function ProductsPage() {
  return (
    <Suspense fallback={<Spinner />}>
      <ProductsContent />
    </Suspense>
  );
}
