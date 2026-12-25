//nolint:lll // struct tags can get long and it's more readable to keep them in one line
package config

type SentryConfig struct {
	DSN                     string  `json:"dsn"                        mapstructure:"dsn"                        validate:"omitempty,url"`
	TraceSampleRate         float64 `json:"trace_sample_rate"          mapstructure:"trace_sample_rate"          validate:"omitempty,gte=0,lte=1"`
	ReplaySessionSampleRate float64 `json:"replay_session_sample_rate" mapstructure:"replay_session_sample_rate" validate:"omitempty,gte=0,lte=1"`
	ReplayErrorSampleRate   float64 `json:"replay_error_sample_rate"   mapstructure:"replay_error_sample_rate"   validate:"omitempty,gte=0,lte=1"`
	Environment             string  `json:"environment"                mapstructure:"environment"                validate:"required"`
	Version                 string  `json:"version"                    mapstructure:"version"                    validate:"required"`
}

type AppConfig struct {
	Version string `mapstructure:"version"`

	GinMode     string `mapstructure:"gin_mode" validate:"required,oneof=debug release test"`
	Environment string `mapstructure:"env"      validate:"required,oneof=development staging production test"`

	LogLevel  string `mapstructure:"log_level"  validate:"required,oneof=debug info warn error"`
	LogFormat string `mapstructure:"log_format" validate:"required,oneof=json text"`

	DbFilename         string                 `mapstructure:"db_filename"         validate:"required"`
	FrontendURL        string                 `mapstructure:"frontend_url"        validate:"required,http_url"`
	CorsAllowOrigins   CorsAllowOriginsConfig `mapstructure:"cors_allow_origins"  validate:"dive,required"`
	EnvironmentMessage string                 `mapstructure:"environment_message"`
	RedisURL           RedisURL               `mapstructure:"redis_url"           validate:"omitempty,url"`

	OtelEndpoint string `mapstructure:"otel_endpoint" validate:"omitempty"`
	Port         int    `mapstructure:"port"          validate:"required,gt=0,lte=65535"`
}

type CorsAllowOriginsConfig []string

type DateFormatOptionsConfig map[string]any

type DateFormatConfig struct {
	Locale  string                  `json:"locale"  mapstructure:"locale"  validate:"required"`
	Options DateFormatOptionsConfig `json:"options" mapstructure:"options"`
}

type FormatConfig struct {
	Date DateFormatConfig `json:"date" mapstructure:"date"`
}

// AuthConfig: Scope is requested by the frontend. The "groups" scope is appended automatically while
// AdminGroup is set, because providers only emit the groups claim with it. A user is admin when
// AdminGroup is in the GroupsClaim of the token, or when the email, preferred_username or subject is in Admins.
type AuthConfig struct {
	Type          string   `json:"type"         mapstructure:"type"            validate:"required,oneof=oidc"`
	Name          string   `json:"name"         mapstructure:"name"            validate:"required"`
	AuthorityURL  string   `json:"authority"    mapstructure:"authority"       validate:"required,url"`
	ClientID      string   `json:"client_id"    mapstructure:"client_id"       validate:"required"`
	Scope         string   `json:"scope"        mapstructure:"scope"`
	SkipTLSVerify bool     `json:"-"            mapstructure:"skip_tls_verify"`
	GroupsClaim   string   `json:"groups_claim" mapstructure:"groups_claim"`
	AdminGroup    string   `json:"admin_group"  mapstructure:"admin_group"`
	Admins        []string `json:"admins"       mapstructure:"admins"          validate:"dive,required"`
}

type Config struct {
	InstanceConfig `mapstructure:",squash"`

	App    AppConfig    `mapstructure:"app"`
	Sentry SentryConfig `mapstructure:"sentry"`
	Format FormatConfig `mapstructure:"format"`
	Auth   *AuthConfig  `mapstructure:"auth"   validate:"omitempty"`
}
