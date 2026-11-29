package httpapi

import (
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/text/language"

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

// pageLocales are the preview page's locales, German first as the fallback.
var pageLocales = language.NewMatcher([]language.Tag{language.German, language.English})

// previewPage answers a crawler's request for a share link, which the edge rewrites here: the share's preview
// page in the Accept-Language's first supported locale, German otherwise. A share id that names no visible
// finished run gets the generic page with 404. It neither reads nor sets the player cookie.
func (h *Handler) previewPage(w http.ResponseWriter, r *http.Request) {
	if !h.allowPreview(w, r) {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writePage(w, http.StatusNotFound, preview.GenericPage())
		return
	}
	shared, err := h.svc.Share(r.Context(), quiz.ShareID(id))
	if errors.Is(err, quiz.ErrShareNotFound) {
		writePage(w, http.StatusNotFound, preview.GenericPage())
		return
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	host, name, err := requestHost(r)
	if err != nil {
		httpx.MapError(w, r, err, errorTable)
		return
	}
	locale := preview.German
	if _, i := language.MatchStrings(pageLocales, r.Header.Get("Accept-Language")); i == 1 {
		locale = preview.English
	}
	origin := "https://" + host
	page, err := preview.Page(preview.Card{Name: shared.Name, Score: shared.Score, Host: name}, locale,
		origin+"/s/"+id.String(),
		origin+"/api/shares/"+id.String()+"/preview.png?l="+string(locale)+"&v="+strconv.Itoa(preview.Version))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	writePage(w, http.StatusOK, page)
}

func writePage(w http.ResponseWriter, status int, page []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(page)))
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	_, _ = w.Write(page) //nolint:gosec // G705: html/template escaped every field of page.
}

// requestHost returns the request's host and its name without a port, lowercased and without a trailing dot,
// which the image paints and caches by. It refuses a name that is empty or longer than a DNS name's 253 bytes.
func requestHost(r *http.Request) (host, name string, err error) {
	host = strings.ToLower(r.Host)
	name, port, splitErr := net.SplitHostPort(host)
	if splitErr != nil {
		name, port = host, ""
	}
	name = strings.TrimSuffix(name, ".")
	if name == "" || len(name) > 253 {
		return "", "", errInvalidHost
	}
	host = name
	if port != "" {
		host = net.JoinHostPort(name, port)
	}
	return host, name, nil
}
