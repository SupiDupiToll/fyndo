"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";

/**
 * Der frühere clientseitige Passwort-Gate war nicht sicher (Passwort und
 * Cookie lagen im Browser-Bundle). Der Zugangsschutz erfolgt jetzt
 * ausschließlich über die Anmeldung der API; diese Seite leitet nur noch auf
 * die Startseite weiter.
 */
export default function GatePage() {
  const router = useRouter();

  useEffect(() => {
    router.replace("/");
  }, [router]);

  return (
    <div className="flex min-h-screen items-center justify-center bg-surf px-4">
      <p className="text-sm text-mute">Weiterleitung zur Startseite …</p>
    </div>
  );
}
