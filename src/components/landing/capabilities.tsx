import Link from "next/link";
import {
  ArrowUpRight,
  ClipboardList,
  ConciergeBell,
  CreditCard,
  Gift,
  Monitor,
  Settings2,
  Store,
  Ticket,
} from "lucide-react";

const ITEMS = [
  {
    icon: Store,
    title: "Marktplatz",
    text: "Produkte, Varianten, Preise und Verkäuferseiten in einer Übersicht.",
    href: "/features/marktplatz",
  },
  {
    icon: CreditCard,
    title: "Checkout",
    text: "Bezahlen über RBank, mit Rabattcode und Gutschein in einem Ablauf.",
  },
  {
    icon: Ticket,
    title: "Gutscheine",
    text: "Feste Beträge oder Wertstufen, einlösbar per Link oder Code.",
  },
  {
    icon: Gift,
    title: "Geschenkkarten",
    text: "Fyndo-Guthaben mit persönlicher Nachricht und Restbetrag.",
  },
  {
    icon: ConciergeBell,
    title: "Concierge",
    text: "Produkte aus fremden Shops per URL anfragen und bestellen.",
  },
  {
    icon: Monitor,
    title: "POS-Kasse",
    text: "Kiosk, Toppings, Varianten und fünf Zahlungsarten am Tablet.",
    href: "/features/kiosk",
  },
  {
    icon: ClipboardList,
    title: "Bestellübersicht",
    text: "Nummern in Bearbeitung und zur Abholung, mit Countdown.",
  },
  {
    icon: Settings2,
    title: "Admin",
    text: "Verkäufer, Produkte, Auszahlungen, Push und Bon-Drucker.",
  },
];

const TARGETS = ["Marktplatz", "Kasse", "Gutscheine", "Concierge"];

export function Capabilities() {
  return (
    <section className="f-section f-section--screen" id="funktionen" aria-labelledby="caps-h">
      <div className="f-wrap">
        <div className="max-w-[46rem]">
          <p className="f-eyebrow">Ein System</p>
          <h2 id="caps-h">Was Fyndo übernimmt.</h2>
          <p className="f-lead mt-5">
            Jeder Baustein nutzt dieselben Artikel, Preise und Bestellungen.
          </p>
        </div>

        <div className="f-caps mt-12 md:mt-16">
          {ITEMS.map((item) => {
            const Icon = item.icon;
            const inner = (
              <>
                <span className="f-cap__icon" aria-hidden="true">
                  <Icon size={19} strokeWidth={1.8} />
                </span>
                <div>
                  <h3>
                    {item.title}
                    {item.href ? <ArrowUpRight size={14} className="f-cap__arrow" aria-hidden="true" /> : null}
                  </h3>
                  <p>{item.text}</p>
                </div>
              </>
            );

            return item.href ? (
              <Link key={item.title} href={item.href} className="f-cap f-cap--link">
                {inner}
              </Link>
            ) : (
              <div key={item.title} className="f-cap">
                {inner}
              </div>
            );
          })}
        </div>

        <div className="f-flow-diagram" aria-hidden="true">
          <div className="f-flow-diagram__source">
            <span className="f-flow-diagram__icon">
              <Store size={18} />
            </span>
            <div>
              <b>Ein Sortiment</b>
              <span>Produkte, Preise, Varianten</span>
            </div>
          </div>

          <div className="f-flow-diagram__line">
            <span />
            <span />
            <span />
          </div>

          <div className="f-flow-diagram__targets">
            {TARGETS.map((label) => (
              <span key={label} className="f-flow-diagram__target">
                {label}
              </span>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}
