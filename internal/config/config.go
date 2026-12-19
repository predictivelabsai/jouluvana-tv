// Package config reads Jouluvana.tv settings from the environment only.
package config

import (
	"os"
	"strconv"
	"strings"
)

const (
	DefaultPort         = "5032"
	DefaultAvatarID     = "1c690fe7-23e0-49f9-bfba-14344450285b" // Santa Fireplace Front
	SandboxAvatarID     = "dd73ea75-1218-4ef3-92ce-606d5f7fbc0a" // LiveAvatar sandbox (Wayne)
	DefaultJutustaVoice = "tanel"
	// LiveAvatar preset "Daniel" (British English male voice, verified via GET /v1/voices).
	DefaultEnglishVoiceID = "4033082c-4549-459b-bde4-df8caceadbd6"
	// Pin mistral-large-2512 (Mistral Large 3) rather than mistral-large-latest:
	// Large 4 emits thinking blocks incompatible with the 180-token voice cap as-is.
	DefaultMistralModel    = "mistral-large-2512"
	DefaultModerationModel = "mistral-moderation-2603"
	DefaultGiftTemplate    = "https://www.google.com/search?q={query}&hl={lang}"
	DefaultMaxCallSeconds  = 300
	DefaultCallsPerChild   = 3
	DefaultDailyMinutes    = 120
	DefaultMaxConcurrent   = 2
	DefaultAdminEmails     = "kaljuvee@gmail.com"
	// LiveAvatar Essential plan: $99 for 1,110 credits, overage $0.095 (docs.liveavatar.com/docs/faq/credits).
	DefaultCreditUSD = 0.09
	// mistral-small list price per million tokens.
	DefaultMistralInUSD  = 0.10
	DefaultMistralOutUSD = 0.30
)

// Config is everything the process needs. Secrets stay on the server.
type Config struct {
	Host     string
	Port     string
	BaseURL  string
	DataDir  string
	AppEnv   string
	Database string

	SessionSecret string

	LiveAvatarKey       string
	LiveAvatarURL       string
	LiveAvatarSandbox   bool
	AvatarID            string
	SandboxAvatarID     string
	LiveAvatarVoiceID   string
	LiveAvatarVoiceEN   string
	LiveAvatarLLMConfig string
	LiveAvatarContextRU string
	LiveAvatarContextEN string

	JutustaKey   string
	JutustaURL   string
	JutustaVoice string

	MistralKey      string
	MistralModel    string
	MistralURL      string
	ModerationModel string
	LLMProxySecret  string

	MaxCallSeconds     int
	CallsPerChildDay   int
	GlobalDailyMinutes int
	MaxConcurrent      int

	GiftTemplate string
	GiftProvider string

	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
	SMTPFrom string

	GoogleClientID     string
	GoogleClientSecret string
	// GoogleCallbackBase, when set (GOOGLE_CALLBACK_BASE, e.g. https://talktosanta.tv), is the one
	// origin whose /auth/google/callback Google returns to for every domain. Empty keeps the
	// per-host callback (local dev and staging work without it).
	GoogleCallbackBase string

	ContactEmail string
	Sites        Sites

	// AdminEmails may open /admin after a verified Google sign-in. Nothing else grants admin.
	AdminEmails []string
	// AdminClassifier runs the after-call topic and safety classifier in the background.
	AdminClassifier bool
	// Cost estimate inputs for the admin dashboard (USD). They are estimates, not invoices.
	CostCreditUSD     float64
	CostMistralInUSD  float64
	CostMistralOutUSD float64
}

// Load reads the process environment. Missing keys are empty, and the app
// keeps serving in mock mode.
func Load() Config {
	c := Config{
		Host:                env("HOST", "0.0.0.0"),
		Port:                env("PORT", DefaultPort),
		BaseURL:             strings.TrimRight(env("BASE_URL", "http://localhost:"+env("PORT", DefaultPort)), "/"),
		DataDir:             env("DATA_DIR", "data"),
		AppEnv:              env("APP_ENV", "development"),
		Database:            os.Getenv("DATABASE_URL"),
		SessionSecret:       os.Getenv("SESSION_SECRET"),
		LiveAvatarKey:       os.Getenv("LIVEAVATAR_API_KEY"),
		LiveAvatarURL:       env("LIVEAVATAR_API_URL", "https://api.liveavatar.com"),
		AvatarID:            env("LIVEAVATAR_AVATAR_ID", DefaultAvatarID),
		SandboxAvatarID:     env("LIVEAVATAR_SANDBOX_AVATAR_ID", SandboxAvatarID),
		LiveAvatarVoiceID:   os.Getenv("LIVEAVATAR_VOICE_ID"),
		LiveAvatarVoiceEN:   env("LIVEAVATAR_VOICE_ID_EN", DefaultEnglishVoiceID),
		LiveAvatarLLMConfig: os.Getenv("LIVEAVATAR_LLM_CONFIGURATION_ID"),
		LiveAvatarContextRU: os.Getenv("LIVEAVATAR_CONTEXT_ID_RU"),
		LiveAvatarContextEN: os.Getenv("LIVEAVATAR_CONTEXT_ID_EN"),
		JutustaKey:          os.Getenv("JUTUSTA_API_KEY"),
		JutustaURL:          env("JUTUSTA_API_URL", "https://jutusta.ee/api/v1"),
		JutustaVoice:        env("JUTUSTA_VOICE_ID", DefaultJutustaVoice),
		MistralKey:          os.Getenv("MISTRAL_API_KEY"),
		MistralModel:        env("MISTRAL_MODEL", DefaultMistralModel),
		MistralURL:          env("MISTRAL_BASE_URL", "https://api.mistral.ai/v1"),
		ModerationModel:     env("MISTRAL_MODERATION_MODEL", DefaultModerationModel),
		LLMProxySecret:      os.Getenv("LLM_PROXY_SECRET"),
		MaxCallSeconds:      envInt("MAX_CALL_SECONDS", DefaultMaxCallSeconds),
		CallsPerChildDay:    envInt("MAX_CALLS_PER_CHILD_PER_DAY", DefaultCallsPerChild),
		GlobalDailyMinutes:  envInt("GLOBAL_DAILY_MINUTES", DefaultDailyMinutes),
		MaxConcurrent:       envInt("MAX_CONCURRENT_CALLS", DefaultMaxConcurrent),
		GiftTemplate:        env("GIFT_AFFILIATE_URL_TEMPLATE", DefaultGiftTemplate),
		GiftProvider:        env("GIFT_PROVIDER", "template"),
		SMTPHost:            os.Getenv("SMTP_HOST"),
		SMTPPort:            envInt("SMTP_PORT", 587),
		SMTPUser:            os.Getenv("SMTP_USER"),
		SMTPPass:            os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:            os.Getenv("SMTP_FROM"),
		ContactEmail:        env("CONTACT_EMAIL", "privacy@jouluvana.tv"),
		GoogleClientID:      os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:  os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleCallbackBase:  strings.TrimRight(strings.TrimSpace(os.Getenv("GOOGLE_CALLBACK_BASE")), "/"),
	}
	c.Sites = loadSites()
	c.AdminEmails = parseEmails(env("ADMIN_EMAILS", DefaultAdminEmails))
	switch strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_CLASSIFIER"))) {
	case "0", "false", "no", "off":
		c.AdminClassifier = false
	default:
		c.AdminClassifier = true
	}
	c.CostCreditUSD = envFloat("COST_LIVEAVATAR_USD_PER_CREDIT", DefaultCreditUSD)
	c.CostMistralInUSD = envFloat("COST_MISTRAL_USD_PER_M_IN", DefaultMistralInUSD)
	c.CostMistralOutUSD = envFloat("COST_MISTRAL_USD_PER_M_OUT", DefaultMistralOutUSD)
	switch strings.ToLower(strings.TrimSpace(os.Getenv("LIVEAVATAR_SANDBOX"))) {
	case "0", "false", "no", "off":
		c.LiveAvatarSandbox = false
	default:
		c.LiveAvatarSandbox = true
	}
	if c.MaxCallSeconds < 30 {
		c.MaxCallSeconds = DefaultMaxCallSeconds
	}
	if c.MaxCallSeconds > 900 {
		c.MaxCallSeconds = 900
	}
	if c.MaxConcurrent < 1 {
		c.MaxConcurrent = 1
	}
	if c.SMTPPort == 0 {
		c.SMTPPort = 587
	}
	return c
}

// GoogleEnabled is true when both Google OAuth values are set. The button is hidden otherwise.
func (c Config) GoogleEnabled() bool {
	return strings.TrimSpace(c.GoogleClientID) != "" && strings.TrimSpace(c.GoogleClientSecret) != ""
}

// Production is true when APP_ENV=production. Magic links are not printed on screen.
func (c Config) Production() bool {
	return strings.EqualFold(c.AppEnv, "production")
}

// PublicBase reports whether LiveAvatar's cloud can call our LLM proxy.
func (c Config) PublicBase() bool {
	u := strings.ToLower(c.BaseURL)
	return !strings.Contains(u, "://localhost") &&
		!strings.Contains(u, "://127.0.0.1") &&
		!strings.Contains(u, "://[::1]")
}

// VoiceFor returns the LiveAvatar FULL-mode voice ID for a language.
// English uses a British English preset by default; other FULL-mode languages use LIVEAVATAR_VOICE_ID (or the avatar's stock Santa voice when empty).
func (c Config) VoiceFor(lang string) string {
	if lang == "en" && strings.TrimSpace(c.LiveAvatarVoiceEN) != "" {
		return strings.TrimSpace(c.LiveAvatarVoiceEN)
	}
	return strings.TrimSpace(c.LiveAvatarVoiceID)
}

// AvatarFor returns the id to put on a session token.
func (c Config) AvatarFor() string {
	if c.LiveAvatarSandbox {
		return c.SandboxAvatarID
	}
	return c.AvatarID
}

// Status is safe to show in /healthz.
type Status struct {
	LiveAvatar bool `json:"liveavatar"`
	Jutusta    bool `json:"jutusta"`
	Mistral    bool `json:"mistral"`
	Sandbox    bool `json:"sandbox"`
	Mock       bool `json:"mock"`
}

// Health describes which providers are configured. It never includes secrets.
func (c Config) Health() Status {
	la := strings.TrimSpace(c.LiveAvatarKey) != ""
	jt := strings.TrimSpace(c.JutustaKey) != ""
	mi := strings.TrimSpace(c.MistralKey) != ""
	return Status{
		LiveAvatar: la,
		Jutusta:    jt,
		Mistral:    mi,
		Sandbox:    c.LiveAvatarSandbox,
		Mock:       !la || !jt,
	}
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return def
	}
	return n
}

// IsAdmin reports whether a Google-verified address is on the admin allowlist.
// The comparison is exact after lower-casing; an empty address is never admin.
func (c Config) IsAdmin(email string) bool {
	e := strings.ToLower(strings.TrimSpace(email))
	if e == "" {
		return false
	}
	for _, a := range c.AdminEmails {
		if a == e {
			return true
		}
	}
	return false
}

func parseEmails(v string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\n' }) {
		p = strings.ToLower(strings.TrimSpace(p))
		if strings.Count(p, "@") == 1 && !strings.HasPrefix(p, "@") && !strings.HasSuffix(p, "@") {
			out = append(out, p)
		}
	}
	return out
}

func envFloat(k string, def float64) float64 {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || f < 0 {
		return def
	}
	return f
}
