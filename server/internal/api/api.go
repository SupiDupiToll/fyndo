package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/SupiDupiToll/fyndo/server/internal/auth"
	"github.com/SupiDupiToll/fyndo/server/internal/config"
	"github.com/SupiDupiToll/fyndo/server/internal/hexclave"
	"github.com/SupiDupiToll/fyndo/server/internal/notify"
	"github.com/SupiDupiToll/fyndo/server/internal/rbank"
	"github.com/SupiDupiToll/fyndo/server/internal/store"
)

type Server struct {
	cfg      config.Config
	store    *store.Store
	auth     *auth.Verifier
	rabatt   *rabattCache
	rbank    *rbank.Client
	hex      *hexclave.Client
	notify   *notify.Client
	audioDir string

	adminVerifyLimiter  *rateLimiter
	giftCardLimiter     *rateLimiter
	posOrderLimiter     *rateLimiter
	previewLimiter      *rateLimiter
	rabattDetailLimiter *rateLimiter
}

func New(cfg config.Config, st *store.Store, verifier *auth.Verifier) http.Handler {
	s := &Server{
		cfg:    cfg,
		store:  st,
		auth:   verifier,
		rabatt: newRabattCache(),
		rbank: rbank.New(rbank.Config{
			APIURL:         cfg.RbankAPIURL,
			MerchantID:     cfg.RbankMerchantID,
			MerchantSecret: cfg.RbankSecret,
			EmbedKey:       cfg.RbankEmbedKey,
		}),
		hex:      hexclave.New(cfg.HexclaveProjectID, cfg.HexclaveSecretKey),
		notify:   notify.New(cfg.NtfyWebhookURL),
		audioDir: cfg.PosAudioDir,

		adminVerifyLimiter:  newRateLimiter(),
		giftCardLimiter:     newRateLimiter(),
		posOrderLimiter:     newRateLimiter(),
		previewLimiter:      newRateLimiter(),
		rabattDetailLimiter: newRateLimiter(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)

	// Katalog
	mux.HandleFunc("GET /api/products", s.handleListProducts)
	mux.HandleFunc("POST /api/products", s.handleCreateProduct)
	mux.HandleFunc("GET /api/products/{id}", s.handleGetProduct)
	mux.HandleFunc("PUT /api/products/{id}", s.handleUpdateProduct)
	mux.HandleFunc("DELETE /api/products/{id}", s.handleDeleteProduct)

	// Versandgutscheine
	mux.HandleFunc("GET /api/shipping-vouchers", s.handleListVouchers)
	mux.HandleFunc("POST /api/shipping-vouchers/{id}/activate", s.handleActivateVoucher)
	mux.HandleFunc("GET /api/admin/shipping-vouchers", s.handleAdminListVouchers)
	mux.HandleFunc("POST /api/admin/shipping-vouchers", s.handleAdminCreateVoucher)
	mux.HandleFunc("PATCH /api/admin/shipping-vouchers/{id}", s.handleAdminUpdateVoucher)
	mux.HandleFunc("DELETE /api/admin/shipping-vouchers/{id}", s.handleAdminDeleteVoucher)

	// Rabatt-Cashback
	mux.HandleFunc("GET /api/rabatt/merchants", s.handleMerchants)
	mux.HandleFunc("GET /api/rabatt/merchant/{id}", s.handleMerchantDetail)

	// Vendor-Seite, Admin-Dashboard, POS-Bootstrap
	mux.HandleFunc("GET /api/vendor/{name}", s.handleVendorProducts)
	mux.HandleFunc("GET /api/admin/overview", s.handleAdminOverview)
	mux.HandleFunc("GET /api/admin/products", s.handleAdminProducts)
	mux.HandleFunc("GET /api/pos/bootstrap", s.handlePosBootstrap)

	// Nutzer & Bestellungen
	mux.HandleFunc("GET /api/user/me", s.handleMe)
	mux.HandleFunc("GET /api/orders", s.handleMyOrders)
	mux.HandleFunc("GET /api/checkout/complete", s.handleCheckoutComplete)
	mux.HandleFunc("POST /api/checkout/create", s.handleCheckoutCreate)
	mux.HandleFunc("POST /api/checkout/bulk", s.handleCheckoutBulk)
	mux.HandleFunc("GET /api/gift-cards/complete", s.handleGiftCardComplete)
	mux.HandleFunc("POST /api/gift-cards/create", s.handleGiftCardCreate)
	mux.HandleFunc("POST /api/gift-cards/validate", s.handleGiftCardValidate)

	// Drittshop / Concierge
	mux.HandleFunc("GET /api/third-party-orders", s.handleListThirdPartyOrders)
	mux.HandleFunc("POST /api/third-party-orders", s.handleCreateThirdPartyOrder)
	mux.HandleFunc("GET /api/third-party-orders/preview", s.handleThirdPartyPreview)
	mux.HandleFunc("PATCH /api/third-party-orders/{id}", s.handlePatchThirdPartyOrder)
	mux.HandleFunc("POST /api/third-party-orders/{id}/pay", s.handlePayThirdPartyOrder)
	mux.HandleFunc("GET /api/bestellungen/complete", s.handleThirdPartyComplete)

	// Admin
	mux.HandleFunc("GET /api/admin/sellers", s.handleListSellers)
	mux.HandleFunc("POST /api/admin/sellers", s.handleCreateSeller)
	mux.HandleFunc("POST /api/admin/payout-request", s.handlePayoutRequest)

	// POS
	mux.HandleFunc("POST /api/pos/orders", s.handlePosCreateOrder)
	mux.HandleFunc("GET /api/pos/orders/status", s.handlePosStatus)
	mux.HandleFunc("GET /api/pos/groups", s.handlePosGroups)
	mux.HandleFunc("GET /api/pos/settings", s.handlePosGetSettings)
	mux.HandleFunc("PUT /api/pos/settings", s.handlePosPutSettings)
	mux.HandleFunc("POST /api/pos/orders/pay", s.handlePosPay)
	mux.HandleFunc("POST /api/pos/orders/cancel", s.handlePosCancel)
	mux.HandleFunc("POST /api/pos/orders/confirm", s.handlePosConfirm)
	mux.HandleFunc("POST /api/pos/orders/fulfill", s.handlePosFulfill)
	mux.HandleFunc("POST /api/pos/orders/giftcard", s.handlePosGiftCard)
	mux.HandleFunc("POST /api/pos/admin-verify", s.handlePosAdminVerify)
	mux.HandleFunc("GET /api/pos/audio/{key}", s.handlePosAudio)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Nicht gefunden")
	})

	return s.withCORS(s.withLogging(mux))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "datenbank"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// currentUser liefert den synchronisierten Nutzer oder nil, wenn kein gueltiges
// Token mitgeschickt wurde.
func (s *Server) currentUser(r *http.Request) *store.User {
	token := auth.TokenFromRequest(r)
	if token == "" || s.auth == nil {
		return nil
	}
	claims, err := s.auth.Verify(token)
	if err != nil {
		slog.Debug("token abgelehnt", "err", err)
		return nil
	}
	user, err := s.store.SyncUser(r.Context(), claims, s.cfg.IsAdminEmail)
	if err != nil {
		slog.Warn("nutzer-sync fehlgeschlagen", "err", err)
		return nil
	}
	return &user
}

// requireUser schreibt selbst die Fehlerantwort und gibt nil zurueck.
func (s *Server) requireUser(w http.ResponseWriter, r *http.Request) *store.User {
	user := s.currentUser(r)
	if user == nil {
		writeError(w, http.StatusUnauthorized, "Bitte zuerst einloggen.")
		return nil
	}
	return user
}

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) *store.User {
	user := s.currentUser(r)
	if user == nil {
		writeError(w, http.StatusForbidden, "Nicht autorisiert")
		return nil
	}
	if user.Role != "SUPER_ADMIN" {
		writeError(w, http.StatusForbidden, "Nicht autorisiert")
		return nil
	}
	return user
}

func (s *Server) requireSeller(w http.ResponseWriter, r *http.Request) *store.User {
	user := s.currentUser(r)
	if user == nil {
		writeError(w, http.StatusUnauthorized, "Zugriff verweigert.")
		return nil
	}
	if user.Role != "SUPER_ADMIN" && user.Role != "SELLER" {
		writeError(w, http.StatusForbidden, "Zugriff verweigert.")
		return nil
	}
	return user
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("response schreiben", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("panic", "path", r.URL.Path, "panic", recovered)
				writeError(w, http.StatusInternalServerError, "Interner Fehler")
			}
			slog.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", recorder.status,
				"duration", time.Since(start).Round(time.Millisecond).String(),
			)
		}()
		next.ServeHTTP(recorder, r)
	})
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if s.cfg.OriginAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Hexclave-Access-Token,X-Stack-Access-Token")
			w.Header().Set("Access-Control-Max-Age", "86400")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
