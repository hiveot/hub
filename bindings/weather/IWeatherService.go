package weather

import (
	"github.com/hiveot/hivekit/go/api"
)

// weatherservice API constants
const (
	// - Input: locationID
	// - Output: LocationConfig
	GetLocationAction = "getLocation"

	// no input
	// - Output: LocationConfig
	GetLocationsAction = "getLocations"

	// Update the location. If the location doesn't exist it is added.
	// - input: LocationConfig
	// - output: locationID
	UpdateLocationAction = "updateLocation"

	// Remove the location.
	// - input: locationID
	RemoveLocationAction = "removeLocation"
)

// Weather service configuration
type WeatherConfig struct {
	// Available weather providers
	Providers map[string]*ProviderConfig `yaml:"providers"`

	// Configured locations
	Locations map[string]LocationConfig `yaml:"locations"`

	// Default provider ID for new locations
	DefaultProvider string `yaml:"defaultProvider,omitempty"`
}

// Create a default weather configuration
func NewWeatherConfig() *WeatherConfig {
	cfg := &WeatherConfig{
		Providers:       make(map[string]*ProviderConfig),
		Locations:       make(map[string]LocationConfig, 0),
		DefaultProvider: "",
	}
	return cfg
}

// The weather service
type IWeatherService interface {
	api.IHiveCell

	// Get the instance of the location Thing for the given location ID
	GetLocationThing(thingID string) (locThing IWeatherLocation, err error)

	// Get the configuration of a location
	GetLocation(thingID string) (locCfg LocationConfig, err error)

	// Return the list of configured locations by ID
	GetLocations() []LocationConfig

	// Remove a location
	RemoveLocation(thingID string) error

	// Update or add a location
	// This returns the thingID of the updated location
	UpdateLocation(newloc LocationConfig) (string, error)
}
