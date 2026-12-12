package weather

import (
	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/vocab"
)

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
	UVIndex                  = "uv_index"
	Visibility               = vocab.PropEnvVisibility
	WeatherCode              = vocab.PropEnvWeatherCode   // wmo code
	WeatherDescription       = vocab.PropEnvWeatherDescr  // wmo description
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

// WMO Weather interpretation codes (WW)
var WeatherCodes = map[string]string{
	"0":  "Clear sky",
	"1":  "Mainly clear",
	"2":  "Partly cloudy",
	"3":  "Overcast",
	"45": "Fog",
	"48": "Depositing rime fog",
	"51": "Light drizzle",
	"53": "Moderate drizzle",
	"55": "Dense drizzle",
	"56": "Light freezing drizzle",
	"57": "Dense freezing drizzle",
	"61": "Slight rain",
	"63": "Moderate rain",
	"65": "Heavy rain",
	"66": "Light freezing rain",
	"67": "Heavy freezing rain",
	"71": "Slight snowfall",
	"73": "Moderate snowfall",
	"75": "Heavy snowfall",
	"77": "Snow grains",
	"80": "Slight rain showers",
	"81": "Moderate rain showers",
	"82": "Violent rain showers",
	"85": "Slight snow showers",
	"86": "Heavy snow showers",
	"95": "Thunderstorm",
	"96": "Thunderstorm with slight hail",
	"97": "Heavy thunderstorm",
	"99": "Thunderstorm with heavy hail",
}

// HourlyWeatherForecast holds the hourly forecast
type HourlyWeatherForecast struct {
	Updated string `json:"updated"` // time the forecast was last updated
	// TODO forcast information. Is this provider dependent?
	// how to identify capabilities?
}

// Definition of available weather parameter as defined by the provider
// These will be used to generate the TD
type WeatherParam struct {
	// Include the parameter in the query of no parameters are specified
	Default bool
	// Native ID from the weather provider
	Native string
	// Short title of the parameter
	Title string
	// Description of the parameter
	Description string
	// WoT Datatype
	DataType string // wot.DataTypeString, ...
	// Data unit. See also vocab.Unit...
	Unit string
}

// Definition of the capabilities of a weather provider
type ProviderCapabilities struct {
	AvailableParams map[string]WeatherParam

	// Default settings for new locations for this provider
	Defaults LocationDefaults

	// HasCurrentWeather accepts request for current weather
	HasCurrentWeather bool

	// HasHourlyForecast accepts requests for hourly forecast
	HasHourlyForecast bool

	// list of available parameters for current weather
	CurrentParameters []string

	// list of available parameters for hourly and daily forecast
	ForecastParameters []string
}

// Definition to access a weather provider
type ProviderConfig struct {
	// ID of the weather provider
	// ID string `yaml:"id"`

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
	//
	// This returns a map of paramName:value, and the provider reported update interval in seconds
	ReadCurrentWeather(lat string, lon string, params []string) (map[string]any, int, error)

	// Read the hourly forecast by lat, lon
	//
	//	lat, lon coordinates in latitude and longitude
	//	param  parameters to retrieve
	//
	// This returns a map of UTC timestamp:value of the requested parameter
	ReadHourlyForecast(lat string, lon string, param string) ([]msg.ThingValue, error)
}
