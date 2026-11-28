import type { ReactNode } from "react";

export type ProductKind = "mug" | "coffee" | "notebook" | "card" | "vase";

const ART_BG: Record<ProductKind, string> = {
  mug: "#efe3de",
  coffee: "#efe8d9",
  notebook: "#e5ebe2",
  card: "#dfeae7",
  vase: "#e9e0d8",
};

export function ProductArt({
  kind,
  className,
}: {
  kind: ProductKind;
  className?: string;
}) {
  return (
    <svg
      viewBox="0 0 120 120"
      className={className}
      aria-hidden="true"
      focusable="false"
    >
      <rect width="120" height="120" fill={ART_BG[kind]} />
      <ellipse cx="60" cy="99" rx="30" ry="5" fill="#06525c" opacity="0.08" />
      {kind === "mug" && (
        <>
          <path
            d="M83 52h5a11 11 0 0 1 0 22h-5"
            fill="none"
            stroke="#8f4b36"
            strokeWidth="5"
            strokeLinecap="round"
          />
          <rect x="33" y="42" width="52" height="49" rx="10" fill="#b96a4e" />
          <ellipse cx="59" cy="43" rx="26" ry="6" fill="#d18a6c" />
          <ellipse cx="59" cy="43" rx="20" ry="4" fill="#6f3c2c" />
          <path
            d="M47 31c-4-5 4-8 0-13M59 30c-4-5 4-8 0-13M71 31c-4-5 4-8 0-13"
            fill="none"
            stroke="#8f4b36"
            strokeWidth="2.4"
            strokeLinecap="round"
            opacity="0.5"
          />
        </>
      )}
      {kind === "coffee" && (
        <>
          <rect x="37" y="26" width="46" height="70" rx="5" fill="#7a5b3e" />
          <path d="M37 32h46" stroke="#5e442d" strokeWidth="4" />
          <rect x="43" y="48" width="34" height="30" rx="3" fill="#f7f9f8" />
          <circle cx="52" cy="58" r="4" fill="#7a5b3e" />
          <path d="M57 58a4 4 0 0 1 4 4" stroke="#7a5b3e" strokeWidth="1.4" fill="none" />
          <path d="M49 68h22M49 72h15" stroke="#b9cdc9" strokeWidth="2" strokeLinecap="round" />
          <path d="M45 26h30" stroke="#9a7450" strokeWidth="3" strokeLinecap="round" />
        </>
      )}
      {kind === "notebook" && (
        <>
          <rect x="34" y="28" width="54" height="66" rx="4" fill="#f7f9f8" />
          <rect x="34" y="28" width="50" height="66" rx="4" fill="#6f8f72" />
          <path d="M84 28v66" stroke="#57735a" strokeWidth="1.5" />
          <rect x="46" y="48" width="24" height="16" rx="2" fill="#f7f9f8" opacity="0.9" />
          <path d="M50 54h16M50 58h10" stroke="#6f8f72" strokeWidth="1.8" strokeLinecap="round" />
          <path d="M79 28v66" stroke="#d7e0dd" strokeWidth="1" />
        </>
      )}
      {kind === "card" && (
        <>
          <rect x="24" y="36" width="72" height="48" rx="7" fill="#06525c" />
          <circle cx="86" cy="46" r="18" fill="none" stroke="#f7f9f8" strokeWidth="1" opacity="0.3" />
          <circle cx="86" cy="46" r="28" fill="none" stroke="#f7f9f8" strokeWidth="1" opacity="0.16" />
          <rect x="34" y="58" width="26" height="4" rx="2" fill="#f7f9f8" opacity="0.75" />
          <rect x="34" y="66" width="16" height="4" rx="2" fill="#f7f9f8" opacity="0.45" />
          <path
            d="M62 38c4-6 12-6 14 0 2-6 10-6 12 0 2 5-4 9-13 14-9-5-15-9-13-14Z"
            fill="#f7f9f8"
            opacity="0.9"
          />
        </>
      )}
      {kind === "vase" && (
        <>
          <path
            d="M52 32h16c-2 12 9 16 9 33 0 14-8 25-17 25s-17-11-17-25c0-17 11-21 9-33Z"
            fill="#c08a63"
          />
          <path d="M60 33c0-12 5-17 12-20M60 33c-1-11-7-15-12-18" stroke="#4f7355" strokeWidth="2.4" strokeLinecap="round" fill="none" />
          <circle cx="74" cy="12" r="5" fill="#d9a45b" />
          <circle cx="45" cy="14" r="4" fill="#8ba888" />
        </>
      )}
    </svg>
  );
}

export function MiniProduct({
  art,
  title,
  seller,
  price,
  compact = false,
}: {
  art: ProductKind;
  title: string;
  seller: string;
  price: string;
  compact?: boolean;
}) {
  return (
    <div className="f-prod">
      <div className="f-prod__art">
        <ProductArt kind={art} className="h-full w-full" />
      </div>
      <p className="f-prod__title">{title}</p>
      <p className="f-prod__meta">{seller}</p>
      <div className="f-prod__price">
        <span>{price}</span>
        {!compact && (
          <span className="f-prod__add" aria-hidden="true">
            <svg width="11" height="11" viewBox="0 0 12 12" fill="none">
              <path d="M6 2v8M2 6h8" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
            </svg>
          </span>
        )}
      </div>
    </div>
  );
}

export function SectionHead({
  id,
  title,
  lead,
  aside,
}: {
  id: string;
  title: ReactNode;
  lead?: ReactNode;
  aside?: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-6 md:flex-row md:items-end md:justify-between">
      <div className="max-w-[44rem]">
        <h2 id={id}>{title}</h2>
        {lead ? <p className="f-lead mt-5">{lead}</p> : null}
      </div>
      {aside ? <div className="flex-none">{aside}</div> : null}
    </div>
  );
}
