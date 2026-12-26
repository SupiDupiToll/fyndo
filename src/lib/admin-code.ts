// Isomorphe Hash-Hilfsfunktionen (Browser + Node 19+/Edge-kompatibel).
// Gesalzener PBKDF2-Hash; alte SHA-256-Hashes werden weiterhin geprüft.

const LEGACY_PEPPER = "fyndo::pos::admin::v1::";
const ADMIN_CODE_ITERATIONS = 120000;

function toHex(buffer: ArrayBuffer): string {
  return Array.from(new Uint8Array(buffer))
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("");
}

function fromHex(value: string): Uint8Array {
  const bytes = new Uint8Array(Math.floor(value.length / 2));
  for (let i = 0; i < bytes.length; i++) {
    bytes[i] = parseInt(value.slice(i * 2, i * 2 + 2), 16);
  }
  return bytes;
}

async function derivePbkdf2(input: string, salt: Uint8Array, iterations: number): Promise<string> {
  const key = await crypto.subtle.importKey(
    "raw",
    new TextEncoder().encode(input),
    "PBKDF2",
    false,
    ["deriveBits"],
  );
  const bits = await crypto.subtle.deriveBits(
    { name: "PBKDF2", salt: salt as unknown as BufferSource, iterations, hash: "SHA-256" },
    key,
    256,
  );
  return toHex(bits);
}

export async function hashAdminCode(input: string): Promise<string> {
  const salt = new Uint8Array(16);
  crypto.getRandomValues(salt);
  const derived = await derivePbkdf2(input, salt, ADMIN_CODE_ITERATIONS);
  return `pbkdf2-sha256$${ADMIN_CODE_ITERATIONS}$${toHex(salt.buffer)}$${derived}`;
}

export async function hashAdminCodeLegacy(input: string): Promise<string> {
  const data = new TextEncoder().encode(LEGACY_PEPPER + input);
  const digest = await crypto.subtle.digest("SHA-256", data);
  return toHex(digest);
}

export async function verifyAdminCode(input: string, stored: string): Promise<boolean> {
  if (stored.startsWith("pbkdf2-sha256$")) {
    const parts = stored.split("$");
    if (parts.length !== 4) return false;
    const iterations = Number(parts[1]);
    if (!Number.isInteger(iterations) || iterations < 10000 || iterations > 2000000) return false;
    const derived = await derivePbkdf2(input, fromHex(parts[2]), iterations);
    return safeEqual(derived, parts[3]);
  }
  return safeEqual(await hashAdminCodeLegacy(input), stored);
}

export function safeEqual(a: string, b: string): boolean {
  const ab = new TextEncoder().encode(a);
  const bb = new TextEncoder().encode(b);
  if (ab.length !== bb.length) return false;
  let diff = 0;
  for (let i = 0; i < ab.length; i++) diff |= ab[i] ^ bb[i];
  return diff === 0;
}
