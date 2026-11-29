import Link from "next/link";
import type { ReactNode } from "react";
import { ArrowRight, Check, PlayCircle } from "lucide-react";
import { LandingCta } from "@/components/landing/landing-cta";

export function BrowserShot({
  src,
  alt,
  url,
  badge,
  small = false,
  priority = false,
}: {
  src: string;
  alt: string;
  url: string;
  badge?: ReactNode;
  small?: boolean;
  priority?: boolean;
}) {
  return (
    <div className={`f-browser${small ? " f-browser--small" : ""}`}>
      <div className="f-browser__bar" aria-hidden="true">
        <span className="f-browser__dot" />
        <span className="f-browser__dot" />
        <span className="f-browser__dot" />
        <span className="f-browser__url">{url}</span>
        {badge ? <span className="f-browser__badge">{badge}</span> : null}
      </div>
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={src}
        alt={alt}
        width={1440}
        height={813}
        loading={priority ? "eager" : "lazy"}
        fetchPriority={priority ? "high" : undefined}
      />
    </div>
  );
}

export function FeatureHero({
  eyebrow,
  title,
  lead,
  points,
  actions,
  image,
  imageAlt,
  imageUrl,
  caption,
}: {
  eyebrow: string;
  title: ReactNode;
  lead: ReactNode;
  points?: string[];
  actions?: ReactNode;
  image: string;
  imageAlt: string;
  imageUrl: string;
  caption: string;
}) {
  return (
    <section className="f-feature-hero">
      <div className="f-wrap f-feature-hero__grid">
        <div className="f-feature-hero__text">
          <p className="f-eyebrow">{eyebrow}</p>
          <h1>{title}</h1>
          <p className="f-lead mt-6">{lead}</p>

          {points?.length ? (
            <div className="f-feature-points">
              {points.map((point) => (
                <span key={point} className="f-feature-point">
                  <Check size={14} strokeWidth={2.6} aria-hidden="true" />
                  {point}
                </span>
              ))}
            </div>
          ) : null}

          <div className="f-feature-hero__actions">
            {actions ?? (
              <>
                <LandingCta
                  guestHref="/demos"
                  guestLabel="Demo öffnen"
                  authHref="/products"
                  authLabel="Zur App"
                  className="f-btn f-btn--primary f-btn--lg"
                  icon={<PlayCircle className="f-arrow" aria-hidden="true" />}
                  iconPosition="start"
                />
                <Link href="/features/kiosk" className="f-btn f-btn--secondary f-btn--lg">
                  Kiosk ansehen
                  <ArrowRight className="f-arrow" aria-hidden="true" />
                </Link>
              </>
            )}
          </div>
        </div>

        <figure className="f-feature-hero__visual">
          <BrowserShot src={image} alt={imageAlt} url={imageUrl} priority badge="Echte Demo" />
          <figcaption>{caption}</figcaption>
        </figure>
      </div>
    </section>
  );
}

export function FeatureStats({ items }: { items: string[] }) {
  return (
    <div className="f-wrap">
      <div className="f-feature-stats">
        {items.map((item) => (
          <span key={item}>{item}</span>
        ))}
      </div>
    </div>
  );
}

export function FeatureBlock({
  eyebrow,
  title,
  text,
  bullets,
  image,
  imageAlt,
  imageUrl,
  caption,
  reverse = false,
  extra,
}: {
  eyebrow: string;
  title: ReactNode;
  text: ReactNode;
  bullets?: string[];
  image: string;
  imageAlt: string;
  imageUrl: string;
  caption: string;
  reverse?: boolean;
  extra?: ReactNode;
}) {
  return (
    <section className="f-feature-block">
      <div className={`f-wrap f-feature-block__grid${reverse ? " f-feature-block__grid--reverse" : ""}`}>
        <div className="f-feature-block__text">
          <p className="f-eyebrow">{eyebrow}</p>
          <h2>{title}</h2>
          <p className="f-lead mt-5">{text}</p>
          {bullets?.length ? (
            <div className="f-check-row">
              {bullets.map((bullet) => (
                <p className="f-check-row__item" key={bullet}>
                  <Check size={16} strokeWidth={2.4} aria-hidden="true" />
                  {bullet}
                </p>
              ))}
            </div>
          ) : null}
          {extra}
        </div>

        <figure className="f-shot-card">
          <BrowserShot src={image} alt={imageAlt} url={imageUrl} small />
          <figcaption>{caption}</figcaption>
        </figure>
      </div>
    </section>
  );
}

export function FeatureCta({
  eyebrow,
  title,
  text,
  primaryHref,
  primaryLabel,
  primaryAuthHref,
  primaryAuthLabel,
  secondaryHref,
  secondaryLabel,
}: {
  eyebrow: string;
  title: ReactNode;
  text: ReactNode;
  primaryHref: string;
  primaryLabel: string;
  primaryAuthHref?: string;
  primaryAuthLabel?: string;
  secondaryHref: string;
  secondaryLabel: string;
}) {
  return (
    <section className="f-feature-cta">
      <div className="f-wrap f-feature-cta__inner">
        <div>
          <p className="f-eyebrow f-eyebrow--dark">{eyebrow}</p>
          <h2>{title}</h2>
          <p className="f-feature-cta__text">{text}</p>
        </div>
        <div className="f-feature-cta__actions">
          <LandingCta
            guestHref={primaryHref}
            guestLabel={primaryLabel}
            authHref={primaryAuthHref ?? primaryHref}
            authLabel={primaryAuthLabel ?? primaryLabel}
            className="f-btn f-btn--inverse f-btn--lg"
            icon={<ArrowRight className="f-arrow" aria-hidden="true" />}
          />
          <Link href={secondaryHref} className="f-btn f-btn--ghost-dark f-btn--lg">
            {secondaryLabel}
          </Link>
        </div>
      </div>
    </section>
  );
}
