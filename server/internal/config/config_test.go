package config

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"log/slog"
	"maps"
	"math/big"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/transformteamsg/teacher-workspace/server/pkg/dotenv"
)

func TestDefault(t *testing.T) {
	t.Run("sets default values", func(t *testing.T) {
		cfg := Default()

		if want, got := EnvDevelopment, cfg.Env; want != got {
			t.Errorf("want: %q; got: %q", want, got)
		}
		if want, got := slog.LevelInfo, cfg.LogLevel; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}
		if want, got := "http://127.0.0.1:3001", cfg.DevServerURL.String(); want != got {
			t.Errorf("want: %q; got: %q", want, got)
		}
		if want, got := "apps/host/dist", cfg.BuildDir; want != got {
			t.Errorf("want: %q; got: %q", want, got)
		}

		if want, got := 3000, cfg.Server.Port; want != got {
			t.Errorf("want: %d; got: %d", want, got)
		}
		if want, got := 2*time.Second, cfg.Server.ReadHeaderTimeout; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}
		if want, got := 15*time.Second, cfg.Server.ReadTimeout; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}
		if want, got := 30*time.Second, cfg.Server.WriteTimeout; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}
		if want, got := 60*time.Second, cfg.Server.IdleTimeout; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}

		if want, got := "tw_session", cfg.Session.Name; want != got {
			t.Errorf("want: %q; got: %q", want, got)
		}
		if want, got := time.Hour, cfg.Session.DefaultTTL; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}
		if want, got := 30*time.Minute, cfg.Session.AuthenticatedIdleTTL; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}
		if want, got := 30*24*time.Hour, cfg.Session.AuthenticatedAbsoluteTTL; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}
		if want, got := true, cfg.Session.Secure; want != got {
			t.Errorf("want: %t; got: %t", want, got)
		}
		if want, got := SessionStoreProviderMemory, cfg.Session.StoreProvider; want != got {
			t.Errorf("want: %q; got: %q", want, got)
		}
		if want, got := "session:", cfg.Session.Valkey.Prefix; want != got {
			t.Errorf("want: %q; got: %q", want, got)
		}

		if want, got := EdupassAppCodeTW, cfg.Edupass.AppCode; want != got {
			t.Errorf("want: %q; got: %q", want, got)
		}

		if want, got := time.Minute, cfg.RemoteApps.SignedTokenTTL; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}
		if want, got := 25*time.Second, cfg.RemoteApps.ProxyTimeout; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}
		if want, got := 5*time.Minute, cfg.RemoteApps.ProxyStreamTimeout; want != got {
			t.Errorf("want: %v; got: %v", want, got)
		}
	})

	t.Run("leaves deployment-specific values unset", func(t *testing.T) {
		cfg := Default()

		if got := cfg.Session.Valkey.URL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}

		if got := cfg.Edupass.IssuerURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.Edupass.AuthURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.Edupass.TokenURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.Edupass.JWKSURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.Edupass.EndSessionURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.Edupass.ClientID; got != "" {
			t.Errorf("want: empty; got: %q", got)
		}
		if cfg.Edupass.ForwardMockAccount {
			t.Error("want cfg.Edupass.ForwardMockAccount: false; got: true")
		}
		if want, got := OAuth2ClientAuthMethodClientSecretPost, cfg.Edupass.ClientAuthMethod; want != got {
			t.Errorf("want: %q; got: %q", want, got)
		}
		if got := cfg.Edupass.ClientSecret; got != "" {
			t.Errorf("want: empty; got: %q", got)
		}
		if got := cfg.Edupass.ClientSecretFile; got != "" {
			t.Errorf("want: empty; got: %q", got)
		}
		if got := cfg.Edupass.ClientPrivateKey; got != "" {
			t.Errorf("want: empty; got: %q", got)
		}
		if got := cfg.Edupass.ClientPrivateKeyFile; got != "" {
			t.Errorf("want: empty; got: %q", got)
		}
		if got := cfg.Edupass.ClientCertificate; got != "" {
			t.Errorf("want: empty; got: %q", got)
		}
		if got := cfg.Edupass.ClientCertificateFile; got != "" {
			t.Errorf("want: empty; got: %q", got)
		}
		if got := cfg.Edupass.RedirectURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.Edupass.PostLogoutRedirectURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}

		if got := cfg.RemoteApps.PostsManifestURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.RemoteApps.PostsBackendBaseURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.RemoteApps.PostsBackendSigningKey; got != "" {
			t.Errorf("want: empty; got: %q", got)
		}
		if got := cfg.RemoteApps.GroupsManifestURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.RemoteApps.GroupsBackendBaseURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.RemoteApps.GroupsBackendSigningKey; got != "" {
			t.Errorf("want: empty; got: %q", got)
		}
		if got := cfg.RemoteApps.StudentInsightsManifestURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.RemoteApps.StudentInsightsBackendBaseURL; got != nil {
			t.Errorf("want: nil; got: %q", got)
		}
		if got := cfg.RemoteApps.StudentInsightsBackendSigningKey; got != "" {
			t.Errorf("want: empty; got: %q", got)
		}
		for _, a := range cfg.RemoteApps.Allowlists() {
			if got := a.Allowlist; got != "" {
				t.Errorf("want %s: empty; got: %q", a.Setting, got)
			}
		}
	})
}

// validConfig returns Default with the fields that have no default filled in,
// and every remote app registered, so it passes Validate.
func validConfig() Config {
	cfg := Default()
	cfg.Edupass = EdupassConfig{
		IssuerURL:             &url.URL{Scheme: "http", Host: "localhost:9000"},
		AuthURL:               &url.URL{Scheme: "http", Host: "localhost:9000", Path: "/authorize"},
		TokenURL:              &url.URL{Scheme: "http", Host: "localhost:9000", Path: "/token"},
		JWKSURL:               &url.URL{Scheme: "http", Host: "localhost:9000", Path: "/jwks"},
		EndSessionURL:         &url.URL{Scheme: "http", Host: "localhost:9000", Path: "/session/end"},
		ClientID:              "teacher-workspace",
		RedirectURL:           &url.URL{Scheme: "http", Host: "localhost:3000", Path: "/auth/edupass/callback"},
		PostLogoutRedirectURL: &url.URL{Scheme: "http", Host: "localhost:3000", Path: "/login"},

		AppCode: EdupassAppCodeTW,

		ClientAuthMethod: OAuth2ClientAuthMethodClientSecretPost,
		ClientSecret:     "teacher-workspace-secret",
	}
	cfg.RemoteApps.PostsManifestURL = &url.URL{Scheme: "https", Host: "posts.example.com", Path: "/mf-manifest.json"}
	cfg.RemoteApps.PostsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.posts.example.com"}
	cfg.RemoteApps.PostsBackendSigningKey = "a-string-secret-at-least-256-bits-long"
	cfg.RemoteApps.GroupsManifestURL = &url.URL{Scheme: "https", Host: "groups.example.com", Path: "/mf-manifest.json"}
	cfg.RemoteApps.GroupsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.groups.example.com"}
	cfg.RemoteApps.GroupsBackendSigningKey = "a-string-secret-at-least-256-bits-long"
	cfg.RemoteApps.StudentInsightsManifestURL = &url.URL{Scheme: "https", Host: "student-insights.example.com", Path: "/mf-manifest.json"}
	cfg.RemoteApps.StudentInsightsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.student-insights.example.com"}
	cfg.RemoteApps.StudentInsightsBackendSigningKey = "a-string-secret-at-least-256-bits-long"

	return cfg
}

func TestConfig_Validate(t *testing.T) {
	t.Run("accepts HTTP and HTTPS dev server URLs", func(t *testing.T) {
		for _, scheme := range []string{"http", "https"} {
			t.Run(scheme, func(t *testing.T) {
				cfg := validConfig()
				cfg.DevServerURL = &url.URL{Scheme: scheme, Host: "127.0.0.1:3001"}

				if err := cfg.Validate(); err != nil {
					t.Errorf("want err: nil; got: %v", err)
				}
			})
		}
	})

	t.Run("accepts production pointing at an existing build dir", func(t *testing.T) {
		cfg := validConfig()
		cfg.Env = EnvProduction
		cfg.BuildDir = t.TempDir()

		if err := cfg.Validate(); err != nil {
			t.Errorf("want err: nil; got: %v", err)
		}
	})

	t.Run("accepts a proxy timeout below the write timeout", func(t *testing.T) {
		cfg := validConfig()
		cfg.RemoteApps.ProxyTimeout = cfg.Server.WriteTimeout - time.Second

		if err := cfg.Validate(); err != nil {
			t.Errorf("want err: nil; got: %v", err)
		}
	})

	t.Run("accepts an authenticated absolute TTL equal to the authenticated idle TTL", func(t *testing.T) {
		cfg := validConfig()
		cfg.Session.AuthenticatedAbsoluteTTL = cfg.Session.AuthenticatedIdleTTL

		if err := cfg.Validate(); err != nil {
			t.Errorf("want err: nil; got: %v", err)
		}
	})

	t.Run("rejects invalid values", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			mutate func(*Config)
			want   string
		}{
			{
				name:   "unknown env",
				mutate: func(c *Config) { c.Env = "staging" },
				want:   `TW_ENV must be "development" or "production"; got "staging"`,
			},
			{
				name:   "missing dev server URL",
				mutate: func(c *Config) { c.DevServerURL = nil },
				want:   "TW_DEV_SERVER_URL is required",
			},
			{
				name:   "dev server URL with a non-HTTP scheme",
				mutate: func(c *Config) { c.DevServerURL = &url.URL{Scheme: "ftp", Host: "127.0.0.1:3001"} },
				want:   `TW_DEV_SERVER_URL must use scheme http or https; got "ftp://127.0.0.1:3001"`,
			},
			{
				name:   "dev server URL without a host",
				mutate: func(c *Config) { c.DevServerURL = &url.URL{Scheme: "http"} },
				want:   `TW_DEV_SERVER_URL must include host[:port]; got "http:"`,
			},
			{
				name: "empty build dir in production",
				mutate: func(c *Config) {
					c.Env = EnvProduction
					c.BuildDir = ""
				},
				want: "TW_BUILD_DIR is required",
			},
			{
				name: "nonexistent build dir in production",
				mutate: func(c *Config) {
					c.Env = EnvProduction
					c.BuildDir = "testdata/does-not-exist"
				},
				want: `TW_BUILD_DIR does not exist: "testdata/does-not-exist"`,
			},
			{
				name: "remote manifest URL with a non-HTTP scheme",
				mutate: func(c *Config) {
					c.RemoteApps.PostsManifestURL = &url.URL{Scheme: "ftp", Host: "posts.example.com", Path: "/mf-manifest.json"}
				},
				want: `TW_REMOTE_POSTS_MANIFEST_URL must use scheme http or https; got "ftp://posts.example.com/mf-manifest.json"`,
			},
			{
				name:   "proxy timeout equal to the write timeout",
				mutate: func(c *Config) { c.RemoteApps.ProxyTimeout = c.Server.WriteTimeout },
				want:   "TW_REMOTE_PROXY_TIMEOUT must be < TW_SERVER_WRITE_TIMEOUT (30s); got 30s",
			},
			{
				name:   "proxy timeout above the write timeout",
				mutate: func(c *Config) { c.RemoteApps.ProxyTimeout = c.Server.WriteTimeout + time.Second },
				want:   "TW_REMOTE_PROXY_TIMEOUT must be < TW_SERVER_WRITE_TIMEOUT (30s); got 31s",
			},
			{
				name:   "authenticated absolute TTL below the authenticated idle TTL",
				mutate: func(c *Config) { c.Session.AuthenticatedAbsoluteTTL = c.Session.AuthenticatedIdleTTL - time.Second },
				want:   "TW_SESSION_AUTHENTICATED_ABSOLUTE_TTL must be >= TW_SESSION_AUTHENTICATED_IDLE_TTL (30m0s); got 29m59s",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := validConfig()
				test.mutate(&cfg)

				err := cfg.Validate()

				if err == nil {
					t.Fatal("want err: non-nil; got: nil")
				}
				if !strings.Contains(err.Error(), test.want) {
					t.Errorf("want err: containing %q; got: %q", test.want, err)
				}
			})
		}
	})

	t.Run("rejects the default config", func(t *testing.T) {
		cfg := Default()

		if err := cfg.Validate(); err == nil {
			t.Error("want err: non-nil; got: nil")
		}
	})

	t.Run("skips the dev server URL outside development", func(t *testing.T) {
		cfg := validConfig()
		cfg.Env = EnvProduction
		cfg.BuildDir = t.TempDir()
		cfg.DevServerURL = &url.URL{}

		if err := cfg.Validate(); err != nil {
			t.Errorf("want err: nil; got: %v", err)
		}
	})

	t.Run("skips the build dir outside production", func(t *testing.T) {
		cfg := validConfig()
		cfg.BuildDir = "testdata/does-not-exist"

		if err := cfg.Validate(); err != nil {
			t.Errorf("want err: nil; got: %v", err)
		}
	})

	t.Run("reports multiple invalid fields in one error", func(t *testing.T) {
		cfg := validConfig()
		cfg.Env = "staging"
		cfg.Server.Port = 0
		cfg.Session.Name = ""
		cfg.Edupass.ClientID = ""
		cfg.RemoteApps.PostsManifestURL = &url.URL{Scheme: "ftp", Host: "posts.example.com", Path: "/mf-manifest.json"}

		err := cfg.Validate()

		if err == nil {
			t.Fatal("want err: non-nil; got: nil")
		}
		for _, want := range []string{"TW_ENV", "TW_SERVER_PORT", "TW_SESSION_NAME", "TW_EDUPASS_CLIENT_ID", "TW_REMOTE_POSTS_MANIFEST_URL"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("want err: containing %q; got: %q", want, err)
			}
		}
	})

	t.Run("reports constraints between fields only once every field is valid", func(t *testing.T) {
		cfg := validConfig()
		cfg.Server.WriteTimeout = 0

		err := cfg.Validate()

		if err == nil {
			t.Fatal("want err: non-nil; got: nil")
		}
		if want := "TW_SERVER_WRITE_TIMEOUT must be > 0"; !strings.Contains(err.Error(), want) {
			t.Errorf("want err: containing %q; got: %q", want, err)
		}
		if unwanted := "TW_REMOTE_PROXY_TIMEOUT"; strings.Contains(err.Error(), unwanted) {
			t.Errorf("want err: not containing %q; got: %q", unwanted, err)
		}
	})
}

func TestServerConfig_validate(t *testing.T) {
	t.Run("accepts valid values", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			mutate func(*ServerConfig)
		}{
			{
				name:   "port at the bottom of the range",
				mutate: func(c *ServerConfig) { c.Port = 1 },
			},
			{
				name:   "port at the top of the range",
				mutate: func(c *ServerConfig) { c.Port = 65535 },
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := Default().Server
				test.mutate(&cfg)

				if err := cfg.validate(); err != nil {
					t.Errorf("want err: nil; got: %v", err)
				}
			})
		}
	})

	t.Run("rejects invalid values", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			mutate func(*ServerConfig)
			want   string
		}{
			{
				name:   "port below the range",
				mutate: func(c *ServerConfig) { c.Port = 0 },
				want:   "TW_SERVER_PORT must be 1-65535; got 0",
			},
			{
				name:   "port above the range",
				mutate: func(c *ServerConfig) { c.Port = 65536 },
				want:   "TW_SERVER_PORT must be 1-65535; got 65536",
			},
			{
				name:   "zero read header timeout",
				mutate: func(c *ServerConfig) { c.ReadHeaderTimeout = 0 },
				want:   "TW_SERVER_READ_HEADER_TIMEOUT must be > 0; got 0s",
			},
			{
				name:   "negative read header timeout",
				mutate: func(c *ServerConfig) { c.ReadHeaderTimeout = -time.Second },
				want:   "TW_SERVER_READ_HEADER_TIMEOUT must be > 0; got -1s",
			},
			{
				name:   "zero read timeout",
				mutate: func(c *ServerConfig) { c.ReadTimeout = 0 },
				want:   "TW_SERVER_READ_TIMEOUT must be > 0; got 0s",
			},
			{
				name:   "negative read timeout",
				mutate: func(c *ServerConfig) { c.ReadTimeout = -time.Second },
				want:   "TW_SERVER_READ_TIMEOUT must be > 0; got -1s",
			},
			{
				name:   "zero write timeout",
				mutate: func(c *ServerConfig) { c.WriteTimeout = 0 },
				want:   "TW_SERVER_WRITE_TIMEOUT must be > 0; got 0s",
			},
			{
				name:   "negative write timeout",
				mutate: func(c *ServerConfig) { c.WriteTimeout = -time.Second },
				want:   "TW_SERVER_WRITE_TIMEOUT must be > 0; got -1s",
			},
			{
				name:   "zero idle timeout",
				mutate: func(c *ServerConfig) { c.IdleTimeout = 0 },
				want:   "TW_SERVER_IDLE_TIMEOUT must be > 0; got 0s",
			},
			{
				name:   "negative idle timeout",
				mutate: func(c *ServerConfig) { c.IdleTimeout = -time.Second },
				want:   "TW_SERVER_IDLE_TIMEOUT must be > 0; got -1s",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := Default().Server
				test.mutate(&cfg)

				err := cfg.validate()

				if err == nil {
					t.Fatal("want err: non-nil; got: nil")
				}
				if !strings.Contains(err.Error(), test.want) {
					t.Errorf("want err: containing %q; got: %q", test.want, err)
				}
			})
		}
	})
}

func TestSessionConfig_validate(t *testing.T) {
	t.Run("accepts valid values", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			mutate func(*SessionConfig)
		}{
			{
				name:   "default TTL of exactly 1s",
				mutate: func(c *SessionConfig) { c.DefaultTTL = time.Second },
			},
			{
				name:   "authenticated idle TTL of exactly 1s",
				mutate: func(c *SessionConfig) { c.AuthenticatedIdleTTL = time.Second },
			},
			{
				name:   "authenticated absolute TTL of exactly 1s",
				mutate: func(c *SessionConfig) { c.AuthenticatedAbsoluteTTL = time.Second },
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := Default().Session
				test.mutate(&cfg)

				if err := cfg.validate(); err != nil {
					t.Errorf("want err: nil; got: %v", err)
				}
			})
		}
	})

	t.Run("rejects invalid values", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			mutate func(*SessionConfig)
			want   string
		}{
			{
				name:   "empty name",
				mutate: func(c *SessionConfig) { c.Name = "" },
				want:   "TW_SESSION_NAME is required",
			},
			{
				name:   "name with a space",
				mutate: func(c *SessionConfig) { c.Name = "tw session" },
				want:   `TW_SESSION_NAME must be a valid cookie name; got "tw session"`,
			},
			{
				name:   "name with an equals sign",
				mutate: func(c *SessionConfig) { c.Name = "tw=session" },
				want:   `TW_SESSION_NAME must be a valid cookie name; got "tw=session"`,
			},
			{
				name:   "name with a semicolon",
				mutate: func(c *SessionConfig) { c.Name = "tw;session" },
				want:   `TW_SESSION_NAME must be a valid cookie name; got "tw;session"`,
			},
			{
				name:   "name with the __Host- prefix",
				mutate: func(c *SessionConfig) { c.Name = "__Host-tw_session" },
				want:   `TW_SESSION_NAME must not start with __Host- or __Secure-; got "__Host-tw_session"`,
			},
			{
				name:   "name with the __Secure- prefix",
				mutate: func(c *SessionConfig) { c.Name = "__Secure-tw_session" },
				want:   `TW_SESSION_NAME must not start with __Host- or __Secure-; got "__Secure-tw_session"`,
			},
			{
				name:   "name with a prefix in another case",
				mutate: func(c *SessionConfig) { c.Name = "__host-tw_session" },
				want:   `TW_SESSION_NAME must not start with __Host- or __Secure-; got "__host-tw_session"`,
			},
			{
				name:   "zero default TTL",
				mutate: func(c *SessionConfig) { c.DefaultTTL = 0 },
				want:   "TW_SESSION_DEFAULT_TTL must be at least 1s; got 0s",
			},
			{
				name:   "negative default TTL",
				mutate: func(c *SessionConfig) { c.DefaultTTL = -time.Second },
				want:   "TW_SESSION_DEFAULT_TTL must be at least 1s; got -1s",
			},
			{
				name:   "sub-second default TTL",
				mutate: func(c *SessionConfig) { c.DefaultTTL = 500 * time.Millisecond },
				want:   "TW_SESSION_DEFAULT_TTL must be at least 1s; got 500ms",
			},
			{
				name:   "zero authenticated idle TTL",
				mutate: func(c *SessionConfig) { c.AuthenticatedIdleTTL = 0 },
				want:   "TW_SESSION_AUTHENTICATED_IDLE_TTL must be at least 1s; got 0s",
			},
			{
				name:   "negative authenticated idle TTL",
				mutate: func(c *SessionConfig) { c.AuthenticatedIdleTTL = -time.Second },
				want:   "TW_SESSION_AUTHENTICATED_IDLE_TTL must be at least 1s; got -1s",
			},
			{
				name:   "sub-second authenticated idle TTL",
				mutate: func(c *SessionConfig) { c.AuthenticatedIdleTTL = 500 * time.Millisecond },
				want:   "TW_SESSION_AUTHENTICATED_IDLE_TTL must be at least 1s; got 500ms",
			},
			{
				name:   "zero authenticated absolute TTL",
				mutate: func(c *SessionConfig) { c.AuthenticatedAbsoluteTTL = 0 },
				want:   "TW_SESSION_AUTHENTICATED_ABSOLUTE_TTL must be at least 1s; got 0s",
			},
			{
				name:   "negative authenticated absolute TTL",
				mutate: func(c *SessionConfig) { c.AuthenticatedAbsoluteTTL = -time.Second },
				want:   "TW_SESSION_AUTHENTICATED_ABSOLUTE_TTL must be at least 1s; got -1s",
			},
			{
				name:   "sub-second authenticated absolute TTL",
				mutate: func(c *SessionConfig) { c.AuthenticatedAbsoluteTTL = 500 * time.Millisecond },
				want:   "TW_SESSION_AUTHENTICATED_ABSOLUTE_TTL must be at least 1s; got 500ms",
			},
			{
				name:   "unknown store provider",
				mutate: func(c *SessionConfig) { c.StoreProvider = "postgres" },
				want:   `TW_SESSION_STORE_PROVIDER must be "memory" or "valkey"; got "postgres"`,
			},
			{
				name: "valkey provider without a URL",
				mutate: func(c *SessionConfig) {
					c.StoreProvider = SessionStoreProviderValkey
					c.Valkey.URL = nil
				},
				want: "TW_SESSION_VALKEY_URL is required",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := Default().Session
				test.mutate(&cfg)

				err := cfg.validate()

				if err == nil {
					t.Fatal("want err: non-nil; got: nil")
				}
				if !strings.Contains(err.Error(), test.want) {
					t.Errorf("want err: containing %q; got: %q", test.want, err)
				}
			})
		}
	})

	t.Run("validates the valkey settings when the provider is valkey", func(t *testing.T) {
		cfg := Default().Session
		cfg.StoreProvider = SessionStoreProviderValkey
		cfg.Valkey.Prefix = ""

		err := cfg.validate()

		if err == nil {
			t.Fatal("want err: non-nil; got: nil")
		}
		if want := "TW_SESSION_VALKEY_PREFIX is required"; !strings.Contains(err.Error(), want) {
			t.Errorf("want err: containing %q; got: %q", want, err)
		}
	})

	t.Run("skips the valkey settings when the provider is memory", func(t *testing.T) {
		cfg := Default().Session
		cfg.Valkey.URL = &url.URL{Scheme: "nonsense"}
		cfg.Valkey.Prefix = ""

		if err := cfg.validate(); err != nil {
			t.Errorf("want err: nil; got: %v", err)
		}
	})
}

func TestSessionValkeyConfig_validate(t *testing.T) {
	t.Run("accepts the platform URL format", func(t *testing.T) {
		cfg := Default().Session.Valkey
		cfg.URL = &url.URL{
			Scheme:   "valkey",
			Host:     "cache.example.com:6379",
			Path:     "/0",
			RawQuery: "tls=true",
		}

		if err := cfg.validate(); err != nil {
			t.Errorf("want err: nil; got: %v", err)
		}
	})

	t.Run("accepts a URL without credentials or TLS", func(t *testing.T) {
		cfg := Default().Session.Valkey
		cfg.URL = &url.URL{Scheme: "valkey", Host: "127.0.0.1:6379"}

		if err := cfg.validate(); err != nil {
			t.Errorf("want err: nil; got: %v", err)
		}
	})

	t.Run("rejects invalid values", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			mutate func(*SessionValkeyConfig)
			want   string
		}{
			{
				name:   "missing URL",
				mutate: func(c *SessionValkeyConfig) { c.URL = nil },
				want:   "TW_SESSION_VALKEY_URL is required",
			},
			{
				name:   "URL with a non-valkey scheme",
				mutate: func(c *SessionValkeyConfig) { c.URL.Scheme = "rediss" },
				want:   `TW_SESSION_VALKEY_URL must use scheme "valkey"; got "rediss"`,
			},
			{
				name:   "URL without a port",
				mutate: func(c *SessionValkeyConfig) { c.URL.Host = "cache.example.com" },
				want:   "TW_SESSION_VALKEY_URL must include a port",
			},
			{
				name:   "URL without a hostname",
				mutate: func(c *SessionValkeyConfig) { c.URL.Host = "" },
				want:   "TW_SESSION_VALKEY_URL must include a hostname",
			},
			{
				name:   "URL with a non-boolean TLS value",
				mutate: func(c *SessionValkeyConfig) { c.URL.RawQuery = "tls=1" },
				want:   `TW_SESSION_VALKEY_URL "tls" must be "true" or "false"; got "1"`,
			},
			{
				name:   "empty key prefix",
				mutate: func(c *SessionValkeyConfig) { c.Prefix = "" },
				want:   "TW_SESSION_VALKEY_PREFIX is required",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := Default().Session.Valkey
				cfg.URL = &url.URL{
					Scheme:   "valkey",
					Host:     "cache.example.com:6379",
					Path:     "/0",
					RawQuery: "tls=true",
				}
				test.mutate(&cfg)

				err := cfg.validate()

				if err == nil {
					t.Fatal("want err: non-nil; got: nil")
				}
				if !strings.Contains(err.Error(), test.want) {
					t.Errorf("want err: containing %q; got: %q", test.want, err)
				}
			})
		}
	})

	t.Run("keeps credentials out of the error", func(t *testing.T) {
		// The validation error is logged at startup, so a malformed URL must not
		// carry the password into the logs with it.
		cfg := Default().Session.Valkey
		cfg.URL = &url.URL{Scheme: "valkey", Host: "cache.example.com"}
		cfg.URL.User = url.UserPassword("someone", "s3cret")

		err := cfg.validate()

		if err == nil {
			t.Fatal("want err: non-nil; got: nil")
		}
		if strings.Contains(err.Error(), "s3cret") {
			t.Errorf("want err: without the password; got: %q", err)
		}
	})
}

func TestEdupassConfig_validate(t *testing.T) {
	t.Run("accepts HTTP and HTTPS URLs", func(t *testing.T) {
		for _, scheme := range []string{"http", "https"} {
			t.Run(scheme, func(t *testing.T) {
				cfg := validConfig().Edupass
				cfg.IssuerURL = &url.URL{Scheme: scheme, Host: "localhost:9000"}
				cfg.AuthURL = &url.URL{Scheme: scheme, Host: "localhost:9000", Path: "/authorize"}
				cfg.TokenURL = &url.URL{Scheme: scheme, Host: "localhost:9000", Path: "/token"}
				cfg.JWKSURL = &url.URL{Scheme: scheme, Host: "localhost:9000", Path: "/jwks"}
				cfg.RedirectURL = &url.URL{Scheme: scheme, Host: "localhost:3000", Path: "/auth/edupass/callback"}
				cfg.EndSessionURL = &url.URL{Scheme: scheme, Host: "localhost:9000", Path: "/session/end"}
				cfg.PostLogoutRedirectURL = &url.URL{Scheme: scheme, Host: "localhost:3000", Path: "/login"}

				if err := cfg.validate(); err != nil {
					t.Errorf("want err: nil; got: %v", err)
				}
			})
		}
	})

	t.Run("accepts the production and pre-prod app codes", func(t *testing.T) {
		for _, appCode := range []EdupassAppCode{EdupassAppCodeTW, EdupassAppCodeTWSTG} {
			t.Run(string(appCode), func(t *testing.T) {
				cfg := validConfig().Edupass
				cfg.AppCode = appCode

				if err := cfg.validate(); err != nil {
					t.Errorf("want err: nil; got: %v", err)
				}
			})
		}
	})

	t.Run("rejects invalid values", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			mutate func(*EdupassConfig)
			want   string
		}{
			{
				name:   "missing issuer URL",
				mutate: func(c *EdupassConfig) { c.IssuerURL = nil },
				want:   "TW_EDUPASS_ISSUER_URL is required",
			},
			{
				name:   "issuer URL with a non-HTTP scheme",
				mutate: func(c *EdupassConfig) { c.IssuerURL = &url.URL{Scheme: "ftp", Host: "localhost:9000"} },
				want:   "TW_EDUPASS_ISSUER_URL must use scheme http or https",
			},
			{
				name:   "issuer URL without a host",
				mutate: func(c *EdupassConfig) { c.IssuerURL = &url.URL{Scheme: "http"} },
				want:   "TW_EDUPASS_ISSUER_URL must include host",
			},
			{
				name:   "missing auth URL",
				mutate: func(c *EdupassConfig) { c.AuthURL = nil },
				want:   "TW_EDUPASS_AUTH_URL is required",
			},
			{
				name:   "auth URL with a non-HTTP scheme",
				mutate: func(c *EdupassConfig) { c.AuthURL = &url.URL{Scheme: "ftp", Host: "localhost:9000"} },
				want:   "TW_EDUPASS_AUTH_URL must use scheme http or https",
			},
			{
				name:   "auth URL without a host",
				mutate: func(c *EdupassConfig) { c.AuthURL = &url.URL{Scheme: "http"} },
				want:   "TW_EDUPASS_AUTH_URL must include host",
			},
			{
				name:   "missing token URL",
				mutate: func(c *EdupassConfig) { c.TokenURL = nil },
				want:   "TW_EDUPASS_TOKEN_URL is required",
			},
			{
				name:   "token URL with a non-HTTP scheme",
				mutate: func(c *EdupassConfig) { c.TokenURL = &url.URL{Scheme: "ftp", Host: "localhost:9000"} },
				want:   "TW_EDUPASS_TOKEN_URL must use scheme http or https",
			},
			{
				name:   "token URL without a host",
				mutate: func(c *EdupassConfig) { c.TokenURL = &url.URL{Scheme: "http"} },
				want:   "TW_EDUPASS_TOKEN_URL must include host",
			},
			{
				name:   "missing JWKS URI",
				mutate: func(c *EdupassConfig) { c.JWKSURL = nil },
				want:   "TW_EDUPASS_JWKS_URL is required",
			},
			{
				name:   "JWKS URI with a non-HTTP scheme",
				mutate: func(c *EdupassConfig) { c.JWKSURL = &url.URL{Scheme: "ftp", Host: "localhost:9000"} },
				want:   "TW_EDUPASS_JWKS_URL must use scheme http or https",
			},
			{
				name:   "JWKS URI without a host",
				mutate: func(c *EdupassConfig) { c.JWKSURL = &url.URL{Scheme: "http"} },
				want:   "TW_EDUPASS_JWKS_URL must include host",
			},
			{
				name:   "empty client ID",
				mutate: func(c *EdupassConfig) { c.ClientID = "" },
				want:   "TW_EDUPASS_CLIENT_ID is required",
			},
			{
				name:   "missing redirect URL",
				mutate: func(c *EdupassConfig) { c.RedirectURL = nil },
				want:   "TW_EDUPASS_REDIRECT_URL is required",
			},
			{
				name:   "redirect URL with a non-HTTP scheme",
				mutate: func(c *EdupassConfig) { c.RedirectURL = &url.URL{Scheme: "ftp", Host: "localhost:3000"} },
				want:   "TW_EDUPASS_REDIRECT_URL must use scheme http or https",
			},
			{
				name:   "redirect URL without a host",
				mutate: func(c *EdupassConfig) { c.RedirectURL = &url.URL{Scheme: "http"} },
				want:   "TW_EDUPASS_REDIRECT_URL must include host",
			},
			{
				name:   "missing end-session URL",
				mutate: func(c *EdupassConfig) { c.EndSessionURL = nil },
				want:   "TW_EDUPASS_END_SESSION_URL is required",
			},
			{
				name:   "end-session URL with a non-HTTP scheme",
				mutate: func(c *EdupassConfig) { c.EndSessionURL = &url.URL{Scheme: "ftp", Host: "localhost:9000"} },
				want:   "TW_EDUPASS_END_SESSION_URL must use scheme http or https",
			},
			{
				name:   "end-session URL without a host",
				mutate: func(c *EdupassConfig) { c.EndSessionURL = &url.URL{Scheme: "http"} },
				want:   "TW_EDUPASS_END_SESSION_URL must include host",
			},
			{
				name:   "missing post-logout redirect URL",
				mutate: func(c *EdupassConfig) { c.PostLogoutRedirectURL = nil },
				want:   "TW_EDUPASS_POST_LOGOUT_REDIRECT_URL is required",
			},
			{
				name:   "post-logout redirect URL with a non-HTTP scheme",
				mutate: func(c *EdupassConfig) { c.PostLogoutRedirectURL = &url.URL{Scheme: "ftp", Host: "localhost:3000"} },
				want:   "TW_EDUPASS_POST_LOGOUT_REDIRECT_URL must use scheme http or https",
			},
			{
				name:   "post-logout redirect URL without a host",
				mutate: func(c *EdupassConfig) { c.PostLogoutRedirectURL = &url.URL{Scheme: "http"} },
				want:   "TW_EDUPASS_POST_LOGOUT_REDIRECT_URL must include host",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := validConfig().Edupass
				test.mutate(&cfg)

				err := cfg.validate()

				if err == nil {
					t.Fatal("want err: non-nil; got: nil")
				}
				if !strings.Contains(err.Error(), test.want) {
					t.Errorf("want err: containing %q; got: %q", test.want, err)
				}
			})
		}
	})

	t.Run("rejects an unknown client auth method", func(t *testing.T) {
		cfg := validConfig().Edupass
		cfg.ClientAuthMethod = "client_secret_basic"

		err := cfg.validate()

		if err == nil {
			t.Fatal("want err: non-nil; got: nil")
		}
		if want := `TW_EDUPASS_CLIENT_AUTH_METHOD must be "client_secret_post" or "private_key_jwt"; got "client_secret_basic"`; !strings.Contains(err.Error(), want) {
			t.Errorf("want err: containing %q; got: %q", want, err)
		}
	})

	t.Run("rejects an unknown app code", func(t *testing.T) {
		cfg := validConfig().Edupass
		cfg.AppCode = "TWUAT"

		err := cfg.validate()

		if err == nil {
			t.Fatal("want err: non-nil; got: nil")
		}
		if want := `TW_EDUPASS_APP_CODE must be "TW" or "TWSTG"; got "TWUAT"`; !strings.Contains(err.Error(), want) {
			t.Errorf("want err: containing %q; got: %q", want, err)
		}
	})

	t.Run("accepts mock account forwarding to a mock-edupass auth URL", func(t *testing.T) {
		for _, test := range []struct {
			name    string
			authURL *url.URL
		}{
			{name: "on localhost", authURL: &url.URL{Scheme: "http", Host: "localhost:9000", Path: "/authorize"}},
			{name: "on 127.0.0.1", authURL: &url.URL{Scheme: "http", Host: "127.0.0.1:9000", Path: "/authorize"}},
			{name: "on ::1", authURL: &url.URL{Scheme: "http", Host: "[::1]:9000", Path: "/authorize"}},
			{name: "on the dev mock-edupass", authURL: &url.URL{Scheme: "https", Host: "dev-mock-edupass.edutech.works", Path: "/authorize"}},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := validConfig().Edupass
				cfg.ForwardMockAccount = true
				cfg.AuthURL = test.authURL

				if err := cfg.validate(); err != nil {
					t.Errorf("want err: nil; got: %v", err)
				}
			})
		}
	})

	t.Run("rejects mock account forwarding to any other auth URL", func(t *testing.T) {
		for _, test := range []struct {
			name    string
			authURL *url.URL
		}{
			{name: "on the real Edupass", authURL: &url.URL{Scheme: "https", Host: "login.microsoftonline.com", Path: "/tenant-id/oauth2/v2.0/authorize"}},
			{name: "on a host that only starts with a mock-edupass host", authURL: &url.URL{Scheme: "https", Host: "dev-mock-edupass.edutech.works.example.com", Path: "/authorize"}},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := validConfig().Edupass
				cfg.ForwardMockAccount = true
				cfg.AuthURL = test.authURL

				err := cfg.validate()

				if err == nil {
					t.Fatal("want err: non-nil; got: nil")
				}
				if want := "TW_EDUPASS_FORWARD_MOCK_ACCOUNT must be off unless TW_EDUPASS_AUTH_URL is on a mock-edupass host"; !strings.Contains(err.Error(), want) {
					t.Errorf("want err: containing %q; got: %q", want, err)
				}
			})
		}
	})

	t.Run("accepts the real Edupass auth URL when mock account forwarding is off", func(t *testing.T) {
		cfg := validConfig().Edupass
		cfg.AuthURL = &url.URL{Scheme: "https", Host: "login.microsoftonline.com", Path: "/tenant-id/oauth2/v2.0/authorize"}

		if err := cfg.validate(); err != nil {
			t.Errorf("want err: nil; got: %v", err)
		}
	})

	t.Run("client_secret_post", func(t *testing.T) {
		t.Run("rejects a client secret set both ways", func(t *testing.T) {
			cfg := validConfig().Edupass
			cfg.ClientSecretFile = "/run/secrets/client-secret"

			err := cfg.validate()

			if err == nil {
				t.Fatal("want err: non-nil; got: nil")
			}
			if want := "TW_EDUPASS_CLIENT_SECRET and TW_EDUPASS_CLIENT_SECRET_FILE are both set; set only one"; !strings.HasPrefix(err.Error(), want) {
				t.Errorf("want err: starting with %q; got: %q", want, err)
			}
		})

		t.Run("rejects a missing client secret", func(t *testing.T) {
			cfg := validConfig().Edupass
			cfg.ClientSecret = ""

			err := cfg.validate()

			if err == nil {
				t.Fatal("want err: non-nil; got: nil")
			}
			if want := "TW_EDUPASS_CLIENT_SECRET or TW_EDUPASS_CLIENT_SECRET_FILE is required for client_secret_post"; !strings.HasPrefix(err.Error(), want) {
				t.Errorf("want err: starting with %q; got: %q", want, err)
			}
		})

		t.Run("returns the client secret", func(t *testing.T) {
			clientSecretFilePath := filepath.Join(t.TempDir(), "client-secret")
			if err := os.WriteFile(clientSecretFilePath, []byte("test-secret"), 0o600); err != nil {
				t.Fatalf("os.WriteFile: %v", err)
			}
			clientSecretFileWithLFPath := filepath.Join(t.TempDir(), "client-secret-lf")
			if err := os.WriteFile(clientSecretFileWithLFPath, []byte("test-secret\n"), 0o600); err != nil {
				t.Fatalf("os.WriteFile: %v", err)
			}
			clientSecretFileWithCRLFPath := filepath.Join(t.TempDir(), "client-secret-crlf")
			if err := os.WriteFile(clientSecretFileWithCRLFPath, []byte("test-secret\r\n"), 0o600); err != nil {
				t.Fatalf("os.WriteFile: %v", err)
			}

			for _, test := range []struct {
				name             string
				clientSecret     string
				clientSecretFile string
				want             string
			}{
				{name: "from the value", clientSecret: "test-secret", want: "test-secret"},
				{name: "from a file", clientSecretFile: clientSecretFilePath, want: "test-secret"},
				{name: "from a file ending in LF", clientSecretFile: clientSecretFileWithLFPath, want: "test-secret"},
				{name: "from a file ending in CRLF", clientSecretFile: clientSecretFileWithCRLFPath, want: "test-secret"},
			} {
				t.Run(test.name, func(t *testing.T) {
					cfg := validConfig().Edupass
					cfg.ClientSecret, cfg.ClientSecretFile = test.clientSecret, test.clientSecretFile

					if err := cfg.validate(); err != nil {
						t.Fatalf("want err: nil; got: %v", err)
					}
					if want, got := test.want, cfg.ClientCredentials.Secret; want != got {
						t.Errorf("want: %q; got: %q", want, got)
					}
				})
			}
		})

		t.Run("rejects an unusable client secret file", func(t *testing.T) {
			missingFilePath := filepath.Join(t.TempDir(), "missing")
			emptyClientSecretFilePath := filepath.Join(t.TempDir(), "empty-client-secret")
			if err := os.WriteFile(emptyClientSecretFilePath, []byte("\n"), 0o600); err != nil {
				t.Fatalf("os.WriteFile: %v", err)
			}

			for _, test := range []struct {
				name             string
				clientSecretFile string
				want             string
			}{
				{name: "unreadable file", clientSecretFile: missingFilePath, want: "TW_EDUPASS_CLIENT_SECRET_FILE: open " + missingFilePath + ": no such file or directory"},
				{name: "empty file", clientSecretFile: emptyClientSecretFilePath, want: "TW_EDUPASS_CLIENT_SECRET_FILE: "},
			} {
				t.Run(test.name, func(t *testing.T) {
					cfg := validConfig().Edupass
					cfg.ClientSecret, cfg.ClientSecretFile = "", test.clientSecretFile

					err := cfg.validate()

					if err == nil {
						t.Fatal("want err: non-nil; got: nil")
					}
					if !strings.HasPrefix(err.Error(), test.want) {
						t.Errorf("want err: starting with %q; got: %q", test.want, err)
					}
				})
			}
		})
	})

	t.Run("private_key_jwt", func(t *testing.T) {
		clientPrivateKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa.GenerateKey: %v", err)
		}
		clientPrivateKeyDER, err := x509.MarshalPKCS8PrivateKey(clientPrivateKey)
		if err != nil {
			t.Fatalf("x509.MarshalPKCS8PrivateKey: %v", err)
		}
		var clientPrivateKeyPEMBuffer bytes.Buffer
		if err := pem.Encode(&clientPrivateKeyPEMBuffer, &pem.Block{Type: "PRIVATE KEY", Bytes: clientPrivateKeyDER}); err != nil {
			t.Fatalf("pem.Encode: %v", err)
		}
		clientPrivateKeyPEM := clientPrivateKeyPEMBuffer.String()
		clientCertificateTemplate := &x509.Certificate{
			SerialNumber: big.NewInt(1),
			Subject:      pkix.Name{CommonName: "teacher-workspace"},
			NotBefore:    time.Now().Add(-time.Hour),
			NotAfter:     time.Now().Add(time.Hour),
		}
		clientCertificateDER, err := x509.CreateCertificate(rand.Reader, clientCertificateTemplate, clientCertificateTemplate, &clientPrivateKey.PublicKey, clientPrivateKey)
		if err != nil {
			t.Fatalf("x509.CreateCertificate: %v", err)
		}
		var clientCertificatePEMBuffer bytes.Buffer
		if err := pem.Encode(&clientCertificatePEMBuffer, &pem.Block{Type: "CERTIFICATE", Bytes: clientCertificateDER}); err != nil {
			t.Fatalf("pem.Encode: %v", err)
		}
		clientCertificatePEM := clientCertificatePEMBuffer.String()

		t.Run("rejects a private key set both ways", func(t *testing.T) {
			cfg := validConfig().Edupass
			cfg.ClientAuthMethod = OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.ClientSecret = ""
			cfg.ClientPrivateKey = clientPrivateKeyPEM
			cfg.ClientPrivateKeyFile = "/run/secrets/client.key"
			cfg.ClientCertificate = clientCertificatePEM

			err := cfg.validate()

			if err == nil {
				t.Fatal("want err: non-nil; got: nil")
			}
			if want := "TW_EDUPASS_CLIENT_PRIVATE_KEY and TW_EDUPASS_CLIENT_PRIVATE_KEY_FILE are both set; set only one"; !strings.HasPrefix(err.Error(), want) {
				t.Errorf("want err: starting with %q; got: %q", want, err)
			}
		})

		t.Run("rejects a missing private key", func(t *testing.T) {
			cfg := validConfig().Edupass
			cfg.ClientAuthMethod = OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.ClientSecret = ""
			cfg.ClientCertificate = clientCertificatePEM

			err := cfg.validate()

			if err == nil {
				t.Fatal("want err: non-nil; got: nil")
			}
			if want := "TW_EDUPASS_CLIENT_PRIVATE_KEY or TW_EDUPASS_CLIENT_PRIVATE_KEY_FILE is required for private_key_jwt"; !strings.HasPrefix(err.Error(), want) {
				t.Errorf("want err: starting with %q; got: %q", want, err)
			}
		})

		t.Run("rejects a certificate set both ways", func(t *testing.T) {
			cfg := validConfig().Edupass
			cfg.ClientAuthMethod = OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.ClientSecret = ""
			cfg.ClientPrivateKey = clientPrivateKeyPEM
			cfg.ClientCertificate = clientCertificatePEM
			cfg.ClientCertificateFile = "/run/secrets/client.crt"

			err := cfg.validate()

			if err == nil {
				t.Fatal("want err: non-nil; got: nil")
			}
			if want := "TW_EDUPASS_CLIENT_CERTIFICATE and TW_EDUPASS_CLIENT_CERTIFICATE_FILE are both set; set only one"; !strings.HasPrefix(err.Error(), want) {
				t.Errorf("want err: starting with %q; got: %q", want, err)
			}
		})

		t.Run("rejects a missing certificate", func(t *testing.T) {
			cfg := validConfig().Edupass
			cfg.ClientAuthMethod = OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.ClientSecret = ""
			cfg.ClientPrivateKey = clientPrivateKeyPEM

			err := cfg.validate()

			if err == nil {
				t.Fatal("want err: non-nil; got: nil")
			}
			if want := "TW_EDUPASS_CLIENT_CERTIFICATE or TW_EDUPASS_CLIENT_CERTIFICATE_FILE is required for private_key_jwt"; !strings.HasPrefix(err.Error(), want) {
				t.Errorf("want err: starting with %q; got: %q", want, err)
			}
		})

		t.Run("returns the private key and certificate thumbprint", func(t *testing.T) {
			clientPrivateKeyFileWithLFPath := filepath.Join(t.TempDir(), "client.key")
			if err := os.WriteFile(clientPrivateKeyFileWithLFPath, []byte(clientPrivateKeyPEM+"\n"), 0o600); err != nil {
				t.Fatalf("os.WriteFile: %v", err)
			}
			clientCertificateFileWithLFPath := filepath.Join(t.TempDir(), "client.crt")
			if err := os.WriteFile(clientCertificateFileWithLFPath, []byte(clientCertificatePEM+"\n"), 0o600); err != nil {
				t.Fatalf("os.WriteFile: %v", err)
			}
			clientCertificateThumbprint := sha256.Sum256(clientCertificateDER)

			for _, test := range []struct {
				name                      string
				clientPrivateKey          string
				clientPrivateKeyFile      string
				clientCertificate         string
				clientCertificateFile     string
				wantCertificateThumbprint string
			}{
				{
					name:                      "from values",
					clientPrivateKey:          clientPrivateKeyPEM,
					clientCertificate:         clientCertificatePEM,
					wantCertificateThumbprint: base64.RawURLEncoding.EncodeToString(clientCertificateThumbprint[:]),
				},
				{
					name:                      "from files ending in LF",
					clientPrivateKeyFile:      clientPrivateKeyFileWithLFPath,
					clientCertificateFile:     clientCertificateFileWithLFPath,
					wantCertificateThumbprint: base64.RawURLEncoding.EncodeToString(clientCertificateThumbprint[:]),
				},
			} {
				t.Run(test.name, func(t *testing.T) {
					cfg := validConfig().Edupass
					cfg.ClientAuthMethod = OAuth2ClientAuthMethodPrivateKeyJWT
					cfg.ClientSecret = ""
					cfg.ClientPrivateKey, cfg.ClientPrivateKeyFile = test.clientPrivateKey, test.clientPrivateKeyFile
					cfg.ClientCertificate, cfg.ClientCertificateFile = test.clientCertificate, test.clientCertificateFile

					if err := cfg.validate(); err != nil {
						t.Fatalf("want err: nil; got: %v", err)
					}
					if got := clientPrivateKey.Equal(cfg.ClientCredentials.Key); !got {
						t.Error("want: true; got: false")
					}
					if want, got := test.wantCertificateThumbprint, cfg.ClientCredentials.CertificateThumbprint; want != got {
						t.Errorf("want: %q; got: %q", want, got)
					}
				})
			}
		})

		t.Run("rejects an unusable private key", func(t *testing.T) {
			missingFilePath := filepath.Join(t.TempDir(), "missing")
			var pkcs1PrivateKeyPEMBuffer bytes.Buffer
			if err := pem.Encode(&pkcs1PrivateKeyPEMBuffer, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(clientPrivateKey)}); err != nil {
				t.Fatalf("pem.Encode: %v", err)
			}
			pkcs1PrivateKeyPEM := pkcs1PrivateKeyPEMBuffer.String()
			ecdsaPrivateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			if err != nil {
				t.Fatalf("ecdsa.GenerateKey: %v", err)
			}
			ecdsaPrivateKeyDER, err := x509.MarshalPKCS8PrivateKey(ecdsaPrivateKey)
			if err != nil {
				t.Fatalf("x509.MarshalPKCS8PrivateKey: %v", err)
			}
			var ecdsaPrivateKeyPEMBuffer bytes.Buffer
			if err := pem.Encode(&ecdsaPrivateKeyPEMBuffer, &pem.Block{Type: "PRIVATE KEY", Bytes: ecdsaPrivateKeyDER}); err != nil {
				t.Fatalf("pem.Encode: %v", err)
			}
			ecdsaPrivateKeyPEM := ecdsaPrivateKeyPEMBuffer.String()
			rsa1024PrivateKey, err := rsa.GenerateKey(rand.Reader, 1024)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}
			rsa1024PrivateKeyDER, err := x509.MarshalPKCS8PrivateKey(rsa1024PrivateKey)
			if err != nil {
				t.Fatalf("x509.MarshalPKCS8PrivateKey: %v", err)
			}
			var rsa1024PrivateKeyPEMBuffer bytes.Buffer
			if err := pem.Encode(&rsa1024PrivateKeyPEMBuffer, &pem.Block{Type: "PRIVATE KEY", Bytes: rsa1024PrivateKeyDER}); err != nil {
				t.Fatalf("pem.Encode: %v", err)
			}
			rsa1024PrivateKeyPEM := rsa1024PrivateKeyPEMBuffer.String()
			notPEMFilePath := filepath.Join(t.TempDir(), "client.key")
			if err := os.WriteFile(notPEMFilePath, []byte("not a key"), 0o600); err != nil {
				t.Fatalf("os.WriteFile: %v", err)
			}

			for _, test := range []struct {
				name                 string
				clientPrivateKey     string
				clientPrivateKeyFile string
				want                 string
			}{
				{name: "unreadable file", clientPrivateKeyFile: missingFilePath, want: "TW_EDUPASS_CLIENT_PRIVATE_KEY_FILE: open " + missingFilePath + ": no such file or directory"},
				{name: "not PEM", clientPrivateKey: "not a key", want: "TW_EDUPASS_CLIENT_PRIVATE_KEY: not PEM"},
				{name: "file not PEM", clientPrivateKeyFile: notPEMFilePath, want: "TW_EDUPASS_CLIENT_PRIVATE_KEY_FILE: not PEM"},
				{name: "PKCS#1", clientPrivateKey: pkcs1PrivateKeyPEM, want: "TW_EDUPASS_CLIENT_PRIVATE_KEY: not PKCS#8"},
				{name: "certificate instead of a key", clientPrivateKey: clientCertificatePEM, want: "TW_EDUPASS_CLIENT_PRIVATE_KEY: not PKCS#8"},
				{name: "not RSA", clientPrivateKey: ecdsaPrivateKeyPEM, want: "TW_EDUPASS_CLIENT_PRIVATE_KEY: not RSA, got *ecdsa.PrivateKey"},
				{name: "under 2048 bits", clientPrivateKey: rsa1024PrivateKeyPEM, want: "TW_EDUPASS_CLIENT_PRIVATE_KEY: 1024 bits, want at least 2048"},
			} {
				t.Run(test.name, func(t *testing.T) {
					cfg := validConfig().Edupass
					cfg.ClientAuthMethod = OAuth2ClientAuthMethodPrivateKeyJWT
					cfg.ClientSecret = ""
					cfg.ClientPrivateKey, cfg.ClientPrivateKeyFile = test.clientPrivateKey, test.clientPrivateKeyFile
					cfg.ClientCertificate = clientCertificatePEM

					err := cfg.validate()

					if err == nil {
						t.Fatal("want err: non-nil; got: nil")
					}
					if !strings.HasPrefix(err.Error(), test.want) {
						t.Errorf("want err: starting with %q; got: %q", test.want, err)
					}
				})
			}
		})

		t.Run("rejects an unusable certificate", func(t *testing.T) {
			missingFilePath := filepath.Join(t.TempDir(), "missing")
			otherPrivateKey, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatalf("rsa.GenerateKey: %v", err)
			}
			otherCertificateDER, err := x509.CreateCertificate(rand.Reader, clientCertificateTemplate, clientCertificateTemplate, &otherPrivateKey.PublicKey, otherPrivateKey)
			if err != nil {
				t.Fatalf("x509.CreateCertificate: %v", err)
			}
			var otherCertificatePEMBuffer bytes.Buffer
			if err := pem.Encode(&otherCertificatePEMBuffer, &pem.Block{Type: "CERTIFICATE", Bytes: otherCertificateDER}); err != nil {
				t.Fatalf("pem.Encode: %v", err)
			}
			otherCertificatePEM := otherCertificatePEMBuffer.String()
			expiredCertificateTemplate := &x509.Certificate{
				SerialNumber: big.NewInt(2),
				Subject:      pkix.Name{CommonName: "teacher-workspace"},
				NotBefore:    time.Now().Add(-2 * time.Hour),
				NotAfter:     time.Now().Add(-time.Hour),
			}
			expiredCertificateDER, err := x509.CreateCertificate(rand.Reader, expiredCertificateTemplate, expiredCertificateTemplate, &clientPrivateKey.PublicKey, clientPrivateKey)
			if err != nil {
				t.Fatalf("x509.CreateCertificate: %v", err)
			}
			var expiredCertificatePEMBuffer bytes.Buffer
			if err := pem.Encode(&expiredCertificatePEMBuffer, &pem.Block{Type: "CERTIFICATE", Bytes: expiredCertificateDER}); err != nil {
				t.Fatalf("pem.Encode: %v", err)
			}
			expiredCertificatePEM := expiredCertificatePEMBuffer.String()
			notPEMFilePath := filepath.Join(t.TempDir(), "client.crt")
			if err := os.WriteFile(notPEMFilePath, []byte("not a certificate"), 0o600); err != nil {
				t.Fatalf("os.WriteFile: %v", err)
			}

			for _, test := range []struct {
				name                  string
				clientCertificate     string
				clientCertificateFile string
				want                  string
			}{
				{name: "unreadable file", clientCertificateFile: missingFilePath, want: "TW_EDUPASS_CLIENT_CERTIFICATE_FILE: open " + missingFilePath + ": no such file or directory"},
				{name: "not PEM", clientCertificate: "not a certificate", want: "TW_EDUPASS_CLIENT_CERTIFICATE: not PEM"},
				{name: "file not PEM", clientCertificateFile: notPEMFilePath, want: "TW_EDUPASS_CLIENT_CERTIFICATE_FILE: not PEM"},
				{name: "holding a private key", clientCertificate: clientPrivateKeyPEM, want: "TW_EDUPASS_CLIENT_CERTIFICATE: not X.509"},
				{name: "expired", clientCertificate: expiredCertificatePEM, want: "TW_EDUPASS_CLIENT_CERTIFICATE: expired at"},
				{name: "for another key", clientCertificate: otherCertificatePEM, want: "TW_EDUPASS_CLIENT_CERTIFICATE does not match TW_EDUPASS_CLIENT_PRIVATE_KEY"},
			} {
				t.Run(test.name, func(t *testing.T) {
					cfg := validConfig().Edupass
					cfg.ClientAuthMethod = OAuth2ClientAuthMethodPrivateKeyJWT
					cfg.ClientSecret = ""
					cfg.ClientPrivateKey = clientPrivateKeyPEM
					cfg.ClientCertificate, cfg.ClientCertificateFile = test.clientCertificate, test.clientCertificateFile

					err := cfg.validate()

					if err == nil {
						t.Fatal("want err: non-nil; got: nil")
					}
					if !strings.HasPrefix(err.Error(), test.want) {
						t.Errorf("want err: starting with %q; got: %q", test.want, err)
					}
				})
			}
		})

		t.Run("omits the private key from the error", func(t *testing.T) {
			var pkcs1PrivateKeyPEMBuffer bytes.Buffer
			if err := pem.Encode(&pkcs1PrivateKeyPEMBuffer, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(clientPrivateKey)}); err != nil {
				t.Fatalf("pem.Encode: %v", err)
			}
			pkcs1PrivateKeyPEM := pkcs1PrivateKeyPEMBuffer.String()
			cfg := validConfig().Edupass
			cfg.ClientAuthMethod = OAuth2ClientAuthMethodPrivateKeyJWT
			cfg.ClientSecret = ""
			cfg.ClientPrivateKey = pkcs1PrivateKeyPEM
			cfg.ClientCertificate = clientCertificatePEM

			err := cfg.validate()

			if err == nil {
				t.Fatal("want err: non-nil; got: nil")
			}
			if got := err.Error(); strings.Contains(got, "PRIVATE KEY") {
				t.Errorf("want err: without the private key; got: %q", got)
			}
		})
	})
}

func TestRemoteAppsConfig_validate(t *testing.T) {
	t.Run("accepts no remote apps", func(t *testing.T) {
		cfg := Default().RemoteApps

		if err := cfg.validate(); err != nil {
			t.Errorf("want err: nil; got: %v", err)
		}
	})

	t.Run("accepts HTTP and HTTPS URLs", func(t *testing.T) {
		for _, scheme := range []string{"http", "https"} {
			t.Run(scheme, func(t *testing.T) {
				cfg := validConfig().RemoteApps
				cfg.PostsManifestURL = &url.URL{Scheme: scheme, Host: "posts.example.com", Path: "/mf-manifest.json"}
				cfg.PostsBackendBaseURL = &url.URL{Scheme: scheme, Host: "api.posts.example.com"}
				cfg.GroupsManifestURL = &url.URL{Scheme: scheme, Host: "groups.example.com", Path: "/mf-manifest.json"}
				cfg.GroupsBackendBaseURL = &url.URL{Scheme: scheme, Host: "api.groups.example.com"}
				cfg.StudentInsightsManifestURL = &url.URL{Scheme: scheme, Host: "student-insights.example.com", Path: "/mf-manifest.json"}
				cfg.StudentInsightsBackendBaseURL = &url.URL{Scheme: scheme, Host: "api.student-insights.example.com"}

				if err := cfg.validate(); err != nil {
					t.Errorf("want err: nil; got: %v", err)
				}
			})
		}
	})

	t.Run("accepts valid values", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			mutate func(*RemoteAppsConfig)
		}{
			{
				name: "posts backend base URL with a path",
				mutate: func(c *RemoteAppsConfig) {
					c.PostsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.posts.example.com", Path: "/v1"}
				},
			},
			{
				name: "groups backend base URL with a path",
				mutate: func(c *RemoteAppsConfig) {
					c.GroupsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.groups.example.com", Path: "/v1"}
				},
			},
			{
				name: "student insights backend base URL with a path",
				mutate: func(c *RemoteAppsConfig) {
					c.StudentInsightsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.student-insights.example.com", Path: "/v1"}
				},
			},
			{
				name:   "posts backend signing key of exactly 32 bytes",
				mutate: func(c *RemoteAppsConfig) { c.PostsBackendSigningKey = strings.Repeat("k", 32) },
			},
			{
				name:   "groups backend signing key of exactly 32 bytes",
				mutate: func(c *RemoteAppsConfig) { c.GroupsBackendSigningKey = strings.Repeat("k", 32) },
			},
			{
				name:   "student insights backend signing key of exactly 32 bytes",
				mutate: func(c *RemoteAppsConfig) { c.StudentInsightsBackendSigningKey = strings.Repeat("k", 32) },
			},
			{
				name:   "signed token TTL of exactly 1s",
				mutate: func(c *RemoteAppsConfig) { c.SignedTokenTTL = time.Second },
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := validConfig().RemoteApps
				test.mutate(&cfg)

				if err := cfg.validate(); err != nil {
					t.Errorf("want err: nil; got: %v", err)
				}
			})
		}
	})

	t.Run("rejects invalid values", func(t *testing.T) {
		for _, test := range []struct {
			name   string
			mutate func(*RemoteAppsConfig)
			want   string
		}{
			{
				name:   "zero signed token TTL",
				mutate: func(c *RemoteAppsConfig) { c.SignedTokenTTL = 0 },
				want:   "TW_REMOTE_SIGNED_TOKEN_TTL must be at least 1s; got 0s",
			},
			{
				name:   "negative signed token TTL",
				mutate: func(c *RemoteAppsConfig) { c.SignedTokenTTL = -time.Second },
				want:   "TW_REMOTE_SIGNED_TOKEN_TTL must be at least 1s; got -1s",
			},
			{
				name:   "sub-second signed token TTL",
				mutate: func(c *RemoteAppsConfig) { c.SignedTokenTTL = 500 * time.Millisecond },
				want:   "TW_REMOTE_SIGNED_TOKEN_TTL must be at least 1s; got 500ms",
			},
			{
				name:   "zero proxy timeout",
				mutate: func(c *RemoteAppsConfig) { c.ProxyTimeout = 0 },
				want:   "TW_REMOTE_PROXY_TIMEOUT must be > 0; got 0s",
			},
			{
				name:   "negative proxy timeout",
				mutate: func(c *RemoteAppsConfig) { c.ProxyTimeout = -time.Second },
				want:   "TW_REMOTE_PROXY_TIMEOUT must be > 0; got -1s",
			},
			{
				name:   "zero proxy stream timeout",
				mutate: func(c *RemoteAppsConfig) { c.ProxyStreamTimeout = 0 },
				want:   "TW_REMOTE_PROXY_STREAM_TIMEOUT must be > 0; got 0s",
			},
			{
				name:   "negative proxy stream timeout",
				mutate: func(c *RemoteAppsConfig) { c.ProxyStreamTimeout = -time.Second },
				want:   "TW_REMOTE_PROXY_STREAM_TIMEOUT must be > 0; got -1s",
			},
			{
				name:   "missing posts manifest URL",
				mutate: func(c *RemoteAppsConfig) { c.PostsManifestURL = nil },
				want:   "TW_REMOTE_POSTS_MANIFEST_URL is required to register the posts remote",
			},
			{
				name: "posts manifest URL with a non-HTTP scheme",
				mutate: func(c *RemoteAppsConfig) {
					c.PostsManifestURL = &url.URL{Scheme: "ftp", Host: "posts.example.com", Path: "/mf-manifest.json"}
				},
				want: `TW_REMOTE_POSTS_MANIFEST_URL must use scheme http or https; got "ftp://posts.example.com/mf-manifest.json"`,
			},
			{
				name:   "posts manifest URL without a host",
				mutate: func(c *RemoteAppsConfig) { c.PostsManifestURL = &url.URL{Scheme: "https", Path: "/mf-manifest.json"} },
				want:   `TW_REMOTE_POSTS_MANIFEST_URL must include host[:port]; got "https:///mf-manifest.json"`,
			},
			{
				name:   "missing posts backend base URL",
				mutate: func(c *RemoteAppsConfig) { c.PostsBackendBaseURL = nil },
				want:   "TW_REMOTE_POSTS_BACKEND_BASE_URL is required to register the posts remote",
			},
			{
				name: "posts backend base URL with a non-HTTP scheme",
				mutate: func(c *RemoteAppsConfig) {
					c.PostsBackendBaseURL = &url.URL{Scheme: "ftp", Host: "api.posts.example.com"}
				},
				want: `TW_REMOTE_POSTS_BACKEND_BASE_URL must use scheme http or https; got "ftp://api.posts.example.com"`,
			},
			{
				name:   "posts backend base URL without a host",
				mutate: func(c *RemoteAppsConfig) { c.PostsBackendBaseURL = &url.URL{Scheme: "http"} },
				want:   `TW_REMOTE_POSTS_BACKEND_BASE_URL must include host[:port]; got "http:"`,
			},
			{
				name: "posts backend base URL with a query",
				mutate: func(c *RemoteAppsConfig) {
					c.PostsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.posts.example.com", RawQuery: "key=abc"}
				},
				want: `TW_REMOTE_POSTS_BACKEND_BASE_URL must not include a query; got "https://api.posts.example.com?key=abc"`,
			},
			{
				name: "posts backend base URL with a fragment",
				mutate: func(c *RemoteAppsConfig) {
					c.PostsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.posts.example.com", Fragment: "frag"}
				},
				want: `TW_REMOTE_POSTS_BACKEND_BASE_URL must not include a fragment; got "https://api.posts.example.com#frag"`,
			},
			{
				name:   "empty posts backend signing key",
				mutate: func(c *RemoteAppsConfig) { c.PostsBackendSigningKey = "" },
				want:   "TW_REMOTE_POSTS_BACKEND_SIGNING_KEY is required to register the posts remote",
			},
			{
				name:   "short posts backend signing key",
				mutate: func(c *RemoteAppsConfig) { c.PostsBackendSigningKey = strings.Repeat("k", 31) },
				want:   "TW_REMOTE_POSTS_BACKEND_SIGNING_KEY must be at least 32 bytes; got 31",
			},
			{
				name:   "missing groups manifest URL",
				mutate: func(c *RemoteAppsConfig) { c.GroupsManifestURL = nil },
				want:   "TW_REMOTE_GROUPS_MANIFEST_URL is required to register the groups remote",
			},
			{
				name: "groups manifest URL with a non-HTTP scheme",
				mutate: func(c *RemoteAppsConfig) {
					c.GroupsManifestURL = &url.URL{Scheme: "ftp", Host: "groups.example.com", Path: "/mf-manifest.json"}
				},
				want: `TW_REMOTE_GROUPS_MANIFEST_URL must use scheme http or https; got "ftp://groups.example.com/mf-manifest.json"`,
			},
			{
				name:   "groups manifest URL without a host",
				mutate: func(c *RemoteAppsConfig) { c.GroupsManifestURL = &url.URL{Scheme: "https", Path: "/mf-manifest.json"} },
				want:   `TW_REMOTE_GROUPS_MANIFEST_URL must include host[:port]; got "https:///mf-manifest.json"`,
			},
			{
				name:   "missing groups backend base URL",
				mutate: func(c *RemoteAppsConfig) { c.GroupsBackendBaseURL = nil },
				want:   "TW_REMOTE_GROUPS_BACKEND_BASE_URL is required to register the groups remote",
			},
			{
				name: "groups backend base URL with a non-HTTP scheme",
				mutate: func(c *RemoteAppsConfig) {
					c.GroupsBackendBaseURL = &url.URL{Scheme: "ftp", Host: "api.groups.example.com"}
				},
				want: `TW_REMOTE_GROUPS_BACKEND_BASE_URL must use scheme http or https; got "ftp://api.groups.example.com"`,
			},
			{
				name:   "groups backend base URL without a host",
				mutate: func(c *RemoteAppsConfig) { c.GroupsBackendBaseURL = &url.URL{Scheme: "http"} },
				want:   `TW_REMOTE_GROUPS_BACKEND_BASE_URL must include host[:port]; got "http:"`,
			},
			{
				name: "groups backend base URL with a query",
				mutate: func(c *RemoteAppsConfig) {
					c.GroupsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.groups.example.com", RawQuery: "key=abc"}
				},
				want: `TW_REMOTE_GROUPS_BACKEND_BASE_URL must not include a query; got "https://api.groups.example.com?key=abc"`,
			},
			{
				name: "groups backend base URL with a fragment",
				mutate: func(c *RemoteAppsConfig) {
					c.GroupsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.groups.example.com", Fragment: "frag"}
				},
				want: `TW_REMOTE_GROUPS_BACKEND_BASE_URL must not include a fragment; got "https://api.groups.example.com#frag"`,
			},
			{
				name:   "empty groups backend signing key",
				mutate: func(c *RemoteAppsConfig) { c.GroupsBackendSigningKey = "" },
				want:   "TW_REMOTE_GROUPS_BACKEND_SIGNING_KEY is required to register the groups remote",
			},
			{
				name:   "short groups backend signing key",
				mutate: func(c *RemoteAppsConfig) { c.GroupsBackendSigningKey = strings.Repeat("k", 31) },
				want:   "TW_REMOTE_GROUPS_BACKEND_SIGNING_KEY must be at least 32 bytes; got 31",
			},
			{
				name:   "missing student insights manifest URL",
				mutate: func(c *RemoteAppsConfig) { c.StudentInsightsManifestURL = nil },
				want:   "TW_REMOTE_STUDENT_INSIGHTS_MANIFEST_URL is required to register the student insights remote",
			},
			{
				name: "student insights manifest URL with a non-HTTP scheme",
				mutate: func(c *RemoteAppsConfig) {
					c.StudentInsightsManifestURL = &url.URL{Scheme: "ftp", Host: "student-insights.example.com", Path: "/mf-manifest.json"}
				},
				want: `TW_REMOTE_STUDENT_INSIGHTS_MANIFEST_URL must use scheme http or https; got "ftp://student-insights.example.com/mf-manifest.json"`,
			},
			{
				name: "student insights manifest URL without a host",
				mutate: func(c *RemoteAppsConfig) {
					c.StudentInsightsManifestURL = &url.URL{Scheme: "https", Path: "/mf-manifest.json"}
				},
				want: `TW_REMOTE_STUDENT_INSIGHTS_MANIFEST_URL must include host[:port]; got "https:///mf-manifest.json"`,
			},
			{
				name:   "missing student insights backend base URL",
				mutate: func(c *RemoteAppsConfig) { c.StudentInsightsBackendBaseURL = nil },
				want:   "TW_REMOTE_STUDENT_INSIGHTS_BACKEND_BASE_URL is required to register the student insights remote",
			},
			{
				name: "student insights backend base URL with a non-HTTP scheme",
				mutate: func(c *RemoteAppsConfig) {
					c.StudentInsightsBackendBaseURL = &url.URL{Scheme: "ftp", Host: "api.student-insights.example.com"}
				},
				want: `TW_REMOTE_STUDENT_INSIGHTS_BACKEND_BASE_URL must use scheme http or https; got "ftp://api.student-insights.example.com"`,
			},
			{
				name:   "student insights backend base URL without a host",
				mutate: func(c *RemoteAppsConfig) { c.StudentInsightsBackendBaseURL = &url.URL{Scheme: "http"} },
				want:   `TW_REMOTE_STUDENT_INSIGHTS_BACKEND_BASE_URL must include host[:port]; got "http:"`,
			},
			{
				name: "student insights backend base URL with a query",
				mutate: func(c *RemoteAppsConfig) {
					c.StudentInsightsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.student-insights.example.com", RawQuery: "key=abc"}
				},
				want: `TW_REMOTE_STUDENT_INSIGHTS_BACKEND_BASE_URL must not include a query; got "https://api.student-insights.example.com?key=abc"`,
			},
			{
				name: "student insights backend base URL with a fragment",
				mutate: func(c *RemoteAppsConfig) {
					c.StudentInsightsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.student-insights.example.com", Fragment: "frag"}
				},
				want: `TW_REMOTE_STUDENT_INSIGHTS_BACKEND_BASE_URL must not include a fragment; got "https://api.student-insights.example.com#frag"`,
			},
			{
				name:   "empty student insights backend signing key",
				mutate: func(c *RemoteAppsConfig) { c.StudentInsightsBackendSigningKey = "" },
				want:   "TW_REMOTE_STUDENT_INSIGHTS_BACKEND_SIGNING_KEY is required to register the student insights remote",
			},
			{
				name:   "short student insights backend signing key",
				mutate: func(c *RemoteAppsConfig) { c.StudentInsightsBackendSigningKey = strings.Repeat("k", 31) },
				want:   "TW_REMOTE_STUDENT_INSIGHTS_BACKEND_SIGNING_KEY must be at least 32 bytes; got 31",
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				cfg := validConfig().RemoteApps
				test.mutate(&cfg)

				err := cfg.validate()

				if err == nil {
					t.Fatal("want err: non-nil; got: nil")
				}
				if !strings.Contains(err.Error(), test.want) {
					t.Errorf("want err: containing %q; got: %q", test.want, err)
				}
			})
		}
	})

	t.Run("requires every value of a remote app once any is set", func(t *testing.T) {
		cfg := Default().RemoteApps
		cfg.PostsBackendBaseURL = &url.URL{Scheme: "https", Host: "api.posts.example.com"}

		err := cfg.validate()

		if err == nil {
			t.Fatal("want err: non-nil; got: nil")
		}
		for _, want := range []string{"TW_REMOTE_POSTS_MANIFEST_URL is required", "TW_REMOTE_POSTS_BACKEND_SIGNING_KEY is required"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("want err: containing %q; got: %q", want, err)
			}
		}
	})

	t.Run("reports every remote app in one error", func(t *testing.T) {
		cfg := validConfig().RemoteApps
		cfg.PostsManifestURL = &url.URL{Scheme: "ftp", Host: "posts.example.com", Path: "/mf-manifest.json"}
		cfg.GroupsBackendSigningKey = ""
		cfg.StudentInsightsManifestURL = &url.URL{Scheme: "https", Path: "/mf-manifest.json"}

		err := cfg.validate()

		if err == nil {
			t.Fatal("want err: non-nil; got: nil")
		}
		for _, want := range []string{"TW_REMOTE_POSTS_MANIFEST_URL", "TW_REMOTE_GROUPS_BACKEND_SIGNING_KEY", "TW_REMOTE_STUDENT_INSIGHTS_MANIFEST_URL"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("want err: containing %q; got: %q", want, err)
			}
		}
	})

	t.Run("rejects an invalid allowlist with an error naming its setting", func(t *testing.T) {
		for _, a := range (RemoteAppsConfig{}).Allowlists() {
			t.Run(a.App, func(t *testing.T) {
				t.Chdir(t.TempDir())
				t.Setenv(a.Setting, "12A4")
				cfg := Default()
				if err := dotenv.Load(&cfg); err != nil {
					t.Fatalf("dotenv.Load: %v", err)
				}

				err := cfg.RemoteApps.validate()

				if err == nil {
					t.Fatal("want err: non-nil; got: nil")
				}
				if want := a.Setting + ` must contain only 4-digit school codes; got "12A4"`; !strings.Contains(err.Error(), want) {
					t.Errorf("want err: containing %q; got: %q", want, err)
				}
			})
		}
	})
}

func TestRemoteAppsConfig_Allowlists(t *testing.T) {
	t.Run("returns every allowlist field under the setting it is read from", func(t *testing.T) {
		cfg := RemoteAppsConfig{}
		want := map[string]SchoolAllowlist{}
		v := reflect.ValueOf(&cfg).Elem()
		for i := range v.NumField() {
			if field := v.Type().Field(i); field.Type == reflect.TypeFor[SchoolAllowlist]() {
				// A distinct value per field shows a row reading the wrong field.
				allowlist := SchoolAllowlist(fmt.Sprintf("%04d", i))
				v.Field(i).Set(reflect.ValueOf(allowlist))
				want[field.Tag.Get("dotenv")] = allowlist
			}
		}

		allowlists := cfg.Allowlists()

		got := map[string]SchoolAllowlist{}
		for _, a := range allowlists {
			got[a.Setting] = a.Allowlist
		}
		if !maps.Equal(want, got) || len(allowlists) != len(want) {
			t.Errorf("want allowlists by setting: %v; got: %v", want, got)
		}
	})
}

func TestRemoteAppsConfig_IsPostsRegistered(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*RemoteAppsConfig)
		want   bool
	}{
		{
			name:   "all values set",
			mutate: func(c *RemoteAppsConfig) {},
			want:   true,
		},
		{
			name: "no values set",
			mutate: func(c *RemoteAppsConfig) {
				c.PostsManifestURL = nil
				c.PostsBackendBaseURL = nil
				c.PostsBackendSigningKey = ""
			},
			want: false,
		},
		{
			name:   "missing manifest URL",
			mutate: func(c *RemoteAppsConfig) { c.PostsManifestURL = nil },
			want:   false,
		},
		{
			name:   "missing backend base URL",
			mutate: func(c *RemoteAppsConfig) { c.PostsBackendBaseURL = nil },
			want:   false,
		},
		{
			name:   "empty backend signing key",
			mutate: func(c *RemoteAppsConfig) { c.PostsBackendSigningKey = "" },
			want:   false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := validConfig().RemoteApps
			test.mutate(&cfg)

			if want, got := test.want, cfg.IsPostsRegistered(); want != got {
				t.Errorf("want: %t; got: %t", want, got)
			}
		})
	}
}

func TestRemoteAppsConfig_IsGroupsRegistered(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*RemoteAppsConfig)
		want   bool
	}{
		{
			name:   "all values set",
			mutate: func(c *RemoteAppsConfig) {},
			want:   true,
		},
		{
			name: "no values set",
			mutate: func(c *RemoteAppsConfig) {
				c.GroupsManifestURL = nil
				c.GroupsBackendBaseURL = nil
				c.GroupsBackendSigningKey = ""
			},
			want: false,
		},
		{
			name:   "missing manifest URL",
			mutate: func(c *RemoteAppsConfig) { c.GroupsManifestURL = nil },
			want:   false,
		},
		{
			name:   "missing backend base URL",
			mutate: func(c *RemoteAppsConfig) { c.GroupsBackendBaseURL = nil },
			want:   false,
		},
		{
			name:   "empty backend signing key",
			mutate: func(c *RemoteAppsConfig) { c.GroupsBackendSigningKey = "" },
			want:   false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := validConfig().RemoteApps
			test.mutate(&cfg)

			if want, got := test.want, cfg.IsGroupsRegistered(); want != got {
				t.Errorf("want: %t; got: %t", want, got)
			}
		})
	}
}

func TestRemoteAppsConfig_IsStudentInsightsRegistered(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*RemoteAppsConfig)
		want   bool
	}{
		{
			name:   "all values set",
			mutate: func(c *RemoteAppsConfig) {},
			want:   true,
		},
		{
			name: "no values set",
			mutate: func(c *RemoteAppsConfig) {
				c.StudentInsightsManifestURL = nil
				c.StudentInsightsBackendBaseURL = nil
				c.StudentInsightsBackendSigningKey = ""
			},
			want: false,
		},
		{
			name:   "missing manifest URL",
			mutate: func(c *RemoteAppsConfig) { c.StudentInsightsManifestURL = nil },
			want:   false,
		},
		{
			name:   "missing backend base URL",
			mutate: func(c *RemoteAppsConfig) { c.StudentInsightsBackendBaseURL = nil },
			want:   false,
		},
		{
			name:   "empty backend signing key",
			mutate: func(c *RemoteAppsConfig) { c.StudentInsightsBackendSigningKey = "" },
			want:   false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := validConfig().RemoteApps
			test.mutate(&cfg)

			if want, got := test.want, cfg.IsStudentInsightsRegistered(); want != got {
				t.Errorf("want: %t; got: %t", want, got)
			}
		})
	}
}

func TestSchoolAllowlist_Allows(t *testing.T) {
	t.Run("reports whether the list allows the school", func(t *testing.T) {
		tests := []struct {
			name       string
			allowlist  SchoolAllowlist
			schoolCode string
			want       bool
		}{
			{name: "when the school is listed", allowlist: "0001,0002", schoolCode: "0002", want: true},
			{name: "when the school is not listed", allowlist: "0001,0002", schoolCode: "0003", want: false},
			{name: "when spaces surround the listed codes", allowlist: " 0001 , 0002 ", schoolCode: "0002", want: true},
			{name: "when the codes differ only by a leading zero", allowlist: "0718", schoolCode: "718", want: false},
			{name: "under * alone", allowlist: "*", schoolCode: "0001", want: true},
			{name: "under * when the school is excluded", allowlist: "*,!0001", schoolCode: "0001", want: false},
			{name: "under * when the school is not excluded", allowlist: "*,!0001", schoolCode: "0002", want: true},
			{name: "under * when spaces surround the exclusions", allowlist: " * , !0001 ", schoolCode: "0001", want: false},
			{name: "when the list is unset", allowlist: "", schoolCode: "0001", want: false},
			{name: "when the list is blank", allowlist: "   ", schoolCode: "0001", want: false},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				allowed := test.allowlist.Allows(test.schoolCode)

				if test.want != allowed {
					t.Errorf("want allowlist.Allows(%q): %t; got: %t", test.schoolCode, test.want, allowed)
				}
			})
		}
	})
}

func TestSchoolAllowlist_IsEmpty(t *testing.T) {
	t.Run("reports whether the list allows no school", func(t *testing.T) {
		tests := []struct {
			name      string
			allowlist SchoolAllowlist
			want      bool
		}{
			{name: "when unset", allowlist: "", want: true},
			{name: "when blank", allowlist: "   ", want: true},
			{name: "when the list has a code", allowlist: "0001", want: false},
			{name: "when the list has a code surrounded by spaces", allowlist: " 0001 ", want: false},
			{name: "when the list is *", allowlist: "*", want: false},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				empty := test.allowlist.IsEmpty()

				if test.want != empty {
					t.Errorf("want allowlist.IsEmpty(): %t; got: %t", test.want, empty)
				}
			})
		}
	})
}

func TestSchoolAllowlist_validate(t *testing.T) {
	t.Run("accepts a valid list", func(t *testing.T) {
		tests := []struct {
			name      string
			allowlist SchoolAllowlist
		}{
			{name: "when unset", allowlist: ""},
			{name: "when blank", allowlist: "   "},
			{name: "with one code", allowlist: "0001"},
			{name: "with several codes", allowlist: "0001,0002"},
			{name: "with spaces around codes", allowlist: " 0001 , 0002 "},
			{name: "with a repeated code", allowlist: "0001,0001"},
			{name: "with a leading zero", allowlist: "0718"},
			{name: "with * alone", allowlist: "*"},
			{name: "with * and exclusions", allowlist: "*,!0001,!0002"},
			{name: "with a repeated exclusion", allowlist: "*,!0001,!0001"},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				err := test.allowlist.validate("TW_SETTING")

				if err != nil {
					t.Errorf("want err: nil; got: %v", err)
				}
			})
		}
	})

	t.Run("rejects an invalid list with an error naming the setting and the item", func(t *testing.T) {
		tests := []struct {
			name      string
			allowlist SchoolAllowlist
			want      string
		}{
			{name: "with a letter in a code", allowlist: "12A4", want: `TW_SETTING must contain only 4-digit school codes; got "12A4"`},
			{name: "with a 3-digit code", allowlist: "123", want: `TW_SETTING must contain only 4-digit school codes; got "123"`},
			{name: "with a code missing its leading zero", allowlist: "718", want: `TW_SETTING must contain only 4-digit school codes; got "718"`},
			{name: "with a 5-digit code", allowlist: "12345", want: `TW_SETTING must contain only 4-digit school codes; got "12345"`},
			{name: "with a word", allowlist: "all", want: `TW_SETTING must contain only 4-digit school codes; got "all"`},
			{name: "with an empty item between codes", allowlist: "0001,,0002", want: `TW_SETTING must not contain an empty item; got "0001,,0002"`},
			{name: "with a trailing comma", allowlist: "0001,", want: `TW_SETTING must not contain an empty item; got "0001,"`},
			{name: "with a leading comma", allowlist: ",0001", want: `TW_SETTING must not contain an empty item; got ",0001"`},
			{name: "with an exclusion alone", allowlist: "!0001", want: `TW_SETTING must start with * to exclude a code; got "!0001"`},
			{name: "with an exclusion after a code", allowlist: "0001,!0002", want: `TW_SETTING must start with * to exclude a code; got "!0002"`},
			{name: "with a code after *", allowlist: "*,0001", want: `TW_SETTING must list only excluded codes after *; got "0001"`},
			{name: "with * after a code", allowlist: "0001,*", want: `TW_SETTING must have * only as its first item; got "0001,*"`},
			{name: "with * twice", allowlist: "*,*", want: `TW_SETTING must have * only as its first item; got "*,*"`},
			{name: "with an invalid excluded code", allowlist: "*,!12A4", want: `TW_SETTING must contain only 4-digit school codes; got "!12A4"`},
			{name: "with an exclusion missing its code", allowlist: "*,!", want: `TW_SETTING must contain only 4-digit school codes; got "!"`},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				err := test.allowlist.validate("TW_SETTING")

				if err == nil {
					t.Fatal("want err: non-nil; got: nil")
				}
				if got := err.Error(); test.want != got {
					t.Errorf("want err: %q; got: %q", test.want, got)
				}
			})
		}
	})
}
