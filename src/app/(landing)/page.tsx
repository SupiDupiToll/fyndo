import type { Metadata } from "next";
import { Hero } from "@/components/landing/hero";
import { AppTour } from "@/components/landing/app-tour";
import { Capabilities } from "@/components/landing/capabilities";
import { PosMoment } from "@/components/landing/pos-moment";
import { GiftSection } from "@/components/landing/gift-section";
import { ConciergeSection } from "@/components/landing/concierge-section";
import { AdminSection } from "@/components/landing/admin-section";
import { Statement } from "@/components/landing/statement";
import { Faq } from "@/components/landing/faq";
import { LandingClose } from "@/components/landing/close";

export const metadata: Metadata = {
  title: "Fyndo: Marktplatz und Kasse für deinen Laden",
  description:
    "Fyndo verbindet Marktplatz, Kasse, Gutscheine und Concierge-Bestellungen in einer Anwendung. Jetzt die Demo öffnen.",
  openGraph: {
    title: "Fyndo: Marktplatz und Kasse für deinen Laden",
    description:
      "Marktplatz, Kasse, Gutscheine und Concierge in einer Anwendung.",
    type: "website",
  },
};

export default function LandingPage() {
  return (
    <>
      <Hero />
      <AppTour />
      <Capabilities />
      <PosMoment />
      <GiftSection />
      <ConciergeSection />
      <AdminSection />
      <Statement />
      <Faq />
      <LandingClose />
    </>
  );
}
