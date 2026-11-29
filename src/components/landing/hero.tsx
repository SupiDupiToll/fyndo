import Link from "next/link";
import { ArrowRight, PlayCircle, Sparkles } from "lucide-react";
import { LandingCta } from "@/components/landing/landing-cta";

function HeroWindow() {
  return (
    <div className="f-hero__shot">
      <div className="f-browser">
        <div className="f-browser__bar" aria-hidden="true">
          <span className="f-browser__dot" />
          <span className="f-browser__dot" />
          <span className="f-browser__dot" />
          <span className="f-browser__url">
            <span className="f-browser__live" />
            fyndo.de/marktplatz
          </span>
          <span className="f-browser__badge">Demo</span>
        </div>
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img
          className="f-browser__img"
          src="/landing/marketplace.webp"
          alt="Marktplatz von Fyndo mit Produktkarten, Varianten und Preisen"
          width={1440}
          height={813}
          fetchPriority="high"
        />
      </div>

      <div className="f-hero__tag" aria-hidden="true">
        <span className="f-live-dot" />
        Echte Demo-Ansicht
      </div>
    </div>
  );
}

export function Hero() {
  return (
    <section className="f-hero" aria-labelledby="hero-h">
      <div className="f-wrap f-hero__wrap">
        <div className="f-hero__text f-enter">
          <div>
            <a href="#funktionen" className="f-pill">
              <span className="f-pill__tag">4 in 1</span>
              Ein Login für vier Bereiche
            </a>
          </div>

          <h1 id="hero-h">Marktplatz und Kasse für deinen Laden.</h1>

          <p className="f-hero__lead">
            Fyndo verbindet Verkauf, Kasse, Gutscheine und Bestellungen aus fremden
            Shops. Du pflegst ein Sortiment und siehst jede Bestellung an einem Ort.
          </p>

          <div className="f-hero__actions">
            <LandingCta
              guestHref="/demos"
              guestLabel="Demo öffnen"
              authHref="/products"
              authLabel="Zum Marktplatz"
              className="f-btn f-btn--primary f-btn--lg"
              icon={<PlayCircle className="f-arrow" aria-hidden="true" />}
              iconPosition="start"
            />
            <Link href="/features/marktplatz" className="f-btn f-btn--secondary f-btn--lg">
              Marktplatz im Detail
              <ArrowRight className="f-arrow" aria-hidden="true" />
            </Link>
          </div>

          <p className="f-hero__micro">
            <Sparkles size={14} aria-hidden="true" />
            Kein Konto nötig · Beispieldaten aus der laufenden Demo
          </p>
        </div>

        <div className="f-hero__window f-enter-window">
          <HeroWindow />
        </div>
      </div>
    </section>
  );
}
