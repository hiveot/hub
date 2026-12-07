package weather

const WeatherServiceCellType = "weather"

// read-only properties that are not subscribeable
const PropNameCurrentUpdated = "currentUpdated"
const PropNameHourlyUpdated = "hourlyUpdated"

// configuration properties
const PropNameCurrentEnabled = "currentEnabled"
const PropNameCurrentInterval = "currentInterval"
const PropNameWeatherProvider = "weatherProvider"
const PropNameHourlyEnabled = "hourlyEnabled"
const PropNameHourlyInterval = "hourlyInterval"
const PropNameWindSpeedUnits = "windSpeedUnits"

// actions
const UpdateLocationAction = "addLocation"
const RemoveLocationAction = "removedLocation"

// WeatherLocationDefaults holds the default values for a new location
type LocationDefaults struct {

	// The default weather provider if not specified in the location
	DefaultProvider string `yaml:"defaultProvider"`

	// Default polling interval for current weather in seconds
	DefaultCurrentEnabled         bool `yaml:"defaultCurrentEnabled,omitempty"`
	DefaultCurrentInterval        int  `yaml:"defaultCurrentInterval,omitempty"`
	DefaultHourlyEnabled          bool `yaml:"defaultHourlyEnabled,omitempty"`
	DefaultHourlyForecastInterval int  `yaml:"defaultHourlyForecastInterval,omitempty"`

	WindSpeedUnits string `yaml:"windSpeedUnits,omitempty"`

	// Minimum allowable polling interval for current weather in seconds
	MinCurrentInterval  int `yaml:"minCurrentInterval,omitempty"`
	MinForecastInterval int `yaml:"minForecastInterval,omitempty"`

	// Providers map[string]WeatherProvider `yaml:"providers"`

	// pre-configured locations by thingID
	// these do not accept modification
	// Locations map[string]WeatherLocationConfig `yaml:"locations"`
}

// NewWeatherConfig creates a new default weather binding configuration
func NewLocationDefaults() LocationDefaults {
	defaults := LocationDefaults{
		DefaultProvider:               "open-meteo", // must match providers.OpenMeteoProviderID
		DefaultCurrentInterval:        15 * 60,
		DefaultHourlyForecastInterval: 60 * 60,
		DefaultCurrentEnabled:         true,
		DefaultHourlyEnabled:          false,
		MinCurrentInterval:            5 * 60,
		MinForecastInterval:           10 * 60,
		//
		WindSpeedUnits: "ms", // meters per second
	}
	return defaults
}

// LocationConfig holds the configuration for a weather location
// A location can be added through the binding config.
// (future plan is to allow managing locations using actions)
type LocationConfig struct {
	// ThingID and description of the location
	ID          string `yaml:"ID,omitempty"`
	Description string `yaml:"description,omitempty"`
	Latitude    string `yaml:"latitude"`
	Longitude   string `yaml:"longitude"`
	Title       string `yaml:"name"`

	// Enable/disable current weather lookup for this location
	CurrentEnabled bool `yaml:"currentEnabled,omitempty"`
	// override nr of seconds interval to poll current weather
	CurrentInterval int `yaml:"currentInterval,omitempty"`

	// Enable/disable current weather lookup for this location
	HourlyEnabled bool `yaml:"forecastEnabled,omitempty"`
	// HourlyInterval interval to obtain the next hourly forecast. Default 3600
	HourlyInterval int `yaml:"hourlyInterval,omitempty"`

	// WeatherProvider optionally overrides the default provider
	WeatherProvider string `yaml:"provider,omitempty"`
}

// weather sources
type WeatherConfig struct {
	// Available weather providers
	Providers map[string]ProviderConfig `yaml:"providers"`

	// Default settings for new locations
	Defaults LocationDefaults `yaml:"defaults,omitempty"`

	// Configured locations
	Locations map[string]LocationConfig `yaml:"locations"`
}

// Create a default weather configuration
func NewWeatherConfig() WeatherConfig {
	cfg := WeatherConfig{
		Defaults:  NewLocationDefaults(),
		Providers: make(map[string]ProviderConfig),
		Locations: make(map[string]LocationConfig),
	}
	return cfg
}
