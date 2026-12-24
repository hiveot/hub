package weather_pkg

import (
	"path"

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

// Create a weather service instance with the given environment and config
func NewWeatherServiceFactory(f api.ICellFactory, def *api.CellDefinition) (api.IHiveCell, error) {
	env := f.GetEnvironment()
	var cfg *weather.WeatherConfig
	if def.Config != nil {
		cfg = def.Config.(*weather.WeatherConfig)
	}
	storeDir := path.Join(env.StoresDir, env.ClientID)

	svc, err := NewWeatherService(env.ClientID, storeDir, cfg)
	return svc, err
}
