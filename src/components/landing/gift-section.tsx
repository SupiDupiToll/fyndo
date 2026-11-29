import Link from "next/link";
import { ArrowRight, Check, Gift, Ticket } from "lucide-react";
import { LandingCta } from "@/components/landing/landing-cta";

const POINTS = [
  "Code per Link einlösen",
  "Restbetrag bleibt auf dem Code",
  "Im POS genauso gültig wie online",
];

export function GiftSection() {
  return (
    <section className="f-section f-section--screen" id="gutscheine" aria-labelledby="gift-h">
      <div className="f-wrap f-split f-split--wide-visual">
        <div className="f-split__text">
          <p className="f-eyebrow">Gutscheine & Geschenkkarten</p>
          <h2 id="gift-h">Gutscheine, die ankommen.</h2>
          <p className="f-lead mt-5">
            Feste Beträge oder Wertstufen, als Gutschein für ein Produkt oder als
            Fyndo-Geschenkkarte mit persönlicher Nachricht. Einlösbar im Checkout
            und an der Kasse.
          </p>

          <div className="f-check-row">
            {POINTS.map((point) => (
              <p className="f-check-row__item" key={point}>
                <Check size={16} strokeWidth={2.4} aria-hidden="true" />
                {point}
              </p>
            ))}
          </div>

          <div className="f-mini-cards">
            <div className="f-mini-card">
              <span className="f-mini-card__icon">
                <Ticket size={16} aria-hidden="true" />
              </span>
              <div>
                <b>Wertgutschein</b>
                <span>1 € bis 100 €, frei wählbar</span>
              </div>
            </div>
            <div className="f-mini-card">
              <span className="f-mini-card__icon">
                <Gift size={16} aria-hidden="true" />
              </span>
              <div>
                <b>Geschenkkarte</b>
                <span>Mit Nachricht und Code</span>
              </div>
            </div>
          </div>

          <div className="f-btn-row mt-8">
            <LandingCta
              guestHref="/demos/marketplace/gift-cards"
              guestLabel="Gutschein kaufen"
              authHref="/gift-cards"
              authLabel="Zu Gutscheinen"
              className="f-btn f-btn--primary"
              icon={<ArrowRight className="f-arrow" aria-hidden="true" />}
            />
            <Link href="/features/marktplatz" className="f-btn f-btn--secondary">
              Mehr zum Marktplatz
            </Link>
          </div>
        </div>

        <figure className="f-shot-card">
          <div className="f-browser f-browser--small">
            <div className="f-browser__bar" aria-hidden="true">
              <span className="f-browser__dot" />
              <span className="f-browser__dot" />
              <span className="f-browser__dot" />
              <span className="f-browser__url">fyndo.de/gutschein</span>
            </div>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src="/landing/gift-cards.webp"
              alt="Echte Fyndo-Seite für Geschenkgutscheine mit Betragsauswahl und Nachricht"
              width={1440}
              height={813}
              loading="lazy"
            />
          </div>
          <figcaption>Echte Ansicht: Betrag wählen, Nachricht schreiben, Code erhalten.</figcaption>
        </figure>
      </div>
    </section>
  );
}
