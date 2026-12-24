package main

import (
	"github.com/hiveot/hivekit/go/api"
	rcdevice_recipe "github.com/hiveot/hivekit/go/factory/recipes/rcdevice"
	"github.com/hiveot/hub/bindings/isy99x/config"
	"github.com/hiveot/hub/bindings/isy99x/service"
)

// Start the ISY99x protocol binding
func main() {

	env := api.NewAppEnvironment("", true)
	cfg := config.NewIsy99xConfig()
	rcdevice_recipe.RunRCDeviceRecipe(env, cfg, service.NewIsyBindingFactory)
}
