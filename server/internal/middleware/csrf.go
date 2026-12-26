package middleware

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"

	"github.com/transformteamsg/teacher-workspace/server/internal/httputil"
)

// CSRFOptions configures the [CSRF] middleware. The zero value accepts a token
// only from the X-CSRF-Token header.
type CSRFOptions struct {
	// FormField is the name of the URL-encoded form field that may carry the token
	// of a request without an X-CSRF-Token header. Empty means no form field is
	// accepted.
	FormField string
}

// CSRF returns a middleware that protects the handler it wraps from cross-site
// request forgery. A request with a method other than GET, HEAD, or OPTIONS is
// served with reject, and logged as a warning, unless it is same-origin and
// carries a CSRF token for its session.
//
// The token goes in the X-CSRF-Token header. If [CSRFOptions.FormField] is set, a
// request without that header can carry it in that field of a URL-encoded form
// instead, and such a form over 1 MB gets a 413. The wrapped handler can still
// read the body.
//
// A request is same-origin when its Sec-Fetch-Site header is same-origin or
// none. Without Sec-Fetch-Site, it is same-origin when its Origin header is
// missing or names the request's host.
//
// Rejecting a request does not change the client's session or session cookie.
// Any changes reject makes to the session are not saved.
//
// The middleware must run inside [Session]. A request that needs a token but has
// no session gets a 500.
func CSRF(reject http.HandlerFunc, opts CSRFOptions) Middleware {
	origin := http.NewCrossOriginProtection()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
				return
			}

			logger := LoggerFromContext(r.Context())

			sess, ok := SessionFromContext(r.Context())
			if !ok {
				logger.Error("no session found in context")
				httputil.RenderPlain(w, logger, http.StatusInternalServerError)
				return
			}

			// A rejected request must not replace the client's session or issue a new
			// session cookie, even when it arrives without one, as a cross-site POST
			// does.
			discardAndReject := func() {
				sess.Discard()
				reject(w, r)
			}

			if err := origin.Check(r); err != nil {
				logger.Warn("rejected cross-origin request", "err", err)
				discardAndReject()
				return
			}

			var token string
			if values := r.Header.Values("X-CSRF-Token"); len(values) > 0 {
				token = values[0]
			} else if opts.FormField != "" && isURLEncodedForm(r) {
				body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
				if err != nil {
					if tooLarge, ok := errors.AsType[*http.MaxBytesError](err); ok {
						logger.Warn("rejected request with an oversized form body", "limit", tooLarge.Limit)
						sess.Discard()
						httputil.RenderPlain(w, logger, http.StatusRequestEntityTooLarge)
						return
					}

					logger.Warn("rejected request with an unreadable form body", "err", err)
					discardAndReject()
					return
				}

				form, err := url.ParseQuery(string(body))
				if err != nil {
					logger.Warn("rejected request with a malformed form body", "err", err)
					discardAndReject()
					return
				}
				token = form.Get(opts.FormField)

				// Reading the body used it up, so give next a fresh one.
				r = r.WithContext(r.Context())
				r.Body = io.NopCloser(bytes.NewReader(body))
			}

			if !sess.VerifyCSRFToken(token) {
				logger.Warn("rejected request without a valid CSRF token")
				discardAndReject()
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// isURLEncodedForm reports whether r's Content-Type is that of a URL-encoded
// form, with or without parameters such as a charset.
func isURLEncodedForm(r *http.Request) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get(httputil.HeaderContentType))
	return err == nil && mediaType == httputil.MIMEApplicationForm
}
