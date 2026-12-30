package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	stdhttputil "net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/transformteamsg/teacher-workspace/server/internal/config"
	"github.com/transformteamsg/teacher-workspace/server/internal/htmlutil"
	"github.com/transformteamsg/teacher-workspace/server/internal/httputil"
	"github.com/transformteamsg/teacher-workspace/server/internal/middleware"
	"github.com/transformteamsg/teacher-workspace/server/internal/session"
	"golang.org/x/oauth2"
)

type Handler struct {
	cfg *config.Config

	indexTemplate  htmlutil.Template
	devServerProxy http.Handler
	prdFileSystem  fs.FS

	edupassHTTPClient      *http.Client
	edupassOAuth2Config    *oauth2.Config
	edupassIDTokenVerifier *oidc.IDTokenVerifier

	// schoolNames contains the name of each school the configured Edupass
	// grants roles at, by location code.
	schoolNames map[string]string

	// now is the time source for signed tokens. Nil means [time.Now].
	now func() time.Time
}

func New(cfg *config.Config) (*Handler, error) {
	edupassHTTPClient := &http.Client{Timeout: 10 * time.Second}

	h := &Handler{
		cfg:               cfg,
		edupassHTTPClient: edupassHTTPClient,
		edupassOAuth2Config: &oauth2.Config{
			ClientID:    cfg.Edupass.ClientID,
			RedirectURL: cfg.Edupass.RedirectURL.String(),
			Endpoint: oauth2.Endpoint{
				AuthURL:   cfg.Edupass.AuthURL.String(),
				TokenURL:  cfg.Edupass.TokenURL.String(),
				AuthStyle: oauth2.AuthStyleInParams,
			},
			Scopes: []string{oidc.ScopeOpenID},
		},
		edupassIDTokenVerifier: oidc.NewVerifier(
			cfg.Edupass.IssuerURL.String(),
			oidc.NewRemoteKeySet(
				oidc.ClientContext(context.Background(), edupassHTTPClient),
				cfg.Edupass.JWKSURL.String(),
			),
			&oidc.Config{ClientID: cfg.Edupass.ClientID},
		),
		schoolNames: schoolNamesFor(cfg.Edupass.AppCode),
	}

	switch cfg.Env {
	case config.EnvDevelopment:
		h.indexTemplate = htmlutil.NewURLTemplate(cfg.DevServerURL.String())

		h.devServerProxy = newDevServerProxy(cfg.DevServerURL)
	case config.EnvProduction:
		tmpl, err := htmlutil.NewFileTemplate(filepath.Join(cfg.BuildDir, "index.html"))
		if err != nil {
			return nil, fmt.Errorf("load index template: %w", err)
		}
		h.indexTemplate = tmpl

		root, err := os.OpenRoot(cfg.BuildDir)
		if err != nil {
			return nil, fmt.Errorf("open build directory: %w", err)
		}
		h.prdFileSystem = root.FS()
	default:
		return nil, fmt.Errorf("unsupported environment: %s", cfg.Env)
	}

	return h, nil
}

// Routes returns the application's routes, keeping sessions in store.
//
// Static assets, the login page, the Edupass login routes, and the logout route
// are open to anyone. Every other route requires a logged-in user. A user who is
// not logged in gets a 401 under /api/, and is otherwise redirected to the login
// page, carrying the requested URL to return to.
//
// Every route except the static assets, open or not, is protected by
// [middleware.CSRF]. A request under /api/ must carry its token in the
// X-CSRF-Token header, and any other request can carry it in the csrf_token form
// field instead. A request that is rejected gets a 403, which under /api/ carries
// the invalid_csrf_token error code. It is never checked for a logged-in user, and
// leaves the client's session cookie as it is.
func (h *Handler) Routes(store session.Store) http.Handler {
	sessionOpts := middleware.SessionOptions{
		Name:                     h.cfg.Session.Name,
		DefaultTTL:               h.cfg.Session.DefaultTTL,
		AuthenticatedIdleTTL:     h.cfg.Session.AuthenticatedIdleTTL,
		AuthenticatedAbsoluteTTL: h.cfg.Session.AuthenticatedAbsoluteTTL,
		Secure:                   h.cfg.Session.Secure,
	}

	app := http.NewServeMux()
	app.HandleFunc("GET /login", h.login)
	app.Handle("POST /logout", h.logout())
	app.HandleFunc("POST /auth/edupass", h.authEdupass)
	app.HandleFunc("GET /auth/edupass/callback", h.authEdupassCallback)
	app.Handle("/api/", middleware.RequireAuth(render401)(h.proxy()))
	app.Handle("/", middleware.RequireAuth(redirectToLogin)(h.index()))

	mux := http.NewServeMux()
	// Static assets skip the session middleware, so their responses stay
	// cacheable and each asset request doesn't load a session from the store.
	mux.HandleFunc("/static/", h.static)
	// A form token under /api/ would be forwarded to the remote app backend with
	// the rest of the body, so only the header is accepted there.
	mux.Handle("/api/", middleware.Chain(
		app,
		middleware.Session(store, sessionOpts),
		middleware.CSRF(renderInvalidCSRFToken, middleware.CSRFOptions{}),
	))
	mux.Handle("/", middleware.Chain(
		app,
		middleware.Session(store, sessionOpts),
		middleware.CSRF(render403, middleware.CSRFOptions{FormField: "csrf_token"}),
	))

	return mux
}

// PreloadedState is the state the index template embeds in the page.
type PreloadedState struct {
	CSRFToken string `json:"csrfToken"`

	// Remotes contains those the page registers at startup. It must be
	// non-nil, even when empty, since the page rejects a null list.
	Remotes []Remote `json:"remotes"`

	// Apps contains the keys of the apps the page offers, such as "posts". It
	// must be non-nil, even when empty, so the page always receives a list.
	Apps []string `json:"apps"`

	// User is the signed-in user, or nil when the page is served to a user who
	// is not logged in.
	User *User `json:"user,omitempty"`

	// PostHog holds the browser analytics settings, or is nil when analytics is disabled.
	PostHog *PostHog `json:"posthog,omitempty"`
}

// PostHog is the public analytics configuration the page receives.
type PostHog struct {
	ProjectToken string `json:"projectToken"`
	Host         string `json:"host"`
}

// Remote is a reference to a Module Federation remote.
type Remote struct {
	// Name is the module ID prefix.
	Name string `json:"name"`

	// Entry is the manifest URL.
	Entry string `json:"entry"`
}

// User is the signed-in user as the page receives it.
type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`

	// Role is the resolved role's display label, such as "Teacher".
	Role string `json:"role"`

	// RoleCode is the resolved role's Edupass base role code, such as
	// "ROLE_TEACHER".
	RoleCode string `json:"roleCode"`

	// Attributes contains the user's Edupass attribute codes, such as
	// "ATTR_PG_ADMIN". It must be non-nil, even when empty, since the page
	// rejects a null list.
	Attributes []string `json:"attributes"`

	// School is the name of the school the role was granted at, or empty when
	// the school's code has no known name.
	School string `json:"school,omitempty"`
}

// renderIndexTemplate writes a 200 HTML response whose body is the index
// template rendered with state. If the template cannot be rendered, a 500 plain
// text response is written instead.
func (h *Handler) renderIndexTemplate(w http.ResponseWriter, r *http.Request, state *PreloadedState) {
	logger := middleware.LoggerFromContext(r.Context())

	if h.cfg != nil {
		if cfg := h.cfg.PostHog; cfg.ProjectToken != "" && cfg.Host != "" {
			state.PostHog = &PostHog{ProjectToken: cfg.ProjectToken, Host: cfg.Host}
		}
	}

	var buf bytes.Buffer
	if err := h.indexTemplate.Execute(r.Context(), &buf, state); err != nil {
		logger.Error("failed to execute index template", "err", err)
		httputil.RenderPlain(w, logger, http.StatusInternalServerError)
		return
	}

	httputil.RenderHTML(w, logger, http.StatusOK, buf.Bytes())
}

// render401 writes a 401 JSON error response.
func render401(w http.ResponseWriter, r *http.Request) {
	logger := middleware.LoggerFromContext(r.Context())
	httputil.RenderJSON(w, logger, http.StatusUnauthorized, &httputil.ErrorResponse{
		Message: http.StatusText(http.StatusUnauthorized),
	})
}

// render403 writes a 403 error response: plain text if the request accepts HTML,
// as one the browser shows as a page does, and JSON otherwise.
func render403(w http.ResponseWriter, r *http.Request) {
	logger := middleware.LoggerFromContext(r.Context())

	if strings.Contains(r.Header.Get("Accept"), httputil.MIMETextHTML) {
		httputil.RenderPlain(w, logger, http.StatusForbidden)
		return
	}

	httputil.RenderJSON(w, logger, http.StatusForbidden, &httputil.ErrorResponse{
		Message: http.StatusText(http.StatusForbidden),
	})
}

// renderInvalidCSRFToken writes a 403 JSON error response with the
// invalid_csrf_token code, which tells it apart from a 403 sent by a remote app
// backend.
func renderInvalidCSRFToken(w http.ResponseWriter, r *http.Request) {
	logger := middleware.LoggerFromContext(r.Context())
	httputil.RenderJSON(w, logger, http.StatusForbidden, &httputil.ErrorResponse{
		Code:    "invalid_csrf_token",
		Message: "Invalid CSRF token",
	})
}

// render404 writes a 404 JSON error response.
func render404(w http.ResponseWriter, r *http.Request) {
	logger := middleware.LoggerFromContext(r.Context())
	httputil.RenderJSON(w, logger, http.StatusNotFound, &httputil.ErrorResponse{
		Message: http.StatusText(http.StatusNotFound),
	})
}

var errDevServerResourceNotFound = errors.New("resource not found")

func newDevServerProxy(target *url.URL) *stdhttputil.ReverseProxy {
	return &stdhttputil.ReverseProxy{
		Rewrite: func(pr *stdhttputil.ProxyRequest) {
			pr.SetURL(target)
		},
		ModifyResponse: func(resp *http.Response) error {
			if resp.StatusCode == http.StatusNotFound {
				return errDevServerResourceNotFound
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logger := middleware.LoggerFromContext(r.Context())

			if errors.Is(err, errDevServerResourceNotFound) {
				httputil.RenderPlain(w, logger, http.StatusNotFound)
				return
			}

			logger.Error("failed to proxy request to dev server", "err", err)
			httputil.RenderPlain(w, logger, http.StatusBadGateway)
		},
	}
}
