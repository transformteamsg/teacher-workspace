package handler

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/golang-jwt/jwt/v5"
	"github.com/transformteamsg/teacher-workspace/server/internal/config"
	"github.com/transformteamsg/teacher-workspace/server/internal/httputil"
	"github.com/transformteamsg/teacher-workspace/server/internal/middleware"
	"github.com/transformteamsg/teacher-workspace/server/internal/session"
	"golang.org/x/oauth2"
)

func TestHandler_login(t *testing.T) {
	t.Run("responds with 500 when the request has no session", func(t *testing.T) {
		h := &Handler{indexTemplate: stubTemplate{}}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/login", nil)
		rec := httptest.NewRecorder()

		h.login(rec, req)

		if want, got := http.StatusInternalServerError, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if got := rec.Header().Get("Location"); got != "" {
			t.Errorf("want Location: empty; got: %q", got)
		}
	})

	t.Run("logs an error when the request has no session", func(t *testing.T) {
		h := &Handler{indexTemplate: stubTemplate{}}

		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, nil))
		ctx := middleware.WithLogger(t.Context(), logger)

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/login", nil)
		rec := httptest.NewRecorder()

		h.login(rec, req)

		records := decodeLogRecords(t, &logs)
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

	t.Run("serves the login page to a user who is not logged in", func(t *testing.T) {
		h := &Handler{indexTemplate: stubTemplate{}}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, session.New())

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/login?return_to="+url.QueryEscape("/announcements?id=1"), nil)
		rec := httptest.NewRecorder()

		h.login(rec, req)

		if want, got := http.StatusOK, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if want, got := httputil.MIMETextHTMLCharsetUTF8, rec.Header().Get("Content-Type"); want != got {
			t.Errorf("want Content-Type: %q; got: %q", want, got)
		}
		if want, got := "<html>Hello world!</html>", rec.Body.String(); want != got {
			t.Errorf("want body: %q; got: %q", want, got)
		}
		if got := rec.Header().Get("Location"); got != "" {
			t.Errorf("want Location: empty; got: %q", got)
		}
	})

	t.Run("serves the login page with empty lists of remotes and apps", func(t *testing.T) {
		h := &Handler{indexTemplate: newPreloadedStateTemplate()}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, session.New())

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/login", nil)
		rec := httptest.NewRecorder()

		h.login(rec, req)

		if want, got := http.StatusOK, rec.Code; want != got {
			t.Fatalf("want status: %d; got: %d", want, got)
		}

		state := decodePreloadedState(t, rec.Body.String())
		if want, got := `[]`, string(state.Remotes); want != got {
			t.Errorf("want state.Remotes: %q; got: %q", want, got)
		}
		if want, got := `[]`, string(state.Apps); want != got {
			t.Errorf("want state.Apps: %q; got: %q", want, got)
		}
	})

	t.Run("redirects a user who is already logged in", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			target string
			want   string
		}{
			{
				name:   "to the given return_to when it is safe",
				target: "/login?return_to=" + url.QueryEscape("/announcements?id=1"),
				want:   "/announcements?id=1",
			},
			{
				name:   `to "/" when return_to is unsafe`,
				target: "/login?return_to=" + url.QueryEscape("//evil.example"),
				want:   "/",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				h := &Handler{indexTemplate: stubTemplate{}}

				sess := session.New()
				sess.SetUser(session.User{Email: "teacher@example.com"})
				ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = middleware.WithSession(ctx, sess)

				req := httptest.NewRequestWithContext(ctx, http.MethodGet, test.target, nil)
				rec := httptest.NewRecorder()

				h.login(rec, req)

				if want, got := http.StatusFound, rec.Code; want != got {
					t.Errorf("want status: %d; got: %d", want, got)
				}
				if want, got := test.want, rec.Header().Get("Location"); want != got {
					t.Errorf("want Location: %q; got: %q", want, got)
				}
			})
		}
	})
}

func TestHandler_logout(t *testing.T) {
	t.Run("responds with 500 when the request has no session", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/logout", nil)
		rec := httptest.NewRecorder()

		h.logout().ServeHTTP(rec, req)

		if want, got := http.StatusInternalServerError, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if got := rec.Header().Get("Location"); got != "" {
			t.Errorf("want Location: empty; got: %q", got)
		}
	})

	t.Run("logs an error when the request has no session", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, nil))
		ctx := middleware.WithLogger(t.Context(), logger)

		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/logout", nil)
		rec := httptest.NewRecorder()

		h.logout().ServeHTTP(rec, req)

		records := decodeLogRecords(t, &logs)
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

	t.Run("destroys the session and redirects to the Edupass end-session endpoint when the session is authenticated", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		sess := session.New()
		sess.SetUser(session.User{Email: "a@example.com"})
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/logout", nil)
		rec := httptest.NewRecorder()

		h.logout().ServeHTTP(rec, req)

		if !sess.IsDestroyed() {
			t.Error("want sess.IsDestroyed(): true; got: false")
		}
		if want, got := http.StatusSeeOther, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		wantLocation := "https://edupass.example.com/oauth2/logout?post_logout_redirect_uri=https%3A%2F%2Ftw.example.com%2Flogin"
		if got := rec.Header().Get("Location"); wantLocation != got {
			t.Errorf("want Location: %q; got: %q", wantLocation, got)
		}
	})

	t.Run("destroys the session and redirects to the Edupass end-session endpoint when the session is unauthenticated", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		sess := session.New()
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/logout", nil)
		rec := httptest.NewRecorder()

		h.logout().ServeHTTP(rec, req)

		if !sess.IsDestroyed() {
			t.Error("want sess.IsDestroyed(): true; got: false")
		}
		if want, got := http.StatusSeeOther, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		wantLocation := "https://edupass.example.com/oauth2/logout?post_logout_redirect_uri=https%3A%2F%2Ftw.example.com%2Flogin"
		if got := rec.Header().Get("Location"); wantLocation != got {
			t.Errorf("want Location: %q; got: %q", wantLocation, got)
		}
	})
}

func TestHandler_authEdupass(t *testing.T) {
	t.Run("responds with 500 when the request has no session", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		if want, got := http.StatusInternalServerError, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if got := rec.Header().Get("Location"); got != "" {
			t.Errorf("want Location: empty; got: %q", got)
		}
	})

	t.Run("logs an error when the request has no session", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, nil))
		ctx := middleware.WithLogger(t.Context(), logger)

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		records := decodeLogRecords(t, &logs)
		if want, got := 1, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelError.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "no session found in context", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
		if want, got := "edupass", records[0].Provider; want != got {
			t.Errorf("want records[0].Provider: %q; got: %q", want, got)
		}
	})

	t.Run("redirects to the Edupass authorization endpoint", func(t *testing.T) {
		cfg := newEdupassConfig()
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, session.New())

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		if want, got := http.StatusFound, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		if want, got := cfg.Edupass.AuthURL.Scheme, location.Scheme; want != got {
			t.Errorf("want location.Scheme: %q; got: %q", want, got)
		}
		if want, got := cfg.Edupass.AuthURL.Host, location.Host; want != got {
			t.Errorf("want location.Host: %q; got: %q", want, got)
		}
		if want, got := cfg.Edupass.AuthURL.Path, location.Path; want != got {
			t.Errorf("want location.Path: %q; got: %q", want, got)
		}
	})

	t.Run("requests an authorization code for the configured client", func(t *testing.T) {
		cfg := newEdupassConfig()
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, session.New())

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		query := location.Query()
		if want, got := "code", query.Get("response_type"); want != got {
			t.Errorf("want response_type: %q; got: %q", want, got)
		}
		if want, got := cfg.Edupass.ClientID, query.Get("client_id"); want != got {
			t.Errorf("want client_id: %q; got: %q", want, got)
		}
		if want, got := cfg.Edupass.RedirectURL.String(), query.Get("redirect_uri"); want != got {
			t.Errorf("want redirect_uri: %q; got: %q", want, got)
		}
		if want, got := "openid", query.Get("scope"); want != got {
			t.Errorf("want scope: %q; got: %q", want, got)
		}
	})

	t.Run("requests an S256 code challenge", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, session.New())

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		if want, got := "S256", location.Query().Get("code_challenge_method"); want != got {
			t.Errorf("want code_challenge_method: %q; got: %q", want, got)
		}
	})

	t.Run("forwards the account to Edupass with prompt=login in development", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, session.New())

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass?account=staff-13", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		query := location.Query()
		if want, got := "staff-13", query.Get("account"); want != got {
			t.Errorf("want account: %q; got: %q", want, got)
		}
		if want, got := "login", query.Get("prompt"); want != got {
			t.Errorf("want prompt: %q; got: %q", want, got)
		}
	})

	t.Run("does not forward the account to Edupass in production", func(t *testing.T) {
		cfg := newEdupassConfig()
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		// New would load index.html in production, so flip Env after construction: the handler reads h.cfg.Env on each request.
		cfg.Env = config.EnvProduction

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, session.New())

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass?account=staff-13", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		query := location.Query()
		if got := query.Get("account"); got != "" {
			t.Errorf("want account: empty; got: %q", got)
		}
		if got := query.Get("prompt"); got != "" {
			t.Errorf("want prompt: empty; got: %q", got)
		}
	})

	t.Run("does not add account or prompt when the request has no account", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, session.New())

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		query := location.Query()
		if query.Has("account") {
			t.Error("want account: absent; got: present")
		}
		if query.Has("prompt") {
			t.Error("want prompt: absent; got: present")
		}
	})

	t.Run("encodes the account so it cannot add authorization parameters", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, session.New())

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass?account=staff-1%26prompt%3Dnone", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		query := location.Query()
		if want, got := "staff-1&prompt=none", query.Get("account"); want != got {
			t.Errorf("want account: %q; got: %q", want, got)
		}
		if want, got := "login", query.Get("prompt"); want != got {
			t.Errorf("want prompt: %q; got: %q", want, got)
		}
	})

	t.Run("records the state it sends to Edupass in the session", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		sess := session.New()
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		state, ok := sess.Get[string](sessionKeyEdupassState)
		if !ok {
			t.Fatal("want sess.Get(sessionKeyEdupassState) ok: true; got: false")
		}
		if state == "" {
			t.Fatal("want state: non-empty; got: empty")
		}
		if got := location.Query().Get("state"); state != got {
			t.Errorf("want state: %q; got: %q", state, got)
		}
	})

	t.Run("records the nonce it sends to Edupass in the session", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		sess := session.New()
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		nonce, ok := sess.Get[string](sessionKeyEdupassNonce)
		if !ok {
			t.Fatal("want sess.Get(sessionKeyEdupassNonce) ok: true; got: false")
		}
		if nonce == "" {
			t.Fatal("want nonce: non-empty; got: empty")
		}
		if got := location.Query().Get("nonce"); nonce != got {
			t.Errorf("want nonce: %q; got: %q", nonce, got)
		}
	})

	t.Run("records the code verifier for the code challenge it sends to Edupass in the session", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		sess := session.New()
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass", nil)
		rec := httptest.NewRecorder()

		h.authEdupass(rec, req)

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		codeVerifier, ok := sess.Get[string](sessionKeyEdupassCodeVerifier)
		if !ok {
			t.Fatal("want sess.Get(sessionKeyEdupassCodeVerifier) ok: true; got: false")
		}
		if codeVerifier == "" {
			t.Fatal("want codeVerifier: non-empty; got: empty")
		}
		if want, got := oauth2.S256ChallengeFromVerifier(codeVerifier), location.Query().Get("code_challenge"); want != got {
			t.Errorf("want code_challenge: %q; got: %q", want, got)
		}
	})

	t.Run("records in the session the path the user lands on after logging in", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			target string
			want   string
		}{
			{
				name:   "as the given return_to when it is safe",
				target: "/auth/edupass?return_to=" + url.QueryEscape("/announcements?id=1"),
				want:   "/announcements?id=1",
			},
			{
				name:   `as "/" when return_to is missing`,
				target: "/auth/edupass",
				want:   "/",
			},
			{
				name:   `as "/" when return_to is unsafe`,
				target: "/auth/edupass?return_to=" + url.QueryEscape("//evil.example"),
				want:   "/",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				h, err := New(newEdupassConfig())
				if err != nil {
					t.Fatalf("New: %v", err)
				}

				sess := session.New()
				ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = middleware.WithSession(ctx, sess)

				req := httptest.NewRequestWithContext(ctx, http.MethodGet, test.target, nil)
				rec := httptest.NewRecorder()

				h.authEdupass(rec, req)

				returnTo, ok := sess.Get[string](sessionKeyEdupassReturnTo)
				if !ok {
					t.Fatal("want sess.Get(sessionKeyEdupassReturnTo) ok: true; got: false")
				}
				if want := test.want; want != returnTo {
					t.Errorf("want returnTo: %q; got: %q", want, returnTo)
				}
			})
		}
	})

	t.Run("replaces the pending login when another login starts on the same session", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		sess := session.New()
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)

		firstReq := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass?return_to=%2Ffirst", nil)
		firstRec := httptest.NewRecorder()
		h.authEdupass(firstRec, firstReq)

		secondReq := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass?return_to=%2Fsecond", nil)
		secondRec := httptest.NewRecorder()
		h.authEdupass(secondRec, secondReq)

		firstLocation, err := firstRec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		secondLocation, err := secondRec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		firstQuery := firstLocation.Query()
		secondQuery := secondLocation.Query()
		for _, param := range []string{"state", "nonce", "code_challenge"} {
			if want, got := firstQuery.Get(param), secondQuery.Get(param); want == got {
				t.Fatalf("want secondQuery.Get(%q): != %q; got: %q", param, want, got)
			}
		}

		state, ok := sess.Get[string](sessionKeyEdupassState)
		if !ok {
			t.Fatal("want sess.Get(sessionKeyEdupassState) ok: true; got: false")
		}
		if want := secondQuery.Get("state"); want != state {
			t.Errorf("want state: %q; got: %q", want, state)
		}

		nonce, ok := sess.Get[string](sessionKeyEdupassNonce)
		if !ok {
			t.Fatal("want sess.Get(sessionKeyEdupassNonce) ok: true; got: false")
		}
		if want := secondQuery.Get("nonce"); want != nonce {
			t.Errorf("want nonce: %q; got: %q", want, nonce)
		}

		codeVerifier, ok := sess.Get[string](sessionKeyEdupassCodeVerifier)
		if !ok {
			t.Fatal("want sess.Get(sessionKeyEdupassCodeVerifier) ok: true; got: false")
		}
		if want, got := secondQuery.Get("code_challenge"), oauth2.S256ChallengeFromVerifier(codeVerifier); want != got {
			t.Errorf("want code challenge of codeVerifier: %q; got: %q", want, got)
		}

		returnTo, ok := sess.Get[string](sessionKeyEdupassReturnTo)
		if !ok {
			t.Fatal("want sess.Get(sessionKeyEdupassReturnTo) ok: true; got: false")
		}
		if want := "/second"; want != returnTo {
			t.Errorf("want returnTo: %q; got: %q", want, returnTo)
		}
	})
}

func TestHandler_authEdupassCallback(t *testing.T) {
	t.Run("responds with 500 when the request has no session", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		if want, got := http.StatusInternalServerError, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if got := rec.Header().Get("Location"); got != "" {
			t.Errorf("want Location: empty; got: %q", got)
		}
	})

	t.Run("logs an error when the request has no session", func(t *testing.T) {
		h, err := New(newEdupassConfig())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, nil))
		ctx := middleware.WithLogger(t.Context(), logger)

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		records := decodeLogRecords(t, &logs)
		if want, got := 1, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelError.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "no session found in context", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
		if want, got := "edupass", records[0].Provider; want != got {
			t.Errorf("want records[0].Provider: %q; got: %q", want, got)
		}
	})

	t.Run("sends the code and code verifier", func(t *testing.T) {
		var tokenPostForm url.Values
		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			tokenPostForm = r.PostForm
			w.WriteHeader(http.StatusBadRequest)
		}))
		t.Cleanup(edupass.Close)

		cfg := newEdupassConfig()
		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		if tokenPostForm == nil {
			t.Fatal("want: a token request; got: none")
		}
		if want, got := "authorization_code", tokenPostForm.Get("grant_type"); want != got {
			t.Errorf("want grant_type: %q; got: %q", want, got)
		}
		if want, got := "test-code", tokenPostForm.Get("code"); want != got {
			t.Errorf("want code: %q; got: %q", want, got)
		}
		if want, got := cfg.Edupass.RedirectURL.String(), tokenPostForm.Get("redirect_uri"); want != got {
			t.Errorf("want redirect_uri: %q; got: %q", want, got)
		}
		if want, got := "test-verifier", tokenPostForm.Get("code_verifier"); want != got {
			t.Errorf("want code_verifier: %q; got: %q", want, got)
		}
		if want, got := cfg.Edupass.ClientID, tokenPostForm.Get("client_id"); want != got {
			t.Errorf("want client_id: %q; got: %q", want, got)
		}
	})

	for _, test := range []struct {
		name    string
		handler http.HandlerFunc
	}{
		{
			name: "Edupass rejects the client",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				if _, err := w.Write([]byte(`{"error":"invalid_client"}`)); err != nil {
					t.Errorf("w.Write: %v", err)
				}
			},
		},
		{
			name: "Edupass rejects the code",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				if _, err := w.Write([]byte(`{"error":"invalid_grant"}`)); err != nil {
					t.Errorf("w.Write: %v", err)
				}
			},
		},
		{
			name: "the token response has no ID token",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write([]byte(`{"access_token":"test-access-token","token_type":"Bearer"}`)); err != nil {
					t.Errorf("w.Write: %v", err)
				}
			},
		},
	} {
		t.Run("redirects to the login page without logging in when "+test.name, func(t *testing.T) {
			edupass := httptest.NewServer(test.handler)
			t.Cleanup(edupass.Close)

			cfg := newEdupassConfig()
			cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
			h, err := New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			sess := session.New()
			sess.Set(sessionKeyEdupassState, "test-state")
			sess.Set(sessionKeyEdupassNonce, "test-nonce")
			sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
			ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
			ctx = middleware.WithSession(ctx, sess)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
			rec := httptest.NewRecorder()

			h.authEdupassCallback(rec, req)

			if want, got := http.StatusFound, rec.Code; want != got {
				t.Fatalf("want status: %d; got: %d", want, got)
			}
			if want, got := "/login?error=oauth2_callback_failed&return_to=%2F", rec.Header().Get("Location"); want != got {
				t.Errorf("want Location: %q; got: %q", want, got)
			}
			if sess.IsAuthenticated() {
				t.Error("want sess.IsAuthenticated(): false; got: true")
			}
		})
	}

	t.Run("redirects to the login page without logging in when the token request times out", func(t *testing.T) {
		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("r.ParseForm: %v", err)
			}
			<-r.Context().Done()
		}))
		t.Cleanup(edupass.Close)

		cfg := newEdupassConfig()
		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		h.edupassHTTPClient = &http.Client{Timeout: 200 * time.Millisecond}

		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		if want, got := http.StatusFound, rec.Code; want != got {
			t.Fatalf("want status: %d; got: %d", want, got)
		}
		if want, got := "/login?error=oauth2_callback_failed&return_to=%2F", rec.Header().Get("Location"); want != got {
			t.Errorf("want Location: %q; got: %q", want, got)
		}
		if sess.IsAuthenticated() {
			t.Error("want sess.IsAuthenticated(): false; got: true")
		}
	})

	t.Run("redirects to the login page without logging in when the ID token's nbf is in the future", func(t *testing.T) {
		signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa.GenerateKey: %v", err)
		}

		cfg := newEdupassConfig()

		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			idToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss":      cfg.Edupass.IssuerURL.String(),
				"aud":      cfg.Edupass.ClientID,
				"sub":      "test-sub",
				"name":     "John Smith",
				"id":       "test-id",
				"nonce":    "test-nonce",
				"nbf":      now.Add(time.Hour).Unix(),
				"iat":      now.Unix(),
				"exp":      now.Add(2 * time.Hour).Unix(),
				"cesEmail": "john_tan@schools.gov.sg",
				"groups":   []string{"1234_TW_ROLE_TEACHER"},
			})
			signedIDToken, err := idToken.SignedString(signingKey)
			if err != nil {
				t.Errorf("SignedString: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]any{
				"access_token": "test-access-token",
				"token_type":   "Bearer",
				"expires_in":   3599,
				"id_token":     signedIDToken,
			}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		h.edupassIDTokenVerifier = oidc.NewVerifier(
			cfg.Edupass.IssuerURL.String(),
			&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
			&oidc.Config{ClientID: cfg.Edupass.ClientID},
		)

		sess := session.New()
		sess.Set(sessionKeyEdupassReturnTo, "/posts")
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		if want, got := http.StatusFound, rec.Code; want != got {
			t.Fatalf("want status: %d; got: %d", want, got)
		}
		if want, got := "/login?error=oauth2_callback_failed&return_to=%2Fposts", rec.Header().Get("Location"); want != got {
			t.Errorf("want Location: %q; got: %q", want, got)
		}
		if sess.IsAuthenticated() {
			t.Error("want sess.IsAuthenticated(): false; got: true")
		}
	})

	t.Run("redirects to the login page without logging in when the ID token has no iat", func(t *testing.T) {
		signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa.GenerateKey: %v", err)
		}

		cfg := newEdupassConfig()

		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			idToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss":      cfg.Edupass.IssuerURL.String(),
				"aud":      cfg.Edupass.ClientID,
				"sub":      "test-sub",
				"name":     "John Smith",
				"id":       "test-id",
				"nonce":    "test-nonce",
				"exp":      now.Add(time.Hour).Unix(),
				"cesEmail": "john_tan@schools.gov.sg",
				"groups":   []string{"1234_TW_ROLE_TEACHER"},
			})
			signedIDToken, err := idToken.SignedString(signingKey)
			if err != nil {
				t.Errorf("SignedString: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]any{
				"access_token": "test-access-token",
				"token_type":   "Bearer",
				"expires_in":   3599,
				"id_token":     signedIDToken,
			}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		h.edupassIDTokenVerifier = oidc.NewVerifier(
			cfg.Edupass.IssuerURL.String(),
			&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
			&oidc.Config{ClientID: cfg.Edupass.ClientID},
		)

		sess := session.New()
		sess.Set(sessionKeyEdupassReturnTo, "/posts")
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		if want, got := http.StatusFound, rec.Code; want != got {
			t.Fatalf("want status: %d; got: %d", want, got)
		}
		if want, got := "/login?error=oauth2_callback_failed&return_to=%2Fposts", rec.Header().Get("Location"); want != got {
			t.Errorf("want Location: %q; got: %q", want, got)
		}
		if sess.IsAuthenticated() {
			t.Error("want sess.IsAuthenticated(): false; got: true")
		}
	})

	t.Run("redirects to the login page without logging in when the ID token's iat is in the future", func(t *testing.T) {
		signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa.GenerateKey: %v", err)
		}

		cfg := newEdupassConfig()

		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			idToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss":      cfg.Edupass.IssuerURL.String(),
				"aud":      cfg.Edupass.ClientID,
				"sub":      "test-sub",
				"name":     "John Smith",
				"id":       "test-id",
				"nonce":    "test-nonce",
				"iat":      now.Add(time.Hour).Unix(),
				"exp":      now.Add(2 * time.Hour).Unix(),
				"cesEmail": "john_tan@schools.gov.sg",
				"groups":   []string{"1234_TW_ROLE_TEACHER"},
			})
			signedIDToken, err := idToken.SignedString(signingKey)
			if err != nil {
				t.Errorf("SignedString: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]any{
				"access_token": "test-access-token",
				"token_type":   "Bearer",
				"expires_in":   3599,
				"id_token":     signedIDToken,
			}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		h.edupassIDTokenVerifier = oidc.NewVerifier(
			cfg.Edupass.IssuerURL.String(),
			&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
			&oidc.Config{ClientID: cfg.Edupass.ClientID},
		)

		sess := session.New()
		sess.Set(sessionKeyEdupassReturnTo, "/posts")
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		if want, got := http.StatusFound, rec.Code; want != got {
			t.Fatalf("want status: %d; got: %d", want, got)
		}
		if want, got := "/login?error=oauth2_callback_failed&return_to=%2Fposts", rec.Header().Get("Location"); want != got {
			t.Errorf("want Location: %q; got: %q", want, got)
		}
		if sess.IsAuthenticated() {
			t.Error("want sess.IsAuthenticated(): false; got: true")
		}
	})

	t.Run("logs in and redirects to the return path when the ID token's iat is less than 5 minutes in the future", func(t *testing.T) {
		signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa.GenerateKey: %v", err)
		}

		cfg := newEdupassConfig()

		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			idToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss":      cfg.Edupass.IssuerURL.String(),
				"aud":      cfg.Edupass.ClientID,
				"sub":      "test-sub",
				"name":     "John Smith",
				"id":       "test-id",
				"nonce":    "test-nonce",
				"iat":      now.Add(4 * time.Minute).Unix(),
				"exp":      now.Add(time.Hour).Unix(),
				"cesEmail": "john_tan@schools.gov.sg",
				"groups":   []string{"1234_TW_ROLE_TEACHER"},
			})
			signedIDToken, err := idToken.SignedString(signingKey)
			if err != nil {
				t.Errorf("SignedString: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]any{
				"access_token": "test-access-token",
				"token_type":   "Bearer",
				"expires_in":   3599,
				"id_token":     signedIDToken,
			}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		h.edupassIDTokenVerifier = oidc.NewVerifier(
			cfg.Edupass.IssuerURL.String(),
			&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
			&oidc.Config{ClientID: cfg.Edupass.ClientID},
		)

		sess := session.New()
		sess.Set(sessionKeyEdupassReturnTo, "/posts")
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		if want, got := "/posts", rec.Header().Get("Location"); want != got {
			t.Errorf("want Location: %q; got: %q", want, got)
		}
		if !sess.IsAuthenticated() {
			t.Error("want sess.IsAuthenticated(): true; got: false")
		}
	})

	t.Run("redirects to the login page without logging in when the ID token has no id", func(t *testing.T) {
		signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa.GenerateKey: %v", err)
		}

		cfg := newEdupassConfig()

		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			idToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss":      cfg.Edupass.IssuerURL.String(),
				"aud":      cfg.Edupass.ClientID,
				"sub":      "test-sub",
				"name":     "John Smith",
				"cesEmail": "john.smith@example.com",
				"nonce":    "test-nonce",
				"iat":      now.Unix(),
				"exp":      now.Add(time.Hour).Unix(),
				"groups":   []string{"1234_TW_ROLE_TEACHER"},
			})
			signedIDToken, err := idToken.SignedString(signingKey)
			if err != nil {
				t.Errorf("SignedString: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]any{
				"access_token": "test-access-token",
				"token_type":   "Bearer",
				"expires_in":   3599,
				"id_token":     signedIDToken,
			}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		h.edupassIDTokenVerifier = oidc.NewVerifier(
			cfg.Edupass.IssuerURL.String(),
			&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
			&oidc.Config{ClientID: cfg.Edupass.ClientID},
		)

		sess := session.New()
		sess.Set(sessionKeyEdupassReturnTo, "/posts")
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		if want, got := http.StatusFound, rec.Code; want != got {
			t.Fatalf("want status: %d; got: %d", want, got)
		}
		if want, got := "/login?error=oauth2_callback_failed&return_to=%2Fposts", rec.Header().Get("Location"); want != got {
			t.Errorf("want Location: %q; got: %q", want, got)
		}
		if sess.IsAuthenticated() {
			t.Error("want sess.IsAuthenticated(): false; got: true")
		}
	})

	t.Run("redirects to the login page without logging in when the ID token has no name", func(t *testing.T) {
		signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa.GenerateKey: %v", err)
		}

		cfg := newEdupassConfig()

		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			idToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss":      cfg.Edupass.IssuerURL.String(),
				"aud":      cfg.Edupass.ClientID,
				"sub":      "test-sub",
				"cesEmail": "john.smith@example.com",
				"id":       "test-id",
				"nonce":    "test-nonce",
				"iat":      now.Unix(),
				"exp":      now.Add(time.Hour).Unix(),
				"groups":   []string{"1234_TW_ROLE_TEACHER"},
			})
			signedIDToken, err := idToken.SignedString(signingKey)
			if err != nil {
				t.Errorf("SignedString: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]any{
				"access_token": "test-access-token",
				"token_type":   "Bearer",
				"expires_in":   3599,
				"id_token":     signedIDToken,
			}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		h.edupassIDTokenVerifier = oidc.NewVerifier(
			cfg.Edupass.IssuerURL.String(),
			&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
			&oidc.Config{ClientID: cfg.Edupass.ClientID},
		)

		sess := session.New()
		sess.Set(sessionKeyEdupassReturnTo, "/posts")
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		if want, got := http.StatusFound, rec.Code; want != got {
			t.Fatalf("want status: %d; got: %d", want, got)
		}
		if want, got := "/login?error=oauth2_callback_failed&return_to=%2Fposts", rec.Header().Get("Location"); want != got {
			t.Errorf("want Location: %q; got: %q", want, got)
		}
		if sess.IsAuthenticated() {
			t.Error("want sess.IsAuthenticated(): false; got: true")
		}
	})

	t.Run("redirects to the login page without logging in when the ID token has no cesEmail", func(t *testing.T) {
		signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa.GenerateKey: %v", err)
		}

		cfg := newEdupassConfig()

		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			idToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss":    cfg.Edupass.IssuerURL.String(),
				"aud":    cfg.Edupass.ClientID,
				"sub":    "test-sub",
				"name":   "John Smith",
				"id":     "test-id",
				"nonce":  "test-nonce",
				"iat":    now.Unix(),
				"exp":    now.Add(time.Hour).Unix(),
				"groups": []string{"1234_TW_ROLE_TEACHER"},
			})
			signedIDToken, err := idToken.SignedString(signingKey)
			if err != nil {
				t.Errorf("SignedString: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]any{
				"access_token": "test-access-token",
				"token_type":   "Bearer",
				"expires_in":   3599,
				"id_token":     signedIDToken,
			}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		h.edupassIDTokenVerifier = oidc.NewVerifier(
			cfg.Edupass.IssuerURL.String(),
			&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
			&oidc.Config{ClientID: cfg.Edupass.ClientID},
		)

		sess := session.New()
		sess.Set(sessionKeyEdupassReturnTo, "/posts")
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		if want, got := http.StatusFound, rec.Code; want != got {
			t.Fatalf("want status: %d; got: %d", want, got)
		}
		if want, got := "/login?error=oauth2_callback_failed&return_to=%2Fposts", rec.Header().Get("Location"); want != got {
			t.Errorf("want Location: %q; got: %q", want, got)
		}
		if sess.IsAuthenticated() {
			t.Error("want sess.IsAuthenticated(): false; got: true")
		}
	})

	t.Run("logs in and redirects to the return path when Edupass issues a valid ID token", func(t *testing.T) {
		signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa.GenerateKey: %v", err)
		}

		cfg := newEdupassConfig()

		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			idToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss":      cfg.Edupass.IssuerURL.String(),
				"aud":      cfg.Edupass.ClientID,
				"sub":      "test-sub",
				"name":     "John Smith",
				"id":       "test-id",
				"iat":      now.Unix(),
				"exp":      now.Add(time.Hour).Unix(),
				"nonce":    "test-nonce",
				"cesEmail": "john.smith@example.com",
				"groups":   []string{"1234_TW_ROLE_TEACHER"},
			})
			signedIDToken, err := idToken.SignedString(signingKey)
			if err != nil {
				t.Errorf("SignedString: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]any{
				"access_token": "test-access-token",
				"token_type":   "Bearer",
				"expires_in":   3599,
				"id_token":     signedIDToken,
			}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		h.edupassIDTokenVerifier = oidc.NewVerifier(
			cfg.Edupass.IssuerURL.String(),
			&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
			&oidc.Config{ClientID: cfg.Edupass.ClientID},
		)

		sess := session.New()
		sess.Set(sessionKeyEdupassReturnTo, "/posts")
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
		rec := httptest.NewRecorder()

		h.authEdupassCallback(rec, req)

		if want, got := "/posts", rec.Header().Get("Location"); want != got {
			t.Errorf("want Location: %q; got: %q", want, got)
		}
		if !sess.IsAuthenticated() {
			t.Error("want sess.IsAuthenticated(): true; got: false")
		}
	})

	t.Run("logs the login with the Edupass ID and email", func(t *testing.T) {
		h := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
			"cesEmail": "john.smith@example.com",
			"groups":   []string{"1234_TW_ROLE_TEACHER"},
		})

		h.schoolNames = map[string]string{"1234": "Whitley Secondary School"}

		var logs bytes.Buffer
		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		records := decodeLogRecords(t, &logs)
		if want, got := 1, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelInfo.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "user logged in", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
		if want, got := "test-id", records[0].EdupassID; want != got {
			t.Errorf("want records[0].EdupassID: %q; got: %q", want, got)
		}
		if want, got := "john.smith@example.com", records[0].Email; want != got {
			t.Errorf("want records[0].Email: %q; got: %q", want, got)
		}
	})

	t.Run("logs a warning when the user's school has no known name", func(t *testing.T) {
		h := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
			"cesEmail": "john.smith@example.com",
			"groups":   []string{"1234_TW_ROLE_TEACHER"},
		})
		h.schoolNames = map[string]string{"3015": "Whitley Secondary School"}

		var logs bytes.Buffer
		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		records := decodeLogRecords(t, &logs)
		if want, got := 2, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelWarn.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "no school name for location code", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
		if want, got := "1234", records[0].Location; want != got {
			t.Errorf("want records[0].Location: %q; got: %q", want, got)
		}
		if want, got := "test-id", records[0].EdupassID; want != got {
			t.Errorf("want records[0].EdupassID: %q; got: %q", want, got)
		}
		if want, got := "john.smith@example.com", records[0].Email; want != got {
			t.Errorf("want records[0].Email: %q; got: %q", want, got)
		}
		if want, got := "user logged in", records[1].Msg; want != got {
			t.Errorf("want records[1].Msg: %q; got: %q", want, got)
		}
	})

	t.Run("logs in with the ID token's cesEmail as the user's email", func(t *testing.T) {
		signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa.GenerateKey: %v", err)
		}

		cfg := newEdupassConfig()

		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now()
			idToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss":      cfg.Edupass.IssuerURL.String(),
				"aud":      cfg.Edupass.ClientID,
				"sub":      "test-sub",
				"name":     "John Smith",
				"id":       "test-id",
				"iat":      now.Unix(),
				"exp":      now.Add(time.Hour).Unix(),
				"nonce":    "test-nonce",
				"email":    "john.smith@example.com",
				"cesEmail": "john_tan@schools.gov.sg",
				"groups":   []string{"1234_TW_ROLE_TEACHER"},
			})
			signedIDToken, err := idToken.SignedString(signingKey)
			if err != nil {
				t.Errorf("SignedString: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]any{
				"access_token": "test-access-token",
				"token_type":   "Bearer",
				"expires_in":   3599,
				"id_token":     signedIDToken,
			}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		h.edupassIDTokenVerifier = oidc.NewVerifier(
			cfg.Edupass.IssuerURL.String(),
			&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
			&oidc.Config{ClientID: cfg.Edupass.ClientID},
		)

		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		user, ok := sess.User()
		if !ok {
			t.Fatal("want sess.User() ok: true; got: false")
		}
		if want, got := "john_tan@schools.gov.sg", user.Email; want != got {
			t.Errorf("want user.Email: %q; got: %q", want, got)
		}
	})

	t.Run("logs the fields of a failed token response but not the client secret", func(t *testing.T) {
		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			if _, err := w.Write([]byte(`{
				"error": "invalid_client",
				"error_description": "client authentication failed",
				"error_codes": [7000215],
				"timestamp": "2026-10-09 02:02:12Z",
				"trace_id": "test-trace-id",
				"correlation_id": "test-correlation-id"
			}`)); err != nil {
				t.Errorf("w.Write: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg := newEdupassConfig()
		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		cfg.Edupass.ClientCredentials = config.EdupassClientCredentials{Secret: "test-secret"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		var logs bytes.Buffer
		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		var record map[string]any
		if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
			t.Fatalf("json.Unmarshal: %v; logs: %s", err, logs.String())
		}
		for field, want := range map[string]any{
			"msg":                    "failed to exchange code for token",
			"provider":               "edupass",
			"status":                 float64(http.StatusUnauthorized),
			"error_code":             "invalid_client",
			"error_description":      "client authentication failed",
			"edupass_timestamp":      "2026-10-09 02:02:12Z",
			"edupass_trace_id":       "test-trace-id",
			"edupass_correlation_id": "test-correlation-id",
		} {
			if got := record[field]; want != got {
				t.Errorf("want record[%q]: %v; got: %v", field, want, got)
			}
		}
		if want, got := []any{float64(7000215)}, record["edupass_error_codes"]; !reflect.DeepEqual(want, got) {
			t.Errorf("want record[\"edupass_error_codes\"]: %v; got: %v", want, got)
		}
		if got := logs.String(); strings.Contains(got, "test-secret") {
			t.Errorf("want logs: without the client secret; got: %s", got)
		}
	})

	t.Run("logs the status of a failed token response that is not JSON", func(t *testing.T) {
		edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusBadGateway)
			if _, err := w.Write([]byte("<html><body>502 Bad Gateway</body></html>")); err != nil {
				t.Errorf("w.Write: %v", err)
			}
		}))
		t.Cleanup(edupass.Close)

		cfg := newEdupassConfig()
		cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
		h, err := New(cfg)
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		var logs bytes.Buffer
		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		var record map[string]any
		if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
			t.Fatalf("json.Unmarshal: %v; logs: %s", err, logs.String())
		}
		if want, got := "failed to exchange code for token", record["msg"]; want != got {
			t.Errorf("want record[\"msg\"]: %q; got: %v", want, got)
		}
		if want, got := float64(http.StatusBadGateway), record["status"]; want != got {
			t.Errorf("want record[\"status\"]: %v; got: %v", want, got)
		}
	})

	t.Run("client_secret_post", func(t *testing.T) {
		t.Run("sends client_secret", func(t *testing.T) {
			var tokenPostForm url.Values
			edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				tokenPostForm = r.PostForm
				w.WriteHeader(http.StatusBadRequest)
			}))
			t.Cleanup(edupass.Close)

			cfg := newEdupassConfig()
			cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
			cfg.Edupass.ClientAuthMethod = config.OAuth2ClientAuthMethodClientSecretPost
			cfg.Edupass.ClientCredentials = config.EdupassClientCredentials{Secret: "test-secret"}
			h, err := New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			sess := session.New()
			sess.Set(sessionKeyEdupassState, "test-state")
			sess.Set(sessionKeyEdupassNonce, "test-nonce")
			sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
			ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
			ctx = middleware.WithSession(ctx, sess)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

			h.authEdupassCallback(httptest.NewRecorder(), req)

			if tokenPostForm == nil {
				t.Fatal("want: a token request; got: none")
			}
			if want, got := "test-secret", tokenPostForm.Get("client_secret"); want != got {
				t.Errorf("want client_secret: %q; got: %q", want, got)
			}
			if tokenPostForm.Has("client_assertion") {
				t.Error("want client_assertion: absent; got: present")
			}
		})
	})

	t.Run("private_key_jwt", func(t *testing.T) {
		t.Run("sends client_assertion", func(t *testing.T) {
			var tokenPostForm url.Values
			edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				tokenPostForm = r.PostForm
				w.WriteHeader(http.StatusBadRequest)
			}))
			t.Cleanup(edupass.Close)

			clientPrivateKey, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}
			cfg := newEdupassConfig()
			cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
			cfg.Edupass.ClientAuthMethod = config.OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.Edupass.ClientCredentials = config.EdupassClientCredentials{
				Secret:                "test-secret",
				Key:                   clientPrivateKey,
				CertificateThumbprint: "test-certificate-thumbprint",
			}
			h, err := New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			sess := session.New()
			sess.Set(sessionKeyEdupassState, "test-state")
			sess.Set(sessionKeyEdupassNonce, "test-nonce")
			sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
			ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
			ctx = middleware.WithSession(ctx, sess)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

			h.authEdupassCallback(httptest.NewRecorder(), req)

			if tokenPostForm == nil {
				t.Fatal("want: a token request; got: none")
			}
			if got := tokenPostForm.Get("client_assertion"); got == "" {
				t.Error("want: non-empty; got: empty")
			}
			if want, got := "urn:ietf:params:oauth:client-assertion-type:jwt-bearer", tokenPostForm.Get("client_assertion_type"); want != got {
				t.Errorf("want: %q; got: %q", want, got)
			}
			if got := tokenPostForm.Has("client_secret"); got {
				t.Error("want: false; got: true")
			}
		})

		t.Run("sends the code verifier", func(t *testing.T) {
			var tokenPostForm url.Values
			edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				tokenPostForm = r.PostForm
				w.WriteHeader(http.StatusBadRequest)
			}))
			t.Cleanup(edupass.Close)

			clientPrivateKey, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}
			cfg := newEdupassConfig()
			cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
			cfg.Edupass.ClientAuthMethod = config.OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.Edupass.ClientCredentials = config.EdupassClientCredentials{
				Key:                   clientPrivateKey,
				CertificateThumbprint: "test-certificate-thumbprint",
			}
			h, err := New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			sess := session.New()
			sess.Set(sessionKeyEdupassState, "test-state")
			sess.Set(sessionKeyEdupassNonce, "test-nonce")
			sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
			ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
			ctx = middleware.WithSession(ctx, sess)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

			h.authEdupassCallback(httptest.NewRecorder(), req)

			if tokenPostForm == nil {
				t.Fatal("want: a token request; got: none")
			}
			if want, got := "test-verifier", tokenPostForm.Get("code_verifier"); want != got {
				t.Errorf("want code_verifier: %q; got: %q", want, got)
			}
		})

		t.Run("logs a failed token response without the client assertion", func(t *testing.T) {
			var tokenPostForm url.Values
			edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				tokenPostForm = r.PostForm
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				if _, err := w.Write([]byte(`{"error":"invalid_client","error_description":"client authentication failed"}`)); err != nil {
					t.Errorf("w.Write: %v", err)
				}
			}))
			t.Cleanup(edupass.Close)

			clientPrivateKey, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}
			cfg := newEdupassConfig()
			cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
			cfg.Edupass.ClientAuthMethod = config.OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.Edupass.ClientCredentials = config.EdupassClientCredentials{
				Key:                   clientPrivateKey,
				CertificateThumbprint: "test-certificate-thumbprint",
			}
			h, err := New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			var logs bytes.Buffer
			sess := session.New()
			sess.Set(sessionKeyEdupassState, "test-state")
			sess.Set(sessionKeyEdupassNonce, "test-nonce")
			sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
			ctx := middleware.WithLogger(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)))
			ctx = middleware.WithSession(ctx, sess)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

			h.authEdupassCallback(httptest.NewRecorder(), req)

			clientAssertion := tokenPostForm.Get("client_assertion")
			if clientAssertion == "" {
				t.Fatal("want client_assertion: non-empty; got: empty")
			}
			if logs.Len() == 0 {
				t.Fatal("want logs: non-empty; got: empty")
			}
			if got := logs.String(); strings.Contains(got, clientAssertion) {
				t.Errorf("want logs: without the client assertion; got: %s", got)
			}
		})

		t.Run("signs client_assertion with PS256 and the certificate thumbprint", func(t *testing.T) {
			var tokenPostForm url.Values
			edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				tokenPostForm = r.PostForm
				w.WriteHeader(http.StatusBadRequest)
			}))
			t.Cleanup(edupass.Close)

			clientPrivateKey, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}
			cfg := newEdupassConfig()
			cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
			cfg.Edupass.ClientAuthMethod = config.OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.Edupass.ClientCredentials = config.EdupassClientCredentials{
				Key:                   clientPrivateKey,
				CertificateThumbprint: "test-certificate-thumbprint",
			}
			h, err := New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			sess := session.New()
			sess.Set(sessionKeyEdupassState, "test-state")
			sess.Set(sessionKeyEdupassNonce, "test-nonce")
			sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
			ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
			ctx = middleware.WithSession(ctx, sess)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

			h.authEdupassCallback(httptest.NewRecorder(), req)

			if tokenPostForm == nil {
				t.Fatal("want: a token request; got: none")
			}
			clientAssertion, err := jwt.Parse(
				tokenPostForm.Get("client_assertion"),
				func(*jwt.Token) (any, error) { return &clientPrivateKey.PublicKey, nil },
				jwt.WithValidMethods([]string{"PS256"}),
			)
			if err != nil {
				t.Fatalf("want err: nil; got: %v", err)
			}
			if want, got := "test-certificate-thumbprint", clientAssertion.Header["x5t#S256"]; want != got {
				t.Errorf("want: %q; got: %v", want, got)
			}
		})

		t.Run("addresses client_assertion from the client to the token endpoint", func(t *testing.T) {
			var tokenPostForm url.Values
			edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				tokenPostForm = r.PostForm
				w.WriteHeader(http.StatusBadRequest)
			}))
			t.Cleanup(edupass.Close)

			clientPrivateKey, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}
			cfg := newEdupassConfig()
			cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
			cfg.Edupass.ClientAuthMethod = config.OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.Edupass.ClientCredentials = config.EdupassClientCredentials{
				Key:                   clientPrivateKey,
				CertificateThumbprint: "test-certificate-thumbprint",
			}
			h, err := New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			sess := session.New()
			sess.Set(sessionKeyEdupassState, "test-state")
			sess.Set(sessionKeyEdupassNonce, "test-nonce")
			sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
			ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
			ctx = middleware.WithSession(ctx, sess)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

			h.authEdupassCallback(httptest.NewRecorder(), req)

			if tokenPostForm == nil {
				t.Fatal("want: a token request; got: none")
			}
			var clientAssertionClaims jwt.RegisteredClaims
			if _, _, err := jwt.NewParser().ParseUnverified(tokenPostForm.Get("client_assertion"), &clientAssertionClaims); err != nil {
				t.Fatalf("jwt.Parser.ParseUnverified: %v", err)
			}
			if want, got := cfg.Edupass.ClientID, clientAssertionClaims.Issuer; want != got {
				t.Errorf("want: %q; got: %q", want, got)
			}
			if want, got := cfg.Edupass.ClientID, clientAssertionClaims.Subject; want != got {
				t.Errorf("want: %q; got: %q", want, got)
			}
			if want, got := edupass.URL+"/token", clientAssertionClaims.Audience; len(got) != 1 || want != got[0] {
				t.Errorf("want: [%q]; got: %q", want, got)
			}
		})

		t.Run("expires client_assertion within 5 minutes", func(t *testing.T) {
			var tokenPostForm url.Values
			edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				tokenPostForm = r.PostForm
				w.WriteHeader(http.StatusBadRequest)
			}))
			t.Cleanup(edupass.Close)

			clientPrivateKey, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}
			cfg := newEdupassConfig()
			cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
			cfg.Edupass.ClientAuthMethod = config.OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.Edupass.ClientCredentials = config.EdupassClientCredentials{
				Key:                   clientPrivateKey,
				CertificateThumbprint: "test-certificate-thumbprint",
			}
			h, err := New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			sess := session.New()
			sess.Set(sessionKeyEdupassState, "test-state")
			sess.Set(sessionKeyEdupassNonce, "test-nonce")
			sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
			ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
			ctx = middleware.WithSession(ctx, sess)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

			signedBefore := time.Now().Truncate(time.Second)
			h.authEdupassCallback(httptest.NewRecorder(), req)

			if tokenPostForm == nil {
				t.Fatal("want: a token request; got: none")
			}
			var clientAssertionClaims jwt.RegisteredClaims
			if _, _, err := jwt.NewParser().ParseUnverified(tokenPostForm.Get("client_assertion"), &clientAssertionClaims); err != nil {
				t.Fatalf("jwt.Parser.ParseUnverified: %v", err)
			}
			if clientAssertionClaims.ExpiresAt == nil {
				t.Fatal("want: non-nil; got: nil")
			}
			if want, got := signedBefore.Add(5*time.Minute+time.Second), clientAssertionClaims.ExpiresAt.Time; got.After(want) {
				t.Errorf("want: no later than %v; got: %v", want, got)
			}
		})

		t.Run("sends a new jti per request", func(t *testing.T) {
			var tokenPostForms []url.Values
			edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				tokenPostForms = append(tokenPostForms, r.PostForm)
				w.WriteHeader(http.StatusBadRequest)
			}))
			t.Cleanup(edupass.Close)

			clientPrivateKey, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}
			cfg := newEdupassConfig()
			cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
			cfg.Edupass.ClientAuthMethod = config.OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.Edupass.ClientCredentials = config.EdupassClientCredentials{Key: clientPrivateKey}
			h, err := New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			for range 2 {
				sess := session.New()
				sess.Set(sessionKeyEdupassState, "test-state")
				sess.Set(sessionKeyEdupassNonce, "test-nonce")
				sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
				ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = middleware.WithSession(ctx, sess)
				req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

				h.authEdupassCallback(httptest.NewRecorder(), req)
			}

			if got := len(tokenPostForms); got != 2 {
				t.Fatalf("want: 2 token requests; got: %d", got)
			}
			clientAssertionIDs := make([]string, 0, len(tokenPostForms))
			for _, tokenPostForm := range tokenPostForms {
				var clientAssertionClaims jwt.RegisteredClaims
				if _, _, err := jwt.NewParser().ParseUnverified(tokenPostForm.Get("client_assertion"), &clientAssertionClaims); err != nil {
					t.Fatalf("jwt.Parser.ParseUnverified: %v", err)
				}
				clientAssertionIDs = append(clientAssertionIDs, clientAssertionClaims.ID)
			}
			if want, got := clientAssertionIDs[0], clientAssertionIDs[1]; want == got {
				t.Errorf("want: != %q; got: %q", want, got)
			}
		})

		t.Run("logs in and redirects to the return path when Edupass accepts the client assertion", func(t *testing.T) {
			clientPrivateKey, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}
			signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}

			cfg := newEdupassConfig()
			cfg.Edupass.ClientAuthMethod = config.OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.Edupass.ClientCredentials = config.EdupassClientCredentials{
				Key:                   clientPrivateKey,
				CertificateThumbprint: "test-certificate-thumbprint",
			}

			edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				if _, err := jwt.Parse(
					r.PostForm.Get("client_assertion"),
					func(*jwt.Token) (any, error) { return &clientPrivateKey.PublicKey, nil },
					jwt.WithValidMethods([]string{jwt.SigningMethodPS256.Alg()}),
					jwt.WithAudience(cfg.Edupass.TokenURL.String()),
					jwt.WithIssuer(cfg.Edupass.ClientID),
					jwt.WithSubject(cfg.Edupass.ClientID),
				); err != nil {
					t.Errorf("jwt.Parse(client_assertion): %v", err)
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusUnauthorized)
					if _, err := w.Write([]byte(`{"error":"invalid_client"}`)); err != nil {
						t.Errorf("w.Write: %v", err)
					}
					return
				}

				now := time.Now()
				idToken := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
					"iss":      cfg.Edupass.IssuerURL.String(),
					"aud":      cfg.Edupass.ClientID,
					"sub":      "test-sub",
					"name":     "John Smith",
					"id":       "test-id",
					"iat":      now.Unix(),
					"exp":      now.Add(time.Hour).Unix(),
					"nonce":    "test-nonce",
					"cesEmail": "john.smith@example.com",
					"groups":   []string{"1234_TW_ROLE_TEACHER"},
				})
				signedIDToken, err := idToken.SignedString(signingKey)
				if err != nil {
					t.Errorf("SignedString: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]any{
					"access_token": "test-access-token",
					"token_type":   "Bearer",
					"expires_in":   3599,
					"id_token":     signedIDToken,
				}); err != nil {
					t.Errorf("Encode: %v", err)
				}
			}))
			t.Cleanup(edupass.Close)

			cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
			h, err := New(cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			h.edupassIDTokenVerifier = oidc.NewVerifier(
				cfg.Edupass.IssuerURL.String(),
				&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
				&oidc.Config{ClientID: cfg.Edupass.ClientID},
			)

			sess := session.New()
			sess.Set(sessionKeyEdupassReturnTo, "/posts")
			sess.Set(sessionKeyEdupassState, "test-state")
			sess.Set(sessionKeyEdupassNonce, "test-nonce")
			sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
			ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
			ctx = middleware.WithSession(ctx, sess)
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
			rec := httptest.NewRecorder()

			h.authEdupassCallback(rec, req)

			if want, got := "/posts", rec.Header().Get("Location"); want != got {
				t.Errorf("want Location: %q; got: %q", want, got)
			}
			if !sess.IsAuthenticated() {
				t.Error("want sess.IsAuthenticated(): true; got: false")
			}
		})
	})

	t.Run("logs the user in with the ID, name, email, base role and attributes from their ID token", func(t *testing.T) {
		h := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
			"cesEmail": "john.smith@example.com",
			"groups":   []string{"1234_TW_ROLE_TEACHER", "1234_TW_ATTR_PG_ADMIN", "1234_TW_ATTR_CCE"},
		})

		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		user, ok := sess.User()
		if !ok {
			t.Fatal("want sess.User() ok: true; got: false")
		}
		want := session.User{
			ID:         "test-id",
			Name:       "John Smith",
			Email:      "john.smith@example.com",
			Role:       "ROLE_TEACHER",
			SchoolCode: "1234",
			Attributes: []string{"ATTR_PG_ADMIN", "ATTR_CCE"},
		}
		if !reflect.DeepEqual(want, user) {
			t.Errorf("want user: %+v; got: %+v", want, user)
		}
	})

	t.Run("logs the user in with ATTR_CCE as their only attribute", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			groups []string
		}{
			{
				name:   "when another school also grants an attribute",
				groups: []string{"1234_TW_ROLE_TEACHER", "1234_TW_ATTR_CCE", "5678_TW_ATTR_SDE"},
			},
			{
				name:   "when their school grants it more than once",
				groups: []string{"1234_TW_ROLE_TEACHER", "1234_TW_ATTR_CCE", "1234_TW_ATTR_CCE"},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				h := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
					"cesEmail": "john.smith@example.com",
					"groups":   test.groups,
				})

				sess := session.New()
				sess.Set(sessionKeyEdupassState, "test-state")
				sess.Set(sessionKeyEdupassNonce, "test-nonce")
				sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
				ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = middleware.WithSession(ctx, sess)
				req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

				h.authEdupassCallback(httptest.NewRecorder(), req)

				user, ok := sess.User()
				if !ok {
					t.Fatal("want sess.User() ok: true; got: false")
				}
				if want, got := []string{"ATTR_CCE"}, user.Attributes; !reflect.DeepEqual(want, got) {
					t.Errorf("want user.Attributes: %q; got: %q", want, got)
				}
			})
		}
	})

	t.Run("logs the user in with a base role carrying the configured app code", func(t *testing.T) {
		cfg := newEdupassConfig()
		cfg.Edupass.AppCode = config.EdupassAppCodeTWSTG
		h := newHandlerIssuingIDToken(t, cfg, jwt.MapClaims{
			"cesEmail": "john.smith@example.com",
			"groups":   []string{"1234_TWSTG_ROLE_TEACHER"},
		})

		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		user, ok := sess.User()
		if !ok {
			t.Fatal("want sess.User() ok: true; got: false")
		}
		if want, got := "ROLE_TEACHER", user.Role; want != got {
			t.Errorf("want user.Role: %q; got: %q", want, got)
		}
	})

	t.Run("logs the user in when their ID token also carries unrecognized Edupass codes", func(t *testing.T) {
		h := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
			"cesEmail": "john.smith@example.com",
			"groups":   []string{"1234_TW_ROLE_TEACHER", "1234_TW_ROLE_SUPERINTENDENT", "1234_OTHERAPP_ROLE_PRINCIPAL"},
		})

		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		user, ok := sess.User()
		if !ok {
			t.Fatal("want sess.User() ok: true; got: false")
		}
		if want, got := "ROLE_TEACHER", user.Role; want != got {
			t.Errorf("want user.Role: %q; got: %q", want, got)
		}
	})

	t.Run("logs the user in with their base role elsewhere when their ID token also carries one at an MK school", func(t *testing.T) {
		h := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
			"cesEmail": "john.smith@example.com",
			"groups":   []string{"6101_TW_ROLE_HOD", "1234_TW_ROLE_TEACHER"},
		})

		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		user, ok := sess.User()
		if !ok {
			t.Fatal("want sess.User() ok: true; got: false")
		}
		if want, got := "ROLE_TEACHER", user.Role; want != got {
			t.Errorf("want user.Role: %q; got: %q", want, got)
		}
	})

	t.Run("logs the user in with their base role at a school when their ID token also carries one at a global location", func(t *testing.T) {
		h := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
			"cesEmail": "john.smith@example.com",
			"groups":   []string{"1234_TW_ROLE_TEACHER", "X_TW_ROLE_PRINCIPAL"},
		})

		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		user, ok := sess.User()
		if !ok {
			t.Fatal("want sess.User() ok: true; got: false")
		}
		if want, got := "ROLE_TEACHER", user.Role; want != got {
			t.Errorf("want user.Role: %q; got: %q", want, got)
		}
	})

	t.Run("logs a warning when the ID token carries unrecognized Edupass codes", func(t *testing.T) {
		h := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
			"cesEmail": "john.smith@example.com",
			"groups":   []string{"1234_TW_ROLE_TEACHER", "1234_TW_ROLE_SUPERINTENDENT"},
		})

		h.schoolNames = map[string]string{"1234": "Whitley Secondary School"}

		var logs bytes.Buffer
		sess := session.New()
		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)))
		ctx = middleware.WithSession(ctx, sess)
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		h.authEdupassCallback(httptest.NewRecorder(), req)

		records := decodeLogRecords(t, &logs)
		if want, got := 2, len(records); want != got {
			t.Fatalf("want len(records): %d; got: %d", want, got)
		}
		if want, got := slog.LevelWarn.String(), records[0].Level; want != got {
			t.Errorf("want records[0].Level: %q; got: %q", want, got)
		}
		if want, got := "discarded unrecognized Edupass role/attribute codes", records[0].Msg; want != got {
			t.Errorf("want records[0].Msg: %q; got: %q", want, got)
		}
		if want, got := "test-id", records[0].EdupassID; want != got {
			t.Errorf("want records[0].EdupassID: %q; got: %q", want, got)
		}
		if want, got := "john.smith@example.com", records[0].Email; want != got {
			t.Errorf("want records[0].Email: %q; got: %q", want, got)
		}
		if want, got := []string{"1234_TW_ROLE_SUPERINTENDENT"}, records[0].Codes; !reflect.DeepEqual(want, got) {
			t.Errorf("want records[0].Codes: %q; got: %q", want, got)
		}
		if want, got := "user logged in", records[1].Msg; want != got {
			t.Errorf("want records[1].Msg: %q; got: %q", want, got)
		}
	})

	t.Run("redirects to the login page with the error code for the refusal", func(t *testing.T) {
		for _, test := range []struct {
			name         string
			groups       []string
			wantLocation string
		}{
			{
				name:         "no_role when the ID token's groups claim is empty",
				groups:       []string{},
				wantLocation: "/login?error=no_role&return_to=%2Fposts",
			},
			{
				name:         "no_role when the ID token carries only an attribute and an unrecognized role",
				groups:       []string{"1234_TW_ATTR_CCE", "1234_TW_ROLE_SUPERINTENDENT"},
				wantLocation: "/login?error=no_role&return_to=%2Fposts",
			},
			{
				name:         "no_role when the only MK entry has an unrecognized role code",
				groups:       []string{"6101_TW_ROLE_SUPERINTENDENT"},
				wantLocation: "/login?error=no_role&return_to=%2Fposts",
			},
			{
				name:         "no_role when the only MK entry has an extra segment ahead of the app code",
				groups:       []string{"6101_5678_TW_ROLE_TEACHER"},
				wantLocation: "/login?error=no_role&return_to=%2Fposts",
			},
			{
				name:         "no_role when the only MK entry is an attribute",
				groups:       []string{"6101_TW_ATTR_CCE"},
				wantLocation: "/login?error=no_role&return_to=%2Fposts",
			},
			{
				name:         "multiple_roles when two base roles are at one school",
				groups:       []string{"1234_TW_ROLE_TEACHER", "1234_TW_ROLE_HOD"},
				wantLocation: "/login?error=multiple_roles&return_to=%2Fposts",
			},
			{
				name:         "multiple_roles when a base role is at each of two schools",
				groups:       []string{"1234_TW_ROLE_PRINCIPAL", "5678_TW_ROLE_TEACHER"},
				wantLocation: "/login?error=multiple_roles&return_to=%2Fposts",
			},
			{
				name:         "multiple_roles when two base roles share a school and a third is at another",
				groups:       []string{"1234_TW_ROLE_TEACHER", "1234_TW_ROLE_HOD", "5678_TW_ROLE_TEACHER"},
				wantLocation: "/login?error=multiple_roles&return_to=%2Fposts",
			},
			{
				name:         "multiple_roles when two non-MK base roles remain beside an MK one",
				groups:       []string{"6101_TW_ROLE_TEACHER", "1234_TW_ROLE_TEACHER", "1234_TW_ROLE_HOD"},
				wantLocation: "/login?error=multiple_roles&return_to=%2Fposts",
			},
			{
				name:         "unsupported_school_mk when the only base role is at an MK school",
				groups:       []string{"6101_TW_ROLE_TEACHER"},
				wantLocation: "/login?error=unsupported_school_mk&return_to=%2Fposts",
			},
			{
				name:         "no_role when the only base role is at a global location",
				groups:       []string{"X_TW_ROLE_TEACHER"},
				wantLocation: "/login?error=no_role&return_to=%2Fposts",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				h := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
					"cesEmail": "john.smith@example.com",
					"groups":   test.groups,
				})

				sess := session.New()
				sess.Set(sessionKeyEdupassReturnTo, "/posts")
				sess.Set(sessionKeyEdupassState, "test-state")
				sess.Set(sessionKeyEdupassNonce, "test-nonce")
				sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
				ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
				ctx = middleware.WithSession(ctx, sess)
				req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
				rec := httptest.NewRecorder()

				h.authEdupassCallback(rec, req)

				if want, got := http.StatusFound, rec.Code; want != got {
					t.Fatalf("want status: %d; got: %d", want, got)
				}
				if want, got := test.wantLocation, rec.Header().Get("Location"); want != got {
					t.Errorf("want Location: %q; got: %q", want, got)
				}
				if sess.IsAuthenticated() {
					t.Error("want sess.IsAuthenticated(): false; got: true")
				}
			})
		}
	})

	t.Run("logs a warning with the refusal reason and the groups, roles and locations it saw", func(t *testing.T) {
		for _, test := range []struct {
			name          string
			groups        []string
			wantReason    string
			wantRoles     []string
			wantLocations []string
		}{
			{
				name:          "as no_role when the ID token carries only an attribute",
				groups:        []string{"1234_TW_ATTR_CCE"},
				wantReason:    "no_role",
				wantRoles:     []string{},
				wantLocations: []string{},
			},
			{
				name:          "as multiple_roles when two base roles are at one location",
				groups:        []string{"1234_TW_ROLE_PRINCIPAL", "1234_TW_ROLE_TEACHER"},
				wantReason:    "multiple_roles",
				wantRoles:     []string{"ROLE_PRINCIPAL", "ROLE_TEACHER"},
				wantLocations: []string{"1234", "1234"},
			},
			{
				name:          "as multiple_locations when base roles are at two locations",
				groups:        []string{"1234_TW_ROLE_PRINCIPAL", "5678_TW_ROLE_TEACHER"},
				wantReason:    "multiple_locations",
				wantRoles:     []string{"ROLE_PRINCIPAL", "ROLE_TEACHER"},
				wantLocations: []string{"1234", "5678"},
			},
			{
				name:          "as multiple_locations when two base roles share a location and a third is elsewhere",
				groups:        []string{"1234_TW_ROLE_TEACHER", "1234_TW_ROLE_HOD", "5678_TW_ROLE_TEACHER"},
				wantReason:    "multiple_locations",
				wantRoles:     []string{"ROLE_TEACHER", "ROLE_HOD", "ROLE_TEACHER"},
				wantLocations: []string{"1234", "1234", "5678"},
			},
			{
				name:          "as unsupported_school_mk when the only base role is at an MK school",
				groups:        []string{"6101_TW_ROLE_TEACHER"},
				wantReason:    "unsupported_school_mk",
				wantRoles:     []string{},
				wantLocations: []string{},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				h := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
					"cesEmail": "john.smith@example.com",
					"groups":   test.groups,
				})

				var logs bytes.Buffer
				sess := session.New()
				sess.Set(sessionKeyEdupassState, "test-state")
				sess.Set(sessionKeyEdupassNonce, "test-nonce")
				sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
				ctx := middleware.WithLogger(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)))
				ctx = middleware.WithSession(ctx, sess)
				req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

				h.authEdupassCallback(httptest.NewRecorder(), req)

				const refusalMsg = "staff does not have exactly one recognized base role"
				var refusal *logRecord
				records := decodeLogRecords(t, &logs)
				for i := range records {
					if records[i].Msg == refusalMsg {
						refusal = &records[i]
						break
					}
				}
				if refusal == nil {
					t.Fatalf("want record with Msg %q: non-nil; got: nil", refusalMsg)
				}
				if want, got := slog.LevelWarn.String(), refusal.Level; want != got {
					t.Errorf("want refusal.Level: %q; got: %q", want, got)
				}
				if want, got := test.wantReason, refusal.Reason; want != got {
					t.Errorf("want refusal.Reason: %q; got: %q", want, got)
				}
				if want, got := "test-id", refusal.EdupassID; want != got {
					t.Errorf("want refusal.EdupassID: %q; got: %q", want, got)
				}
				if want, got := "john.smith@example.com", refusal.Email; want != got {
					t.Errorf("want refusal.Email: %q; got: %q", want, got)
				}
				if want, got := test.wantRoles, refusal.Roles; !reflect.DeepEqual(want, got) {
					t.Errorf("want refusal.Roles: %q; got: %q", want, got)
				}
				if want, got := test.wantLocations, refusal.Locations; !reflect.DeepEqual(want, got) {
					t.Errorf("want refusal.Locations: %q; got: %q", want, got)
				}
				if want, got := test.groups, refusal.Groups; !reflect.DeepEqual(want, got) {
					t.Errorf("want refusal.Groups: %q; got: %q", want, got)
				}
			})
		}
	})

	t.Run("replaces the user's role and attributes when they log in again", func(t *testing.T) {
		firstHandler := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
			"cesEmail": "john.smith@example.com",
			"groups":   []string{"1234_TW_ROLE_TEACHER", "1234_TW_ATTR_CCE"},
		})
		secondHandler := newHandlerIssuingIDToken(t, newEdupassConfig(), jwt.MapClaims{
			"cesEmail": "john.smith@example.com",
			"groups":   []string{"1234_TW_ROLE_HOD"},
		})

		sess := session.New()
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))
		ctx = middleware.WithSession(ctx, sess)

		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		firstReq := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)
		firstHandler.authEdupassCallback(httptest.NewRecorder(), firstReq)

		firstUser, ok := sess.User()
		if !ok {
			t.Fatal("want sess.User() ok: true; got: false")
		}
		if want, got := "ROLE_TEACHER", firstUser.Role; want != got {
			t.Fatalf("want firstUser.Role: %q; got: %q", want, got)
		}

		sess.Set(sessionKeyEdupassState, "test-state")
		sess.Set(sessionKeyEdupassNonce, "test-nonce")
		sess.Set(sessionKeyEdupassCodeVerifier, "test-verifier")
		secondReq := httptest.NewRequestWithContext(ctx, http.MethodGet, "/auth/edupass/callback?code=test-code&state=test-state", nil)

		secondHandler.authEdupassCallback(httptest.NewRecorder(), secondReq)

		user, ok := sess.User()
		if !ok {
			t.Fatal("want sess.User() ok: true; got: false")
		}
		want := session.User{
			ID:         "test-id",
			Name:       "John Smith",
			Email:      "john.smith@example.com",
			Role:       "ROLE_HOD",
			SchoolCode: "1234",
			Attributes: []string{},
		}
		if !reflect.DeepEqual(want, user) {
			t.Errorf("want user: %+v; got: %+v", want, user)
		}
	})
}

func TestRedirectToLogin(t *testing.T) {
	t.Run("redirects with 303 to the login page carrying the requested URL", func(t *testing.T) {
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/announcements?id=1&tab=students", nil)
		rec := httptest.NewRecorder()

		redirectToLogin(rec, req)

		if want, got := http.StatusSeeOther, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}

		location, err := rec.Result().Location()
		if err != nil {
			t.Fatalf("want err: nil; got: %v", err)
		}
		if want, got := "/login", location.Path; want != got {
			t.Errorf("want location.Path: %q; got: %q", want, got)
		}
		if want, got := "/announcements?id=1&tab=students", location.Query().Get("return_to"); want != got {
			t.Errorf("want return_to: %q; got: %q", want, got)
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

func TestRender422(t *testing.T) {
	t.Run("writes a 422 JSON error response when the Accept header", func(t *testing.T) {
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

				render422(rec, req)

				if want, got := http.StatusUnprocessableEntity, rec.Code; want != got {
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
				if want, got := "Invalid CSRF token", body.Message; want != got {
					t.Errorf("want body.Message: %q; got: %q", want, got)
				}
			})
		}
	})

	t.Run("writes a 422 plain text response when the Accept header names HTML", func(t *testing.T) {
		ctx := middleware.WithLogger(t.Context(), slog.New(slog.DiscardHandler))

		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/logout", nil)
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		rec := httptest.NewRecorder()

		render422(rec, req)

		if want, got := http.StatusUnprocessableEntity, rec.Code; want != got {
			t.Errorf("want status: %d; got: %d", want, got)
		}
		if want, got := httputil.MIMETextPlainCharsetUTF8, rec.Header().Get("Content-Type"); want != got {
			t.Errorf("want Content-Type: %q; got: %q", want, got)
		}
		if want, got := http.StatusText(http.StatusUnprocessableEntity), rec.Body.String(); want != got {
			t.Errorf("want rec.Body.String(): %q; got: %q", want, got)
		}
	})
}

func TestSafeReturnTo(t *testing.T) {
	t.Run("returns the given path", func(t *testing.T) {
		for _, test := range []struct {
			name      string
			candidate string
		}{
			{
				name:      "when it is the root path",
				candidate: "/",
			},
			{
				name:      "when it is a nested path",
				candidate: "/classes/123",
			},
			{
				name:      "when it has a query string",
				candidate: "/classes?tab=students",
			},
			{
				name:      "when it has a fragment",
				candidate: "/classes#roster",
			},
			{
				name:      "when it has a percent-encoded slash in a segment",
				candidate: "/groups/P5%2F3",
			},
			{
				name:      "when its query holds an encoded absolute URL",
				candidate: "/search?q=https%3A%2F%2Fevil.example.com",
			},
			{
				name:      "when its query holds a dot-dot",
				candidate: "/search?q=../classes",
			},
			{
				name:      "when its fragment holds a dot-dot",
				candidate: "/classes#../roster",
			},
			{
				name:      "when its query holds a backslash",
				candidate: `/search?q=a\b`,
			},
			{
				name:      "when it has a trailing slash",
				candidate: "/classes/",
			},
			{
				name:      "when a segment starts with a dot",
				candidate: "/.well-known/security.txt",
			},
			{
				name:      "when a segment starts with a dot-dot",
				candidate: "/files/..draft",
			},
			{
				name:      "when it is exactly 1024 bytes long",
				candidate: "/" + strings.Repeat("a", 1023),
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				returnTo := safeReturnTo(test.candidate, "/home")

				if want := test.candidate; want != returnTo {
					t.Errorf("want returnTo: %q; got: %q", want, returnTo)
				}
			})
		}
	})

	t.Run("returns the fallback", func(t *testing.T) {
		for _, test := range []struct {
			name      string
			candidate string
		}{
			{
				name:      "when the given path is empty",
				candidate: "",
			},
			{
				name:      "when the given path is relative",
				candidate: "classes/123",
			},
			{
				name:      "when the given path is a bare host name",
				candidate: "evil.example.com",
			},
			{
				name:      "when the given path is only a query string",
				candidate: "?tab=students",
			},
			{
				name:      "when the given path is an absolute URL",
				candidate: "https://evil.example.com/classes",
			},
			{
				name:      "when the given path has a javascript scheme",
				candidate: "javascript:alert(1)",
			},
			{
				name:      "when the given path is protocol-relative",
				candidate: "//evil.example.com/classes",
			},
			{
				name:      "when the given path is percent-encoded protocol-relative",
				candidate: "%2F%2Fevil.example.com/classes",
			},
			{
				name:      "when the given path starts with a slash and a backslash",
				candidate: `/\evil.example.com/classes`,
			},
			{
				name:      "when the given path has a backslash",
				candidate: `/classes\roster`,
			},
			{
				name:      "when the given path has a percent-encoded backslash",
				candidate: "/%5Cevil.example.com",
			},
			{
				name:      "when the given path is longer than 1024 bytes",
				candidate: "/" + strings.Repeat("a", 1024),
			},
			{
				name:      "when the given path has an invalid percent-encoding",
				candidate: "/classes/%zz",
			},
			{
				name:      "when the given path has a control character",
				candidate: "/\t/evil.example.com/classes",
			},
			{
				name:      "when the given path has a CRLF header injection",
				candidate: "/classes\r\nSet-Cookie: session=evil",
			},
			{
				name:      "when the given path has a dot-dot segment",
				candidate: "/x/../classes",
			},
			{
				name:      "when the given path has consecutive dot-dot segments",
				candidate: "/a/b/../../classes",
			},
			{
				name:      "when the given path has a percent-encoded dot-dot segment",
				candidate: "/x/%2e%2e/classes",
			},
			{
				name:      "when the given path has an uppercase percent-encoded dot-dot segment",
				candidate: "/x/%2E%2E/classes",
			},
			{
				name:      "when the given path has a partly percent-encoded dot-dot segment",
				candidate: "/x/.%2e/classes",
			},
			{
				name:      "when the given path resolves to a protocol-relative path through a dot-dot segment",
				candidate: "/a/..//evil.example.com",
			},
			{
				name:      "when the given path has a dot segment",
				candidate: "/./classes",
			},
			{
				name:      "when the given path resolves to a protocol-relative path through a dot segment",
				candidate: "/.//evil.example.com",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				returnTo := safeReturnTo(test.candidate, "/home")

				if want := "/home"; want != returnTo {
					t.Errorf("want returnTo: %q; got: %q", want, returnTo)
				}
			})
		}
	})
}

func TestResolveEdupassGroups(t *testing.T) {
	t.Run("resolves a single base role to its code and location", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"1234_TW_ROLE_TEACHER"}, config.EdupassAppCodeTW)

		if want, got := []edupassRole{{location: "1234", code: "ROLE_TEACHER"}}, resolved.roles; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.roles: %+v; got: %+v", want, got)
		}
		if want, got := []string{}, resolved.attributes; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.attributes: %q; got: %q", want, got)
		}
		if want, got := []string{}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("splits roles and attributes and strips the app code", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"1234_TW_ROLE_TEACHER", "1234_TW_ATTR_PG_ADMIN", "1234_TW_ATTR_CCE"}, config.EdupassAppCodeTW)

		if want, got := []edupassRole{{location: "1234", code: "ROLE_TEACHER"}}, resolved.roles; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.roles: %+v; got: %+v", want, got)
		}
		if want, got := []string{"ATTR_PG_ADMIN", "ATTR_CCE"}, resolved.attributes; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.attributes: %q; got: %q", want, got)
		}
		if want, got := []string{}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("resolves pre-prod codes with the pre-prod app code the same as production codes with the production app code", func(t *testing.T) {
		prod := resolveEdupassGroups([]string{"1234_TW_ROLE_TEACHER", "1234_TW_ATTR_CCE"}, config.EdupassAppCodeTW)
		stg := resolveEdupassGroups([]string{"1234_TWSTG_ROLE_TEACHER", "1234_TWSTG_ATTR_CCE"}, config.EdupassAppCodeTWSTG)

		if !reflect.DeepEqual(prod, stg) {
			t.Errorf("want stg: %+v; got: %+v", prod, stg)
		}
	})

	t.Run("resolves no base role when none is recognized", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"1234_TW_ATTR_CCE"}, config.EdupassAppCodeTW)

		if want, got := []edupassRole{}, resolved.roles; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.roles: %+v; got: %+v", want, got)
		}
	})

	t.Run("resolves every base role", func(t *testing.T) {
		for _, test := range []struct {
			name string
			raw  []string
			want []edupassRole
		}{
			{
				name: "when more than one shares a location",
				raw:  []string{"1234_TW_ROLE_PRINCIPAL", "1234_TW_ROLE_TEACHER"},
				want: []edupassRole{
					{location: "1234", code: "ROLE_PRINCIPAL"},
					{location: "1234", code: "ROLE_TEACHER"},
				},
			},
			{
				name: "when they span more than one location",
				raw:  []string{"1234_TW_ROLE_TEACHER", "5678_TW_ROLE_TEACHER"},
				want: []edupassRole{
					{location: "1234", code: "ROLE_TEACHER"},
					{location: "5678", code: "ROLE_TEACHER"},
				},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resolved := resolveEdupassGroups(test.raw, config.EdupassAppCodeTW)

				if want, got := test.want, resolved.roles; !reflect.DeepEqual(want, got) {
					t.Errorf("want resolved.roles: %+v; got: %+v", want, got)
				}
			})
		}
	})

	t.Run("drops and reports an unrecognized code without affecting the rest", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"1234_TW_ROLE_TEACHER", "1234_TW_ROLE_SUPERINTENDENT"}, config.EdupassAppCodeTW)

		if want, got := []edupassRole{{location: "1234", code: "ROLE_TEACHER"}}, resolved.roles; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.roles: %+v; got: %+v", want, got)
		}
		if want, got := []string{"1234_TW_ROLE_SUPERINTENDENT"}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("treats a base role at an MK school as unrecognized", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"6101_TW_ROLE_HOD", "1234_TW_ROLE_TEACHER"}, config.EdupassAppCodeTW)

		if want, got := []edupassRole{{location: "1234", code: "ROLE_TEACHER"}}, resolved.roles; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.roles: %+v; got: %+v", want, got)
		}
		if want, got := []string{"6101_TW_ROLE_HOD"}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("reports a base role whose location is not four digits as unrecognized", func(t *testing.T) {
		for _, test := range []struct {
			name  string
			entry string
		}{
			{
				name:  "when the location is the global X",
				entry: "X_TW_ROLE_TEACHER",
			},
			{
				name:  "when the location is three digits",
				entry: "123_TW_ROLE_TEACHER",
			},
			{
				name:  "when the location is five digits",
				entry: "12345_TW_ROLE_TEACHER",
			},
			{
				name:  "when the location is letters",
				entry: "ABCD_TW_ROLE_TEACHER",
			},
			{
				name:  "when the location is four digits mixed with a letter",
				entry: "123A_TW_ROLE_TEACHER",
			},
			{
				name:  "when the location is full-width digits",
				entry: "\uFF11\uFF12\uFF13\uFF14_TW_ROLE_TEACHER",
			},
			{
				name:  "when the location is four bytes long with a non-ASCII digit",
				entry: "12\u0663_TW_ROLE_TEACHER",
			},
			{
				name:  "when the location is missing",
				entry: "_TW_ROLE_TEACHER",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resolved := resolveEdupassGroups([]string{test.entry}, config.EdupassAppCodeTW)

				want := edupassGroups{
					roles:        []edupassRole{},
					attributes:   []string{},
					unrecognized: []string{test.entry},
				}
				if !reflect.DeepEqual(want, resolved) {
					t.Errorf("want resolved: %+v; got: %+v", want, resolved)
				}
			})
		}
	})

	t.Run("reports a base role at a global location without affecting a valid one", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"1234_TW_ROLE_TEACHER", "X_TW_ROLE_PRINCIPAL"}, config.EdupassAppCodeTW)

		if want, got := []edupassRole{{location: "1234", code: "ROLE_TEACHER"}}, resolved.roles; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.roles: %+v; got: %+v", want, got)
		}
		if want, got := []string{"X_TW_ROLE_PRINCIPAL"}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("reports a base role with an extra segment ahead of the app code as unrecognized", func(t *testing.T) {
		for _, test := range []struct {
			name  string
			entry string
		}{
			{
				name:  "at a school",
				entry: "1234_5678_TW_ROLE_TEACHER",
			},
			{
				name:  "at an MK school",
				entry: "6101_5678_TW_ROLE_TEACHER",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resolved := resolveEdupassGroups([]string{test.entry}, config.EdupassAppCodeTW)

				want := edupassGroups{roles: []edupassRole{}, attributes: []string{}, unrecognized: []string{test.entry}}
				if !reflect.DeepEqual(want, resolved) {
					t.Errorf("want resolved: %+v; got: %+v", want, resolved)
				}
			})
		}
	})

	t.Run("reports an attribute whose location is not four digits as unrecognized", func(t *testing.T) {
		for _, test := range []struct {
			name  string
			entry string
		}{
			{
				name:  "when the location is the global X",
				entry: "X_TW_ATTR_PG_ADMIN",
			},
			{
				name:  "when the location is three digits",
				entry: "123_TW_ATTR_CCE",
			},
			{
				name:  "when the location is five digits",
				entry: "12345_TW_ATTR_CCE",
			},
			{
				name:  "when the location is letters",
				entry: "ABCD_TW_ATTR_CCE",
			},
			{
				name:  "when the location is four digits mixed with a letter",
				entry: "123A_TW_ATTR_CCE",
			},
			{
				name:  "when the location is full-width digits",
				entry: "\uFF11\uFF12\uFF13\uFF14_TW_ATTR_CCE",
			},
			{
				name:  "when the location is four bytes long with a non-ASCII digit",
				entry: "12\u0663_TW_ATTR_CCE",
			},
			{
				name:  "when the location is missing",
				entry: "_TW_ATTR_CCE",
			},
			{
				name:  "when an extra segment sits ahead of the app code",
				entry: "1234_5_TW_ATTR_CCE",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resolved := resolveEdupassGroups([]string{"1234_TW_ROLE_TEACHER", test.entry}, config.EdupassAppCodeTW)

				want := edupassGroups{
					roles:        []edupassRole{{location: "1234", code: "ROLE_TEACHER"}},
					attributes:   []string{},
					unrecognized: []string{test.entry},
				}
				if !reflect.DeepEqual(want, resolved) {
					t.Errorf("want resolved: %+v; got: %+v", want, resolved)
				}
			})
		}
	})

	t.Run("reports an attribute at another school's location as unrecognized without affecting one at the base role's location", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"1234_TW_ROLE_TEACHER", "1234_TW_ATTR_CCE", "5678_TW_ATTR_SDE"}, config.EdupassAppCodeTW)

		if want, got := []string{"ATTR_CCE"}, resolved.attributes; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.attributes: %q; got: %q", want, got)
		}
		if want, got := []string{"5678_TW_ATTR_SDE"}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("reports an attribute with an unrecognized code as unrecognized without affecting a valid one", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"1234_TW_ROLE_TEACHER", "1234_TW_ATTR_CCE", "1234_TW_ATTR_NOPE"}, config.EdupassAppCodeTW)

		if want, got := []string{"ATTR_CCE"}, resolved.attributes; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.attributes: %q; got: %q", want, got)
		}
		if want, got := []string{"1234_TW_ATTR_NOPE"}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("matches an attribute against the base role's location even when the attribute arrives first", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"1234_TW_ATTR_CCE", "1234_TW_ROLE_TEACHER"}, config.EdupassAppCodeTW)

		if want, got := []string{"ATTR_CCE"}, resolved.attributes; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.attributes: %q; got: %q", want, got)
		}
		if want, got := []string{}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("keeps an attribute granted more than once at the same location once", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{
			"1234_TW_ROLE_TEACHER",
			"1234_TW_ATTR_CCE",
			"1234_TW_ATTR_SDE",
			"1234_TW_ATTR_CCE",
		}, config.EdupassAppCodeTW)

		if want, got := []string{"ATTR_CCE", "ATTR_SDE"}, resolved.attributes; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.attributes: %q; got: %q", want, got)
		}
		if want, got := []string{}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("keeps a base role granted more than once at the same location once", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{
			"1234_TW_ROLE_TEACHER",
			"1234_TW_ATTR_CCE",
			"1234_TW_ROLE_TEACHER",
		}, config.EdupassAppCodeTW)

		if want, got := []edupassRole{{location: "1234", code: "ROLE_TEACHER"}}, resolved.roles; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.roles: %+v; got: %+v", want, got)
		}
		if want, got := []string{"ATTR_CCE"}, resolved.attributes; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.attributes: %q; got: %q", want, got)
		}
		if want, got := []string{}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("reports every attribute as unrecognized", func(t *testing.T) {
		for _, test := range []struct {
			name             string
			raw              []string
			wantUnrecognized []string
		}{
			{
				name:             "when there is no base role",
				raw:              []string{"1234_TW_ATTR_CCE"},
				wantUnrecognized: []string{"1234_TW_ATTR_CCE"},
			},
			{
				name:             "when the only base role is at an MK school",
				raw:              []string{"6101_TW_ROLE_TEACHER", "6101_TW_ATTR_CCE"},
				wantUnrecognized: []string{"6101_TW_ROLE_TEACHER", "6101_TW_ATTR_CCE"},
			},
			{
				name:             "when there is more than one base role",
				raw:              []string{"1234_TW_ROLE_TEACHER", "1234_TW_ROLE_HOD", "1234_TW_ATTR_CCE"},
				wantUnrecognized: []string{"1234_TW_ATTR_CCE"},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resolved := resolveEdupassGroups(test.raw, config.EdupassAppCodeTW)

				if want, got := []string{}, resolved.attributes; !reflect.DeepEqual(want, got) {
					t.Errorf("want resolved.attributes: %q; got: %q", want, got)
				}
				if want, got := test.wantUnrecognized, resolved.unrecognized; !reflect.DeepEqual(want, got) {
					t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
				}
			})
		}
	})

	t.Run("reports an MK removal when a recognized base role is at an MK school", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"6101_TW_ROLE_TEACHER"}, config.EdupassAppCodeTW)

		if !resolved.removedMKRole {
			t.Error("want resolved.removedMKRole: true; got: false")
		}
	})

	t.Run("does not report an MK removal", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			groups []string
		}{
			{
				name:   "when no entry is at an MK school",
				groups: []string{"1234_TW_ROLE_TEACHER"},
			},
			{
				name:   "when the MK entry carries another application's app code",
				groups: []string{"6101_XX_ROLE_TEACHER"},
			},
			{
				name:   "when the MK entry's role code is unrecognized",
				groups: []string{"6101_TW_ROLE_SUPERINTENDENT"},
			},
			{
				name:   "when the MK entry is an attribute",
				groups: []string{"6101_TW_ATTR_CCE"},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resolved := resolveEdupassGroups(test.groups, config.EdupassAppCodeTW)

				if resolved.removedMKRole {
					t.Error("want resolved.removedMKRole: false; got: true")
				}
			})
		}
	})

	t.Run("reports an entry matching neither infix as unrecognized", func(t *testing.T) {
		resolved := resolveEdupassGroups([]string{"1234_TW_SOMETHING_ELSE"}, config.EdupassAppCodeTW)

		if want, got := []string{"1234_TW_SOMETHING_ELSE"}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
			t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
		}
	})

	t.Run("resolves an empty claim to an empty result", func(t *testing.T) {
		for _, test := range []struct {
			name string
			raw  []string
		}{
			{
				name: "when it is nil",
				raw:  nil,
			},
			{
				name: "when it is an empty list",
				raw:  []string{},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resolved := resolveEdupassGroups(test.raw, config.EdupassAppCodeTW)

				want := edupassGroups{
					roles:        []edupassRole{},
					attributes:   []string{},
					unrecognized: []string{},
				}
				if !reflect.DeepEqual(want, resolved) {
					t.Errorf("want resolved: %+v; got: %+v", want, resolved)
				}
			})
		}
	})

	t.Run("rejects an entry from a different application", func(t *testing.T) {
		for _, test := range []struct {
			name  string
			entry string
		}{
			{
				name:  "when it is role-shaped",
				entry: "1234_OTHERAPP_ROLE_TEACHER",
			},
			{
				name:  "when it is attribute-shaped",
				entry: "1234_OTHERAPP_ATTR_CCE",
			},
			{
				name:  "when its prefix merely ends in TW without the underscore",
				entry: "1234_OTHERTW_ROLE_TEACHER",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resolved := resolveEdupassGroups([]string{test.entry}, config.EdupassAppCodeTW)

				want := edupassGroups{
					roles:        []edupassRole{},
					attributes:   []string{},
					unrecognized: []string{test.entry},
				}
				if !reflect.DeepEqual(want, resolved) {
					t.Errorf("want resolved: %+v; got: %+v", want, resolved)
				}
			})
		}
	})

	t.Run("rejects an entry from the other Edupass environment", func(t *testing.T) {
		for _, test := range []struct {
			name    string
			appCode config.EdupassAppCode
			entry   string
		}{
			{
				name:    "when the app code is the production one",
				appCode: config.EdupassAppCodeTW,
				entry:   "1234_TWSTG_ROLE_TEACHER",
			},
			{
				name:    "when the app code is the pre-prod one",
				appCode: config.EdupassAppCodeTWSTG,
				entry:   "1234_TW_ROLE_TEACHER",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resolved := resolveEdupassGroups([]string{test.entry}, test.appCode)

				want := edupassGroups{
					roles:        []edupassRole{},
					attributes:   []string{},
					unrecognized: []string{test.entry},
				}
				if !reflect.DeepEqual(want, resolved) {
					t.Errorf("want resolved: %+v; got: %+v", want, resolved)
				}
			})
		}
	})

	t.Run("rejects an attribute from the other Edupass environment", func(t *testing.T) {
		for _, test := range []struct {
			name      string
			appCode   config.EdupassAppCode
			baseRole  string
			attribute string
		}{
			{
				name:      "when the app code is the production one",
				appCode:   config.EdupassAppCodeTW,
				baseRole:  "1234_TW_ROLE_TEACHER",
				attribute: "1234_TWSTG_ATTR_CCE",
			},
			{
				name:      "when the app code is the pre-prod one",
				appCode:   config.EdupassAppCodeTWSTG,
				baseRole:  "1234_TWSTG_ROLE_TEACHER",
				attribute: "1234_TW_ATTR_CCE",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				resolved := resolveEdupassGroups([]string{test.baseRole, test.attribute}, test.appCode)

				if want, got := []string{}, resolved.attributes; !reflect.DeepEqual(want, got) {
					t.Errorf("want resolved.attributes: %q; got: %q", want, got)
				}
				if want, got := []string{test.attribute}, resolved.unrecognized; !reflect.DeepEqual(want, got) {
					t.Errorf("want resolved.unrecognized: %q; got: %q", want, got)
				}
			})
		}
	})
}

func TestEdupassRoleLabel(t *testing.T) {
	t.Run("returns the name Edupass registers", func(t *testing.T) {
		tests := []struct {
			name string
			code string
			want string
		}{
			{name: "for ROLE_TEACHER", code: "ROLE_TEACHER", want: "Teacher"},
			{name: "for ROLE_VICE_PRINCIPAL_ADMINISTRATION", code: "ROLE_VICE_PRINCIPAL_ADMINISTRATION", want: "Vice Principal (Administration)"},
			{name: "for ROLE_SNR_SWO", code: "ROLE_SNR_SWO", want: "Senior Student Welfare Officer"},
			{name: "for ROLE_AED_TL", code: "ROLE_AED_TL", want: "Allied Educator (T&L)"},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				label := edupassRoleLabel(test.code)

				if test.want != label {
					t.Errorf("want label: %q; got: %q", test.want, label)
				}
			})
		}
	})

	t.Run("labels every recognized base role code", func(t *testing.T) {
		for code := range edupassRoleLabels {
			label := edupassRoleLabel(code)

			if label == "" || label == code {
				t.Errorf("want edupassRoleLabel(%q): a label; got: %q", code, label)
			}
		}
	})

	t.Run("returns an empty label when the code is unrecognized", func(t *testing.T) {
		label := edupassRoleLabel("ROLE_UNKNOWN")

		if label != "" {
			t.Errorf("want label: empty; got: %q", label)
		}
	})
}

// newEdupassConfig returns a development config with every Edupass setting
// filled in, so [New] can build a handler from it.
func newEdupassConfig() *config.Config {
	return &config.Config{
		Env: config.EnvDevelopment,
		DevServerURL: &url.URL{
			Scheme: "http",
			Host:   "127.0.0.1:3001",
		},
		Edupass: config.EdupassConfig{
			IssuerURL: &url.URL{
				Scheme: "https",
				Host:   "edupass.example.com",
			},
			AuthURL: &url.URL{
				Scheme: "https",
				Host:   "edupass.example.com",
				Path:   "/oauth2/authorize",
			},
			TokenURL: &url.URL{
				Scheme: "https",
				Host:   "edupass.example.com",
				Path:   "/oauth2/token",
			},
			JWKSURL: &url.URL{
				Scheme: "https",
				Host:   "edupass.example.com",
				Path:   "/oauth2/jwks",
			},
			EndSessionURL: &url.URL{
				Scheme: "https",
				Host:   "edupass.example.com",
				Path:   "/oauth2/logout",
			},
			ClientID: "teacher-workspace",
			RedirectURL: &url.URL{
				Scheme: "https",
				Host:   "tw.example.com",
				Path:   "/auth/edupass/callback",
			},
			PostLogoutRedirectURL: &url.URL{
				Scheme: "https",
				Host:   "tw.example.com",
				Path:   "/login",
			},
			AppCode:           config.EdupassAppCodeTW,
			ClientAuthMethod:  config.OAuth2ClientAuthMethodClientSecretPost,
			ClientCredentials: config.EdupassClientCredentials{Secret: "teacher-workspace-secret"},
		},
	}
}

// logRecord is one record written by a [slog.JSONHandler].
type logRecord struct {
	Level      string   `json:"level"`
	Msg        string   `json:"msg"`
	Err        string   `json:"err"`
	Provider   string   `json:"provider"`
	EdupassID  string   `json:"edupass_id"`
	Email      string   `json:"email"`
	Codes      []string `json:"codes"`
	Roles      []string `json:"roles"`
	Reason     string   `json:"reason"`
	Location   string   `json:"location"`
	Locations  []string `json:"locations"`
	Groups     []string `json:"groups"`
	App        string   `json:"app"`
	SchoolCode string   `json:"school_code"`
}

// decodeLogRecords returns the records in logs, the output of a
// [slog.JSONHandler], in the order they were written.
func decodeLogRecords(t *testing.T, logs *bytes.Buffer) []logRecord {
	t.Helper()

	var records []logRecord
	for line := range bytes.Lines(logs.Bytes()) {
		var record logRecord
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatalf("json.Unmarshal: %v", err)
		}
		records = append(records, record)
	}

	return records
}

// newHandlerIssuingIDToken returns a handler built from cfg, typically from
// [newEdupassConfig], whose Edupass token endpoint issues a valid ID token for
// subject "test-sub", Edupass ID "test-id" and nonce "test-nonce", carrying
// claims on top of those. It points cfg at that token endpoint.
func newHandlerIssuingIDToken(t *testing.T, cfg *config.Config, claims jwt.MapClaims) *Handler {
	t.Helper()

	signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey: %v", err)
	}

	edupass := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		idTokenClaims := jwt.MapClaims{
			"iss":   cfg.Edupass.IssuerURL.String(),
			"aud":   cfg.Edupass.ClientID,
			"sub":   "test-sub",
			"name":  "John Smith",
			"id":    "test-id",
			"iat":   now.Unix(),
			"exp":   now.Add(time.Hour).Unix(),
			"nonce": "test-nonce",
		}
		maps.Copy(idTokenClaims, claims)
		signedIDToken, err := jwt.NewWithClaims(jwt.SigningMethodRS256, idTokenClaims).SignedString(signingKey)
		if err != nil {
			t.Errorf("SignedString: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"access_token": "test-access-token",
			"token_type":   "Bearer",
			"expires_in":   3599,
			"id_token":     signedIDToken,
		}); err != nil {
			t.Errorf("Encode: %v", err)
		}
	}))
	t.Cleanup(edupass.Close)

	cfg.Edupass.TokenURL = &url.URL{Scheme: "http", Host: edupass.Listener.Addr().String(), Path: "/token"}
	h, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	h.edupassIDTokenVerifier = oidc.NewVerifier(
		cfg.Edupass.IssuerURL.String(),
		&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
		&oidc.Config{ClientID: cfg.Edupass.ClientID},
	)

	return h
}
