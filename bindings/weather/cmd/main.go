package main

import (
	"github.com/hiveot/hivekit/go/api"
	rcdevice_recipe "github.com/hiveot/hivekit/go/factory/recipes/rcdevice"
	"github.com/hiveot/hub/bindings/weather"
	weather_pkg "github.com/hiveot/hub/bindings/weather/pkg"
)

// // possible way to condense boilerplate
func main() {
	env := api.NewAppEnvironment("", true)
	cfg := weather.NewWeatherConfig()
	rcdevice_recipe.RunRCDeviceRecipe(env, cfg, weather_pkg.NewWeatherServiceFactory)
}
