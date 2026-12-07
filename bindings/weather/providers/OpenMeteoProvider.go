package providers

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/hiveot/hub/bindings/weather"
	jsoniter "github.com/json-iterator/go"
)

// TODO: support reading simulation from file for testing
const OpenMeteoProviderID = "open-meteo"
const OpenMeteoBaseURL = "https://api.open-meteo.com/v1/forecast"

// Map of hiveot names to open-meteo parameter names
var paramNameToOpenMeteo = map[string]string{
	weather.CloudCover:       "cloud_cover",
	weather.Precipitation:    "precipitation",
	weather.PressureSealevel: "pressure_msl",
	weather.Rain:             "rain",
	weather.Humidity:         "relative_humidity_2m",
	weather.Showers:          "showers",
	weather.Snow:             "snowfall",
	weather.SoilTemperature0: "soil_temperature_0cm",
	weather.PressureSurface:  "surface_pressure",
	weather.Temperature:      "temperature_2m",
	weather.WeatherCode:      "weather_code",
	weather.WindSpeed10M:     "wind_speed_10m",
	weather.WindDirection10M: "wind_direction_10m",
	weather.WindGusts10M:     "wind_gusts_10m",
}

// The default list of current weather parameters to use if none are specified
var current_default_params = []string{
	weather.Humidity,
	weather.PressureSealevel,
	weather.Precipitation,
	weather.Showers,
	weather.Rain,
	weather.Temperature,
	weather.WindDirection10M,
	weather.WindGusts10M,
	weather.WindSpeed10M,
	weather.WeatherCode,
}

// available properties for current weather
var current_params = append(current_default_params,
	weather.CloudCover,
	weather.PressureSurface,
	weather.Visibility,
)

// The default list of forecasted weather parameters to use if none are specified
var forecast_default_params = []string{
	weather.Humidity,
	weather.PressureSealevel,
	weather.Precipitation,
	weather.Showers,
	weather.Temperature,
	weather.WindDirection10M,
	weather.WindGusts10M,
	weather.WindSpeed10M,
	weather.WeatherCode,
}

var forecast_params = append(forecast_default_params,
	weather.CloudCover,
	weather.PrecipitationProbability,
	weather.PressureSurface,
	weather.SnowDepth,
	weather.SoilTemperature0,
	weather.Visibility,
)

// OpenMeteoProvider implementing IWeatherProvider
type OpenMeteoProvider struct {
	baseURL string

	capabilities *weather.ProviderCapabilities
	// map to convert parameter names to open-meteo names
	paramNamesToOpenMeteo map[string]string
	// map to convert parameter names from open-meteo names
	paramNamesFromOpenMeteo map[string]string
}

func (svc *OpenMeteoProvider) BaseURL() string {
	return svc.baseURL
}

func (svc *OpenMeteoProvider) GetCapabilities() *weather.ProviderCapabilities {
	return svc.capabilities
}

func (svc *OpenMeteoProvider) GetID() string {
	return OpenMeteoProviderID
}

func (svc *OpenMeteoProvider) GetName() string {
	return "Open-Meteo"
}

// ReadCurrent requests the current weather from Open-Meteo provider
func (svc *OpenMeteoProvider) ReadCurrentWeather(
	lat string, lon string, params []string) (map[string]any, error) {

	var rawWeather []byte

	if params == nil {
		params = current_default_params
	}

	// Simulation file
	if strings.HasPrefix(svc.baseURL, "file://") {
		filename := svc.baseURL[7:]
		buffer, err := os.ReadFile(filename)
		if err != nil {
			slog.Error("Unable to read meteo file", "err", err, "filename", filename)
			return nil, err
		}
		rawWeather = buffer
	} else {
		// http request
		// create the list of fields to query
		meteo_fields := make([]string, 0, len(params))
		for _, propName := range params {
			fieldName, _ := svc.paramNamesToOpenMeteo[propName]
			meteo_fields = append(meteo_fields, fieldName)
		}
		currentFields := fmt.Sprintf("&current=%s", strings.Join(meteo_fields, ","))
		timezone := "America/Los_Angeles"

		reqURL := fmt.Sprintf(svc.baseURL+"?timezone=%s&latitude=%s&longitude=%s"+
			// units are hard coded for now
			"&wind_speed_unit=ms&temperature_unit=celsius&precipitation_unit=mm"+
			"&models=gem_seamless"+
			"&current=%s",
			timezone, lat, lon, currentFields)

		req, _ := http.NewRequest("GET", reqURL, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		rawWeather, err = io.ReadAll(resp.Body)
	}
	weatherJson := make(map[string]any)
	err := jsoniter.Unmarshal(rawWeather, &weatherJson)
	if err != nil {
		return nil, err
	}
	// handle open-meteo error
	_, found := weatherJson["error"]
	if found {
		reason, _ := weatherJson["reason"].(string)
		slog.Error("Open-Meteo error:",
			"err", reason)
		err = errors.New(reason)
		return nil, err
	}
	// convert openmeteo names to hiveot names
	currentWeather := weatherJson["current"].(map[string]interface{})
	weatherValues := make(map[string]any)
	for k, v := range currentWeather {
		paramName, found := svc.paramNamesFromOpenMeteo[k]
		if !found {
			// fall back to the unknown key
			paramName = k
		}
		weatherValues[paramName] = v
	}
	return weatherValues, nil
}

func (svc *OpenMeteoProvider) ReadHourlyForecast(lat string, lon string, params []string) (
	map[string]any, error) {

	if params == nil {
		params = forecast_default_params
	}
	return nil, errors.New("not yet implemented")
}

// NewOpenMeteoProvider creates a new instance of the open-meteo weather provider
func NewOpenMeteoProvider() *OpenMeteoProvider {
	// determine the list of weather properties for current weather and hourly forecast
	// currentParams := make([]string, 0, len(currentPropMap))
	// for _, v := range currentPropMap {
	// 	currentParams = append(currentParams, v)
	// }
	// forecastParams := make([]string, 0, len(forecastPropMap))
	// for _, v := range forecastPropMap {
	// 	forecastParams = append(forecastParams, v)
	// }
	cap := &weather.ProviderCapabilities{
		AcceptLatLon:       true,
		AcceptCity:         false,
		HasHourlyForecast:  true,
		HasCurrentWeather:  true,
		CurrentParameters:  current_params,
		ForecastParameters: forecast_params,
	}

	// map for converting openmeteo to hiveot parameters
	paramNameFromOpenMeteo := make(map[string]string)
	for k, v := range paramNameToOpenMeteo {
		paramNameFromOpenMeteo[v] = k
	}
	// last, create the provider
	provider := &OpenMeteoProvider{
		baseURL:                 OpenMeteoBaseURL,
		capabilities:            cap,
		paramNamesFromOpenMeteo: paramNameFromOpenMeteo,
		paramNamesToOpenMeteo:   paramNameToOpenMeteo,
	}
	var _ weather.IWeatherProvider = provider // interface check

	return provider
}
