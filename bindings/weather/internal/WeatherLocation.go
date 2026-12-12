package internal

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/vocab"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/thing"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/bindings/weather"
	"github.com/hiveot/hub/bindings/weather/providers"
)

type WeatherLocation struct {
	*thing.ExposedThing

	// the configuration of this location
	cfg *weather.LocationConfig

	// The provider for this location's weather
	provider weather.IWeatherProvider

	// The current weather status obtained in the last poll
	currentWeather  map[string]any
	lastCurrentPoll time.Time

	// The hourly forcast for this location obtained in the forcast poll
	hourlyForecasts        weather.HourlyWeatherForecast
	lastHourlyForecastPoll time.Time

	// mutex for upgrading the collected weather info
	mux sync.RWMutex
}

// CreateLocationTD creates a Thing TD describing this weather location.
func (loc *WeatherLocation) CreateTD() *wot.TD {

	thingID := loc.GetID()
	deviceType := vocab.DeviceSensorEnvironment
	title := loc.cfg.Title
	tdoc := wot.NewTD(thingID, title, deviceType)
	tdoc.Description = "Current weather for " + loc.cfg.Title

	// Attributes

	prop := tdoc.AddProperty(weather.PropNameWeatherProvider, "Weather Provider",
		"The weather provider for this location",
		wot.DataTypeString)
	prop.Enum = []any{providers.OpenMeteoProviderID}
	prop.Default = loc.provider.GetName()
	prop.ReadOnly = true

	// Configuration
	prop = tdoc.AddProperty(vocab.PropLocationLatitude, "Latitude",
		"Location latitude",
		wot.DataTypeNumber)
	prop.ReadOnly = true
	prop.AtType = vocab.PropLocationLatitude
	prop = tdoc.AddProperty(vocab.PropLocationLongitude, "Longitude",
		"Location longitude",
		wot.DataTypeNumber)
	prop.ReadOnly = true
	prop.AtType = vocab.PropLocationLongitude

	prop = tdoc.AddProperty(vocab.PropLocationName, "Name",
		"Location Name",
		wot.DataTypeString)
	prop.ReadOnly = true

	// Add available weather parameters as events
	caps := loc.provider.GetCapabilities()
	for evName, info := range caps.AvailableParams {
		ev := tdoc.AddEvent(evName,
			info.Title+" changed", "",
			&wot.DataSchema{
				Title:       info.Title,
				Description: info.Description,
				Unit:        info.Unit,
				Type:        info.DataType,
				AtType:      evName,
			})
		_ = ev
	}

	return tdoc
}

// Handle a request for a location
func (loc *WeatherLocation) HandleRequest(
	req *msg.RequestMessage, replyTo msg.ResponseHandler) error {

	var err error
	var newValue any // if newValue is set the property is published

	slog.Info("HandleLocationRequest",
		slog.String("thingID", req.ThingID),
		slog.String("name", req.Name),
		slog.String("senderID", req.SenderID))

	switch req.Operation {
	//update location configuration
	case wot.OpWriteProperty:

		switch req.Name {
		case weather.PropNamePollInterval:
			newIntervalSec := utils.DecodeAsInt(req.Input)
			err = loc.SetPollInterval(newIntervalSec)
			newValue = newIntervalSec
		// case weather.PropNameWeatherProvider:
		// 	newProvider := utils.DecodeAsString(req.Input, 0)
		// 	err = loc.SetProvider(newProvider)
		case vocab.PropLocationLatitude:
			loc.cfg.Latitude = utils.DecodeAsString(req.Input, 0)
			newValue = loc.cfg.Latitude
		case vocab.PropLocationLongitude:
			loc.cfg.Longitude = utils.DecodeAsString(req.Input, 0)
			newValue = loc.cfg.Longitude
		case vocab.PropLocationName:
			loc.cfg.Title = utils.DecodeAsString(req.Input, 0)
			newValue = loc.cfg.Title
		default:
			err = fmt.Errorf("HandleLocationRequest: '%s' is not a configuration", req.Name)
		}
	default:
		return loc.ExposedThing.HandleRequest(req, replyTo)
	}
	if err != nil {
		slog.Warn(err.Error())
	}

	resp := req.CreateResponse(newValue, err)
	return replyTo(resp)
}

// Heartbeat for updates
func (loc *WeatherLocation) HeartBeat() {
	var err error
	// var currentWeather weather.CurrentWeather
	currentInterval := loc.cfg.PollingInterval
	nextPoll := loc.lastCurrentPoll.Add(time.Second * time.Duration(currentInterval))
	if nextPoll.Before(time.Now()) {
		err2 := loc.Poll()

		// keep track of the last error but don't stop polling
		if err2 != nil {
			err = err2
		}
		loc.mux.Lock()
		loc.lastCurrentPoll = time.Now()
		loc.mux.Unlock()
	}
	if err != nil {
		slog.Info("HeartBeat error:", "err", err.Error())
	}
	return
}

// Force a poll of the current weather and publish update events
func (loc *WeatherLocation) Poll() error {
	currentWeather, interval, err := loc.provider.ReadCurrentWeather(
		loc.cfg.Latitude, loc.cfg.Longitude, nil)
	_ = interval

	if err == nil {
		loc.mux.Lock()
		loc.currentWeather = currentWeather
		loc.mux.Unlock()
		slog.Info("Poll successfull",
			slog.String("locationID", loc.GetID()),
			slog.String("provider", loc.provider.GetName()),
		)
		loc.PubCurrentWeather(currentWeather, true)
	}
	return err
}

// Publish a notification with the current weather
// The notification is based on the setting in loc.defaults.ParamsAsEvents and ParamsAsProperties
func (loc *WeatherLocation) PubCurrentWeather(currentWeather map[string]any, onlyChanges bool) {

	//
	for k, v := range currentWeather {
		loc.PubEvent(k, v, onlyChanges)
	}
	// todo: configure unit
	// windGustsKph := math.Round(float64(windGusts) * 3.6)
	// windSpeedKph := math.Round(float64(windSpeed) * 3.6)
	// loc.PubEvent(vocab.PropEnvWindGusts, windGustsKph, onlyChanges) // m/s -> km/h
	// loc.PubEvent(vocab.PropEnvWindSpeed, windSpeedKph, onlyChanges) // m/s -> km/h

}

// Publish a notification with the thing configuration and attributes
// This is only needed once after its TD is published so that ReadAllProperties will
// know about them.
func (loc *WeatherLocation) PubAttr() {
	loc.mux.RLock()
	config := loc.cfg
	loc.mux.RUnlock()

	propMap := map[string]any{
		weather.PropNameWeatherProvider: loc.provider.GetName(),
		// weather.PropNameWeatherProvider: config.ProviderID,
		weather.PropNamePollInterval: config.PollingInterval,
		vocab.PropLocationLatitude:   config.Latitude,
		vocab.PropLocationLongitude:  config.Longitude,
		vocab.PropLocationName:       config.Title,
	}
	loc.PubProperties(propMap, true)
}

// Change the polling interval for this location
func (loc *WeatherLocation) SetPollInterval(newIntervalSec int) error {
	cap := loc.provider.GetCapabilities()
	if newIntervalSec < cap.Defaults.MinCurrentInterval {
		err := fmt.Errorf("SetPollInterval: interval '%d' is too low. Limit is '%d'",
			newIntervalSec, cap.Defaults.MinCurrentInterval)
		slog.Info(err.Error())
		return err
	}
	loc.cfg.PollingInterval = newIntervalSec
	return nil
}

// func (loc *LocationThing) SetProvider(providerID string) error {
// 	return fmt.Errorf("SetProvider is not yet implemented")
// 	// _, isProvider := loc.Providers[newProvider]
// 	// if !isProvider {
// 	// 	err = fmt.Errorf("HandleLocationRequest: unknown weather provider: %s", newProvider)
// 	// 	break
// 	// }
// 	// loc.cfg.WeatherProvider = newProvider
// 	// newValue = newProvider
// }

// Start the weather location.
// This publishes its properties so they can be read.
// Note that events are published at the heartbeat
func (svc *WeatherLocation) Start() {
	svc.PubAttr()
}

// UpdateLocation updates a location.
// Optionally include a provider if changed.
func (svc *WeatherLocation) UpdateLocation(
	locConfig *weather.LocationConfig, provider weather.IWeatherProvider) error {

	if provider == nil {
		return fmt.Errorf("Invalid provider")
	}
	svc.cfg = locConfig
	svc.PubAttr()
	return nil
}

// Create a new instance of the weather location Thing
//
//	locID is the location thing ID
//	cfg is the location configuration
//	defaults are the default location values
func NewWeatherLocation(
	locID string,
	cfg *weather.LocationConfig,
	provider weather.IWeatherProvider) *WeatherLocation {

	// set defaults
	cfg.ProviderID = provider.GetID()
	if cfg.PollingInterval == 0 {
		cfg.PollingInterval = provider.GetCapabilities().Defaults.PollInterval
	}

	locThing := &WeatherLocation{
		ExposedThing: thing.NewExposedThing(locID, nil),
		cfg:          cfg,
		provider:     provider,
	}

	var _ weather.IWeatherLocation = locThing
	return locThing
}
