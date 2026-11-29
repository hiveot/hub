package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/runtime/pkg"
)

// Launch the hub digital twin runtime.
// This starts the digital twin stores and the protocol servers.
//
// commandline:  runtime [options]
//
// This runs
func main() {

	env := api.NewAppEnvironment("", true)
	env.AppID = "runtime"
	env.Print(1)
	utils.SetLogging(env.LogLevel, "")

	hub, f, err := pkg.NewHubRuntime(env)
	if err != nil {
		slog.Error("Runtime startup failed", "err", err.Error())
		os.Exit(1)
	}
	hub.Start()

	fmt.Printf("main: homeDir: %s\n", env.HomeDir)
	fmt.Printf("main: Hub is running and listening on '%v'\n", f.GetConnectURLs())

	// Startup Successful
	// wait until signal
	utils.WaitForSignal()

	println("Graceful shutdown of Runtime")

	hub.Stop()

}
