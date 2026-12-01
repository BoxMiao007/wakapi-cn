package middlewares

import (
	"bytes"
	"net/http"
	"strconv"
	"strings"

	"github.com/muety/wakapi/internal/i18n"
)

type localizeWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	body        bytes.Buffer
}

func (w *localizeWriter) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	w.status = code
	w.wroteHeader = true
}

func (w *localizeWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.status = http.StatusOK
		w.wroteHeader = true
	}
	return w.body.Write(p)
}

// NewLocalizeMiddleware translates rendered HTML and SVG pages without touching
// upstream templates. JSON/plain-text API responses are passed through unchanged.
func NewLocalizeMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			lw := &localizeWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(lw, r)

			body := lw.body.Bytes()
			contentType := lw.Header().Get("Content-Type")
			if contentType == "" {
				contentType = http.DetectContentType(body)
			}

			isMarkup := strings.Contains(contentType, "text/html") ||
				strings.Contains(contentType, "application/xhtml+xml") ||
				strings.Contains(contentType, "image/svg+xml") ||
				(strings.Contains(contentType, "text/xml") && bytes.HasPrefix(bytes.TrimSpace(body), []byte("<svg")))

			if isMarkup && lw.status != http.StatusNoContent && lw.status != http.StatusNotModified {
				body = i18n.TranslateHTML(body)
				lw.Header().Set("Content-Length", strconv.Itoa(len(body)))
			}

			w.WriteHeader(lw.status)
			if r.Method != http.MethodHead && len(body) > 0 {
				_, _ = w.Write(body)
			}
		})
	}
}
