package owserver

// DefaultPollIntervalSec for polling the gateway values
const DefaultPollIntervalSec = 60 * 1

// DefaultRepublishIntervalSec republish all values every 12 hours
const DefaultRepublishIntervalSec = 3600 * 12

// DefaultTDIntervalSec for republishing the node TDs; every 1 day
const DefaultTDIntervalSec = 3600 * 24 * 1

// OWServerConfig contains the plugin configuration
type OWServerConfig struct {

	// OWServerURL optional http://address:port of the EDS OWServer-V2 gateway.
	// Default "" is auto-discover using DNS-SD
	OWServerURL string `yaml:"owServerURL,omitempty"`

	// OWServerLogin and password to the EDS OWserver using Basic Auth.
	OWServerLogin    string `yaml:"owServerLogin,omitempty"`
	OWServerPassword string `yaml:"owServerPassword,omitempty"`

	// TDInterval optional override interval of republishing the full TD, in seconds.
	// Default is on startup and every 24 hours
	TDInterval int `yaml:"tdInterval,omitempty"`

	// PollInterval optional override interval of polling Thing values, in seconds.
	// Default is 60 seconds
	PollInterval int `yaml:"pollInterval,omitempty"`

	// RepublishInterval interval that unmodified Thing values are republished, in seconds.
	RepublishInterval int `yaml:"republishInterval,omitempty"`
}

// NewOWServerConfig returns a OWServerConfig with default values
func NewOWServerConfig() *OWServerConfig {
	cfg := OWServerConfig{}

	// ensure valid defaults
	// cfg.LogLevel = ""
	// re-publish node TDs docs every day
	cfg.TDInterval = DefaultTDIntervalSec
	// poll for value updates every 60 seconds
	cfg.PollInterval = DefaultPollIntervalSec
	// republish same-value after 1 hour
	cfg.RepublishInterval = DefaultRepublishIntervalSec
	return &cfg
}
