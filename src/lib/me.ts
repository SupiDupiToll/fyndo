"use client";

import { useEffect, useState } from "react";
import { apiUrl } from "@/lib/api-base";

export type Me = {
  id: string;
  role: string;
  sellerName: string | null;
  email: string;
  displayName: string;
};

type Subscriber = (me: Me | null) => void;

// Ein einziger /api/user/me-Call pro Tab. Die Antwort wird einige Minuten
// gehalten, damit Remounts oder Render-Schleifen keinen Request-Sturm auslösen.
const CACHE_TTL_MS = 5 * 60_000;

let cache: { data: Me | null; at: number } | null = null;
let inflight: Promise<Me | null> | null = null;
const subscribers = new Set<Subscriber>();

function publish(me: Me | null) {
  cache = { data: me, at: Date.now() };
  subscribers.forEach((fn) => fn(me));
}

export function getMe(force = false): Promise<Me | null> {
  if (!force && cache && Date.now() - cache.at < CACHE_TTL_MS) {
    return Promise.resolve(cache.data);
  }
  if (inflight) return inflight;

  inflight = fetch(apiUrl("/api/user/me?src=me-cache"), { cache: "no-store" })
    .then(async (response) => {
      if (!response.ok) return null;
      return (await response.json()) as Me;
    })
    .then((me) => {
      publish(me);
      return me;
    })
    .catch(() => cache?.data ?? null)
    .finally(() => {
      inflight = null;
    });

  return inflight;
}

/** Gecachter Ersatz für wiederholte `/api/user/me`-Fetches. */
export function useMe(): { data: Me | null; loading: boolean } {
  const [data, setData] = useState<Me | null>(() => cache?.data ?? null);
  const [loading, setLoading] = useState(!cache);

  useEffect(() => {
    let active = true;
    const subscriber: Subscriber = (me) => {
      if (!active) return;
      setData(me);
      setLoading(false);
    };
    subscribers.add(subscriber);
    getMe().then((me) => {
      if (!active) return;
      setData(me);
      setLoading(false);
    });
    return () => {
      active = false;
      subscribers.delete(subscriber);
    };
  }, []);

  return { data, loading };
}

/** Cache leeren, z. B. nach Login/Logout. */
export function invalidateMe() {
  cache = null;
}
