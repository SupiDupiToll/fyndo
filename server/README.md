# Fyndo API (Go)

Go-Backend der Fyndo-App. Ersetzt die bisherigen Next.js-Route-Handler
(`src/app/api/**`) und die Server-Logik der Completion-Pages. Läuft hinter
Caddy auf dem VPS: kein Node, keine Cloudflare-Worker-Limits.

**Größe:** ~12 MB statisches Binary (`CGO_ENABLED=0`, `-s -w`), ~20–30 MB RSS.

## Endpoints

| Methode | Pfad | Ersetzt |
| --- | --- | --- |
| GET | `/healthz` | neu (DB-Ping) |
| GET | `/api/products` | `api/products` (inkl. `?q=`) |
| POST | `/api/products` | `api/products` |
| GET/PUT/DELETE | `/api/products/{id}` | `api/products/[id]` |
| GET | `/api/shipping-vouchers` | `api/shipping-vouchers` |
| POST | `/api/shipping-vouchers/{id}/activate` | dito |
| GET/POST | `/api/admin/shipping-vouchers` | `api/admin/shipping-vouchers` |
| PATCH/DELETE | `/api/admin/shipping-vouchers/{id}` | dito |
| GET | `/api/rabatt/merchants` | `api/rabatt/merchants` (5-min Cache) |
| GET | `/api/rabatt/merchant/{id}` | `api/rabatt/merchant/[id]` |
| GET | `/api/user/me` | `api/user/me` |
| GET | `/api/orders` | Server-Page `bestellungen` (Orders + Drittshop) |
| GET | `/api/checkout/complete` | Server-Page `checkout/complete` (Verify + Finalize) |
| POST | `/api/checkout/create` | `api/checkout/create` |
| POST | `/api/checkout/bulk` | `api/checkout/bulk` |
| GET | `/api/gift-cards/complete` | Server-Page `gift-cards/complete` |
| POST | `/api/gift-cards/create` | `api/gift-cards/create` |
| POST | `/api/gift-cards/validate` | `api/gift-cards/validate` |
| GET/POST | `/api/third-party-orders` | `api/third-party-orders` |
| PATCH | `/api/third-party-orders/{id}` | `api/third-party-orders/[id]` |
| POST | `/api/third-party-orders/{id}/pay` | dito |
| GET | `/api/third-party-orders/preview` | dito |
| GET | `/api/bestellungen/complete` | Server-Page `bestellungen/complete` |
| GET/POST | `/api/admin/sellers` | `api/admin/sellers` |
| POST | `/api/admin/payout-request` | `api/admin/payout-request` |
| POST | `/api/pos/orders` | `api/pos/orders` |
| GET | `/api/pos/orders/status` | dito |
| GET | `/api/pos/groups` | `api/pos/groups` (`scope`, `since`, 5-s-Cache, 304) |
| GET/PUT | `/api/pos/settings` | `api/pos/settings` |
| POST | `/api/pos/orders/pay` | dito |
| POST | `/api/pos/orders/cancel` | dito |
| POST | `/api/pos/orders/confirm` | dito |
| POST | `/api/pos/orders/fulfill` | dito |
| POST | `/api/pos/orders/giftcard` | dito |
| POST | `/api/pos/admin-verify` | dito |
| GET | `/api/pos/audio/{key}` | dito (Dateisystem statt `ASSETS`-Binding) |

Geprüft: `go vet` + `gofmt` sauber, `tsc --noEmit` grün, Laufzeittest gegen die
echte Neon-DB (Produkte, Gutscheine, Rabatt, Preview, 401/403/404-Pfade,
graceful shutdown). Das JSON der Read-Endpoints ist byte-identisch zur alten API.

## Auth

Hexclave-Zugriffstoken werden **lokal** gegen die JWKS geprüft (ES256,
`crypto/ecdsa`, kein Roundtrip, kein SDK):

```
https://api.hexclave.com/api/v1/projects/<project-id>/.well-known/jwks.json
```

Header: `X-Hexclave-Access-Token` (oder `Authorization: Bearer …`).

Im Frontend hängt `src/components/api-auth.tsx` das Token zentral an alle
`/api/*`-Requests. Das Next-SDK-Cookie (`nextjs-cookie`) wird vom Go-Server
bewusst **nicht** geparst (SDK-Interna).

## Lokal starten

```sh
set -a && . ../.env && set +a
go run ./cmd/api          # :8081
curl localhost:8081/healthz
```

## Umgebungsvariablen

| Variable | Pflicht | Default |
| --- | --- | --- |
| `DATABASE_URL` | ja | – |
| `HEXCLAVE_PROJECT_ID` | ja | Fallback `NEXT_PUBLIC_HEXCLAVE_PROJECT_ID` |
| `HEXCLAVE_SECRET_SERVER_KEY` | für Admin/Mails | – |
| `HEXCLAVE_ADMIN_EMAILS` | nein | – |
| `APP_URL` | nein | `http://localhost:3000` |
| `NTFY_WEBHOOK_URL` | nein | – (dann keine Push-Meldungen) |
| `RBANK_API_URL`, `RBANK_MERCHANT_ID`, `RBANK_MERCHANT_SECRET`, `RBANK_EMBED_CHECKOUT_KEY` | für Zahlungen | `RBANK_API_URL` → `https://rbank.sdtoll.de` |
| `TIPPIE_PAY_BASE` | nein | Tippie-Business-URL |
| `POS_AUDIO_DIR` | nein | `assets/pos-audio` |
| `CORS_ORIGINS` | nein | `https://fyndo.sdtoll.de,http://localhost:3000` |
| `NEXT_PUBLIC_API_BASE` (Build-Zeit, Frontend) | nein | leer = gleiche Origin |
| `HOST` | nein | `127.0.0.1` |
| `PORT` | nein | `8081` |

## Deploy auf dem VPS

1. Bauen: `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fyndo-api ./cmd/api`
2. `fyndo-api` + `api.env` nach `/srv/fyndo/`, Unit aus `deploy/fyndo-api.service`
   nach `/etc/systemd/system/`, dann `systemctl enable --now fyndo-api`.
3. `deploy/Caddyfile` nach `/etc/caddy/Caddyfile` (Static + `/api/*`-Proxy).

## Frontend (statisch auf Cloudflare)

Das Frontend liegt als reine Static Assets auf Cloudflare (kein Worker-Code,
keine CPU-Limits). Die API läuft auf dem VPS unter
**https://fyndo-api.sdtoll.de**.

```sh
NEXT_PUBLIC_API_BASE=https://fyndo-api.sdtoll.de pnpm build:static   # out/
pnpm deploy:cf                                                       # wrangler deploy (Assets)
```

`NEXT_PUBLIC_API_BASE` wird beim Build eingebrannt; ohne Wert bleiben die
`/api/*`-Pfade relativ (Betrieb hinter Caddy auf einer Origin).

Das Skript `scripts/build-static.mjs` legt `src/app/api` für den Build kurz
beiseite (statischer Export unterstützt keine dynamischen Route Handler; die
API läuft als Go-Server) und stellt den Ordner danach wieder her.

Deploy auf dem VPS (nur API + Audio-Dateien):

```sh
go build -trimpath -ldflags="-s -w" -o fyndo-api ./cmd/api
rsync -a fyndo-api assets/ /srv/fyndo/
systemctl restart fyndo-api
```

Cloudflare-Seite: `pnpm deploy:cf` lädt `out/` als Assets hoch (Konfiguration in
`wrangler.jsonc`, Custom Domain `fyndo.sdtoll.de` bleibt bestehen).

### API-Host per Tunnel

`fyndo-api.sdtoll.de` zeigt per Cloudflare Tunnel auf den Go-Server:

```sh
cloudflared tunnel create fyndo-api
cloudflared tunnel route dns fyndo-api fyndo-api.sdtoll.de
cloudflared tunnel run --url http://127.0.0.1:8081 fyndo-api
```

Im Go-Server muss `CORS_ORIGINS=https://fyndo.sdtoll.de` gesetzt sein (Default).
Die POS-Ansagen liegen unter `POS_AUDIO_DIR=assets/pos-audio` und werden
ausschließlich über die authentifizierte Route `/api/pos/audio/{key}`
ausgeliefert – sie sind bewusst nicht Teil des statischen Exports.

Weil statischer Export keine dynamischen Segmente kennt, laufen Detailseiten
über Query-Parameter:

| vorher | jetzt |
| --- | --- |
| `/products/abc` | `/products?id=abc` |
| `/checkout/abc` | `/checkout?productId=abc` |
| `/vendor/RundiShop` | `/vendor?name=RundiShop` |
| `/admin/products/abc/edit` | `/admin/products/edit?id=abc` |
| `/pos/RundiShop` | `/pos?vendor=RundiShop` |
| `/pos/RundiShop/board` | `/pos/board?vendor=RundiShop` |

Auth läuft über die **hosted** Seiten von Hexclave (`urls.default.type =
"hosted"`), Tokens liegen im Browser-Cookie. `src/components/api-auth.tsx`
hängt das Access-Token an alle `/api/*`-Requests. Die frühere Route
`/handler/[...hexclave]` gibt es nicht mehr.

Hinweis: Der Passwort-Gate aus `src/proxy.ts` greift im statischen Betrieb nicht
mehr – die Seite ist öffentlich.

## Struktur

```
cmd/api/            main (Konfiguration, HTTP-Server, graceful shutdown)
internal/api/       Router, Middleware, alle Handler
internal/auth/      Hexclave-JWT-Verifikation (JWKS, ES256, stdlib)
internal/config/    Env-Konfiguration
internal/model/     JSON-Modelle (Prisma-kompatibel, ms-Zeitstempel)
internal/store/     SQL (pgx, Neon): Produkte, Orders, Gutscheine, POS, Payouts
internal/shop/      Gutschein-Berechnungen
internal/rbank/     RBank Payment/Payout-Client
internal/hexclave/  REST-Client (Nutzer suchen, E-Mail senden)
internal/notify/    ntfy-Webhooks
internal/possettings/ POS-Einstellungen (Defaults + Clamp)
internal/variants/  Produktvarianten
internal/giftcard/  Gutschein-Codes
internal/format/    Euro-/E-Mail-Formatierung
```

Tabellen-/Spaltennamen sind die von Prisma erzeugten, gequoteten
camelCase-Namen (`"Product"`, `"sellerId"`, …).
