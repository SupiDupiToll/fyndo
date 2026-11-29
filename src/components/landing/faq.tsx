import { ArrowRight } from "lucide-react";
import { LandingCta } from "@/components/landing/landing-cta";

const QUESTIONS = [
  {
    q: "Brauche ich für die Kasse ein eigenes Gerät?",
    a: "Ein Tablet im Browser reicht. Kiosk-Modus, Bestellübersicht und Bon-Drucker laufen daneben.",
  },
  {
    q: "Wie werden Gutscheine eingelöst?",
    a: "Im Checkout und an der Kasse. Der Code zieht nur den offenen Betrag ab, der Rest bleibt stehen.",
  },
  {
    q: "Was passiert bei einer Concierge-Bestellung?",
    a: "Fyndo liest die Produkt-URL, du bekommst ein Angebot und bestätigst. Danach läuft die Bestellung durch vier Status.",
  },
  {
    q: "Welche Zahlungsarten unterstützt die Kasse?",
    a: "RBank, QR über Tippie, Terminal, Bar und Gutschein. Der Bon druckt nach der Bestätigung.",
  },
  {
    q: "Kann ich die Demo ohne Konto ansehen?",
    a: "Ja. Die Demo nutzt Beispieldaten und zeigt alle Bereiche ohne echtes Checkout.",
  },
];

export function Faq() {
  return (
    <section className="f-section f-section--screen" id="fragen" aria-labelledby="faq-h">
      <div className="f-wrap f-faq-split">
        <div className="f-faq-split__intro">
          <p className="f-eyebrow">Fragen</p>
          <h2 id="faq-h">Fragen, die vor dem Start kommen.</h2>
          <p className="f-lead mt-5">
            Die Antworten stehen auch in der Demo. Wenn etwas fehlt, öffne sie
            einfach und klick dich durch.
          </p>
          <div className="f-btn-row mt-8">
            <LandingCta
              guestHref="/demos"
              guestLabel="Demo öffnen"
              authHref="/products"
              authLabel="Zur App"
              className="f-btn f-btn--primary"
              icon={<ArrowRight className="f-arrow" aria-hidden="true" />}
            />
          </div>
        </div>

        <div className="f-faq">
          {QUESTIONS.map((item, index) => (
            <div key={item.q} className="f-faq__item">
              <span className="f-faq__no" aria-hidden="true">
                0{index + 1}
              </span>
              <div>
                <h3>{item.q}</h3>
                <p>{item.a}</p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
