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

type LocationThing struct {
	*thing.ExposedThing

	// the defaults for unassigned values
	defaults *weather.LocationDefaults

	// the configuration of this location
	cfg weather.LocationConfig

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
//
// TODO: how to handle differences between weather provider capabilites?
//
//		option 1: don't try to generalize too much; each provider is its own service
//		       	   pro: easier to handle different capabilities
//				   pro: more in line with single responsibility principle
//				   con: duplication of managing locations between services
//		option 2: use a list for available and reported properties, per provider
//				   pro: handles most cases
//				   con: not really single responsibility
//		option 3: treat current weather and forecasts as different capabilities
//					pro: separation of concerns
//					con: duplicates providers
//
//	 Step 1: move the TD creation to the provider;
//	 Step 2: make current weather and forecasts a dynamic list provided by the provider
func (loc *LocationThing) CreateTD() *wot.TD {

	thingID := loc.GetID()
	deviceType := vocab.DeviceSensorEnvironment
	title := loc.cfg.Title
	tdoc := wot.NewTD(thingID, title, deviceType)
	tdoc.Description = "Current weather for " + loc.cfg.Title

	// Attributes

	prop := tdoc.AddProperty(weather.PropNameCurrentUpdated, "Current Weather Updated",
		"Time the current weather was last updated",
		wot.DataTypeDateTime)
	prop.ReadOnly = true

	prop = tdoc.AddProperty(weather.PropNameWeatherProvider, "Weather Provider",
		"The weather provider for this location",
		wot.DataTypeString)
	prop.Enum = []any{providers.OpenMeteoProviderID}
	prop.Default = loc.defaults.DefaultProvider

	// Configuration

	prop = tdoc.AddProperty(weather.PropNameCurrentEnabled, "Enable Current Weather",
		"Enable read the current weather",
		wot.DataTypeBool)
	prop.ReadOnly = false
	prop.Default = loc.defaults.DefaultCurrentEnabled

	prop = tdoc.AddProperty(weather.PropNameCurrentInterval, "Current Weather Updates",
		"Interval in seconds the current weather is updated",
		wot.DataTypeInteger)
	prop.Unit = vocab.UnitSecond
	prop.Minimum = float64(loc.defaults.MinCurrentInterval)
	prop.Default = loc.defaults.DefaultCurrentInterval
	prop.ReadOnly = false

	prop = tdoc.AddProperty(weather.PropNameHourlyEnabled, "Enable Hourly Forecast",
		"Enable reading the weather forecast",
		wot.DataTypeBool)
	prop.Default = loc.defaults.DefaultHourlyEnabled
	prop.ReadOnly = false

	prop = tdoc.AddProperty(weather.PropNameHourlyInterval, "Hourly Forecast Interval",
		"Interval to update the hourly forecast",
		wot.DataTypeInteger)
	prop.ReadOnly = false
	prop.Default = loc.defaults.DefaultHourlyForecastInterval
	prop.Unit = vocab.UnitSecond

	prop = tdoc.AddProperty(weather.PropNameHourlyUpdated, "Hourly Forecast Updated time",
		"Time the hourly weather forecast was last updated",
		wot.DataTypeDateTime)
	prop.ReadOnly = true

	prop = tdoc.AddProperty(vocab.PropLocationLatitude, "Latitude",
		"Location latitude",
		wot.DataTypeNumber)
	prop.ReadOnly = false
	prop.AtType = vocab.PropLocationLatitude
	prop = tdoc.AddProperty(vocab.PropLocationLongitude, "Longitude",
		"Location longitude",
		wot.DataTypeNumber)
	prop.ReadOnly = false
	prop.AtType = vocab.PropLocationLongitude

	prop = tdoc.AddProperty(vocab.PropLocationName, "Name",
		"Location Name",
		wot.DataTypeString)
	prop.ReadOnly = false

	// Events with the current weather

	ev := tdoc.AddEvent(vocab.PropEnvHumidity, "Relative Humidity", "",
		&wot.DataSchema{
			Unit:   vocab.UnitPercent,
			Type:   wot.DataTypeInteger,
			AtType: vocab.PropEnvHumidity,
		})

	ev = tdoc.AddEvent(vocab.PropEnvPrecipitation, "Precipitation",
		"Rain or snow precipiation",
		&wot.DataSchema{
			Unit:   vocab.UnitMilliMeter,
			Type:   wot.DataTypeInteger,
			AtType: vocab.PropEnvPrecipitation,
		})

	ev = tdoc.AddEvent(vocab.PropEnvPressureSeaLevel, "Sea Level Pressure",
		"Sea level equivalent pressure at "+tdoc.Title,
		&wot.DataSchema{
			Unit:   vocab.UnitHectoPascal, // default hpa (=mbar)
			Type:   wot.DataTypeNumber,
			AtType: vocab.PropEnvPressureSeaLevel,
		})
	ev = tdoc.AddEvent(vocab.PropEnvPressureSurface, "Surface Pressure",
		"Surface pressure at "+tdoc.Title,
		&wot.DataSchema{
			Unit:   vocab.UnitHectoPascal,
			Type:   wot.DataTypeNumber,
			AtType: vocab.PropEnvPressureSurface,
		})

	ev = tdoc.AddEvent(vocab.PropEnvRain, "Rain", "Rainfall amount last hour",
		&wot.DataSchema{
			Unit:   vocab.UnitMilliMeter,
			Type:   wot.DataTypeNumber,
			AtType: vocab.PropEnvRain,
		})

	ev = tdoc.AddEvent(vocab.PropEnvSnow, "Snow", "Snowfall amount last hour",
		&wot.DataSchema{
			Unit:   vocab.UnitMilliMeter,
			Type:   wot.DataTypeNumber,
			AtType: vocab.PropEnvSnow,
		})

	ev = tdoc.AddEvent(vocab.PropEnvTemperature, "Temperature",
		"Temperature at 10 meter",
		&wot.DataSchema{
			Unit:   vocab.UnitCelcius,
			Type:   wot.DataTypeNumber,
			AtType: vocab.PropEnvTemperature,
		})

	ev = tdoc.AddEvent(vocab.PropEnvWindHeading, "Wind Direction",
		"Wind heading at 10 meter in 0-359 degree",
		&wot.DataSchema{
			Unit:   vocab.UnitDegree,
			Type:   wot.DataTypeInteger,
			AtType: vocab.PropEnvWindHeading,
		})

	ev = tdoc.AddEvent(vocab.PropEnvWindGusts, "Wind Gusts", "",
		&wot.DataSchema{
			//Unit: vocab.UnitMeterPerSecond,
			Unit:   vocab.UnitKilometerPerHour, // TODO: configurable
			Type:   wot.DataTypeNumber,
			AtType: vocab.PropEnvWindGusts,
		})

	ev = tdoc.AddEvent(vocab.PropEnvWindSpeed, "Wind Speed", "",
		&wot.DataSchema{
			//Unit: vocab.UnitMeterPerSecond,
			Unit:   vocab.UnitKilometerPerHour, // TODO: configurable
			Type:   wot.DataTypeNumber,
			AtType: vocab.PropEnvWindSpeed,
		})

	_ = ev

	return tdoc
}

// Handle a request for a location
func (loc *LocationThing) HandleRequest(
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
		case weather.PropNameCurrentEnabled:
			loc.cfg.CurrentEnabled = utils.DecodeAsBool(req.Input)
			newValue = loc.cfg.CurrentEnabled
		case weather.PropNameCurrentInterval:
			newInterval := utils.DecodeAsInt(req.Input)
			if newInterval < 0 {
				newInterval = loc.cfg.CurrentInterval
			} else if newInterval < loc.defaults.MinCurrentInterval {
				err = fmt.Errorf("HandleLocationRequest: invalid interval '%d seconds' for obtaining current weather", newInterval)
				break
			}
			loc.cfg.CurrentInterval = newInterval
			newValue = newInterval
		case weather.PropNameWeatherProvider:
			newProvider := utils.DecodeAsString(req.Input, 0)
			err = loc.SetProvider(newProvider)
		case weather.PropNameHourlyEnabled:
			loc.cfg.HourlyEnabled = utils.DecodeAsBool(req.Input)
			newValue = loc.cfg.HourlyEnabled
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

// Interval poll the weather provider for weather updates
func (loc *LocationThing) Poll() (err error) {

	// var currentWeather weather.CurrentWeather
	var currentInterval int

	// each location can have its own interval
	currentInterval = loc.cfg.CurrentInterval
	if currentInterval <= loc.defaults.MinCurrentInterval {
		currentInterval = loc.defaults.DefaultCurrentInterval
	}
	nextPoll := loc.lastCurrentPoll.Add(time.Second * time.Duration(currentInterval))
	if nextPoll.Before(time.Now()) {
		var err2 error
		currentWeather, err2 := loc.provider.ReadCurrentWeather(
			loc.cfg.Latitude, loc.cfg.Longitude, nil)

		if err2 == nil {
			loc.mux.Lock()
			loc.currentWeather = currentWeather
			loc.mux.Unlock()
			slog.Info("Poll successfull",
				slog.String("locationID", loc.GetID()),
				slog.String("provider", loc.provider.GetName()),
			)
			loc.PubCurrentWeather(currentWeather, true)
		}
		// keep track of the last error but don't stop polling
		if err2 != nil {
			err = err2
		}
		loc.mux.Lock()
		loc.lastCurrentPoll = time.Now()
		loc.mux.Unlock()
	}
	return err
}

// Publish a notification with the current weather
func (loc *LocationThing) PubCurrentWeather(currentWeather map[string]any, onlyChanges bool) {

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
func (loc *LocationThing) PubAttr() {
	loc.mux.RLock()
	config := loc.cfg
	loc.mux.RUnlock()

	propMap := map[string]any{
		weather.PropNameCurrentEnabled:  config.CurrentEnabled,
		weather.PropNameCurrentInterval: config.CurrentInterval,
		weather.PropNameCurrentUpdated:  "",
		weather.PropNameHourlyEnabled:   config.HourlyEnabled,
		weather.PropNameHourlyInterval:  config.HourlyInterval,
		weather.PropNameHourlyUpdated:   "",
		weather.PropNameWeatherProvider: config.WeatherProvider,
		vocab.PropLocationLatitude:      config.Latitude,
		vocab.PropLocationLongitude:     config.Longitude,
		vocab.PropLocationName:          config.Title,
	}
	loc.PubProperties(propMap, true)
}

func (loc *LocationThing) SetProvider(providerID string) error {
	return fmt.Errorf("SetProvider is not yet implemented")
	// _, isProvider := loc.Providers[newProvider]
	// if !isProvider {
	// 	err = fmt.Errorf("HandleLocationRequest: unknown weather provider: %s", newProvider)
	// 	break
	// }
	// loc.cfg.WeatherProvider = newProvider
	// newValue = newProvider
}

// Create a new instance of the weather location Thing
//
//	locID is the location thing ID
//	cfg is the location configuration
//	defaults are the default location values
func NewLocationThing(
	locID string,
	cfg weather.LocationConfig,
	defaults *weather.LocationDefaults,
	provider weather.IWeatherProvider) *LocationThing {

	locThing := &LocationThing{
		ExposedThing: thing.NewExposedThing(locID, nil),
		defaults:     defaults,
		cfg:          cfg,
		provider:     provider,
	}
	return locThing
}
