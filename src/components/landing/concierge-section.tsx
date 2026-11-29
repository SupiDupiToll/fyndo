import { ArrowRight, Check, Globe, Link2 } from "lucide-react";
import { LandingCta } from "@/components/landing/landing-cta";

const STEPS = [
  ["URL einfügen", "Fyndo liest Shop, Produkt, Preis und Bild."],
  ["Angebot prüfen", "Du siehst Artikelpreis, Service und Gesamt."],
  ["Bestellung verfolgen", "Status von Anfrage bis Erfüllung an einem Ort."],
];

const PIPELINE = ["Anfrage", "Angebot", "Bestellung", "Erfüllt"];

export function ConciergeSection() {
  return (
    <section className="f-section f-section--screen" id="concierge" aria-labelledby="concierge-h">
      <div className="f-wrap f-split f-split--wide-visual">
        <div className="f-split__text">
          <p className="f-eyebrow">Concierge</p>
          <h2 id="concierge-h">Bestell alles, auch aus fremden Shops.</h2>
          <p className="f-lead mt-5">
            Du fügst eine Produkt-URL ein. Fyndo liest Shop, Preis und Bild, du
            bekommst ein Angebot und bestätigst die Bestellung.
          </p>

          <div className="f-flow-list">
            {STEPS.map(([title, text], index) => (
              <div key={title} className="f-flow-item">
                <span className="f-flow-item__no">0{index + 1}</span>
                <div>
                  <h3>{title}</h3>
                  <p>{text}</p>
                </div>
              </div>
            ))}
          </div>

          <div className="f-pipeline" aria-label="Concierge-Status von Anfrage bis Erfüllt">
            {PIPELINE.map((label, index) => (
              <span className="f-pipeline__step" key={label} data-done={index < 2}>
                <span className="f-pipeline__dot" aria-hidden="true">
                  {index < 2 ? <Check size={10} /> : null}
                </span>
                {label}
              </span>
            ))}
          </div>

          <div className="f-btn-row mt-8">
            <LandingCta
              guestHref="/demos/marketplace/concierge"
              guestLabel="Concierge öffnen"
              authHref="/concierge"
              authLabel="Zu Concierge"
              className="f-btn f-btn--primary"
              icon={<ArrowRight className="f-arrow" aria-hidden="true" />}
            />
          </div>
        </div>

        <figure className="f-shot-card">
          <div className="f-browser f-browser--small">
            <div className="f-browser__bar" aria-hidden="true">
              <span className="f-browser__dot" />
              <span className="f-browser__dot" />
              <span className="f-browser__dot" />
              <span className="f-browser__url">
                <Globe size={10} /> fyndo.de/admin/concierge
              </span>
              <span className="f-browser__badge f-browser__badge--green">
                <Link2 size={9} /> live
              </span>
            </div>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src="/landing/concierge-admin.webp"
              alt="Echte Concierge-Verwaltung mit Anfragen von Amazon, MediaMarkt und OTTO und ihren Status"
              width={1440}
              height={813}
              loading="lazy"
            />
          </div>
          <figcaption>Echte Ansicht: Anfragen mit Shop, Preis, Kunde und Status.</figcaption>
        </figure>
      </div>
    </section>
  );
}
