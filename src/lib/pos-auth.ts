import "server-only";
import { getCurrentUser } from "@/lib/auth";
import { prisma } from "@/lib/db";
import { parsePosSettings } from "@/lib/pos-settings";
import { verifyAdminCode } from "@/lib/admin-code";

/**
 * POS-Mitarbeiterprüfung: erlaubt ist eine angemeldete Verkäufer-/Super-Admin-
 * Sitzung oder der korrekte POS-Admin-Code im Header X-POS-Admin-Code. Der
 * Kiosk speichert den Code nach erfolgreichem Entsperren nur in der Session.
 */
export async function isPosStaffAuthorized(request: Request, sellerId: string): Promise<boolean> {
  try {
    const user = await getCurrentUser();
    if (user && (user.role === "SUPER_ADMIN" || (user.role === "SELLER" && user.id === sellerId))) {
      return true;
    }
  } catch {
    // nicht angemeldet -> Admin-Code prüfen
  }

  const code = request.headers.get("x-pos-admin-code")?.trim() ?? "";
  if (!code || !sellerId) return false;

  const seller = await prisma.user.findUnique({
    where: { id: sellerId },
    select: { posSettings: true },
  });
  const settings = parsePosSettings(seller?.posSettings);
  if (!settings.adminEnabled || !settings.adminCodeHash) return false;
  return verifyAdminCode(code, settings.adminCodeHash);
}
