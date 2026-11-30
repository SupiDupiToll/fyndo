"use client";

import { useHexclaveApp } from "@hexclave/next";

/**
 * Login-Button für Server-Komponenten (z. B. Landing-Footer).
 * Leitet auf die von Hexclave gehostete Anmeldung weiter.
 */
export function SignInLink({
  children,
  className,
}: {
  children: React.ReactNode;
  className?: string;
}) {
  const app = useHexclaveApp();
  return (
    <button type="button" onClick={() => void app.redirectToSignIn()} className={className}>
      {children}
    </button>
  );
}
