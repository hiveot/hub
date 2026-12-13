package pkg

import (
	"github.com/hiveot/hivekit/go/api"
	gatewayrecipe "github.com/hiveot/hivekit/go/factory/recipes/gateway"
)

// the predefined  administrator and launcher service clientID
const AdminClientID = "admin"
const LauncherClientID = "launcher" // must match the ID in launcher app

type HubRuntime struct {
	*gatewayrecipe.GatewayRecipe
	f api.ICellFactory
	// r api.IHiveCell
}

// GetConnectURLs is a convenience function to obtain the server listening URLs
// intended for testing with a client connection
func (rt *HubRuntime) GetConnectURLs() []string {
	urls := rt.f.GetConnectURLs()
	return urls
}

// func (rt *HubRuntime) Start() {
// 	rt.r.Start()

// }
// func (rt *HubRuntime) Stop() {
// 	rt.r.Stop()
// }

// Create a new hub runtime instance.
// This runs the gateway recipe.
// Call Start() before use.
func NewHubRuntime(env *api.AppEnvironment) (*HubRuntime, api.ICellFactory, error) {
	// this recipe does most of the work
	r, f, err := gatewayrecipe.NewGatewayRecipe(env)
	if err != nil {
		return nil, nil, err
	}

	rt := &HubRuntime{
		GatewayRecipe: r,
		f:             f,
	}

	// Create predefined accounts with client cert for the admin and launcher service.
	_, _, err = r.AddAccount(
		AdminClientID, "Administrator", api.ClientRoleAdmin, false, true)
	_, _, err = r.AddAccount(
		LauncherClientID, "Launcher Service", api.ClientRoleService, false, true)

	return rt, f, err
}
