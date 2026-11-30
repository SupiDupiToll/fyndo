"use client";

import { HexclaveClientApp, HexclaveProvider, HexclaveTheme } from "@hexclave/next";
import { ApiAuth } from "@/components/api-auth";

type HexclaveProvidersProps = {
  children: React.ReactNode;
  /**
   * Vom Server-Layout zur Laufzeit übergeben. Auf Cloudflare Workers ist
   * `process.env` beim Import dieses Moduls noch leer, deshalb darf die App
   * nicht auf Modulebene erzeugt werden.
   */
  projectId?: string;
  publishableClientKey?: string;
};

function createClientApp(
  projectId?: string,
  publishableClientKey?: string,
) {
  return new HexclaveClientApp({
    // Statische App ohne Server: Tokens liegen im Browser-Cookie, die
    // Auth-Seiten kommen von Hexclave (hosted). Es gibt keine /handler-Route.
    tokenStore: "cookie",
    urls: {
      default: { type: "hosted" },
      afterSignIn: "/",
      afterSignUp: "/",
      afterSignOut: "/",
      home: "/",
    },
    projectId,
    publishableClientKey,
  });
}

let cachedApp: {
  key: string;
  app: ReturnType<typeof createClientApp>;
} | null = null;

function getClientApp(projectId?: string, publishableClientKey?: string) {
  const key = `${projectId ?? ""}\u0000${publishableClientKey ?? ""}`;

  if (cachedApp?.key !== key) {
    cachedApp = { key, app: createClientApp(projectId, publishableClientKey) };
  }

  return cachedApp.app;
}

export function HexclaveProviders({
  children,
  projectId,
  publishableClientKey,
}: HexclaveProvidersProps) {
  const app = getClientApp(projectId, publishableClientKey);

  return (
    <HexclaveProvider app={app}>
      <HexclaveTheme>
        <ApiAuth />
        {children}
      </HexclaveTheme>
    </HexclaveProvider>
  );
}
