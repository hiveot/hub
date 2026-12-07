package internal

import (
	"github.com/hiveot/hivekit/go/api/vocab"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hub/bindings/weather"
	"github.com/hiveot/hub/bindings/weather/providers"
)

// CreateBindingTD creates a Thing TD of this service
// This binding exposes the TD of itself.
func (svc *WeatherService) CreateBindingTD(serviceID string) *wot.TD {
	// the agent-ID is the thingID of the binding
	tdoc := wot.NewTD(serviceID, "Weather binding", vocab.DeviceTypeService)
	tdoc.Description = "Binding for the weather service"

	// The defaults are defined in the config yaml.
	prop := tdoc.AddProperty(weather.PropNameWeatherProvider, "Default Provider",
		"Name of the current default weather provider used",
		wot.DataTypeString)
	prop.ReadOnly = true
	prop.Enum = []any{providers.OpenMeteoProviderID}

	prop = tdoc.AddProperty(weather.PropNameWindSpeedUnits, "Wind Speed Units",
		"The units for wind speed",
		wot.DataTypeString)
	prop.Default = vocab.UnitMeterPerSecond
	prop.ReadOnly = true
	prop.DataSchema.SetEnumAsStrings([]string{vocab.UnitMeterPerSecond, vocab.UnitKilometerPerHour, vocab.UnitMilesPerHour})

	action := tdoc.AddAction(weather.UpdateLocationAction, "Add/Update Location", "Add or update a location", &wot.DataSchema{
		Title:  "Location configuration",
		Type:   wot.DataTypeObject,
		Schema: "WeatherLocation",
	})
	action.Safe = false
	action.Idempotent = true

	action = tdoc.AddAction(weather.RemoveLocationAction, "Remove Location", "Remove a location", &wot.DataSchema{
		Title: "Location ID",
		Type:  wot.DataTypeString,
	})
	action.Safe = false
	action.Idempotent = true

	return tdoc
}

// // CreateLocationTD creates a Thing TD describing a weather location.
// //
// // TODO: should this be done by the provider? Different providers have different capabilities
// func (svc *WeatherService) CreateLocationTD(cfg *weather.WeatherLocationConfig) *wot.TD {

// 	cfgDefaults := svc.cfg
// 	thingID := svc.GetID() + ":" + cfg.ID
// 	deviceType := vocab.DeviceSensorEnvironment
// 	title := cfg.Title
// 	tdoc := wot.NewTD(thingID, title, deviceType)
// 	tdoc.Description = "Current weather for " + cfg.Title

// 	// Attributes

// 	prop := tdoc.AddProperty(PropNameCurrentUpdated, "Current Weather Updated",
// 		"Time the current weather was last updated",
// 		wot.DataTypeDateTime)
// 	prop.ReadOnly = true

// 	prop = tdoc.AddProperty(PropNameWeatherProvider, "Weather Provider",
// 		"The weather provider for this location",
// 		wot.DataTypeString)
// 	prop.Enum = []any{providers.OpenMeteoProviderID}
// 	prop.Default = cfgDefaults.DefaultProvider

// 	// Configuration

// 	prop = tdoc.AddProperty(PropNameCurrentEnabled, "Enable Current Weather",
// 		"Enable read the current weather",
// 		wot.DataTypeBool)
// 	prop.ReadOnly = false
// 	prop.Default = cfgDefaults.DefaultCurrentEnabled

// 	prop = tdoc.AddProperty(PropNameCurrentInterval, "Current Weather Updates",
// 		"Interval in seconds the current weather is updated",
// 		wot.DataTypeInteger)
// 	prop.Unit = vocab.UnitSecond
// 	prop.Minimum = float64(cfgDefaults.MinCurrentInterval)
// 	prop.Default = cfgDefaults.DefaultCurrentInterval
// 	prop.ReadOnly = false

// 	prop = tdoc.AddProperty(PropNameHourlyEnabled, "Enable Hourly Forecast",
// 		"Enable reading the weather forecast",
// 		wot.DataTypeBool)
// 	prop.Default = cfgDefaults.DefaultHourlyEnabled
// 	prop.ReadOnly = false

// 	prop = tdoc.AddProperty(PropNameHourlyInterval, "Hourly Forecast Interval",
// 		"Interval to update the hourly forecast",
// 		wot.DataTypeInteger)
// 	prop.ReadOnly = false
// 	prop.Default = cfgDefaults.DefaultHourlyForecastInterval
// 	prop.Unit = vocab.UnitSecond

// 	prop = tdoc.AddProperty(PropNameHourlyUpdated, "Hourly Forecast Updated time",
// 		"Time the hourly weather forecast was last updated",
// 		wot.DataTypeDateTime)
// 	prop.ReadOnly = true

// 	prop = tdoc.AddProperty(vocab.PropLocationLatitude, "Latitude",
// 		"Location latitude",
// 		wot.DataTypeNumber)
// 	prop.ReadOnly = false
// 	prop.AtType = vocab.PropLocationLatitude
// 	prop = tdoc.AddProperty(vocab.PropLocationLongitude, "Longitude",
// 		"Location longitude",
// 		wot.DataTypeNumber)
// 	prop.ReadOnly = false
// 	prop.AtType = vocab.PropLocationLongitude

// 	prop = tdoc.AddProperty(vocab.PropLocationName, "Name",
// 		"Location Name",
// 		wot.DataTypeString)
// 	prop.ReadOnly = false

// 	// Events with the current weather

// 	ev := tdoc.AddEvent(vocab.PropEnvHumidity, "Relative Humidity", "",
// 		&wot.DataSchema{
// 			Unit:   vocab.UnitPercent,
// 			Type:   wot.DataTypeInteger,
// 			AtType: vocab.PropEnvHumidity,
// 		})

// 	ev = tdoc.AddEvent(vocab.PropEnvPrecipitation, "Precipitation",
// 		"Rain or snow precipiation",
// 		&wot.DataSchema{
// 			Unit:   vocab.UnitMilliMeter,
// 			Type:   wot.DataTypeInteger,
// 			AtType: vocab.PropEnvPrecipitation,
// 		})

// 	ev = tdoc.AddEvent(vocab.PropEnvPressureSeaLevel, "Sea Level Pressure",
// 		"Sea level equivalent pressure at "+tdoc.Title,
// 		&wot.DataSchema{
// 			Unit:   vocab.UnitHectoPascal, // default hpa (=mbar)
// 			Type:   wot.DataTypeNumber,
// 			AtType: vocab.PropEnvPressureSeaLevel,
// 		})
// 	ev = tdoc.AddEvent(vocab.PropEnvPressureSurface, "Surface Pressure",
// 		"Surface pressure at "+tdoc.Title,
// 		&wot.DataSchema{
// 			Unit:   vocab.UnitHectoPascal,
// 			Type:   wot.DataTypeNumber,
// 			AtType: vocab.PropEnvPressureSurface,
// 		})

// 	ev = tdoc.AddEvent(vocab.PropEnvPrecipitationRain, "Rain", "Rainfall amount last hour",
// 		&wot.DataSchema{
// 			Unit:   vocab.UnitMilliMeter,
// 			Type:   wot.DataTypeNumber,
// 			AtType: vocab.PropEnvPrecipitationRain,
// 		})

// 	ev = tdoc.AddEvent(vocab.PropEnvPrecipitationSnow, "Snow", "Snowfall amount last hour",
// 		&wot.DataSchema{
// 			Unit:   vocab.UnitMilliMeter,
// 			Type:   wot.DataTypeNumber,
// 			AtType: vocab.PropEnvPrecipitationSnow,
// 		})

// 	ev = tdoc.AddEvent(vocab.PropEnvTemperature, "Temperature",
// 		"Temperature at 10 meter",
// 		&wot.DataSchema{
// 			Unit:   vocab.UnitCelcius,
// 			Type:   wot.DataTypeNumber,
// 			AtType: vocab.PropEnvTemperature,
// 		})

// 	ev = tdoc.AddEvent(vocab.PropEnvWindHeading, "Wind Direction",
// 		"Wind heading at 10 meter in 0-359 degree",
// 		&wot.DataSchema{
// 			Unit:   vocab.UnitDegree,
// 			Type:   wot.DataTypeInteger,
// 			AtType: vocab.PropEnvWindHeading,
// 		})

// 	ev = tdoc.AddEvent(vocab.PropEnvWindGusts, "Wind Gusts", "",
// 		&wot.DataSchema{
// 			//Unit: vocab.UnitMeterPerSecond,
// 			Unit:   vocab.UnitKilometerPerHour, // TODO: configurable
// 			Type:   wot.DataTypeNumber,
// 			AtType: vocab.PropEnvWindGusts,
// 		})

// 	ev = tdoc.AddEvent(vocab.PropEnvWindSpeed, "Wind Speed", "",
// 		&wot.DataSchema{
// 			//Unit: vocab.UnitMeterPerSecond,
// 			Unit:   vocab.UnitKilometerPerHour, // TODO: configurable
// 			Type:   wot.DataTypeNumber,
// 			AtType: vocab.PropEnvWindSpeed,
// 		})

// 	_ = ev

// 	return tdoc
// }

// PublishBindingTD publishes the TD and properties of the binding itself
func (svc *WeatherService) PublishBindingTD() {
	thingID := svc.GetID()
	tdoc := svc.CreateBindingTD(thingID)
	svc.WriteTD(tdoc)
	svc.PublishBindingProperties()
}

// PublishLocationTDs publishes the TD of all locationStore and current properties
func (svc *WeatherService) PublishLocationTDs() {
	for _, locThing := range svc.locations {
		tdoc := locThing.CreateTD()
		err := svc.WriteTD(tdoc)
		_ = err
		// svc.PublishLocationTD(loc)
	}
}

// PublishLocationTD publishes the TD of the given location and its current values
// func (svc *WeatherService) PublishLocationTD(loc weather.WeatherLocationConfig) {
// 	tdoc := svc.CreateLocationTD(&loc)
// 	svc.WriteTD(tdoc)
// 	svc.PublishLocationProperties(loc.ID, loc)
// }
