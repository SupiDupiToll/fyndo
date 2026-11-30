"use client";

import { useHexclaveApp } from "@hexclave/next";
import { useEffect } from "react";
import { apiUrl } from "@/lib/api-base";

type TokenProvider = {
  getAccessToken?: () => Promise<string | null>;
  getAuthorizationHeader?: () => Promise<string | null>;
};

async function resolveToken(app: TokenProvider): Promise<string | null> {
  try {
    if (typeof app.getAccessToken === "function") {
      const token = await app.getAccessToken();
      if (token) return token;
    }
    if (typeof app.getAuthorizationHeader === "function") {
      const header = await app.getAuthorizationHeader();
      if (header) return header.replace(/^Bearer\s+/i, "");
    }
  } catch {
    // Nicht eingeloggt oder Token nicht verfuegbar -> ohne Header weitermachen.
  }
  return null;
}

function requestUrl(input: RequestInfo | URL): string {
  if (typeof input === "string") return input;
  if (input instanceof URL) return input.toString();
  return input.url;
}

/**
 * Haengt das Hexclave-Access-Token an alle `/api/*`-Requests.
 *
 * Hintergrund: Das Go-Backend verifiziert JWTs lokal und liest sie aus dem
 * Header (`X-Hexclave-Access-Token`), nicht aus dem Next-SDK-Cookie. Statt in
 * jedem `fetch`-Aufruf das Token mitzugeben, passiert das zentral hier.
 *
 * Fuer die bisherige Next-API ist der zusaetzliche Header harmlos.
 */
export function ApiAuth() {
  const app = useHexclaveApp();

  useEffect(() => {
    const originalFetch = window.fetch.bind(window);

    window.fetch = async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = requestUrl(input);
      const isApiRequest = url.startsWith("/api/") || url.includes("/api/");
      if (!isApiRequest) {
        return originalFetch(input as RequestInfo, init);
      }

      // Cloudflare-Static-Build: /api/* liegt auf einem anderen Host.
      const target = url.startsWith("/api/") ? apiUrl(url) : url;

      const headers = new Headers(
        init?.headers ?? (input instanceof Request ? input.headers : undefined),
      );
      if (!headers.has("X-Hexclave-Access-Token")) {
        const token = await resolveToken(app as TokenProvider);
        if (token) headers.set("X-Hexclave-Access-Token", token);
      }

      if (target !== url) {
        return originalFetch(target, { ...init, headers });
      }
      return originalFetch(input as RequestInfo, { ...init, headers });
    };

    return () => {
      window.fetch = originalFetch;
    };
  }, [app]);

  return null;
}
