import type { Metadata } from "next";
import Link from "next/link";
import { ArrowRight, PlayCircle } from "lucide-react";
import {
  FeatureBlock,
  FeatureCta,
  FeatureHero,
  FeatureStats,
} from "@/components/landing/feature-page";
import { LandingCta } from "@/components/landing/landing-cta";
import { LandingFooter } from "@/components/landing/close";

export const metadata: Metadata = {
  title: "Marktplatz – Fyndo",
  description:
    "Der Fyndo Marktplatz: Produkte, Varianten, Checkout, Gutscheine, Concierge und Bestellungen in einer Anwendung.",
};

export default function MarktplatzFeaturePage() {
  return (
    <>
      <FeatureHero
        eyebrow="Marktplatz"
        title={<>Ein Marktplatz, der deinen Laden kennt.</>}
        lead="Verkaufe Produkte, Varianten und Gutscheine über eine Oberfläche, die Kasse und Bestellungen schon mitliest."
        points={[
          "Produkte und Varianten",
          "RBank-Checkout",
          "Gutscheine und Geschenkkarten",
          "Concierge für fremde Shops",
        ]}
        actions={
          <>
            <LandingCta
              guestHref="/demos/marketplace"
              guestLabel="Marktplatz öffnen"
              authHref="/products"
              authLabel="Zum Marktplatz"
              className="f-btn f-btn--primary f-btn--lg"
              icon={<PlayCircle className="f-arrow" aria-hidden="true" />}
              iconPosition="start"
            />
            <Link href="/features/kiosk" className="f-btn f-btn--secondary f-btn--lg">
              Kiosk ansehen
              <ArrowRight className="f-arrow" aria-hidden="true" />
            </Link>
          </>
        }
        image="/landing/marketplace.webp"
        imageAlt="Echter Fyndo-Marktplatz mit Produkten, Varianten und Preisen"
        imageUrl="fyndo.de/marktplatz"
        caption="Echte Demo-Ansicht: 20 Produkte von vier Verkäufern."
      />

      <FeatureStats
        items={[
          "20 Produkte in der Demo",
          "4 Verkäufer",
          "Varianten & Gutscheine",
          "RBank, QR & bar",
        ]}
      />

      <FeatureBlock
        eyebrow="Sortiment"
        title={<>Ein Produkt, alle Varianten.</>}
        text="Lege Produkte mit Bild, Beschreibung und Preis an. Varianten wie Größe, Farbe oder Modell bekommen ihren eigenen Preis und erscheinen direkt im Checkout."
        bullets={[
          "Varianten mit eigenem Preis",
          "Verkäuferseiten mit eigenem Sortiment",
          "Gutscheine als eigene Produkte",
        ]}
        image="/landing/product.webp"
        imageAlt="Echte Fyndo-Produktseite mit Variantenauswahl für einen Sneaker"
        imageUrl="fyndo.de/marktplatz/produkt"
        caption="Echte Produktseite: Variante wählen, Preis sehen, direkt kaufen."
      />

      <FeatureBlock
        reverse
        eyebrow="Checkout"
        title={<>Ein Checkout für alles.</>}
        text="Der Checkout nimmt Produkt, Gutscheincode und Zahlung in einem Ablauf auf. RBank, QR-Code oder Bar – du entscheidest, was du freischaltest."
        bullets={[
          "Gutscheincode direkt prüfen",
          "RBank und QR in einem Ablauf",
          "Bestellübersicht vor dem Bezahlen",
        ]}
        image="/landing/checkout.webp"
        imageAlt="Echter Fyndo-Checkout mit Gutscheincode und Variantenauswahl"
        imageUrl="fyndo.de/checkout"
        caption="Echte Checkout-Seite mit Gutschein und Varianten."
      />

      <FeatureBlock
        eyebrow="Gutscheine"
        title={<>Guthaben, das bleibt.</>}
        text="Wertgutscheine und Geschenkkarten mit persönlicher Nachricht. Der Code zieht im Checkout und an der Kasse nur den offenen Betrag ab – der Rest bleibt stehen."
        bullets={[
          "1 € bis 100 € frei wählbar",
          "Persönliche Nachricht zum Code",
          "Restbetrag nach Teilzahlung",
        ]}
        image="/landing/gift-cards.webp"
        imageAlt="Echte Fyndo-Geschenkgutschein-Seite mit Betragsauswahl"
        imageUrl="fyndo.de/gutschein"
        caption="Echte Gutschein-Seite: Betrag wählen und Nachricht schreiben."
      />

      <FeatureBlock
        reverse
        eyebrow="Concierge"
        title={<>Fremde Shops, ein Bestellverlauf.</>}
        text="Füge eine Produkt-URL aus einem anderen Shop ein. Fyndo liest Shop, Preis und Bild, du bekommst ein Angebot und verfolgst die Bestellung durch vier Status."
        bullets={[
          "Produkt-URL statt manueller Eingabe",
          "Angebot mit Artikelpreis und Service",
          "Status von Anfrage bis Erfüllt",
        ]}
        image="/landing/concierge-admin.webp"
        imageAlt="Echte Concierge-Verwaltung mit Anfragen und Status"
        imageUrl="fyndo.de/admin/concierge"
        caption="Echte Concierge-Verwaltung mit Shop, Preis und Status."
      />

      <FeatureBlock
        eyebrow="Bestellungen"
        title={<>Jede Bestellung an einem Ort.</>}
        text="Shop-Bestellungen und Drittshop-Vorgänge laufen in derselben Übersicht. Du siehst Status, Datum und Preis, ohne zwischen Systemen zu wechseln."
        bullets={[
          "Shop- und Concierge-Bestellungen",
          "Status auf einen Blick",
          "Detailseite mit allen Positionen",
        ]}
        image="/landing/orders.webp"
        imageAlt="Echte Fyndo-Bestellübersicht mit Shop- und Drittshop-Bestellungen"
        imageUrl="fyndo.de/bestellungen"
        caption="Echte Bestellübersicht mit Shop- und Drittshop-Vorgängen."
      />

      <FeatureCta
        eyebrow="Marktplatz"
        title={<>Öffne den Marktplatz und klick dich durch.</>}
        text="Alle Produkte, Varianten und Gutscheine mit Beispieldaten. Ohne Konto, ohne echtes Checkout."
        primaryHref="/demos/marketplace"
        primaryLabel="Marktplatz öffnen"
        primaryAuthHref="/products"
        primaryAuthLabel="Zum Marktplatz"
        secondaryHref="/features/kiosk"
        secondaryLabel="Kiosk-Modus ansehen"
      />

      <LandingFooter />
    </>
  );
}
