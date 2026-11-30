"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { useHexclaveApp } from "@hexclave/next";
import { formatEuro } from "@/lib/format";

type GiftCardCompleteResponse = {
  success: boolean;
  message: string;
  code: string;
  amountCents: number;
};

type PageStatus = "loading" | "unauthorized" | "missing" | "notfound" | "error" | "ok";

export default function GiftCardCompletePage() {
  const app = useHexclaveApp();
  const [status, setStatus] = useState<PageStatus>("loading");
  const [result, setResult] = useState<GiftCardCompleteResponse | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const id = params.get("id") ?? "";
    if (!id) {
      setStatus("missing");
      return;
    }

    const token = params.get("token") ?? "";
    const search = new URLSearchParams({ id });
    if (token) search.set("token", token);

    let cancelled = false;
    setStatus("loading");
    setError(null);

    fetch(`/api/gift-cards/complete?${search.toString()}`, { cache: "no-store" })
      .then(async (response) => {
        const data = (await response.json().catch(() => null)) as
          | (GiftCardCompleteResponse & { error?: string })
          | null;
        if (cancelled) return;
        if (response.status === 401) {
          setStatus("unauthorized");
          return;
        }
        if (response.status === 404) {
          setStatus("notfound");
          return;
        }
        if (!response.ok || !data) {
          setError(data?.error ?? "Gutschein konnte nicht geladen werden.");
          setStatus("error");
          return;
        }
        setResult(data);
        setStatus("ok");
      })
      .catch(() => {
        if (cancelled) return;
        setError("Verbindung fehlgeschlagen.");
        setStatus("error");
      });

    return () => {
      cancelled = true;
    };
  }, []);

  if (status === "loading") {
    return (
      <div className="flex flex-col items-center justify-center py-16">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-accent" />
      </div>
    );
  }

  if (status === "unauthorized") {
    return (
      <div className="flex flex-col items-center justify-center py-16 text-center">
        <h1 className="text-3xl font-bold tracking-tight">Rückkehr</h1>
        <p className="mt-2 text-mute">Bitte einloggen.</p>
        <button
          type="button"
          onClick={() => app.redirectToSignIn()}
          className="mt-6 rounded-full bg-accent px-6 py-3 text-sm font-bold text-white hover:bg-blue-700 transition-all"
        >
          Einloggen
        </button>
      </div>
    );
  }

  if (status === "missing") {
    return (
      <div className="flex flex-col items-center justify-center py-16 text-center">
        <h1 className="text-3xl font-bold">Kein Gutschein gefunden</h1>
        <Link href="/" className="mt-6 rounded-full bg-accent px-6 py-3 text-sm font-bold text-white hover:bg-blue-700 transition-all">Zum Shop</Link>
      </div>
    );
  }

  if (status === "notfound" || status === "error" || !result) {
    return (
      <div className="flex flex-col items-center justify-center py-16 text-center">
        <h1 className="text-3xl font-bold text-red-600">Gutschein nicht gefunden</h1>
        {status === "error" && error && <p className="mt-2 text-mute">{error}</p>}
        <Link href="/" className="mt-6 rounded-full bg-accent px-6 py-3 text-sm font-bold text-white hover:bg-blue-700 transition-all">Zum Shop</Link>
      </div>
    );
  }

  const code = result.code;

  return (
    <div className="flex flex-col items-center justify-center py-16 text-center">
      <h1 className="text-3xl font-bold tracking-tight">Geschenkgutschein</h1>
      <div className="mt-8 p-8 bg-white rounded-3xl border border-line shadow-sm max-w-md">
        <p className="text-mute">{result.message}</p>
        {code && (
          <p className="mt-4 text-2xl font-black tracking-widest text-accent select-all">
            {code}
          </p>
        )}
        <p className={result.success ? "mt-3 text-3xl font-black text-green-600" : "mt-3 text-3xl font-black text-red-600"}>
          {formatEuro(result.amountCents)}
        </p>
      </div>
      <div className="mt-8 flex gap-4">
        <Link href="/" className="rounded-full bg-accent px-8 py-3 text-sm font-bold text-white hover:bg-blue-700 transition-all">
          Zum Shop
        </Link>
        <Link href="/gift-cards" className="rounded-full border border-line px-8 py-3 text-sm font-bold text-ink hover:bg-surf transition-all">
          Weiteren kaufen
        </Link>
      </div>
    </div>
  );
}
