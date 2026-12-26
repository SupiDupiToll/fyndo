"use client";

import { useHexclaveApp } from "@hexclave/next";
import { useEffect } from "react";
import { API_BASE, apiUrl } from "@/lib/api-base";

type TokenProvider = {
  getAccessToken?: () => Promise<string | null>;
  getAuthorizationHeader?: () => Promise<string | null>;
};

// Kurzlebiger Token-Cache: verhindert, dass jeder /api-Request einen
// Hexclave-Token-Refresh (und damit ggf. eine Session-/Render-Schleife) auslöst.
const tokenCache = new WeakMap<object, { token: string | null; expiresAt: number }>();
const TOKEN_CACHE_MS = 60_000;

async function resolveToken(app: TokenProvider): Promise<string | null> {
  const cached = tokenCache.get(app);
  if (cached && cached.expiresAt > Date.now()) return cached.token;

  let token: string | null = null;
  try {
    if (typeof app.getAccessToken === "function") {
      token = await app.getAccessToken();
    }
    if (!token && typeof app.getAuthorizationHeader === "function") {
      const header = await app.getAuthorizationHeader();
      if (header) token = header.replace(/^Bearer\s+/i, "");
    }
  } catch {
    // Nicht eingeloggt oder Token nicht verfuegbar -> ohne Header weitermachen.
  }
  tokenCache.set(app, { token, expiresAt: Date.now() + TOKEN_CACHE_MS });
  return token;
}

function requestUrl(input: RequestInfo | URL): string {
  if (typeof input === "string") return input;
  if (input instanceof URL) return input.toString();
  return input.url;
}

/**
 * Nur Requests an unser Go-Backend bekommen das Hexclave-Token. Insbesondere
 * dürfen Calls an `api.hexclave.com/api/...` NICHT abgefangen werden: das
 * `getAccessToken()` in `ApiAuth` würde dort einen Request-Loop auslösen.
 */
function isOwnApiRequest(url: string): boolean {
  if (url.startsWith("/api/")) return true;
  if (API_BASE) {
    const apiRoot = `${API_BASE}/api/`;
    return url === apiRoot.slice(0, -1) || url.startsWith(apiRoot);
  }
  return false;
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
      const isApiRequest = isOwnApiRequest(url);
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
			if (!headers.has("X-POS-Admin-Code") && /\/api\/pos\/(orders|settings|groups|admin-verify)/.test(target)) {
				try {
					const adminCode = window.sessionStorage.getItem("fyndo-pos-admin-code");
					if (adminCode) headers.set("X-POS-Admin-Code", adminCode);
				} catch {
					// sessionStorage nicht verfügbar
				}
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
