/**
 * Hexclave-Konfiguration.
 *
 * Beim statischen Export (`NEXT_OUTPUT=export`) werden die Werte zur
 * **Build-Zeit** eingebrannt: es gibt keinen Server, der `process.env` zur
 * Laufzeit lesen könnte. Die Projekt-ID und der Publishable-Key sind öffentlich
 * (sie landen ohnehin im Browser-Bundle).
 *
 * Beim Worker-Build bleibt der Laufzeit-Lookup als Fallback erhalten, weil
 * `@opennextjs/cloudflare` `process.env` erst beim ersten Request befüllt.
 */

export type HexclaveRuntimeConfig = {
  projectId: string | undefined;
  publishableClientKey: string | undefined;
  secretServerKey: string | undefined;
};

// Statische Zugriffe: Next ersetzt diese beim Build durch die Literale.
const buildProjectId = process.env.NEXT_PUBLIC_HEXCLAVE_PROJECT_ID;
const buildPublishableKey =
  process.env.NEXT_PUBLIC_HEXCLAVE_PUBLISHABLE_CLIENT_KEY ??
  process.env.NEXT_PUBLIC_STACK_PUBLISHABLE_CLIENT_KEY;

function readEnv(key: string): string | undefined {
  const value = process.env[key];
  return typeof value === "string" && value.trim() ? value : undefined;
}

function firstNonEmpty(...values: (string | undefined)[]): string | undefined {
  for (const value of values) {
    if (typeof value === "string" && value.trim()) return value;
  }
  return undefined;
}

export function getHexclaveRuntimeConfig(): HexclaveRuntimeConfig {
  return {
    projectId: firstNonEmpty(
      buildProjectId,
      readEnv("HEXCLAVE_PROJECT_ID"),
      readEnv("NEXT_PUBLIC_HEXCLAVE_PROJECT_ID"),
    ),
    publishableClientKey: firstNonEmpty(
      buildPublishableKey,
      readEnv("HEXCLAVE_PUBLISHABLE_CLIENT_KEY"),
      readEnv("NEXT_PUBLIC_HEXCLAVE_PUBLISHABLE_CLIENT_KEY"),
      readEnv("NEXT_PUBLIC_STACK_PUBLISHABLE_CLIENT_KEY"),
    ),
    secretServerKey: readEnv("HEXCLAVE_SECRET_SERVER_KEY"),
  };
}
