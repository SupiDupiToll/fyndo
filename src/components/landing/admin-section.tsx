import Link from "next/link";
import { ArrowRight, Bell, Check, Printer, ShieldCheck, Wallet } from "lucide-react";
import { LandingCta } from "@/components/landing/landing-cta";

const POINTS = [
  "Auszahlungen freigeben",
  "Bezahlte Bestellungen als Push",
  "Bon direkt am Thermodrucker",
];

const CARDS = [
  {
    icon: Bell,
    title: "Push bei Zahlung",
    text: "Neue bezahlte Bestellungen landen direkt auf dem Handy.",
  },
  {
    icon: Printer,
    title: "Bon am Drucker",
    text: "Küchenbon und Kundenbon mit Autocut, ohne Extra-App.",
  },
  {
    icon: Wallet,
    title: "Auszahlung im Blick",
    text: "Guthaben, offene Anfragen und Gebühren an einer Stelle.",
  },
];

export function AdminSection() {
  return (
    <section className="f-section f-section--screen" id="admin" aria-labelledby="admin-h">
      <div className="f-wrap f-split f-split--wide-visual">
        <div className="f-split__text">
          <p className="f-eyebrow">Admin</p>
          <h2 id="admin-h">Der Überblick bleibt bei dir.</h2>
          <p className="f-lead mt-5">
            Verkäufer, Produkte, Auszahlungen und Einstellungen liegen im
            Admin-Bereich. Neue bezahlte Bestellungen kommen als Push aufs Handy.
          </p>

          <div className="f-check-row">
            {POINTS.map((point) => (
              <p className="f-check-row__item" key={point}>
                <Check size={16} strokeWidth={2.4} aria-hidden="true" />
                {point}
              </p>
            ))}
          </div>

          <div className="f-admin-cards">
            {CARDS.map((card) => {
              const Icon = card.icon;
              return (
                <div className="f-admin-card" key={card.title}>
                  <span className="f-admin-card__icon" aria-hidden="true">
                    <Icon size={16} />
                  </span>
                  <b>{card.title}</b>
                  <span>{card.text}</span>
                </div>
              );
            })}
          </div>

          <div className="f-btn-row mt-8">
            <LandingCta
              guestHref="/demos/marketplace/admin"
              guestLabel="Admin ansehen"
              authHref="/admin"
              authLabel="Zum Admin"
              className="f-btn f-btn--primary"
              icon={<ArrowRight className="f-arrow" aria-hidden="true" />}
            />
            <Link href="/features/kiosk" className="f-btn f-btn--secondary">
              Kiosk-Modus
            </Link>
          </div>
        </div>

        <figure className="f-shot-card">
          <div className="f-browser f-browser--small">
            <div className="f-browser__bar" aria-hidden="true">
              <span className="f-browser__dot" />
              <span className="f-browser__dot" />
              <span className="f-browser__dot" />
              <span className="f-browser__url">fyndo.de/admin</span>
              <span className="f-browser__badge f-browser__badge--green">
                <ShieldCheck size={9} /> verbunden
              </span>
            </div>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src="/landing/admin.webp"
              alt="Echtes Fyndo-Admin-Dashboard mit Produkten, Bestellungen, Umsatz und Auszahlung"
              width={1440}
              height={813}
              loading="lazy"
            />
          </div>
          <figcaption>Echte Ansicht: Dashboard mit Produkten, Bestellungen und Geldbeutel.</figcaption>
        </figure>
      </div>
    </section>
  );
}
