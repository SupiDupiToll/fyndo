"use client";

import { useRef } from "react";
import { motion, useReducedMotion, useScroll, useTransform } from "motion/react";
import { ArrowRight } from "lucide-react";
import { LandingCta } from "@/components/landing/landing-cta";

const WORDS = [
  "Vom",
  "Regal",
  "bis",
  "zum",
  "Bon.",
  "Ein",
  "System",
  "für",
  "alles",
  "dazwischen.",
];

function Word({
  word,
  index,
  progress,
  still,
}: {
  word: string;
  index: number;
  progress: ReturnType<typeof useScroll>["scrollYProgress"];
  still: boolean;
}) {
  const start = 0.02 + index * 0.048;
  const end = start + 0.2;
  const color = useTransform(
    progress,
    [0, start, end, 1],
    [
      "rgba(23, 26, 38, 0.16)",
      "rgba(23, 26, 38, 0.16)",
      "rgba(23, 26, 38, 1)",
      "rgba(23, 26, 38, 1)",
    ],
  );

  return (
    <motion.span className="f-statement__word" style={{ color: still ? "var(--f-ink)" : color }}>
      {word}{" "}
    </motion.span>
  );
}

export function Statement({ still = false }: { still?: boolean }) {
  const ref = useRef<HTMLElement>(null);
  const reduce = useReducedMotion();
  const { scrollYProgress } = useScroll({
    target: ref,
    offset: ["start 0.88", "end 0.5"],
  });
  const isStill = still || reduce === true;

  return (
    <section className="f-statement" id="system" ref={ref} aria-labelledby="statement-h">
      <div className="f-wrap f-statement__wrap">
        <p className="f-eyebrow">Warum ein System</p>
        <h2 className="f-statement__text" id="statement-h">
          {WORDS.map((word, index) => (
            <Word
              key={`${word}-${index}`}
              word={word}
              index={index}
              progress={scrollYProgress}
              still={isStill}
            />
          ))}
        </h2>

        <div className="f-statement__foot">
          <p className="f-statement__note">
            Marktplatz, Kasse und Bestellungen lesen dieselben Daten. Du pflegst
            ein Sortiment, nicht vier.
          </p>
          <LandingCta
            guestHref="/demos"
            guestLabel="Demo öffnen"
            authHref="/products"
            authLabel="Zum Marktplatz"
            className="f-btn f-btn--primary"
            icon={<ArrowRight className="f-arrow" aria-hidden="true" />}
          />
        </div>
      </div>
    </section>
  );
}
