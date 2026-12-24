package weather

import (
	"github.com/hiveot/hivekit/go/api"
)

// actions
// Update the location. If the location doesn't exist it is added.
// - input: LocationConfig
const UpdateLocationAction = "updateLocation"

// Remove the location.
// - input: locationID
const RemoveLocationAction = "removeLocation"

// Weather service configuration
type WeatherConfig struct {
	// Available weather providers
	Providers map[string]ProviderConfig `yaml:"providers"`

	// Configured locations
	Locations map[string]LocationConfig `yaml:"locations"`

	// Default provider ID for new locations
	DefaultProvider string `yaml:"defaultProvider,omitempty"`
}

// Create a default weather configuration
func NewWeatherConfig() *WeatherConfig {
	cfg := &WeatherConfig{
		Providers:       make(map[string]ProviderConfig),
		Locations:       make(map[string]LocationConfig),
		DefaultProvider: "",
	}
	return cfg
}

// The weather service
type IWeatherService interface {
	api.IHiveCell

	// Get the instance of the location Thing for the given location ID
	GetLocation(thingID string) (locThing IWeatherLocation, found bool)

	// Remove a location
	RemoveLocation(thingID string)

	// Update or add a location
	UpdateLocation(locID string, newloc LocationConfig) error
}
