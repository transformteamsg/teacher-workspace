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

// CSRF returns a middleware that serves a GET, HEAD, or OPTIONS request with
// the handler it wraps. It serves any other request with that handler only
// if the request is same-origin and carries a token that verifies against the
// request's session, and with reject otherwise. Each rejection is logged as a
// warning.
//
// The token is the value of the X-CSRF-Token header, even when that is empty.
// Without the header, it is the csrf_token field of an
// application/x-www-form-urlencoded body. A token in the query string or in any
// other type of body is ignored.
//
// A form body is read only when the header is missing. One over 1 MB gets a 413
// and reaches neither handler, and one that cannot be parsed is rejected. The
// wrapped handler can still read both the parsed form and the raw body.
//
// A request is same-origin when its Sec-Fetch-Site header is same-origin or
// none. Without Sec-Fetch-Site, it is same-origin when its Origin header is
// missing or names the request's host.
//
// A request that is rejected or gets a 413 has its session discarded. A browser
// leaves the session cookie off a cross-site POST, so the request gets a new
// session, whose cookie would replace the one the browser still holds.
//
// The middleware must run inside [Session], which attaches the session it
// reads. If a request with any other method has no session, it responds with 500
// and does not serve either handler.
func CSRF(reject http.HandlerFunc) Middleware {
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

			if err := origin.Check(r); err != nil {
				logger.Warn("rejected cross-origin request", "err", err)
				sess.Discard()
				reject(w, r)
				return
			}

			var token string
			if values := r.Header.Values("X-CSRF-Token"); len(values) > 0 {
				token = values[0]
			} else if mediaType, _, err := mime.ParseMediaType(r.Header.Get(httputil.HeaderContentType)); err == nil && mediaType == httputil.MIMEApplicationForm {
				body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
				if err != nil {
					if tooLarge, ok := errors.AsType[*http.MaxBytesError](err); ok {
						logger.Warn("rejected request with an oversized form body", "limit", tooLarge.Limit)
						sess.Discard()
						httputil.RenderPlain(w, logger, http.StatusRequestEntityTooLarge)
						return
					}
					logger.Warn("rejected request with an unreadable form body", "err", err)
					sess.Discard()
					reject(w, r)
					return
				}

				form, err := url.ParseQuery(string(body))
				if err != nil {
					logger.Warn("rejected request with a malformed form body", "err", err)
					sess.Discard()
					reject(w, r)
					return
				}
				token = form.Get("csrf_token")

				// With PostForm set, ParseForm does not read the body, so next can
				// use both. The copy keeps the caller's request unmodified.
				r = r.WithContext(r.Context())
				r.Body = io.NopCloser(bytes.NewReader(body))
				r.PostForm = form
			}

			if !sess.VerifyCSRFToken(token) {
				logger.Warn("rejected request without a valid CSRF token")
				sess.Discard()
				reject(w, r)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
