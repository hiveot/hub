package providers

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/bindings/weather"
	jsoniter "github.com/json-iterator/go"
)

// TODO: support reading simulation from file for testing
const OpenMeteoProviderID = "open-meteo" // used as default provider
const OpenMeteoBaseURL = "https://api.open-meteo.com/v1/forecast"

// OpenMeteoProvider implementing IWeatherProvider
type OpenMeteoProvider struct {
	baseURL string

	capabilities *weather.ProviderCapabilities

	// map to convert open-meteo to standardized parameter names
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

// readWeather requests the weather from Open-Meteo provider.
// The current/forecast request details are provided in the queryParams.
//
//	lat, lon are the location's coordinates
//	forecastType "current", "hourly", "daily"
//	params is a list of hiveot parameters to read that will be converted
//	 to open-meteo. The names in the result will be converted back from open-meteo
//	 back to standard names.
//
// This returns the raw weather result as a JSON object and a map of requested
// values where the keys are the requested parameters:
//   - for current weather this is a map of parameter:value
//   - for forecast this is a map with "time" and each params,
//     where each is an array of timestamps and parameter values.
func (svc *OpenMeteoProvider) readWeather(
	lat string, lon string, forecastType string, params []string) (
	weatherResult map[string]any, paramValues map[string]any, err error) {

	var rawWeather []byte
	// todo use configured units
	var unitsParams = "&wind_speed_unit=ms&temperature_unit=celsius&precipitation_unit=mm"

	// Simulation file
	if strings.HasPrefix(svc.baseURL, "file://") {
		filename := svc.baseURL[7:]
		buffer, err := os.ReadFile(filename)
		if err != nil {
			slog.Error("Unable to read meteo file", "err", err, "filename", filename)
			return nil, nil, err
		}
		rawWeather = buffer
	} else {
		// convert standard weather parameter names to openmeteo names
		meteo_fields := make([]string, 0, len(params))
		for _, propName := range params {
			paramInfo, found := svc.capabilities.AvailableParams[propName]
			if found {
				meteo_fields = append(meteo_fields, paramInfo.Native)
			}
		}
		fieldParams := strings.Join(meteo_fields, ",")
		// query results are in UTC timezone
		reqURL := fmt.Sprintf("%s?timezone=GMT&latitude=%s&longitude=%s&models=%s",
			svc.baseURL, lat, lon, "gem_seamless")
		reqURL += fmt.Sprintf("%s&%s=%s", unitsParams, forecastType, fieldParams)

		req, _ := http.NewRequest("GET", reqURL, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, nil, err
		}
		rawWeather, err = io.ReadAll(resp.Body)
	}
	weatherJson := make(map[string]any)
	err = jsoniter.Unmarshal(rawWeather, &weatherJson)
	if err != nil {
		return nil, nil, err
	}
	// handle open-meteo error
	_, found := weatherJson["error"]
	if found {
		reason, _ := weatherJson["reason"].(string)
		slog.Info("readWeather: openmeteo returned an error response", "err", reason)
		err = errors.New(reason)
		return nil, nil, err
	}
	// convert openmeteo names to hiveot names
	weatherResult = weatherJson[forecastType].(map[string]interface{})

	paramValues = make(map[string]any)
	// only include the requested parameters in the result values
	for _, paramName := range params {
		var paramValue any
		meteoName, found := svc.capabilities.AvailableParams[paramName]
		if found {
			paramValue, found = weatherResult[meteoName.Native]
		}
		if !found {
			continue
		}
		paramValues[paramName] = paramValue

		// include the weather description if this is a weather code
		// if paramName == weather.WeatherCode {
		// key := utils.DecodeAsString(paramValue, 5)
		// weatherValues[weather.WeatherDescription] = weather.WeatherCodes[key]
		// }
	}
	// // the current forecast has a single time field
	// if forecastType == "current" {
	// 	tsResult, _ := weatherResult["time"]
	// 	tsString := utils.DecodeAsString(tsResult, 0)
	// 	timestamps = []string{tsString}
	// } else {
	// 	// forecasts have an array of timestamps
	// 	// FIXME: this is not crash proof
	// 	tsRaw, _ := weatherResult["time"].([]any)
	// 	timestamps = make([]string, 0, len(tsRaw))
	// 	for _, v := range tsRaw {
	// 		timestamps = append(timestamps, v.(string))
	// 	}
	// }
	// return timestamps, weatherValues, nil
	return weatherResult, paramValues, nil
}

// ReadCurrent requests the current weather from Open-Meteo provider
// open-meteo updates its current weather in 15min intervals.
func (svc *OpenMeteoProvider) ReadCurrentWeather(
	lat string, lon string, params []string) (
	paramValues map[string]any, interval int, err error) {

	if params == nil {
		params = svc.capabilities.CurrentParameters
	}
	slog.Info("ReadCurrentWeather",
		slog.String("lat", lat), slog.String("lon", lon), slog.Int("nrParams", len(params)))

	weatherResult, paramValues, err := svc.readWeather(lat, lon, "current", params)
	if err != nil {
		slog.Info("ReadCurrentWeather <- failed", "err", err.Error())
		return nil, 0, err
	}
	timestamp, _ := weatherResult["time"]
	_ = timestamp
	intervalAny, _ := weatherResult["interval"]
	if intervalAny != nil {
		interval = utils.DecodeAsInt(intervalAny)
	}

	// this includes the params and a timestamp
	slog.Info("ReadCurrentWeather <- result", slog.Int("nrParams", len(paramValues)))
	return paramValues, interval, nil
}

func (svc *OpenMeteoProvider) ReadHourlyForecast(lat string, lon string, param string) (
	[]msg.ThingValue, error) {

	if param == "" {
		return nil, fmt.Errorf("Missing parameter")
	}
	slog.Info("ReadHourlyForecast",
		slog.String("lat", lat), slog.String("lon", lon), "param", param)

	// weatherResults holds an array of timestamps
	// while paramValues holds an array of corresponding values for 'param' of type any
	weatherResult, paramValues, err := svc.readWeather(lat, lon, "hourly", []string{param})
	if err != nil {
		slog.Info("ReadCurrentWeather <- failed", "err", err.Error())
		return nil, err
	}
	timestamps, ok := weatherResult["time"].([]any)
	forecastValues, ok2 := paramValues[param].([]any)
	if !ok || !ok2 {
		err = fmt.Errorf("ReadHourlyForecast: Unable to convert weather forecast values")
	}
	tvList := make([]msg.ThingValue, 0, len(timestamps))
	for i, ts := range timestamps {
		raw := forecastValues[i]
		tsString, _ := ts.(string)
		tv := msg.NewThingValue(raw, tsString, "") // todo unit
		tvList = append(tvList, *tv)
	}
	slog.Info("ReadCurrentWeather <- result", slog.Int("nrValues", len(tvList)))
	return tvList, nil
}

// NewOpenMeteoProvider creates a new instance of the open-meteo weather provider
func NewOpenMeteoProvider() *OpenMeteoProvider {

	// map for converting openmeteo to standardized parameters and obtain the defaults
	// to query from the same map.
	forecast_default_params := make([]string, 0)
	paramNameFromOpenMeteo := make(map[string]string)
	availableParams := OpenMeteoWeatherParams
	for k, v := range availableParams {
		paramNameFromOpenMeteo[v.Native] = k
		if v.Default {
			forecast_default_params = append(forecast_default_params, k)
		}
	}
	cap := &weather.ProviderCapabilities{
		Defaults: weather.LocationDefaults{
			PollInterval:        15 * 60,
			MinCurrentInterval:  5 * 60,
			MinForecastInterval: 10 * 60,
			// WindSpeedUnits:      "ms", // meters per second
		},
		HasHourlyForecast:  true,
		HasCurrentWeather:  true,
		CurrentParameters:  forecast_default_params,
		ForecastParameters: forecast_default_params,
		AvailableParams:    availableParams,
	}
	// last, create the provider
	provider := &OpenMeteoProvider{
		baseURL:                 OpenMeteoBaseURL,
		capabilities:            cap,
		paramNamesFromOpenMeteo: paramNameFromOpenMeteo,
	}
	var _ weather.IWeatherProvider = provider // interface check

	return provider
}
