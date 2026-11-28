import "./landing.css";
import { LandingNav } from "@/components/landing/nav";

export default function LandingLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="landing">
      <a href="#top" className="f-skip">
        Zum Inhalt springen
      </a>
      <LandingNav />
      <main id="top">{children}</main>
    </div>
  );
}
