package web

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// CouponHTTPSRedirect preserves the query on scans of older QR codes that
// contain a hostname without a scheme and can therefore open over HTTP.
func CouponHTTPSRedirect(baseURL string) (http.Handler, error) {
	base, err := url.Parse(baseURL)
	if err != nil || base.Scheme != "https" || base.Hostname() == "" || base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" {
		return nil, fmt.Errorf("HTTP coupon redirects require an HTTPS base URL without credentials, a query or a fragment")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redeem", "/r":
		default:
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		target := *base
		target.Path = strings.TrimRight(base.Path, "/") + r.URL.Path
		target.RawPath = strings.TrimRight(base.EscapedPath(), "/") + r.URL.Path
		target.RawQuery = r.URL.RawQuery
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, target.String(), http.StatusFound)
	}), nil
}
