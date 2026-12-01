"use client";

import { Suspense } from "react";
import { useSearchParams } from "next/navigation";
import {
  AccountSettings,
  CliAuthConfirmation,
  EmailVerification,
  ForgotPassword,
  PasswordReset,
  SignIn,
  SignUp,
} from "@hexclave/next";

// Nicht alle Auth-Seiten werden vom Paket-Root exportiert. Die restlichen
// Components liegen – wie zuvor in der alten Catch-all-Route – im dist-Build.
import { ErrorPage } from "../../node_modules/@hexclave/next/dist/esm/components-page/error-page.js";
import { MagicLinkCallback } from "../../node_modules/@hexclave/next/dist/esm/components-page/magic-link-callback.js";
import { MFA } from "../../node_modules/@hexclave/next/dist/esm/components-page/mfa.js";
import { OAuthCallback } from "../../node_modules/@hexclave/next/dist/esm/components-page/oauth-callback.js";
import { Onboarding } from "../../node_modules/@hexclave/next/dist/esm/components-page/onboarding.js";
import { SignOut } from "../../node_modules/@hexclave/next/dist/esm/components-page/sign-out.js";
import { TeamInvitation } from "../../node_modules/@hexclave/next/dist/esm/components-page/team-invitation.js";

export type AuthHandlerPage =
  | "sign-in"
  | "sign-up"
  | "sign-out"
  | "email-verification"
  | "password-reset"
  | "forgot-password"
  | "oauth-callback"
  | "magic-link-callback"
  | "team-invitation"
  | "account-settings"
  | "cli-auth-confirm"
  | "mfa"
  | "error"
  | "onboarding";

function AuthHandlerInner({ page }: { page: AuthHandlerPage }) {
  const searchParams = Object.fromEntries(useSearchParams().entries());

  switch (page) {
    case "sign-in":
      return <SignIn fullPage automaticRedirect />;
    case "sign-up":
      return <SignUp fullPage automaticRedirect />;
    case "sign-out":
      return <SignOut fullPage searchParams={searchParams} />;
    case "email-verification":
      return <EmailVerification fullPage searchParams={searchParams} />;
    case "password-reset":
      return <PasswordReset fullPage searchParams={searchParams} />;
    case "forgot-password":
      return <ForgotPassword fullPage />;
    case "oauth-callback":
      return <OAuthCallback fullPage />;
    case "magic-link-callback":
      return <MagicLinkCallback fullPage searchParams={searchParams} />;
    case "team-invitation":
      return <TeamInvitation fullPage searchParams={searchParams} />;
    case "account-settings":
      return <AccountSettings fullPage />;
    case "cli-auth-confirm":
      return <CliAuthConfirmation fullPage />;
    case "mfa":
      return <MFA fullPage />;
    case "error":
      return <ErrorPage fullPage searchParams={searchParams} />;
    case "onboarding":
      return <Onboarding fullPage />;
  }
}

/** Rendert eine der Auth-Seiten im eigenen Origin (siehe `urls` in hexclave-providers). */
export function AuthHandler({ page }: { page: AuthHandlerPage }) {
  return (
    <Suspense fallback={null}>
      <AuthHandlerInner page={page} />
    </Suspense>
  );
}
