package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/transformteamsg/teacher-workspace/server/internal/config"
	"github.com/transformteamsg/teacher-workspace/server/internal/httputil"
	"github.com/transformteamsg/teacher-workspace/server/internal/middleware"
	"github.com/transformteamsg/teacher-workspace/server/internal/session"
	"github.com/transformteamsg/teacher-workspace/server/internal/session/memstore"
)

func TestHandler_Routes(t *testing.T) {
	t.Run("sends the user to Edupass on a sign-in request with a valid CSRF token in the form", func(t *testing.T) {
		cfg := newEdupassConfig()
		cfg.Session = config.SessionConfig{
			Name:                     "tw_session",
			DefaultTTL:               time.Hour,
			AuthenticatedIdleTTL:     time.Hour,
			AuthenticatedAbsoluteTTL: 24 * time.Hour,
		}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		store := memstore.New()
		sess := session.New()
		if err := session.Commit(t.Context(), store, sess, time.Hour); err != nil {
			t.Fatalf("session.Commit: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		body := url.Values{"csrf_token": {sess.CSRFToken()}}.Encode()
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/auth/edupass", strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "tw_session", Value: sess.ID()})
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		rec := httptest.NewRecorder()

		h.Routes(store).ServeHTTP(rec, req)

		if want, got := http.StatusSeeOther, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		if want, got := cfg.Edupass.AuthURL.Host, location.Host; want != got {
			t.Errorf("want location.Host: %q; got: %q", want, got)
		}
	})

	t.Run("keeps the pending login when /auth/edupass gets", func(t *testing.T) {
		for _, test := range []struct {
			name      string
			method    string
			fetchSite string
			status    int
		}{
			{
				name:      "a cross-site GET request",
				method:    http.MethodGet,
				fetchSite: "cross-site",
				status:    http.StatusSeeOther,
			},
			{
				name:      "a POST request without a CSRF token",
				method:    http.MethodPost,
				fetchSite: "same-origin",
				status:    http.StatusForbidden,
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := newEdupassConfig()
				cfg.Session = config.SessionConfig{
					Name:                     "tw_session",
					DefaultTTL:               time.Hour,
					AuthenticatedIdleTTL:     time.Hour,
					AuthenticatedAbsoluteTTL: 24 * time.Hour,
				}
				h, err := New(cfg)
				if err != nil {
					t.Fatalf("New: %v", err)
				}

				store := memstore.New()
				sess := session.New()
				sess.Set(sessionKeyEdupassReturnTo, "/posts")
				sess.Set(sessionKeyEdupassState, "test-state")
				if err := session.Commit(t.Context(), store, sess, time.Hour); err != nil {
					t.Fatalf("session.Commit: %v", err)
				}

				ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				req := httptest.NewRequestWithContext(ctx, test.method, "/auth/edupass?return_to=%2Fstudents", nil)
				req.AddCookie(&http.Cookie{Name: "tw_session", Value: sess.ID()})
				req.Header.Set("Sec-Fetch-Site", test.fetchSite)
				rec := httptest.NewRecorder()

				h.Routes(store).ServeHTTP(rec, req)

				if want, got := test.status, rec.Code; want != got {
					t.Errorf("want status: %d; got: %d", want, got)
				}
				loaded, err := session.Load(t.Context(), store, sess.ID())
				if err != nil {
					t.Fatalf("session.Load: %v", err)
				}
				state, ok := loaded.Get[string](sessionKeyEdupassState)
				if !ok {
					t.Fatal("want loaded.Get(sessionKeyEdupassState) ok: true; got: false")
				}
				if want := "test-state"; want != state {
					t.Errorf("want state: %q; got: %q", want, state)
				}
				returnTo, ok := loaded.Get[string](sessionKeyEdupassReturnTo)
				if !ok {
					t.Fatal("want loaded.Get(sessionKeyEdupassReturnTo) ok: true; got: false")
				}
				if want := "/posts"; want != returnTo {
					t.Errorf("want returnTo: %q; got: %q", want, returnTo)
				}
			})
		}
	})

	t.Run("signs the user out on a sign-out request with a valid CSRF token in the form", func(t *testing.T) {
		h := &Handler{
			cfg: &config.Config{
				Session: config.SessionConfig{
					Name:                     "tw_session",
					DefaultTTL:               time.Hour,
					AuthenticatedIdleTTL:     time.Hour,
					AuthenticatedAbsoluteTTL: 24 * time.Hour,
				},
				Edupass: config.EdupassConfig{
					EndSessionURL:         &url.URL{Scheme: "https", Host: "edupass.example.com", Path: "/oauth2/logout"},
					PostLogoutRedirectURL: &url.URL{Scheme: "https", Host: "tw.example.com", Path: "/login"},
				},
			},
		}

		store := memstore.New()
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})
		if err := session.Commit(t.Context(), store, sess, time.Hour); err != nil {
			t.Fatalf("session.Commit: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		body := url.Values{"csrf_token": {sess.CSRFToken()}}.Encode()
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/logout", strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "tw_session", Value: sess.ID()})
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		rec := httptest.NewRecorder()

		h.Routes(store).ServeHTTP(rec, req)

		if want, got := http.StatusSeeOther, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		loaded, err := session.Load(t.Context(), store, sess.ID())
		if err != nil {
			t.Fatalf("session.Load: %v", err)
		}
		if loaded.IsAuthenticated() {
			t.Error("want loaded.IsAuthenticated(): false; got: true")
		}
	})

	t.Run("keeps the user signed in on a sign-out request without a CSRF token", func(t *testing.T) {
		h := &Handler{
			cfg: &config.Config{
				Session: config.SessionConfig{
					Name:                     "tw_session",
					DefaultTTL:               time.Hour,
					AuthenticatedIdleTTL:     time.Hour,
					AuthenticatedAbsoluteTTL: 24 * time.Hour,
				},
				Edupass: config.EdupassConfig{
					EndSessionURL:         &url.URL{Scheme: "https", Host: "edupass.example.com", Path: "/oauth2/logout"},
					PostLogoutRedirectURL: &url.URL{Scheme: "https", Host: "tw.example.com", Path: "/login"},
				},
			},
		}

		store := memstore.New()
		sess := session.New()
		sess.SetUser(session.User{Email: "teacher@example.com"})
		if err := session.Commit(t.Context(), store, sess, time.Hour); err != nil {
			t.Fatalf("session.Commit: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/logout", nil)
		req.AddCookie(&http.Cookie{Name: "tw_session", Value: sess.ID()})
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		rec := httptest.NewRecorder()

		h.Routes(store).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		loaded, err := session.Load(t.Context(), store, sess.ID())
		if err != nil {
			t.Fatalf("session.Load: %v", err)
		}
		if !loaded.IsAuthenticated() {
			t.Error("want loaded.IsAuthenticated(): true; got: false")
		}
	})

	t.Run("leaves the browser's session cookie alone on a cross-site POST request", func(t *testing.T) {
		for _, test := range []struct {
			name string
			path string
		}{
			{
				name: "to sign in",
				path: "/auth/edupass",
			},
			{
				name: "to sign out",
				path: "/logout",
			},
			{
				name: "to a page",
				path: "/",
			},
			{
				name: "under /api/",
				path: "/api/posts/hello",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				h := &Handler{
					cfg: &config.Config{
						Session: config.SessionConfig{
							Name:                     "tw_session",
							DefaultTTL:               time.Hour,
							AuthenticatedIdleTTL:     time.Hour,
							AuthenticatedAbsoluteTTL: 24 * time.Hour,
						},
						Edupass: config.EdupassConfig{
							EndSessionURL:         &url.URL{Scheme: "https", Host: "edupass.example.com", Path: "/oauth2/logout"},
							PostLogoutRedirectURL: &url.URL{Scheme: "https", Host: "tw.example.com", Path: "/login"},
						},
					},
				}

				store := memstore.New()

				// The request has no session cookie: it is SameSite=Lax, so the browser
				// leaves it off a cross-site POST but still holds it.
				ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				req := httptest.NewRequestWithContext(ctx, http.MethodPost, test.path, nil)
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				req.Header.Set("Sec-Fetch-Site", "cross-site")
				rec := httptest.NewRecorder()

				h.Routes(store).ServeHTTP(rec, req)

				if want, got := http.StatusForbidden, rec.Code; want != got {
					t.Errorf("want status: %d; got: %d", want, got)
				}
				if got := rec.Result().Header.Values("Set-Cookie"); len(got) != 0 {
					t.Errorf("want Set-Cookie: empty; got: %q", got)
				}
			})
		}
	})

	t.Run("rejects a cross-origin state-changing request under /api/ before it reaches the remote backend", func(t *testing.T) {
		var reached atomic.Bool
		postsBackendURL := newRemoteBackend(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reached.Store(true)
		}))

		h := &Handler{
			cfg: &config.Config{
				Session: config.SessionConfig{
					Name:                     "tw_session",
					DefaultTTL:               time.Hour,
					AuthenticatedIdleTTL:     time.Hour,
					AuthenticatedAbsoluteTTL: 24 * time.Hour,
				},
				Edupass: config.EdupassConfig{
					EndSessionURL:         &url.URL{Scheme: "https", Host: "edupass.example.com", Path: "/oauth2/logout"},
					PostLogoutRedirectURL: &url.URL{Scheme: "https", Host: "tw.example.com", Path: "/login"},
				},
				RemoteApps: config.RemoteAppsConfig{
					SignedTokenTTL:          time.Minute,
					PostsManifestURL:        &url.URL{Scheme: "https", Host: "posts.example.com", Path: "/mf-manifest.json"},
					PostsBackendBaseURL:     postsBackendURL,
					PostsBackendSigningKey:  "posts-string-secret-at-least-256-bits-long",
					PostsAllowedSchoolCodes: "*",
				},
			},
		}

		store := memstore.New()
		sess := session.New()
		sess.SetUser(session.User{
			ID:         "staff-1",
			Email:      "teacher@example.com",
			Role:       "ROLE_TEACHER",
			SchoolCode: "1234",
			Attributes: []string{},
		})
		token := sess.CSRFToken()
		if err := session.Commit(t.Context(), store, sess, time.Hour); err != nil {
			t.Fatalf("session.Commit: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/posts/hello", nil)
		req.AddCookie(&http.Cookie{Name: "tw_session", Value: sess.ID()})
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("X-CSRF-Token", token)
		rec := httptest.NewRecorder()

		h.Routes(store).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if reached.Load() {
			t.Error("want reached: false; got: true")
		}
	})

	t.Run("rejects a request under /api/ with its CSRF token in the form before it reaches the remote backend", func(t *testing.T) {
		var reached atomic.Bool
		postsBackendURL := newRemoteBackend(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reached.Store(true)
		}))

		h := &Handler{
			cfg: &config.Config{
				Session: config.SessionConfig{
					Name:                     "tw_session",
					DefaultTTL:               time.Hour,
					AuthenticatedIdleTTL:     time.Hour,
					AuthenticatedAbsoluteTTL: 24 * time.Hour,
				},
				Edupass: config.EdupassConfig{
					EndSessionURL:         &url.URL{Scheme: "https", Host: "edupass.example.com", Path: "/oauth2/logout"},
					PostLogoutRedirectURL: &url.URL{Scheme: "https", Host: "tw.example.com", Path: "/login"},
				},
				RemoteApps: config.RemoteAppsConfig{
					SignedTokenTTL:          time.Minute,
					ProxyTimeout:            10 * time.Second,
					ProxyStreamTimeout:      10 * time.Second,
					PostsManifestURL:        &url.URL{Scheme: "https", Host: "posts.example.com", Path: "/mf-manifest.json"},
					PostsBackendBaseURL:     postsBackendURL,
					PostsBackendSigningKey:  "posts-string-secret-at-least-256-bits-long",
					PostsAllowedSchoolCodes: "*",
				},
			},
		}

		store := memstore.New()
		sess := session.New()
		sess.SetUser(session.User{
			ID:         "staff-1",
			Email:      "teacher@example.com",
			Role:       "ROLE_TEACHER",
			SchoolCode: "1234",
			Attributes: []string{},
		})
		if err := session.Commit(t.Context(), store, sess, time.Hour); err != nil {
			t.Fatalf("session.Commit: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		body := url.Values{"csrf_token": {sess.CSRFToken()}}.Encode()
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/posts/hello", strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "tw_session", Value: sess.ID()})
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		h.Routes(store).ServeHTTP(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if reached.Load() {
			t.Error("want reached: false; got: true")
		}
	})

	t.Run("responds with the invalid_csrf_token code to a POST request under /api/ with a token from an earlier session", func(t *testing.T) {
		h := &Handler{
			cfg: &config.Config{
				Session: config.SessionConfig{
					Name:                     "tw_session",
					DefaultTTL:               time.Hour,
					AuthenticatedIdleTTL:     time.Hour,
					AuthenticatedAbsoluteTTL: 24 * time.Hour,
				},
				Edupass: config.EdupassConfig{
					EndSessionURL:         &url.URL{Scheme: "https", Host: "edupass.example.com", Path: "/oauth2/logout"},
					PostLogoutRedirectURL: &url.URL{Scheme: "https", Host: "tw.example.com", Path: "/login"},
				},
			},
		}

		store := memstore.New()
		ended := session.New()
		ended.SetUser(session.User{Email: "teacher@example.com"})
		current := session.New()
		current.SetUser(session.User{Email: "teacher@example.com"})
		if err := session.Commit(t.Context(), store, current, time.Hour); err != nil {
			t.Fatalf("session.Commit: %v", err)
		}

		for _, test := range []struct {
			name      string
			sessionID string
		}{
			{
				name:      "when the user is signed out",
				sessionID: ended.ID(),
			},
			{
				name:      "when the user has signed in again",
				sessionID: current.ID(),
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/posts/hello", nil)
				req.AddCookie(&http.Cookie{Name: "tw_session", Value: test.sessionID})
				req.Header.Set("Sec-Fetch-Site", "same-origin")
				req.Header.Set("X-CSRF-Token", ended.CSRFToken())
				rec := httptest.NewRecorder()

				h.Routes(store).ServeHTTP(rec, req)

				if want, got := http.StatusForbidden, rec.Code; want != got {
					t.Errorf("want status: %d; got: %d", want, got)
				}
				var body struct {
					Code string `json:"code"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("json.Unmarshal: %v", err)
				}
				if want, got := "invalid_csrf_token", body.Code; want != got {
					t.Errorf("want body.Code: %q; got: %q", want, got)
				}
			})
		}
	})

	t.Run("responds with a 401 to a signed-out GET request under /api/", func(t *testing.T) {
		h := &Handler{
			cfg: &config.Config{
				Session: config.SessionConfig{
					Name:                     "tw_session",
					DefaultTTL:               time.Hour,
					AuthenticatedIdleTTL:     time.Hour,
					AuthenticatedAbsoluteTTL: 24 * time.Hour,
				},
				Edupass: config.EdupassConfig{
					EndSessionURL:         &url.URL{Scheme: "https", Host: "edupass.example.com", Path: "/oauth2/logout"},
					PostLogoutRedirectURL: &url.URL{Scheme: "https", Host: "tw.example.com", Path: "/login"},
				},
			},
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/posts/hello", nil)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		rec := httptest.NewRecorder()

		h.Routes(memstore.New()).ServeHTTP(rec, req)

		if want, got := http.StatusUnauthorized, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
	})
}

func TestRender401(t *testing.T) {
	t.Run("writes a 401 JSON error response", func(t *testing.T) {
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/posts/hello", nil)
		rec := httptest.NewRecorder()

		render401(rec, req)

		if want, got := http.StatusUnauthorized, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if want, got := httputil.MIMEApplicationJSONCharsetUTF8, rec.Header().Get("Content-Type"); want != got {
			t.Errorf("want Content-Type: %q; got: %q", want, got)
		}

		var body struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal: %v", err)
		}
		if want, got := http.StatusText(http.StatusUnauthorized), body.Message; want != got {
			t.Errorf("want body.Message: %q; got: %q", want, got)
		}
	})
}

func TestRender403(t *testing.T) {
	t.Run("writes a 403 JSON error response when the Accept header", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			accept string
		}{
			{
				name:   "names JSON",
				accept: "application/json, text/plain, */*",
			},
			{
				name:   "accepts any type",
				accept: "*/*",
			},
			{
				name:   "is empty",
				accept: "",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))

				req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/posts/hello", nil)
				req.Header.Set("Accept", test.accept)
				rec := httptest.NewRecorder()

				render403(rec, req)

				if want, got := http.StatusForbidden, rec.Code; want != got {
					t.Errorf("want status: %d; got: %d", want, got)
				}
				if want, got := httputil.MIMEApplicationJSONCharsetUTF8, rec.Header().Get("Content-Type"); want != got {
					t.Errorf("want Content-Type: %q; got: %q", want, got)
				}

				var body struct {
					Message string `json:"message"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("json.Unmarshal: %v", err)
				}
				if want, got := http.StatusText(http.StatusForbidden), body.Message; want != got {
					t.Errorf("want body.Message: %q; got: %q", want, got)
				}
			})
		}
	})

	t.Run("writes a 403 plain text response when the Accept header names HTML", func(t *testing.T) {
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/logout", nil)
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		rec := httptest.NewRecorder()

		render403(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if want, got := httputil.MIMETextPlainCharsetUTF8, rec.Header().Get("Content-Type"); want != got {
			t.Errorf("want Content-Type: %q; got: %q", want, got)
		}
		if want, got := http.StatusText(http.StatusForbidden), rec.Body.String(); want != got {
			t.Errorf("want rec.Body.String(): %q; got: %q", want, got)
		}
	})
}

func TestRenderInvalidCSRFToken(t *testing.T) {
	t.Run("writes a 403 JSON error response with the invalid_csrf_token code", func(t *testing.T) {
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/posts/hello", nil)
		rec := httptest.NewRecorder()

		renderInvalidCSRFToken(rec, req)

		if want, got := http.StatusForbidden, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if want, got := httputil.MIMEApplicationJSONCharsetUTF8, rec.Header().Get("Content-Type"); want != got {
			t.Errorf("want Content-Type: %q; got: %q", want, got)
		}

		var body struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal: %v", err)
		}
		if want, got := "invalid_csrf_token", body.Code; want != got {
			t.Errorf("want body.Code: %q; got: %q", want, got)
		}
		if want, got := "Invalid CSRF token", body.Message; want != got {
			t.Errorf("want body.Message: %q; got: %q", want, got)
		}
	})
}
