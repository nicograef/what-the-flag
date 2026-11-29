package httpapi

import (
	"errors"
	"net"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/nicograef/what-the-flag/internal/httpx"
	"github.com/nicograef/what-the-flag/internal/preview"
	"github.com/nicograef/what-the-flag/internal/quiz"
)

// previewImage answers a share link's preview image. It resolves the share before it reads the renderer's
// cache, so a hide takes effect at once; it neither reads nor sets the player cookie. `l=en` picks English,
// anything else German; the image URL's `v` only busts crawler caches.
func (h *Handler) previewImage(w http.ResponseWriter, r *http.Request) {
	if !h.allowPreview(w, r) {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.MapError(w, r, errUnparsableShare, errorTable)
		return
	}
	shared, err := h.svc.Share(r.Context(), quiz.ShareID(id))
	if err != nil {
		httpx.MapError(w, r, err, errorTable)
		return
	}
	_, name, err := requestHost(r)
	if err != nil {
		httpx.MapError(w, r, err, errorTable)
		return
	}
	locale := preview.German
	if r.URL.Query().Get("l") == string(preview.English) {
		locale = preview.English
	}
	png, err := h.preview.PNG(r.Context(), preview.Card{Name: shared.Name, Score: shared.Score, Host: name}, locale)
	if err != nil {
		if errors.Is(err, preview.ErrBusy) {
			w.Header().Set("Retry-After", "1")
		}
		httpx.MapError(w, r, err, errorTable)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Length", strconv.Itoa(len(png)))
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(png)
}

// requestHost returns the request's host and its name without a port, which the image paints and caches by.
// It refuses a name that is empty or longer than a DNS name's 253 bytes.
func requestHost(r *http.Request) (host, name string, err error) {
	host, name = r.Host, r.Host
	if n, _, err := net.SplitHostPort(host); err == nil {
		name = n
	}
	if name == "" || len(name) > 253 {
		return "", "", errInvalidHost
	}
	return host, name, nil
}
