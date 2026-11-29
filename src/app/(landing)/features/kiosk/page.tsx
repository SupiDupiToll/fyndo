import type { Metadata } from "next";
import {
  ArrowRight,
  Bell,
  CreditCard,
  LockKeyhole,
  Monitor,
  PlayCircle,
  Printer,
  Volume2,
} from "lucide-react";
import {
  FeatureBlock,
  FeatureCta,
  FeatureHero,
  FeatureStats,
} from "@/components/landing/feature-page";
import { LandingCta } from "@/components/landing/landing-cta";
import { LandingFooter } from "@/components/landing/close";

export const metadata: Metadata = {
  title: "Kiosk-Modus – Fyndo",
  description:
    "Der Fyndo Kiosk-Modus: Bestellen am Tablet, fünf Zahlungsarten, Bestellübersicht mit Countdown, Push und Bon-Drucker.",
};

const KIOSK_FEATURES = [
  {
    icon: Monitor,
    title: "Behälter, Kugeln, Toppings",
    text: "Der Kunde tippt sich durch Becher, Kugeln und Extras. Jede Wahl landet direkt im Warenkorb.",
  },
  {
    icon: CreditCard,
    title: "Fünf Zahlungsarten",
    text: "RBank, QR über Tippie, Kartenterminal, Bar und Fyndo-Gutschein.",
  },
  {
    icon: Bell,
    title: "Push bei Zahlung",
    text: "Neue bezahlte Bestellungen kommen als Push aufs Handy.",
  },
  {
    icon: Printer,
    title: "Bon am Thermodrucker",
    text: "Küchenbon und Kundenbon mit Autocut, direkt nach der Bestätigung.",
  },
  {
    icon: Volume2,
    title: "Ansagen im Kiosk",
    text: "Der Kiosk begleitet die Bestellung mit kurzen Ansagen für Behälter und Extras.",
  },
  {
    icon: LockKeyhole,
    title: "Sperrbildschirm",
    text: "Nach der Bestellung sperrt sich das Tablet und ist bereit für den nächsten Kunden.",
  },
];

export default function KioskFeaturePage() {
  return (
    <>
      <FeatureHero
        eyebrow="Kiosk-Modus"
        title={<>Bestellen am Tablet. Ohne Schlange.</>}
        lead="Der Kunde wählt Behälter, Kugeln und Toppings selbst. Fyndo rechnet, kassiert und schickt die Nummer aufs Bestellboard."
        points={[
          "Behälter, Kugeln und Toppings",
          "Fünf Zahlungsarten",
          "Bestellboard mit Countdown",
          "Push und Bon-Drucker",
        ]}
        actions={
          <>
            <LandingCta
              guestHref="/demos/pos"
              guestLabel="Kiosk testen"
              authHref="/admin/pos"
              authLabel="Zur POS-Kasse"
              className="f-btn f-btn--primary f-btn--lg"
              icon={<PlayCircle className="f-arrow" aria-hidden="true" />}
              iconPosition="start"
            />
            <LandingCta
              guestHref="/demos/pos-board"
              guestLabel="Bestellübersicht"
              authHref="/admin/pos"
              authLabel="Zum POS-Dashboard"
              className="f-btn f-btn--secondary f-btn--lg"
              icon={<ArrowRight className="f-arrow" aria-hidden="true" />}
            />
          </>
        }
        image="/landing/pos-kiosk.webp"
        imageAlt="Echter Fyndo-Kiosk mit Behälterauswahl, Kugeln und Warenkorb"
        imageUrl="fyndo.de/pos/sweet-cream"
        caption="Echte Demo-Ansicht: Becher wählen, Kugeln antippen, Extras dazu."
      />

      <FeatureStats
        items={[
          "5 Zahlungsarten",
          "10-Minuten-Regel",
          "2 Spalten im Board",
          "1 Tablet reicht",
        ]}
      />

      <FeatureBlock
        eyebrow="Kiosk-Modus"
        title={<>Vom Becher zur Kugel.</>}
        text="Der Kunde startet mit Becher oder Schüssel, wählt danach die Kugeln und entscheidet bei den Extras. Der Warenkorb zeigt Preis und Anzahl in Echtzeit."
        bullets={[
          "Behälter mit eigenem Preis",
          "Kugeln mit Varianten wie Kugel oder Doppel",
          "Toppings einzeln oder überspringen",
        ]}
        image="/landing/pos-extras.webp"
        imageAlt="Echte Fyndo-Kiosk-Ansicht mit Toppings wie Sahne, Streusel und Schokosauce"
        imageUrl="fyndo.de/pos/sweet-cream"
        caption="Echte Extras-Ansicht: Sahne, Streusel, Schokosauce und Nüsse."
      />

      <FeatureBlock
        reverse
        eyebrow="Bezahlung"
        title={<>Fünf Wege zu bezahlen.</>}
        text="RBank direkt am Bildschirm, QR-Code über Tippie, Kartenterminal, Bar oder Gutschein. Der Kiosk zeigt die Bestellnummer groß an, bevor es weitergeht."
        bullets={[
          "RBank ohne extra Gerät",
          "QR für PayPal, Apple Pay und Karte",
          "Gutschein ganz oder teilweise",
        ]}
        image="/landing/pos-payment.webp"
        imageAlt="Echter Fyndo-Kiosk-Bezahlbildschirm mit RBank, QR, Terminal, Bar und Gutschein"
        imageUrl="fyndo.de/pos/sweet-cream"
        caption="Echte Zahlungsauswahl mit Bestellnummer und Gesamtbetrag."
      />

      <FeatureBlock
        eyebrow="Bestellübersicht"
        title={<>Große Nummern, klare Wege.</>}
        text="Das Board zeigt links, was in Bearbeitung ist, und rechts, was abholbereit ist. Jede Karte trägt Nummer, Artikelanzahl und Countdown."
        bullets={[
          "Zwei Spalten für den ganzen Ablauf",
          "Countdown pro Bestellung",
          "Neue Nummern erscheinen automatisch",
        ]}
        image="/landing/board-before.webp"
        imageAlt="Echtes Fyndo-Bestellboard mit Bestellungen in Bearbeitung und zur Abholung"
        imageUrl="fyndo.de/pos-board"
        caption="Echtes Bestellboard: zwei in Bearbeitung, zwei abholbereit."
      />

      <FeatureBlock
        reverse
        eyebrow="Fertig"
        title={<>Ein Tipp, die Karte wandert.</>}
        text="Tippe auf Fertig und die Bestellung wechselt nach rechts zu Abholbereit. Nach zehn Minuten räumt das Board die Nummer selbst auf."
        bullets={[
          "Fertig-Button direkt auf der Karte",
          "Countdown startet beim Wechsel",
          "Board räumt nach zehn Minuten auf",
        ]}
        image="/landing/board-after.webp"
        imageAlt="Echtes Fyndo-Bestellboard nach Fertig mit allen Bestellungen rechts"
        imageUrl="fyndo.de/pos-board"
        caption="Echter Zustand nach Fertig: alle Karten stehen rechts."
      />

      <FeatureBlock
        eyebrow="POS-Verwaltung"
        title={<>Alle Bestellungen im Admin.</>}
        text="Im Admin siehst du zu bestätigende und bezahlte Bestellungen, Artikel, Zahlungsart und Betrag. Bestätigen, ausführen oder stornieren – alles an einer Stelle."
        bullets={[
          "Offene und bezahlte Bestellungen",
          "Artikel und Zahlungsart pro Bestellung",
          "Bestätigen, ausführen, stornieren",
        ]}
        image="/landing/pos-admin.webp"
        imageAlt="Echte Fyndo-POS-Verwaltung mit offenen und bezahlten Bestellungen"
        imageUrl="fyndo.de/admin/pos"
        caption="Echte POS-Verwaltung mit offenen und bezahlten Bestellungen."
      />

      <section className="f-section f-section--tight">
        <div className="f-wrap">
          <div className="max-w-[44rem]">
            <p className="f-eyebrow">Alles am Kiosk</p>
            <h2>Was der Kiosk mitbringt.</h2>
            <p className="f-lead mt-5">
              Die kleinen Dinge entscheiden, ob ein Tablet im Laden funktioniert.
            </p>
          </div>

          <div className="f-kiosk-features">
            {KIOSK_FEATURES.map((feature) => {
              const Icon = feature.icon;
              return (
                <div className="f-kiosk-feature" key={feature.title}>
                  <span className="f-kiosk-feature__icon" aria-hidden="true">
                    <Icon size={18} />
                  </span>
                  <h3>{feature.title}</h3>
                  <p>{feature.text}</p>
                </div>
              );
            })}
          </div>
        </div>
      </section>

      <FeatureCta
        eyebrow="Kiosk-Modus"
        title={<>Stell ein Tablet hin und bestell los.</>}
        text="Der Kiosk läuft im Browser. Bestellboard, Verwaltung und Bon-Drucker laufen daneben."
        primaryHref="/demos/pos"
        primaryLabel="Kiosk testen"
        primaryAuthHref="/admin/pos"
        primaryAuthLabel="Zur POS-Kasse"
        secondaryHref="/features/marktplatz"
        secondaryLabel="Marktplatz ansehen"
      />

      <LandingFooter />
    </>
  );
}
