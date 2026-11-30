"use client";

/**
 * Basis-URL der Go-API.
 *
 * Beim Cloudflare-Static-Build zeigt das Frontend auf einen anderen Host
 * (`NEXT_PUBLIC_API_BASE`, z. B. `https://fyndo-api.sdtoll.de`). Läuft alles
 * hinter Caddy auf einer Origin, bleibt der Wert leer und die Pfade sind
 * relativ.
 *
 * Der Zugriff muss statisch erfolgen (`process.env.NEXT_PUBLIC_*`), damit Next
 * den Wert beim Build einsetzt.
 */
export const API_BASE = (process.env.NEXT_PUBLIC_API_BASE ?? "").replace(/\/+$/, "");

/** Macht aus `/api/...` eine absolute URL, sobald eine API-Basis gesetzt ist. */
export function apiUrl(path: string): string {
  if (!API_BASE) return path;
  if (/^https?:\/\//i.test(path)) return path;
  return API_BASE + (path.startsWith("/") ? path : `/${path}`);
}
