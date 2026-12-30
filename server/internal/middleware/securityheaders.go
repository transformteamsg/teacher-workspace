package middleware

import "net/http"

// SecurityHeaders is a middleware that sets headers on every response to turn
// on browser protections:
//
//   - Strict-Transport-Security makes browsers use only HTTPS for the host and
//     its subdomains for a year. Browsers ignore it over plain HTTP.
//   - X-Frame-Options stops pages on other origins from showing the response in
//     a frame.
//   - Referrer-Policy keeps paths and query strings out of the Referer header
//     sent to other origins.
//
// The headers are set before the handler runs, so the handler can override them.
// SecurityHeaders must be chained before [Recover] for the 500 sent after a panic
// to carry them.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		h.Set("X-Frame-Options", "sameorigin")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		next.ServeHTTP(w, r)
	})
}
