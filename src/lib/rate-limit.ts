import "server-only";

type Bucket = { hits: number[] };

const globalForLimiter = globalThis as unknown as {
  __fyndoRateLimits?: Map<string, Bucket>;
};

const buckets = (globalForLimiter.__fyndoRateLimits ??= new Map<string, Bucket>());

export function clientIp(request: Request): string {
  const forwarded = request.headers.get("x-forwarded-for");
  if (forwarded) return forwarded.split(",")[0].trim();
  return request.headers.get("x-real-ip")?.trim() || "unknown";
}

/** Einfacher In-Memory-Limiter (pro Prozess/Isolate). Gibt true zurück, wenn erlaubt. */
export function allowRateLimit(key: string, limit: number, windowMs: number): boolean {
  const now = Date.now();
  const cutoff = now - windowMs;
  const bucket = buckets.get(key) ?? { hits: [] };
  bucket.hits = bucket.hits.filter((stamp) => stamp > cutoff);
  if (bucket.hits.length >= limit) {
    buckets.set(key, bucket);
    return false;
  }
  bucket.hits.push(now);
  buckets.set(key, bucket);
  if (buckets.size > 10000) {
    const first = buckets.keys().next().value;
    if (first && first !== key) buckets.delete(first);
  }
  return true;
}
