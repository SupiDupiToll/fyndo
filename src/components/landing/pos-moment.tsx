"use client";

import { useRef, useState } from "react";
import { motion, useMotionValueEvent, useReducedMotion, useScroll, useTransform } from "motion/react";
import { ArrowRight, CheckCircle2 } from "lucide-react";
import { LandingCta } from "@/components/landing/landing-cta";

const STEPS = [
  { title: "Bestellung geht ein", text: "Die Nummer erscheint groß auf dem Board, links unter In Bearbeitung." },
  { title: "Küche arbeitet", text: "Tippe auf Fertig. Die Karte wandert nach rechts zu Abholbereit." },
  { title: "Abholung", text: "Rechts läuft der Countdown. Nach zehn Minuten räumt das Board selbst auf." },
];

export function PosMoment() {
  const ref = useRef<HTMLElement>(null);
  const reduce = useReducedMotion();
  const still = reduce === true;
  const { scrollYProgress } = useScroll({
    target: ref,
    offset: ["start start", "end end"],
  });

  const [step, setStep] = useState(0);

  useMotionValueEvent(scrollYProgress, "change", (value) => {
    if (still) return;
    const nextStep = value < 0.22 ? 0 : value < 0.62 ? 1 : 2;
    setStep((current) => (current === nextStep ? current : nextStep));
  });

  const afterOpacity = useTransform(scrollYProgress, [0, 0.52, 0.68, 1], [0, 0, 1, 1]);
  const boardScale = useTransform(scrollYProgress, [0, 1], [1.035, 1]);

  return (
    <section className="f-pos on-dark" id="kasse" ref={ref} aria-labelledby="pos-h">
      <div className="f-pos__sticky">
        <div className="f-wrap">
          <div className="f-pos__grid">
            <div className="f-pos__text">
              <p className="f-eyebrow f-eyebrow--dark">Kasse & Bestellübersicht</p>
              <h2 id="pos-h">Die Kasse, die mitdenkt.</h2>
              <p className="f-pos__lead">
                Bestellungen erscheinen als große Nummer. Ein Tipp auf Fertig und
                die Karte wandert nach rechts. Nach zehn Minuten verschwindet sie
                von selbst.
              </p>

              <div className="f-pos__steps">
                {STEPS.map((entry, index) => (
                  <div key={entry.title} className="f-pos__step" data-on={index <= step}>
                    <span className="f-pos__step-no" aria-hidden="true">
                      0{index + 1}
                    </span>
                    <div>
                      <b>{entry.title}</b>
                      <span>{entry.text}</span>
                    </div>
                  </div>
                ))}
              </div>

              <p className="f-pos__mobile-step">
                Live-Board: links in Bearbeitung, rechts abholbereit.
              </p>

              <div className="f-pos__cta">
                <LandingCta
                  guestHref="/demos/pos-board"
                  guestLabel="Bestellübersicht testen"
                  authHref="/admin/pos"
                  authLabel="Zur POS-Kasse"
                  className="f-btn f-btn--inverse"
                  icon={<ArrowRight className="f-arrow" aria-hidden="true" />}
                />
              </div>
            </div>

            <div className="f-pos__visual">
              <div className="f-board-shot">
                <motion.img
                  src="/landing/board-before.webp"
                  alt="Echte Fyndo-Bestellübersicht: zwei Bestellungen in Bearbeitung, zwei zur Abholung bereit"
                  width={1440}
                  height={813}
                  loading="lazy"
                  style={{ scale: still ? 1 : boardScale }}
                />
                <motion.img
                  src="/landing/board-after.webp"
                  alt="Echte Fyndo-Bestellübersicht nach Fertig: alle Bestellungen stehen rechts zur Abholung"
                  width={1440}
                  height={813}
                  loading="lazy"
                  style={{ opacity: still ? 1 : afterOpacity }}
                />
                <span className="f-board-shot__tag">
                  <span className="f-live-dot" />
                  Live-Board
                </span>
              </div>

              <p className="f-pos__shot-note">
                <CheckCircle2 size={14} aria-hidden="true" />
                Echte Demo: „Fertig“ verschiebt die Karte, der Countdown läuft weiter.
              </p>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
