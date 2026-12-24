package main

import (
	"fmt"
	"os"

	"github.com/hiveot/hivekit/go/api"
	rcdevice_recipe "github.com/hiveot/hivekit/go/factory/recipes/rcdevice"
	"github.com/hiveot/hivekit/go/utils"

	"github.com/hiveot/hub/bindings/ipnet/config"
	"github.com/hiveot/hub/bindings/ipnet/service"
)

// Run the ipnet service binding
func main() {

	// use the rcdevice recipe and link the binding ExposedThing
	env := api.NewAppEnvironment("", true)
	if env.ClientID == "" {
		env.ClientID = env.AppID
	}
	env.Print(1)
	utils.SetLogging(env.LogLevel, "")

	cfg := config.NewIPNetConfig()
	_ = env.LoadConfig(env.ClientID, &cfg)

	thingID := config.IPNetCellType
	// if env.ClientID != "" {
	// 	thingID = env.ClientID + ":" + thingID
	// }

	binding := service.NewIpNetBinding(thingID, cfg)

	// link it to the RC device recipe that handles connections.
	r, _, err := rcdevice_recipe.CreateRCDeviceRecipe(env, binding)
	if err != nil {
		fmt.Println("IPNet startup failed: " + err.Error())
		os.Exit(1)
	}
	r.Run()
}
