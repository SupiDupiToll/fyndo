"use client";

import { useRef, useState } from "react";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import Link from "next/link";
import { ArrowRight, CheckCircle2 } from "lucide-react";
import { useUser } from "@hexclave/next";

const TABS = [
  {
    id: "marktplatz",
    label: "Marktplatz",
    image: "/landing/marketplace.webp",
    alt: "Marktplatz mit Produktkarten und Varianten",
    caption: "Sortiment, Suche und Varianten",
    text: "Produkte, Preise und Verkäufer liegen in einer Übersicht. Varianten und Gutscheine inklusive.",
    href: "/demos/marketplace",
    link: "Marktplatz öffnen",
    authHref: "/products",
    authLink: "Zum Marktplatz",
  },
  {
    id: "checkout",
    label: "Checkout",
    image: "/landing/checkout.webp",
    alt: "Bestellübersicht mit Gutscheincode und Varianten",
    caption: "Checkout mit RBank und Gutschein",
    text: "Ein Ablauf für Produkt, Gutscheincode und Zahlung. RBank, QR oder bar.",
    href: "/demos/marketplace/checkout?id=p-airpods",
    link: "Checkout ansehen",
    authHref: "/products",
    authLink: "Zum Marktplatz",
  },
  {
    id: "gutscheine",
    label: "Gutscheine",
    image: "/landing/gift-cards.webp",
    alt: "Geschenkgutschein-Seite mit Betragsauswahl",
    caption: "Gutschein kaufen und einlösen",
    text: "Betrag wählen, persönliche Nachricht mitgeben. Der Code bleibt mit Restbetrag gültig.",
    href: "/demos/marketplace/gift-cards",
    link: "Gutscheine öffnen",
    authHref: "/gift-cards",
    authLink: "Zu Gutscheinen",
  },
  {
    id: "concierge",
    label: "Concierge",
    image: "/landing/concierge.webp",
    alt: "Concierge-Formular für Produktlinks aus fremden Shops",
    caption: "Fremde Shops per Link bestellen",
    text: "Produkt-URL einfügen, Angebot prüfen und die Bestellung durch vier Status begleiten.",
    href: "/demos/marketplace/concierge",
    link: "Concierge öffnen",
    authHref: "/concierge",
    authLink: "Zu Concierge",
  },
] as const;

type TabId = (typeof TABS)[number]["id"];

export function AppTour() {
  const user = useUser();
  const [active, setActive] = useState<TabId>("marktplatz");
  const reduce = useReducedMotion();
  const tabRefs = useRef<Array<HTMLButtonElement | null>>([]);
  const current = TABS.find((tab) => tab.id === active) ?? TABS[0];

  const onKeyDown = (event: React.KeyboardEvent, index: number) => {
    if (event.key !== "ArrowRight" && event.key !== "ArrowLeft") return;
    event.preventDefault();
    const next =
      event.key === "ArrowRight"
        ? (index + 1) % TABS.length
        : (index - 1 + TABS.length) % TABS.length;
    setActive(TABS[next].id);
    tabRefs.current[next]?.focus();
  };

  return (
    <section className="f-section f-section--screen" id="marktplatz" aria-labelledby="tour-h">
      <div className="f-wrap">
        <div className="f-tour__head">
          <div className="max-w-[42rem]">
            <p className="f-eyebrow">Aus der Anwendung</p>
            <h2 id="tour-h">Sieh Fyndo in Betrieb.</h2>
            <p className="f-lead mt-5">
              Vier echte Ansichten aus der Demo. Klick dich durch und öffne jeden
              Bereich direkt.
            </p>
          </div>

          <div className="f-tabs" role="tablist" aria-label="Fyndo Ansichten">
            {TABS.map((tab, index) => {
              const selected = active === tab.id;
              return (
                <button
                  key={tab.id}
                  ref={(node) => {
                    tabRefs.current[index] = node;
                  }}
                  type="button"
                  role="tab"
                  id={`tab-${tab.id}`}
                  aria-selected={selected}
                  aria-controls={`panel-${tab.id}`}
                  tabIndex={selected ? 0 : -1}
                  data-active={selected}
                  className="f-tab"
                  onClick={() => setActive(tab.id)}
                  onKeyDown={(event) => onKeyDown(event, index)}
                >
                  {selected ? (
                    <motion.span
                      layoutId="tour-pill"
                      className="f-tab__pill"
                      transition={reduce ? { duration: 0 } : { type: "spring", stiffness: 520, damping: 42 }}
                    />
                  ) : null}
                  <span className="f-tab__label">{tab.label}</span>
                </button>
              );
            })}
          </div>
        </div>

        <div className="f-tour__frame">
          <AnimatePresence initial={false} mode="wait">
            <motion.div
              key={active}
              role="tabpanel"
              id={`panel-${active}`}
              aria-labelledby={`tab-${active}`}
              className="f-tour__panel"
              initial={reduce ? false : { opacity: 0, y: 8 }}
              animate={{ opacity: 1, y: 0 }}
              exit={reduce ? { opacity: 0 } : { opacity: 0, y: -6 }}
              transition={{ duration: reduce ? 0 : 0.2, ease: [0.23, 1, 0.32, 1] }}
            >
              <div className="f-tour__shot">
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src={current.image} alt={current.alt} width={1440} height={813} loading="lazy" />
              </div>

              <div className="f-tour__meta">
                <div>
                  <p className="f-tour__caption">{current.caption}</p>
                  <p className="f-tour__text">{current.text}</p>
                </div>
                <Link
                  href={user ? current.authHref : current.href}
                  className="f-link-arrow"
                >
                  {user ? current.authLink : current.link}
                  <ArrowRight className="f-arrow" aria-hidden="true" />
                </Link>
              </div>
            </motion.div>
          </AnimatePresence>
        </div>

        <p className="f-shot-note">
          <CheckCircle2 size={14} aria-hidden="true" />
          Screenshots aus der laufenden Fyndo-Demo, ohne gestellte Oberflächen.
        </p>
      </div>
    </section>
  );
}
