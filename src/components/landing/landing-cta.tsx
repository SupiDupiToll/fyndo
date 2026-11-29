"use client";

import Link from "next/link";
import { useUser } from "@hexclave/next";
import type { ReactNode } from "react";

type LandingCtaProps = {
  guestHref: string;
  guestLabel: string;
  authHref: string;
  authLabel: string;
  className?: string;
  icon?: ReactNode;
  iconPosition?: "start" | "end";
  onClick?: () => void;
};

export function LandingCta({
  guestHref,
  guestLabel,
  authHref,
  authLabel,
  className,
  icon,
  iconPosition = "end",
  onClick,
}: LandingCtaProps) {
  const user = useUser();
  const signedIn = Boolean(user);

  return (
    <Link
      href={signedIn ? authHref : guestHref}
      className={className}
      onClick={onClick}
    >
      {iconPosition === "start" ? icon : null}
      {signedIn ? authLabel : guestLabel}
      {iconPosition === "end" ? icon : null}
    </Link>
  );
}
