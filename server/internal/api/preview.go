package api

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type shopPreview struct {
	CanonicalURL string `json:"canonicalUrl"`
	FaviconURL   string `json:"faviconUrl"`
	ShopHost     string `json:"shopHost"`
	ShopName     string `json:"shopName"`
}

var (
	metaPropertyRe = regexp.MustCompile(`(?i)<meta[^>]+(?:property|name)=["']([^"']+)["'][^>]+content=["']([^"']+)["'][^>]*>`)
	metaContentRe  = regexp.MustCompile(`(?i)<meta[^>]+content=["']([^"']+)["'][^>]+(?:property|name)=["']([^"']+)["'][^>]*>`)
	titleRe        = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	linkTagRe      = regexp.MustCompile(`(?i)<link\b[^>]*>`)
	hrefRe         = regexp.MustCompile(`(?i)\bhref\s*=\s*["']([^"']+)["']`)
	relIconRe      = regexp.MustCompile(`(?i)rel\s*=\s*["'][^"']*\bicon\b[^"']*["']`)
	tagRe          = regexp.MustCompile(`<[^>]*>`)
	spaceRe        = regexp.MustCompile(`\s+`)
)

func (s *Server) handleThirdPartyPreview(w http.ResponseWriter, r *http.Request) {
	if !s.previewLimiter.allow(clientIP(r), 30, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "Zu viele Anfragen. Bitte kurz warten.")
		return
	}
	raw := r.URL.Query().Get("url")
	if raw == "" {
		writeError(w, http.StatusBadRequest, "URL-Parameter fehlt.")
		return
	}

	preview, err := fetchShopPreview(r.Context(), raw)
	if err != nil {
		switch {
		case errors.Is(err, errURLScheme):
			writeError(w, http.StatusBadRequest, "Nur HTTP und HTTPS werden unterstuetzt.")
		case errors.Is(err, errURLBlocked):
			writeError(w, http.StatusBadRequest, "Private IPs und Localhost sind blockiert.")
		default:
			writeError(w, http.StatusBadGateway, "Vorschau konnte nicht geladen werden.")
		}
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

var errURLScheme = errors.New("URL_SCHEME_UNSUPPORTED")
var errURLBlocked = errors.New("URL_HOST_BLOCKED")

func fetchShopPreview(ctx context.Context, rawURL string) (shopPreview, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return shopPreview{}, err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return shopPreview{}, errURLScheme
	}
	if isPrivateHostname(parsed.Hostname()) {
		return shopPreview{}, errURLBlocked
	}

	fallback := shopPreview{
		CanonicalURL: parsed.String(),
		FaviconURL:   parsed.Scheme + "://" + parsed.Host + "/favicon.ico",
		ShopHost:     normalizeHostname(parsed.Hostname()),
		ShopName:     normalizeHostname(parsed.Hostname()),
	}
	if fallback.ShopName == "" {
		fallback.ShopName = "Unbekannter Shop"
	}

	requestCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return fallback, nil
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 (compatible; fyndo/1.0; +https://fyndo.sdtoll.de)")
	request.Header.Set("Accept", "text/html,application/xhtml+xml")

	client := &http.Client{
		Timeout: 6 * time.Second,
		Transport: &http.Transport{
			DialContext: safeDialContext,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("zu viele weiterleitungen")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return errURLScheme
			}
			if isPrivateHostname(req.URL.Hostname()) {
				return errURLBlocked
			}
			return nil
		},
	}
	response, err := client.Do(request)
	if err != nil {
		return fallback, nil
	}
	defer response.Body.Close()

	contentType := response.Header.Get("Content-Type")
	if !strings.Contains(contentType, "text/html") && !strings.Contains(contentType, "application/xhtml+xml") {
		finalURL := finalURLOf(response, parsed)
		return shopPreview{
			CanonicalURL: finalURL.String(),
			FaviconURL:   finalURL.Scheme + "://" + finalURL.Host + "/favicon.ico",
			ShopHost:     normalizeHostname(finalURL.Hostname()),
			ShopName:     fallback.ShopName,
		}, nil
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, 512*1024))
	if err != nil {
		return fallback, nil
	}
	html := string(body)
	finalURL := finalURLOf(response, parsed)

	name := pickMeta(html, "og:site_name")
	if name == "" {
		name = pickMeta(html, "application-name")
	}
	if name == "" {
		if match := titleRe.FindStringSubmatch(html); len(match) > 1 {
			name = stripHTML(match[1])
		}
	}
	if name == "" {
		name = fallback.ShopName
	}

	return shopPreview{
		CanonicalURL: finalURL.String(),
		FaviconURL:   pickFavicon(html, finalURL),
		ShopHost:     normalizeHostname(finalURL.Hostname()),
		ShopName:     name,
	}, nil
}

func finalURLOf(response *http.Response, fallback *url.URL) *url.URL {
	if response.Request != nil && response.Request.URL != nil {
		return response.Request.URL
	}
	return fallback
}

func pickMeta(html, name string) string {
	quoted := regexp.QuoteMeta(name)
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)<meta[^>]+(?:property|name)=["']` + quoted + `["'][^>]+content=["']([^"']+)["'][^>]*>`),
		regexp.MustCompile(`(?i)<meta[^>]+content=["']([^"']+)["'][^>]+(?:property|name)=["']` + quoted + `["'][^>]*>`),
	}
	for _, pattern := range patterns {
		if match := pattern.FindStringSubmatch(html); len(match) > 1 {
			return stripHTML(match[1])
		}
	}
	return ""
}

func pickFavicon(html string, base *url.URL) string {
	for _, tag := range linkTagRe.FindAllString(html, -1) {
		if !relIconRe.MatchString(tag) {
			continue
		}
		if match := hrefRe.FindStringSubmatch(tag); len(match) > 1 {
			if resolved, err := base.Parse(match[1]); err == nil {
				return resolved.String()
			}
		}
	}
	return base.Scheme + "://" + base.Host + "/favicon.ico"
}

func stripHTML(value string) string {
	text := tagRe.ReplaceAllString(value, " ")
	text = spaceRe.ReplaceAllString(text, " ")
	return strings.TrimSpace(decodeEntities(text))
}

func decodeEntities(value string) string {
	replacements := map[string]string{
		"&amp;": "&", "&quot;": `"`, "&#39;": "'", "&apos;": "'",
		"&lt;": "<", "&gt;": ">", "&nbsp;": " ",
	}
	for entity, replacement := range replacements {
		value = strings.ReplaceAll(value, entity, replacement)
	}
	return value
}

func normalizeHostname(hostname string) string {
	return strings.TrimPrefix(hostname, "www.")
}

func isPrivateHostname(hostname string) bool {
	lower := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(hostname), "."))
	if lower == "localhost" || strings.HasSuffix(lower, ".localhost") || lower == "::1" {
		return true
	}
	if ip := net.ParseIP(lower); ip != nil {
		return isBlockedIP(ip)
	}
	return false
}

func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified()
}

// safeDialContext resolves the host and connects only to public addresses, so
// DNS rebinding or internal hostnames cannot reach loopback/private networks.
func safeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	if isPrivateHostname(host) {
		return nil, errURLBlocked
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: 4 * time.Second}
	var lastErr error = errURLBlocked
	for _, candidate := range ips {
		if isBlockedIP(candidate.IP) {
			continue
		}
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(candidate.IP.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

var _ = metaPropertyRe
var _ = metaContentRe
