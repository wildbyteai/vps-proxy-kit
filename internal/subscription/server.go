package subscription

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
)

type Handler struct {
	bundle *Bundle
}

func NewHandler(bundle *Bundle) http.Handler {
	return &Handler{bundle: bundle}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.URL.Path == "/healthz" {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		}
		return
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		hide(w)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "sub" || !sameToken(parts[1], h.bundle.config.SubscriptionToken) {
		hide(w)
		return
	}

	var data []byte
	var contentType, tag string
	switch parts[2] {
	case "clash.yaml":
		data, tag = h.bundle.Clash()
		contentType = "text/yaml; charset=utf-8"
	case "vless.txt":
		data, tag = h.bundle.VLESS()
		contentType = "text/plain; charset=utf-8"
	default:
		hide(w)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("ETag", tag)
	if r.Header.Get("If-None-Match") == tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if r.Method == http.MethodGet {
		_, _ = w.Write(data)
	}
}

func sameToken(got, want string) bool {
	gotHash := sha256.Sum256([]byte(got))
	wantHash := sha256.Sum256([]byte(want))
	return subtle.ConstantTimeCompare(gotHash[:], wantHash[:]) == 1
}

func hide(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	http.NotFound(w, nil)
}
