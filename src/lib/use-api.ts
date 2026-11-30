"use client";

import { useCallback, useEffect, useState } from "react";
import { apiUrl } from "@/lib/api-base";

export type ApiState<T> = {
  data: T | null;
  error: string | null;
  loading: boolean;
  reload: () => void;
};

/**
 * Kleiner Fetch-Hook für die statische App: alle Daten kommen aus der Go-API.
 * `url === null` bedeutet "noch nicht laden" (z. B. wenn ein Query-Parameter fehlt).
 */
export function useApi<T>(url: string | null): ApiState<T> {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(Boolean(url));
  const [nonce, setNonce] = useState(0);

  const reload = useCallback(() => setNonce((value) => value + 1), []);

  useEffect(() => {
    if (!url) {
      setData(null);
      setLoading(false);
      return;
    }
    let cancelled = false;
    setLoading(true);
    setError(null);

    fetch(apiUrl(url), { cache: "no-store" })
      .then(async (response) => {
        const payload = (await response.json().catch(() => null)) as
          | (T & { error?: string })
          | null;
        if (cancelled) return;
        if (!response.ok) {
          setError(payload?.error ?? `Fehler ${response.status}`);
          setData(null);
          return;
        }
        setData(payload as T);
      })
      .catch(() => {
        if (!cancelled) setError("Verbindung fehlgeschlagen.");
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, [url, nonce]);

  return { data, error, loading, reload };
}

/** Query-Parameter lesen, ohne `useSearchParams` (kein Suspense nötig). */
export function queryParam(name: string): string | null {
  if (typeof window === "undefined") return null;
  return new URLSearchParams(window.location.search).get(name);
}

export function queryParams(): URLSearchParams {
  if (typeof window === "undefined") return new URLSearchParams();
  return new URLSearchParams(window.location.search);
}
