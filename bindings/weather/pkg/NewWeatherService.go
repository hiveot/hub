package weather_pkg

import (
	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hub/bindings/weather"
	"github.com/hiveot/hub/bindings/weather/internal"
)

// NewWeatherService creates a new weaether service module
//
//	serviceID is the thingID of the weather service, "" for default
//	storeDir directory where to store weather configuration files
//	cfg initial weather configuration defaults
func NewWeatherService(
	serviceID string, storeDir string, cfg *weather.WeatherConfig) (api.IHiveCell, error) {

	svc, err := internal.NewWeatherService(serviceID, storeDir, cfg)
	return svc, err
}
