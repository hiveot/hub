package providers

import (
	"github.com/hiveot/hivekit/go/api/vocab"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hub/bindings/weather"
)

// full map of available weather parameters and their description
var OpenMeteoWeatherParams = map[string]weather.WeatherParam{
	weather.CloudCover: {
		Native:      "cloud_cover",
		Title:       "Cloud Cover",
		Description: "Total cloud cover as an area fraction",
		DataType:    wot.DataTypeInteger,
		Unit:        vocab.UnitPercent,
	},
	weather.Dewpoint2M: {
		Native:      "dew_point_2m",
		Title:       "Dew point",
		Description: "Dew point temperature at 2 meters above ground",
		DataType:    wot.DataTypeNumber,
		Unit:        vocab.UnitCelcius,
	},

	weather.Humidity: {
		Native:      "relative_humidity_2m",
		Title:       "Relative Humidity",
		Description: "Relative humidity at 2 meters above ground",
		DataType:    wot.DataTypeInteger,
		Unit:        vocab.UnitPercent,
		Default:     true,
	},
	weather.Precipitation: {
		Native:      "precipitation",
		Title:       "Precipitation",
		Description: "Rain or snow precipiation of the selected interval (15/60min/day)",
		DataType:    wot.DataTypeInteger,
		Unit:        vocab.UnitMilliMeter,
		Default:     true,
	},
	weather.PrecipitationProbability: {
		Native:      "precipitation_probability",
		Title:       "Precipitation probability",
		Description: "Probability of precipitation",
		DataType:    wot.DataTypeInteger,
		Unit:        vocab.UnitPercent,
		Default:     true,
	},
	weather.PressureSealevel: {
		Native:      "pressure_msl",
		Title:       "Sea Level Pressure",
		Description: "Sea level equivalent atmospheric pressure at this location",
		DataType:    wot.DataTypeNumber,
		Unit:        vocab.UnitHectoPascal, // default hpa (=mbar)
		Default:     true,
	},
	weather.PressureSurface: {
		Native:      "surface_pressure",
		Title:       "Surface Pressure",
		Description: "Atmospheric pressure at location surface",
		DataType:    wot.DataTypeNumber,
		Unit:        vocab.UnitHectoPascal,
	},
	weather.Rain: {
		Native:      "rain",
		Title:       "Rain",
		Description: "Rainfall amount over the selected period (15/60min/day)",
		DataType:    wot.DataTypeNumber,
		Unit:        vocab.UnitMilliMeter,
	},
	weather.Showers: {
		Native:      "showers",
		Title:       "Showers",
		Description: "Showers from convective precipitation in millimeters from the selected period",
		DataType:    wot.DataTypeNumber,
		Default:     true,
	},
	weather.Snow: {
		Native:      "snowfall",
		Title:       "Snow",
		Description: "Snowfall amount over the selected period (15/60min/day)",
		DataType:    wot.DataTypeNumber,
		Unit:        vocab.UnitMilliMeter,
	},
	weather.SoilTemperature0: {
		Native:      "soil_temperature_0cm",
		Title:       "Soil Temperature",
		Description: "Temperature of soil at ground level",
		DataType:    wot.DataTypeNumber,
		Unit:        vocab.UnitCelcius,
	},
	weather.Temperature: {
		Native:      "temperature_2m",
		Title:       "Temperature",
		Description: "Air temperature at 2 meters above ground",
		DataType:    wot.DataTypeInteger,
		Unit:        vocab.UnitCelcius,
		Default:     true,
	},
	weather.UVIndex: {
		Native:      "uv_index",
		Title:       "UV Index",
		Description: "UV index starting from 0 as average of the preceding hour",
		DataType:    wot.DataTypeInteger,
	},
	weather.Visibility: {
		Native:      "visibility",
		Title:       "Visibility",
		Description: "Viewing distance in meters. Influenced by low clouds, humidity and aerosols.",
		DataType:    wot.DataTypeInteger,
	},
	weather.WeatherCode: {
		Native:      "weather_code",
		Title:       "Weather Code",
		Description: "Weather condition as a WMO code",
		DataType:    wot.DataTypeInteger,
		Default:     true,
	},
	weather.WindDirection10M: {
		Native:      "wind_direction_10m",
		Title:       "Wind Direction",
		Description: "Direction the wind comes from at 10 meters above ground",
		DataType:    wot.DataTypeInteger,
		Unit:        vocab.UnitDegree,
		Default:     true,
	},
	weather.WindGusts10M: {
		Native:      "wind_gusts_10m",
		Title:       "Gusts at 10 meters above ground as a maximum of the preceding period",
		Description: "",
		DataType:    wot.DataTypeNumber,
		Unit:        vocab.UnitKilometerPerHour,
		Default:     true,
	},
	weather.WindSpeed10M: {
		Native:      "wind_speed_10m",
		Title:       "Wind speed",
		Description: "Wind speed at 10 meters above ground",
		DataType:    wot.DataTypeInteger,
		Default:     true,
	},
}
