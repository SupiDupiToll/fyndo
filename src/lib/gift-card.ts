export function generateGiftCardCode(): string {
  // Web Crypto statt `node:crypto`, damit die Funktion auch auf Cloudflare
  // Workers (ohne Node-Builtins) läuft. Alle 6 Bytes (48 Bit) werden genutzt.
  const bytes = new Uint8Array(6);
  crypto.getRandomValues(bytes);
  const raw = Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0"))
    .join("")
    .toUpperCase();
  return `FYNDO-${raw.slice(0, 4)}-${raw.slice(4, 8)}-${raw.slice(8, 12)}`;
}

export function formatGiftCardCode(code: string): string {
  const cleaned = code.replace(/[^A-Za-z0-9]/g, "").toUpperCase();
  if (cleaned.length === 12) {
    return `FYNDO-${cleaned.slice(0, 4)}-${cleaned.slice(4, 8)}-${cleaned.slice(8, 12)}`;
  }
  if (cleaned.length === 8) {
    return `FYNDO-${cleaned.slice(0, 4)}-${cleaned.slice(4, 8)}`;
  }
  return code.toUpperCase();
}
