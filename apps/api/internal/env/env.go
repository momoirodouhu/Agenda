package env

import (
	"fmt"
	"net/url"
	"strings"

	troncenv "github.com/FacileStudio/tronc/env"
	mcpkit "github.com/FacileStudio/tronc/mcp"
	"github.com/momoirodouhu/Agenda/apps/api/internal/crypto"

	"github.com/FacileStudio/porte"
)

// OIDCConfig holds the OpenID Connect provider settings read from the
// OIDC_* environment variables.
type OIDCConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	SuccessURL   string

	// CLIAudience is the client id the suite's CLIs hold their device-grant
	// token under. Setting it mounts porte's device exchange; empty leaves
	// the route unmounted and answering 404. It is never the machine
	// audience, which names this app.
	CLIAudience     string
	MachineAudience string
	ScopePrefix     string
}

// Config is the assembled application configuration: shared tronc settings
// plus Agenda-specific storage, OIDC and encryption settings.
type Config struct {
	troncenv.Core
	StorageDir    string
	OIDC          *OIDCConfig
	EncryptionKey []byte
	MCP           MCP
}

// MCP turns on the remote MCP server. Resource is the canonical URI clients
// connect to, such as https://agenda.example.com/mcp, and the RFC 8707
// resource the OIDC provider binds its tokens to. It needs SSO and ENCRYPTION_KEY.
// StateKey signs the confirmation state handed to clients.
type MCP struct {
	Resource string
	StateKey []byte
}

// Load reads the environment and returns a fully populated Config. It fails
// when required OIDC fields are missing for a configured issuer, or when the
// database DSN cannot be resolved.
func Load() (Config, error) {
	core, coreErr := loadCore()
	if coreErr != nil {
		return Config{}, coreErr
	}
	cfg := Config{
		Core:       core,
		StorageDir: troncenv.String("STORAGE_DIR", "./data"),
	}

	if issuer := troncenv.String("OIDC_ISSUER", ""); issuer != "" {
		oidc := &OIDCConfig{
			Issuer:       issuer,
			ClientID:     troncenv.String("OIDC_CLIENT_ID", ""),
			ClientSecret: troncenv.String("OIDC_CLIENT_SECRET", ""),
			RedirectURL:  troncenv.String("OIDC_REDIRECT_URL", ""),
			SuccessURL:   troncenv.String("OIDC_SUCCESS_URL", ""),

			CLIAudience:     troncenv.String("OIDC_CLI_AUDIENCE", ""),
			MachineAudience: troncenv.String("OIDC_MACHINE_AUDIENCE", ""),
			ScopePrefix:     troncenv.String("OIDC_SCOPE_PREFIX", ""),
		}
		if oidc.ClientID == "" || oidc.ClientSecret == "" || oidc.RedirectURL == "" {
			return Config{}, fmt.Errorf("OIDC_CLIENT_ID, OIDC_CLIENT_SECRET, and OIDC_REDIRECT_URL are required when OIDC_ISSUER is set")
		}
		if oidc.SuccessURL == "" {
			oidc.SuccessURL = firstAbsoluteOrigin(cfg.CORSAllowedOrigins)
		}
		cfg.OIDC = oidc
	}

	if cfg.IsProduction() && cfg.OIDC == nil {
		return Config{}, fmt.Errorf("OIDC_ISSUER is required in production: sign-in goes through the OIDC provider only")
	}

	if key := troncenv.String("ENCRYPTION_KEY", ""); key != "" {
		cfg.EncryptionKey = crypto.DeriveKey(key)
		cfg.MCP = MCP{Resource: troncenv.String("MCP_RESOURCE", ""), StateKey: mcpkit.StateKey("agenda", key)}
	}

	return cfg, nil
}

// loadCore fills troncenv.Core without troncenv.LoadCore, which requires
// DATABASE_URL. The deployment only sets DB_USER and DB_PASSWORD, so the DSN is
// still assembled from the DB_* variables when DATABASE_URL is absent.
//
// Every field troncenv.Core grows has to be added here too, because this
// function exists precisely to skip troncenv.LoadCore. Forgetting one leaves it
// at its zero value, which for TrustedProxies means the app quietly ignores
// TRUSTED_PROXIES while the panel shows it set.
func loadCore() (troncenv.Core, error) {
	port, err := troncenv.Int("PORT", 4000)
	if err != nil {
		return troncenv.Core{}, err
	}
	if port < 1 || port > 65535 {
		return troncenv.Core{}, fmt.Errorf("PORT must be a valid TCP port")
	}

	databaseURL, err := resolveDatabaseURL()
	if err != nil {
		return troncenv.Core{}, err
	}

	trustedProxies, err := troncenv.TrustedProxies()
	if err != nil {
		return troncenv.Core{}, err
	}
	cdnProxies, cdnHeader := troncenv.CDN()

	return troncenv.Core{
		TrustedProxies:     trustedProxies,
		CDNProxies:         cdnProxies,
		CDNHeader:          cdnHeader,
		AppEnv:             troncenv.ParseEnvironment(troncenv.String("APP_ENV", string(troncenv.Development))),
		Port:               port,
		LogLevel:           troncenv.String("LOG_LEVEL", "info"),
		DatabaseURL:        databaseURL,
		CORSAllowedOrigins: troncenv.CORSOrigins(),
	}, nil
}

func resolveDatabaseURL() (string, error) {
	if dsn := troncenv.String("DATABASE_URL", ""); dsn != "" {
		return dsn, nil
	}
	dbUser := troncenv.String("DB_USER", "")
	dbPassword := troncenv.String("DB_PASSWORD", "")
	if dbUser == "" || dbPassword == "" {
		return "", fmt.Errorf("set DATABASE_URL, or DB_USER and DB_PASSWORD, to connect to PostgreSQL")
	}
	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(dbUser, dbPassword),
		Host:     troncenv.String("DB_HOST", "db") + ":" + troncenv.String("DB_PORT", "5432"),
		Path:     "/" + troncenv.String("DB_NAME", "agenda"),
		RawQuery: "sslmode=" + troncenv.String("DB_SSLMODE", "disable"),
	}
	return u.String(), nil
}

// firstAbsoluteOrigin returns the first origin usable as a redirect target.
// The CORS list is also fed by DOMAIN, which deployments set to a bare
// hostname; redirecting to one of those would resolve against the callback path
// instead of leaving the site.
func firstAbsoluteOrigin(origins []string) string {
	for _, origin := range origins {
		if strings.HasPrefix(origin, "http://") || strings.HasPrefix(origin, "https://") {
			return origin
		}
	}
	return ""
}

// Porte is the one configuration porte's session manager and OIDC kit are
// built from.
//
// They share it rather than each reading the environment because the fields
// that decide cookie behaviour and the fields that decide the flow are the
// same fields, and porte refuses at boot a kit whose config disagrees with its
// manager's — a mismatch would otherwise change silently whether the session
// cookie is Secure.
func (c Config) Porte() porte.Config {
	var cfg porte.Config
	if c.OIDC == nil {
		return cfg
	}
	cfg.Issuer = c.OIDC.Issuer
	cfg.ClientID = c.OIDC.ClientID
	cfg.ClientSecret = c.OIDC.ClientSecret
	cfg.RedirectURL = c.OIDC.RedirectURL
	cfg.SuccessURL = c.OIDC.SuccessURL
	cfg.CLIAudience = c.OIDC.CLIAudience
	cfg.MachineAudience = c.OIDC.MachineAudience
	cfg.ScopePrefix = c.OIDC.ScopePrefix
	return cfg
}
