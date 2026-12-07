package weather

import "github.com/hiveot/hivekit/go/api/vocab"

// List of standard weather parameter IDs
const (
	// 1 kPa = 0.00986923 atm, 0.145038 psi
	// 1 atm == 101.325 kPa, 14.696 psi
	PressureSealevel         = vocab.PropEnvPressureSeaLevel //
	PressureSurface          = vocab.PropEnvPressureSurface  //
	CloudCover               = vocab.PropEnvCloudCover       // %
	Dewpoint2M               = vocab.PropEnvDewpoint         //
	Humidity                 = vocab.PropEnvHumidity         // %s
	Precipitation            = vocab.PropEnvPrecipitation    // rain+snow mm/hour
	PrecipitationProbability = "precipitation_probablility"
	Rain                     = vocab.PropEnvRain            // mm/hour
	SoilTemperature0         = vocab.PropEnvTemperatureSoil // celcius at 0cm
	Showers                  = vocab.PropEnvShowers         // mm/hour
	Snow                     = vocab.PropEnvSnow            // mm/hour
	SnowDepth                = "snow_depth"                 // cm
	Temperature              = vocab.PropEnvTemperature     // celcius
	WeatherCode              = vocab.PropEnvWeatherCode     // m/s
	Visibility               = vocab.PropEnvVisibility
	WindGusts10M             = vocab.PropEnvWindGusts     // ms/s
	WindDirection10M         = vocab.PropEnvWindDirection // 0-359 degrees
	WindHeading10M           = vocab.PropEnvWindHeading   // 0-359 degrees
	WindSpeed10M             = vocab.PropEnvWindSpeed     // m/s
)

// weather units
const (
	HumidityUnit      = vocab.UnitPercent
	PercipitationUnit = vocab.UnitMillimeterPerHour
	PressureUnit      = vocab.UnitHectoPascal
	TemperatureUnit   = vocab.UnitCelcius
	WindDirectionUnit = vocab.UnitDegree
	WindSpeedUnit     = vocab.UnitMeterPerSecond
)

// CurrentWeather holds the response data for the current weather (non-forecast)
// type CurrentWeather struct {
// 	Temperature         string `json:"temperature"`
// 	Humidity            string `json:"humidity"`
// 	AtmoPressureMsl     string `json:"pressureMsl"`
// 	AtmoPressureSurface string `json:"pressureSurface"`
// 	CloudCover          string `json:"cloudCover"`
// 	Rain                string `json:"rain"`          // mm/hour
// 	Snowfall            string `json:"snowfall"`      // mm/hour
// 	Precipitation       string `json:"precipitation"` // rain or snow
// 	Showers             string `json:"showers"`
// 	Updated             string `json:"updated"` // time the weather was updated
// 	WeatherCode         int    `json:"weatherCode"`
// 	WindHeading         string `json:"windHeading"` // 0-359 degrees
// 	WindGusts           string `json:"windGusts"`   // m/s
// 	WindSpeed           string `json:"windSpeed"`   // m/s
// }

// HourlyWeatherForecast holds the hourly forecast
type HourlyWeatherForecast struct {
	Updated string `json:"updated"` // time the forecast was last updated
	// TODO forcast information. Is this provider dependent?
	// how to identify capabilities?
}

// Definition of the capabilities of a weather provider
type ProviderCapabilities struct {
	// AcceptLatLon accepts location by coordinates
	AcceptLatLon bool

	// AcceptCity accepts location by city
	AcceptCity bool

	// HasCurrentWeather accepts request for current weather
	HasCurrentWeather bool

	// HasHourlyForecast accepts requests for hourly forecast
	HasHourlyForecast bool

	// list of available parameters for current weather
	CurrentParameters []string

	// list of available parameters for forecast
	ForecastParameters []string
}

// Definition to access a weather provider
type ProviderConfig struct {
	// ID of the weather provider
	ID string `yaml:"name"`
	// Name of the weather provider
	Name string `yaml:"name"`
	// The base URL for this weather provider. Defaults to the baked-in URL
	BaseURL string `yaml:"baseURL,omitempty"`
	// API-Key for licensed users
	ApiKey string `yaml:"apiKey,omitempty"`
}

// WeatherProvider defined access to a weather service
type IWeatherProvider interface {

	// URL to the provider
	BaseURL() string

	// Return the list of current weather parameters
	GetCapabilities() *ProviderCapabilities

	// Immutable ID of this provider
	GetID() string

	// Human friendly name of the provider
	GetName() string

	// Read the current weather by lat, lon
	//
	//	lat, lon coordinates in latitude and longitude
	//	params list of parameters to retrieve or nil for the common defaults
	ReadCurrentWeather(lat string, lon string, params []string) (map[string]any, error)

	// Read the hourly forecast by lat, lon
	//
	//	lat, lon coordinates in latitude and longitude
	//	params list of parameters to retrieve or nil for the common defaults
	ReadHourlyForecast(lat string, lon string, params []string) (map[string]any, error)
}
