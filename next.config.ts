import type { NextConfig } from "next";
import { initOpenNextCloudflareForDev } from "@opennextjs/cloudflare";

/** Statischer Export für den VPS (`NEXT_OUTPUT=export`), sonst Server-Build für den Worker. */
const isStaticExport = process.env.NEXT_OUTPUT === "export";

const nextConfig: NextConfig = {
  // Prisma's generierter Client (inkl. Query-Compiler-WASM) wird für die
  // `workerd`-Runtime gebaut und darf nicht von Next vorab gebündelt werden.
  serverExternalPackages: isStaticExport ? [] : ["@prisma/client", ".prisma/client"],

  // Der VPS-Build erzeugt reine statische Dateien (`out/`), die Caddy
  // ausliefert. Die API läuft separat (Go). Der Worker-Build bleibt unverändert.
  output: isStaticExport ? "export" : undefined,
  trailingSlash: isStaticExport,
  images: isStaticExport ? { unoptimized: true } : undefined,
};

export default nextConfig;

// Stellt `next dev` die Cloudflare-Bindings (u. a. `ASSETS`) zur Verfügung,
// damit sich die App lokal wie auf einem Worker verhält.
if (!isStaticExport) initOpenNextCloudflareForDev();
