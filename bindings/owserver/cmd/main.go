package main

import (
	"github.com/hiveot/hivekit/go/api"
	rcdevice_recipe "github.com/hiveot/hivekit/go/factory/recipes/rcdevice"
	"github.com/hiveot/hub/bindings/owserver"
	owserverpkg "github.com/hiveot/hub/bindings/owserver/pkg"
)

// Start the OWServer protocol binding
func main() {

	env := api.NewAppEnvironment("", true)
	cfg := owserver.NewOWServerConfig()
	rcdevice_recipe.RunRCDeviceRecipe(env, cfg, owserverpkg.NewOWServerFactory)
}
