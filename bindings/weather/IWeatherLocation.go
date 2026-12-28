package weather

import (
	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/vocab"
	"github.com/hiveot/hivekit/go/api/wot"
)

const WeatherServiceCellType = "weather"

// property names
const (
	// property name of the location polling interval [sec]
	PropNamePollInterval = "pollInterval"

	// property name of the location weather provider
	PropNameWeatherProvider = "weatherProvider"
	PropNameLatitude        = vocab.PropLocationLatitude
	PropNameLongitude       = vocab.PropLocationLongitude
	PropNameLocationName    = vocab.PropLocationName
)

// WeatherLocationDefaults holds the default values for a new location
type LocationDefaults struct {

	// Default polling interval for current weather in seconds
	PollInterval int `yaml:"defaultCurrentInterval,omitempty"`

	// WindSpeedUnits string `yaml:"windSpeedUnits,omitempty"`

	// Minimum allowable polling interval for current weather in seconds
	MinCurrentInterval  int `yaml:"minCurrentInterval,omitempty"`
	MinForecastInterval int `yaml:"minForecastInterval,omitempty"`
}

// NewWeatherConfig creates a new default weather binding configuration
// LocationConfig holds the configuration for a weather location
// A location can be added through the binding config.
// (future plan is to allow managing locations using actions)
type LocationConfig struct {
	// Internal ID that identifies this location. Not the thingID.
	//
	// Used to a: link the config to the thingID as {providerID:ID},
	// and to uniquely identify this location.
	// Limited to alphanumeric and _ - : . tokens
	// Required. If not provided the Name will be used in lowercase.
	ID string `yaml:"id"`

	// The location is enabled to publish weather information
	Enabled bool `yaml:"enabled"`

	// Location friendly name
	Name string `yaml:"name,omitempty"`
	// More details description of the location
	Description string `yaml:"description,omitempty"`

	// Location City, or latitude/longitude
	City string `yaml:"city,omitempty"`
	// Location latitude in degrees
	Latitude string `yaml:"latitude,omitempty"`
	// Location longitude in degrees
	Longitude string `yaml:"longitude,omitempty"`

	// Enable/disable polling current weather for this location (and send events on changes)
	// In most cases you'd want this enabled.
	PollingEnabled bool `yaml:"currentEnabled,omitempty"`
	// override nr of seconds interval to poll current weather
	PollingInterval int `yaml:"currentInterval,omitempty"`

	// ProviderID optionally overrides the default provider
	ProviderID string `yaml:"providerID,omitempty"`
}

// Location Thing
type IWeatherLocation interface {
	api.IHiveCell

	// Obtain the TD for the location
	CreateTD() *wot.TD

	// Nudge the location with a heartbeat
	// The location can use this to determine if a poll is needed
	HeartBeat()

	// Force a poll of the current weather
	Poll() error

	// Set a new poll interval for this location
	SetPollInterval(newIntervalSec int) error

	// Update or add a location if it doesnt exist.
	// Optionally include a provider if the location's provider has changed.
	// The location republishes its attributes to reflect the new configuration.
	UpdateLocation(newloc LocationConfig, provider IWeatherProvider) error
}
