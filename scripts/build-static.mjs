// Baut die statische Auslieferung für den VPS (`out/`).
//
// Die alten Next-API-Routen (`src/app/api`) werden für den Export kurz
// beiseitegelegt: `output: "export"` unterstützt keine dynamischen Route
// Handler, und die API läuft ohnehin als Go-Server. Der Ordner wird auch bei
// einem Fehlschlag wieder zurückbenannt.
import { execSync } from "node:child_process";
import { existsSync, renameSync } from "node:fs";

const apiDir = "src/app/api";
const parked = "src/app/_api";

if (existsSync(parked)) {
  throw new Error("src/app/_api existiert bereits – bitte manuell prüfen.");
}
if (!existsSync(apiDir)) {
  throw new Error("src/app/api nicht gefunden.");
}

renameSync(apiDir, parked);
try {
  execSync("next build", {
    stdio: "inherit",
    env: { ...process.env, NEXT_OUTPUT: "export" },
  });
} finally {
  renameSync(parked, apiDir);
}
