package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/cells/launcher"
	launcher_service "github.com/hiveot/hivekit/go/cells/launcher/service"
	rcdevice_recipe "github.com/hiveot/hivekit/go/factory/recipes/rcdevice"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/bindings/isy99x"
)

// The clientID used to authenticate with the server
// This can be overridden from the commandline.
const DefaultLauncherClientID = "launcher"

// Run a stand-alone version of the launcher service using the RCDeviceRecipe.
// This connects the service to a gateway for use by a cli.
func main() {
	// setup environment and config
	env := api.NewAppEnvironment("", true)
	env.Print(1)
	if env.ClientID == "" {
		env.ClientID = DefaultLauncherClientID
	}
	utils.SetLogging(env.LogLevel, "")

	cfg := launcher.NewLauncherConfig()
	err := env.LoadConfig(isy99x.Isy99xCellType, &cfg)
	if err != nil {
		slog.Error("Failed loading launcher config: ", "err", err)
		os.Exit(1)
	}

	// start the launcher but do not connect yet as the runtime can be started by the launcher itself.
	// the runtime will generate the launcher key and token.
	svc, err := launcher_service.NewLauncherService("", env, cfg)

	if err != nil {
		slog.Error("Failed creating launcher: ", "err", err)
		os.Exit(1)
	}
	r, _, err := rcdevice_recipe.NewRCDeviceRecipe(env, svc)
	if err != nil {
		fmt.Println("Launcher startup failed: " + err.Error())
		os.Exit(1)
	}
	r.Run()
}
