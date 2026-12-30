package middleware

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityHeaders(t *testing.T) {
	t.Run("adds the security headers to the handler's response", func(t *testing.T) {
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Custom", "custom value")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte("hello"))
		})

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		SecurityHeaders(next).ServeHTTP(rec, req)

		checkSecurityHeaders(t, rec)
		if want, got := http.StatusCreated, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if want, got := "custom value", rec.Result().Header.Get("X-Custom"); want != got {
			t.Errorf("want X-Custom: %q; got: %q", want, got)
		}
		if want, got := "hello", rec.Body.String(); want != got {
			t.Errorf("want rec.Body: %q; got: %q", want, got)
		}
	})

	t.Run("lets the handler override a security header", func(t *testing.T) {
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Frame-Options", "deny")
		})

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		SecurityHeaders(next).ServeHTTP(rec, req)

		if want, got := "deny", rec.Result().Header.Get("X-Frame-Options"); want != got {
			t.Errorf("want X-Frame-Options: %q; got: %q", want, got)
		}
	})

	t.Run("adds the security headers to the 500 sent by Recover when chained before it", func(t *testing.T) {
		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic("boom")
		})

		req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
		rec := httptest.NewRecorder()

		Chain(next, SecurityHeaders, Recover).ServeHTTP(rec, req)

		if want, got := http.StatusInternalServerError, rec.Code; want != got {
			t.Fatalf("want rec.Code: %d; got: %d", want, got)
		}
		checkSecurityHeaders(t, rec)
	})
}

// checkSecurityHeaders checks that the response in rec has each header set by
// [SecurityHeaders].
func checkSecurityHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()

	header := rec.Result().Header
	if want, got := "max-age=31536000; includeSubDomains", header.Get("Strict-Transport-Security"); want != got {
		t.Errorf("want Strict-Transport-Security: %q; got: %q", want, got)
	}
	if want, got := "sameorigin", header.Get("X-Frame-Options"); want != got {
		t.Errorf("want X-Frame-Options: %q; got: %q", want, got)
	}
	if want, got := "strict-origin-when-cross-origin", header.Get("Referrer-Policy"); want != got {
		t.Errorf("want Referrer-Policy: %q; got: %q", want, got)
	}
}
