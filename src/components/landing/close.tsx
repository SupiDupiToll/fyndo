import Link from "next/link";
import { SignInLink } from "@/components/sign-in-link";
import { ArrowRight, ArrowUpRight, Monitor, ShoppingBag, Store } from "lucide-react";
import { LandingCta } from "@/components/landing/landing-cta";

const QUICK_LINKS = [
  {
    href: "/demos/marketplace",
    title: "Marktplatz",
    text: "Sortiment, Warenkorb und Checkout",
    icon: Store,
  },
  {
    href: "/demos/pos",
    title: "Kiosk-Modus",
    text: "Behälter, Kugeln und Zahlung",
    icon: Monitor,
  },
  {
    href: "/demos/pos-board",
    title: "Bestellübersicht",
    text: "Nummern, Status und Countdown",
    icon: ShoppingBag,
  },
];

function FooterColumns() {
  return (
    <>
      <div className="f-footer__grid">
        <div className="f-footer__brand">
          <Link href="/" className="f-logo" aria-label="Fyndo Startseite">
            Fyndo<span className="f-logo__dot">.</span>
          </Link>
          <p>Marktplatz, Kasse, Gutscheine und Concierge in einer Anwendung.</p>
        </div>

        <div className="f-footer__col">
          <h3>Produkt</h3>
          <ul>
            <li>
              <Link href="/features/marktplatz">Marktplatz</Link>
            </li>
            <li>
              <Link href="/features/kiosk">Kiosk-Modus</Link>
            </li>
            <li>
              <Link href="/demos/marketplace/gift-cards">Gutscheine</Link>
            </li>
            <li>
              <Link href="/demos/marketplace/bestellungen">Bestellungen</Link>
            </li>
          </ul>
        </div>

        <div className="f-footer__col">
          <h3>Demo</h3>
          <ul>
            <li>
              <Link href="/demos/marketplace">Marktplatz</Link>
            </li>
            <li>
              <Link href="/demos/pos">Kiosk</Link>
            </li>
            <li>
              <Link href="/demos/pos-board">Bestellübersicht</Link>
            </li>
            <li>
              <Link href="/demos/marketplace/admin">Admin</Link>
            </li>
          </ul>
        </div>

        <div className="f-footer__col">
          <h3>Mehr</h3>
          <ul>
            <li>
              <Link href="/demos">Alle Demos</Link>
            </li>
            <li>
              <SignInLink>Anmelden</SignInLink>
            </li>
            <li>
              <Link href="/#funktionen">Funktionen</Link>
            </li>
          </ul>
        </div>
      </div>

      <div className="f-legal">
        <span>© 2026 Fyndo</span>
        <span>Demo ohne echtes Checkout.</span>
      </div>
    </>
  );
}

export function LandingFooter() {
  return (
    <footer className="f-footer f-footer--standalone">
      <div className="f-wrap">
        <FooterColumns />
      </div>
    </footer>
  );
}

export function LandingClose() {
  return (
    <footer className="f-close" id="demo" aria-labelledby="close-h">
      <div className="f-wrap f-close__wrap">
        <div className="f-close__cta">
          <p className="f-eyebrow">Demo</p>
          <h2 id="close-h">Öffne den Demo-Marktplatz.</h2>
          <p>
            Marktplatz, Kiosk und Bestellübersicht mit Beispieldaten. Ohne echtes
            Checkout, ohne Konto.
          </p>
          <div className="f-close__actions">
            <LandingCta
              guestHref="/demos"
              guestLabel="Demo öffnen"
              authHref="/products"
              authLabel="Zum Marktplatz"
              className="f-btn f-btn--primary f-btn--lg"
              icon={<ArrowRight className="f-arrow" aria-hidden="true" />}
            />
          </div>
        </div>

        <div className="f-quick-links">
          {QUICK_LINKS.map((link) => {
            const Icon = link.icon;
            return (
              <Link href={link.href} key={link.href} className="f-quick-link">
                <span className="f-quick-link__icon">
                  <Icon size={18} aria-hidden="true" />
                </span>
                <span>
                  <b>{link.title}</b>
                  <span>{link.text}</span>
                </span>
                <ArrowUpRight size={16} className="f-quick-link__arrow" aria-hidden="true" />
              </Link>
            );
          })}
        </div>

        <div className="f-footer">
          <FooterColumns />
        </div>
      </div>
    </footer>
  );
}
