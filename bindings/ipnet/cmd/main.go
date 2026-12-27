package main

import (
	"github.com/hiveot/hivekit/go/api"
	rcdevice_recipe "github.com/hiveot/hivekit/go/factory/recipes/rcdevice"

	"github.com/hiveot/hub/bindings/ipnet/config"
	"github.com/hiveot/hub/bindings/ipnet/service"
)

// Run the ipnet service binding
func main() {

	env := api.NewAppEnvironment("", true)
	cfg := config.NewIPNetConfig()
	rcdevice_recipe.RunRCDeviceRecipe(env, cfg, service.NewIPNetBindingFactory)
}
