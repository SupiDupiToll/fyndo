"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ArrowRight, Menu, X } from "lucide-react";

const LINKS = [
  { href: "/features/marktplatz", label: "Marktplatz" },
  { href: "/features/kiosk", label: "Kiosk" },
  { href: "/#gutscheine", label: "Gutscheine" },
  { href: "/#concierge", label: "Concierge" },
];

export function LandingNav() {
  const [open, setOpen] = useState(false);

  useEffect(() => {
    document.body.style.overflow = open ? "hidden" : "";
    return () => {
      document.body.style.overflow = "";
    };
  }, [open]);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <>
      <header className="f-nav">
        <div className="f-wrap f-nav__bar">
          <Link href="/" className="f-logo" aria-label="Fyndo Startseite">
            Fyndo<span className="f-logo__dot">.</span>
          </Link>

          <nav className="f-nav__links" aria-label="Hauptnavigation">
            {LINKS.map((link) => (
              <Link key={link.href} href={link.href} className="f-nav__link">
                {link.label}
              </Link>
            ))}
          </nav>

          <div className="f-nav__actions">
            <Link href="/handler/sign-in" className="f-nav__signin">
              Anmelden
            </Link>
            <Link href="/demos" className="f-btn f-btn--primary">
              Demo öffnen
              <ArrowRight className="f-arrow" aria-hidden="true" />
            </Link>
            <button
              type="button"
              className="f-nav__toggle"
              aria-expanded={open}
              aria-controls="f-menu"
              aria-label={open ? "Menü schließen" : "Menü öffnen"}
              onClick={() => setOpen((value) => !value)}
            >
              {open ? <X size={19} aria-hidden="true" /> : <Menu size={19} aria-hidden="true" />}
            </button>
          </div>
        </div>
      </header>

      {open ? (
        <div className="f-menu" id="f-menu">
          {LINKS.map((link) => (
            <Link
              key={link.href}
              href={link.href}
              className="f-menu__link"
              onClick={() => setOpen(false)}
            >
              {link.label}
              <ArrowRight size={18} aria-hidden="true" />
            </Link>
          ))}
          <div className="f-menu__foot">
            <Link href="/handler/sign-in" className="f-btn f-btn--secondary" onClick={() => setOpen(false)}>
              Anmelden
            </Link>
            <Link href="/demos" className="f-btn f-btn--primary" onClick={() => setOpen(false)}>
              Demo öffnen
              <ArrowRight className="f-arrow" aria-hidden="true" />
            </Link>
          </div>
        </div>
      ) : null}
    </>
  );
}
