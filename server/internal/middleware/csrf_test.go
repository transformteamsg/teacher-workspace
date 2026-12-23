package middleware

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/transformteamsg/teacher-workspace/server/internal/session"
)

func TestCSRF(t *testing.T) {
	t.Run("serves a safe method without a token", func(t *testing.T) {
		for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
			t.Run(method, func(t *testing.T) {
				sess := session.New()
				sess.SetUser(session.User{Email: "teacher@example.com"})

				next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusCreated)
				})
				reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})

				ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = WithSession(ctx, sess)

				req := httptest.NewRequest(method, "/", nil).WithContext(ctx)
				req.Header.Set("Sec-Fetch-Site", "cross-site")
				rec := httptest.NewRecorder()

				CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

				if want, got := http.StatusCreated, rec.Code; want != got {
					t.Errorf("want rec.Code: %d; got: %d", want, got)
				}
			})
		}
	})

	t.Run("serves a same-origin request with a valid token", func(t *testing.T) {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			t.Run(method, func(t *testing.T) {
				sess := session.New()
				sess.SetUser(session.User{Email: "teacher@example.com"})

				next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusCreated)
				})
				reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})

				ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = WithSession(ctx, sess)

				req := httptest.NewRequest(method, "/", nil).WithContext(ctx)
				req.Header.Set("Sec-Fetch-Site", "same-origin")
				req.Header.Set("X-CSRF-Token", sess.CSRFToken())
				rec := httptest.NewRecorder()

				CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

				if want, got := http.StatusCreated, rec.Code; want != got {
					t.Errorf("want rec.Code: %d; got: %d", want, got)
				}
			})
		}
	})

	t.Run("rejects a cross-origin request with a valid token", func(t *testing.T) {
		for _, site := range []string{"cross-site", "same-site"} {
			t.Run(site, func(t *testing.T) {
				sess := session.New()
				sess.SetUser(session.User{Email: "teacher@example.com"})

				var nextCalled bool
				next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					nextCalled = true
				})
				reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})

				ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = WithSession(ctx, sess)

				req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
				req.Header.Set("Sec-Fetch-Site", site)
				req.Header.Set("X-CSRF-Token", sess.CSRFToken())
				rec := httptest.NewRecorder()

				CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

				if want, got := http.StatusForbidden, rec.Code; want != got {
					t.Errorf("want rec.Code: %d; got: %d", want, got)
				}
				if nextCalled {
					t.Error("want nextCalled: false; got: true")
				}
			})
		}
	})

	t.Run("rejects a request whose Origin names another host when Sec-Fetch-Site is missing", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "http://example.com/", nil).WithContext(ctx)
		req.Header.Set("Origin", "http://attacker.example")
		req.Header.Set("X-CSRF-Token", sess.CSRFToken())
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
	})

	t.Run("serves a request whose Origin names its host when Sec-Fetch-Site is missing", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "http://example.com/", nil).WithContext(ctx)
		req.Header.Set("Origin", "http://example.com")
		req.Header.Set("X-CSRF-Token", sess.CSRFToken())
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		if want, got := http.StatusCreated, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
	})

	t.Run("serves a request with neither Sec-Fetch-Site nor Origin when it has a valid token", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
		req.Header.Set("X-CSRF-Token", sess.CSRFToken())
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		if want, got := http.StatusCreated, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
	})

	t.Run("rejects a request with neither Sec-Fetch-Site nor Origin when it has no token", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
	})

	t.Run("rejects a same-origin request without a token", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
	})

	t.Run("rejects a same-origin request with a token that does not verify against the session", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("X-CSRF-Token", session.New().CSRFToken())
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
	})

	t.Run("rejects a same-origin request with a token issued before the user was set", func(t *testing.T) {
		sess := session.New()
		token := sess.CSRFToken()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("X-CSRF-Token", token)
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
	})

	t.Run("serves a same-origin request with a valid token in the form", func(t *testing.T) {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			t.Run(method, func(t *testing.T) {
				sess := session.New()
				sess.SetUser(session.User{Email: "teacher@example.com"})

				next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusCreated)
				})
				reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})

				ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = WithSession(ctx, sess)

				body := url.Values{"csrf_token": {sess.CSRFToken()}}.Encode()
				req := httptest.NewRequest(method, "/", strings.NewReader(body)).WithContext(ctx)
				req.Header.Set("Sec-Fetch-Site", "same-origin")
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				rec := httptest.NewRecorder()

				CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

				if want, got := http.StatusCreated, rec.Code; want != got {
					t.Errorf("want rec.Code: %d; got: %d", want, got)
				}
			})
		}
	})

	t.Run("rejects a request with a valid token in the form when FormField is", func(t *testing.T) {
		for _, test := range []struct {
			name      string
			formField string
		}{
			{
				name:      "empty",
				formField: "",
			},
			{
				name:      "the name of another field",
				formField: "authenticity_token",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				sess := session.New()
				sess.SetUser(session.User{Email: "teacher@example.com"})

				var nextCalled bool
				next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					nextCalled = true
				})
				reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})

				ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = WithSession(ctx, sess)

				// The unnamed field also holds a valid token, so an empty FormField must
				// not be taken as its name.
				body := url.Values{
					"csrf_token": {sess.CSRFToken()},
					"":           {sess.CSRFToken()},
				}.Encode()
				req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
				req.Header.Set("Sec-Fetch-Site", "same-origin")
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				rec := httptest.NewRecorder()

				CSRF(reject, CSRFOptions{FormField: test.formField})(next).ServeHTTP(rec, req)

				if want, got := http.StatusForbidden, rec.Code; want != got {
					t.Errorf("want rec.Code: %d; got: %d", want, got)
				}
				if nextCalled {
					t.Error("want nextCalled: false; got: true")
				}
			})
		}
	})

	t.Run("serves a request with a valid token in a form whose Content-Type has a charset", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		body := url.Values{"csrf_token": {sess.CSRFToken()}}.Encode()
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		if want, got := http.StatusCreated, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
	})

	t.Run("leaves the body readable after reading the token from the form", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var rawBody []byte
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var err error
			rawBody, err = io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("want err: nil; got: %v", err)
			}
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		// The unsorted fields and the "+" would not survive re-encoding the form.
		body := "title=Sports+day&csrf_token=" + sess.CSRFToken() + "&class=1A&class=1B"
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		if got := string(rawBody); body != got {
			t.Errorf("want rawBody: %q; got: %q", body, got)
		}
	})

	t.Run("rejects a form without a csrf_token field", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		body := url.Values{"title": {"Sports day"}}.Encode()
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
	})

	t.Run("rejects a form without a csrf_token field when the query string holds a valid token", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		target := "/?" + url.Values{"csrf_token": {sess.CSRFToken()}}.Encode()
		body := url.Values{"title": {"Sports day"}}.Encode()
		req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
	})

	t.Run("rejects a request with a valid token in the form when the X-CSRF-Token header is", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			header string
		}{
			{
				name:   "invalid",
				header: session.New().CSRFToken(),
			},
			{
				name:   "empty",
				header: "",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				sess := session.New()
				sess.SetUser(session.User{Email: "teacher@example.com"})

				var nextCalled bool
				next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					nextCalled = true
				})
				reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})

				ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = WithSession(ctx, sess)

				body := url.Values{"csrf_token": {sess.CSRFToken()}}.Encode()
				req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
				req.Header.Set("Sec-Fetch-Site", "same-origin")
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				req.Header.Set("X-CSRF-Token", test.header)
				rec := httptest.NewRecorder()

				CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

				if want, got := http.StatusForbidden, rec.Code; want != got {
					t.Errorf("want rec.Code: %d; got: %d", want, got)
				}
				if nextCalled {
					t.Error("want nextCalled: false; got: true")
				}
			})
		}
	})

	t.Run("rejects a request with a valid token in a body that is not a URL-encoded form", func(t *testing.T) {
		for _, test := range []struct {
			name        string
			contentType string
			bodyFormat  string
		}{
			{
				name:        "JSON",
				contentType: "application/json",
				bodyFormat:  `{"csrf_token":"%s"}`,
			},
			{
				name:        "multipart",
				contentType: "multipart/form-data; boundary=x",
				bodyFormat:  "--x\r\nContent-Disposition: form-data; name=\"csrf_token\"\r\n\r\n%s\r\n--x--\r\n",
			},
			{
				name:        "undeclared",
				contentType: "",
				bodyFormat:  "csrf_token=%s",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				sess := session.New()
				sess.SetUser(session.User{Email: "teacher@example.com"})

				var nextCalled bool
				next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					nextCalled = true
				})
				reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})

				ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = WithSession(ctx, sess)

				body := fmt.Sprintf(test.bodyFormat, sess.CSRFToken())
				req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
				req.Header.Set("Sec-Fetch-Site", "same-origin")
				req.Header.Set("Content-Type", test.contentType)
				rec := httptest.NewRecorder()

				CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

				if want, got := http.StatusForbidden, rec.Code; want != got {
					t.Errorf("want rec.Code: %d; got: %d", want, got)
				}
				if nextCalled {
					t.Error("want nextCalled: false; got: true")
				}
			})
		}
	})

	t.Run("rejects a form that cannot be parsed", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		body := "csrf_token=" + sess.CSRFToken() + "&title=%zz"
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
	})

	t.Run("rejects a form that cannot be read", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "/", iotest.ErrReader(errors.New("connection reset"))).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
	})

	t.Run("serves a form of 1 MB", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		prefix := "csrf_token=" + sess.CSRFToken() + "&title="
		body := prefix + strings.Repeat("a", 1<<20-len(prefix))
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		if want, got := http.StatusCreated, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
	})

	t.Run("responds with a 413 to a form over 1 MB", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		var rejectCalled bool
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rejectCalled = true
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		prefix := "csrf_token=" + sess.CSRFToken() + "&title="
		body := prefix + strings.Repeat("a", 1<<20+1-len(prefix))
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		if want, got := http.StatusRequestEntityTooLarge, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
		if rejectCalled {
			t.Error("want rejectCalled: false; got: true")
		}
	})

	t.Run("discards the session of a request", func(t *testing.T) {
		for _, test := range []struct {
			name string
			site string
			body io.Reader
		}{
			{
				name: "that is cross-origin",
				site: "cross-site",
				body: http.NoBody,
			},
			{
				name: "without a valid token",
				site: "same-origin",
				body: http.NoBody,
			},
			{
				name: "with a form that cannot be parsed",
				site: "same-origin",
				body: strings.NewReader("title=%zz"),
			},
			{
				name: "with a form that cannot be read",
				site: "same-origin",
				body: iotest.ErrReader(errors.New("connection reset")),
			},
			{
				name: "with a form over 1 MB",
				site: "same-origin",
				body: strings.NewReader(strings.Repeat("a", 1<<20+1)),
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				sess := session.New()

				next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

				// Session acts on the discard when the response is first written, so
				// a later one has no effect.
				rec := &discardRecordingWriter{
					ResponseRecorder: httptest.NewRecorder(),
					sess:             sess,
				}
				reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})

				ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = WithSession(ctx, sess)

				req := httptest.NewRequest(http.MethodPost, "/", test.body).WithContext(ctx)
				req.Header.Set("Sec-Fetch-Site", test.site)
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

				CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

				if !rec.discarded {
					t.Error("want rec.discarded: true; got: false")
				}
			})
		}
	})

	t.Run("does not discard the session of a request with a valid token", func(t *testing.T) {
		sess := session.New()

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("X-CSRF-Token", sess.CSRFToken())
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		if want, got := http.StatusCreated, rec.Code; want != got {
			t.Fatalf("want rec.Code: %d; got: %d", want, got)
		}
		if sess.IsDiscarded() {
			t.Error("want sess.IsDiscarded(): false; got: true")
		}
	})

	t.Run("logs a warning when it rejects a cross-origin request", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, nil))
		ctx := WithLogger(t.Context(), logger)
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("X-CSRF-Token", sess.CSRFToken())
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		records := decodeLogRecords[csrfLogRecord](t, &logs)
		if want, got := 1, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelWarn.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "rejected cross-origin request", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
		if want, got := "Sec-Fetch-Site", records[0].Err; !strings.Contains(got, want) {
			t.Errorf("want records[0].Err: containing %q; got: %q", want, got)
		}
	})

	t.Run("logs a warning when it rejects a same-origin request without a valid token", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, nil))
		ctx := WithLogger(t.Context(), logger)
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		records := decodeLogRecords[csrfLogRecord](t, &logs)
		if want, got := 1, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelWarn.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "rejected request without a valid CSRF token", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
	})

	t.Run("logs a warning when it rejects a form that cannot be parsed", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, nil))
		ctx := WithLogger(t.Context(), logger)
		ctx = WithSession(ctx, sess)

		body := "title=%zz"
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		records := decodeLogRecords[csrfLogRecord](t, &logs)
		if want, got := 1, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelWarn.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "rejected request with a malformed form body", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
		if want, got := "%zz", records[0].Err; !strings.Contains(got, want) {
			t.Errorf("want records[0].Err: containing %q; got: %q", want, got)
		}
	})

	t.Run("logs a warning when it rejects a form that cannot be read", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, nil))
		ctx := WithLogger(t.Context(), logger)
		ctx = WithSession(ctx, sess)

		req := httptest.NewRequest(http.MethodPost, "/", iotest.ErrReader(errors.New("connection reset"))).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		records := decodeLogRecords[csrfLogRecord](t, &logs)
		if want, got := 1, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelWarn.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "rejected request with an unreadable form body", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
		if want, got := "connection reset", records[0].Err; !strings.Contains(got, want) {
			t.Errorf("want records[0].Err: containing %q; got: %q", want, got)
		}
	})

	t.Run("logs a warning when it rejects a form over 1 MB", func(t *testing.T) {
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, nil))
		ctx := WithLogger(t.Context(), logger)
		ctx = WithSession(ctx, sess)

		body := strings.Repeat("a", 1<<20+1)
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{FormField: "csrf_token"})(next).ServeHTTP(rec, req)

		records := decodeLogRecords[csrfLogRecord](t, &logs)
		if want, got := 1, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelWarn.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "rejected request with an oversized form body", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
		if want, got := int64(1<<20), records[0].Limit; want != got {
			t.Errorf("want records[0].Limit: %d; got: %d", want, got)
		}
	})

	t.Run("aborts with a 500 when the request has no session", func(t *testing.T) {
		var nextCalled bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})

		ctx := WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		if want, got := http.StatusInternalServerError, rec.Code; want != got {
			t.Errorf("want rec.Code: %d; got: %d", want, got)
		}
		if nextCalled {
			t.Error("want nextCalled: false; got: true")
		}
	})

	t.Run("logs an error when the request has no session", func(t *testing.T) {
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
		reject := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, nil))
		ctx := WithLogger(t.Context(), logger)

		req := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
		rec := httptest.NewRecorder()

		CSRF(reject, CSRFOptions{})(next).ServeHTTP(rec, req)

		records := decodeLogRecords[csrfLogRecord](t, &logs)
		if want, got := 1, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelError.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "no session found in context", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
	})
}

// discardRecordingWriter is an [httptest.ResponseRecorder] that records whether
// sess was already discarded when WriteHeader was called.
type discardRecordingWriter struct {
	*httptest.ResponseRecorder

	sess      *session.Session
	discarded bool
}

func (w *discardRecordingWriter) WriteHeader(status int) {
	w.discarded = w.sess.IsDiscarded()
	w.ResponseRecorder.WriteHeader(status)
}

// csrfLogRecord is one record written by [CSRF].
type csrfLogRecord struct {
	Level string `json:"level"`
	Msg   string `json:"msg"`
	Err   string `json:"err"`
	Limit int64  `json:"limit"`
}
