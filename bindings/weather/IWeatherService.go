package weather

import (
	"github.com/hiveot/hivekit/go/api"
)

// actions
const UpdateLocationAction = "addLocation"
const RemoveLocationAction = "removedLocation"

// Weather service configuration
type WeatherConfig struct {
	// Available weather providers
	Providers map[string]ProviderConfig `yaml:"providers"`

	// Configured locations
	Locations map[string]LocationConfig `yaml:"locations"`

	// Default provider
	DefaultProvider string `yaml:"defaultProvider,omitempty"`
}

// Create a default weather configuration
func NewWeatherConfig() WeatherConfig {
	cfg := WeatherConfig{
		Providers:       make(map[string]ProviderConfig),
		Locations:       make(map[string]LocationConfig),
		DefaultProvider: "", // yse tge furst ibe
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
