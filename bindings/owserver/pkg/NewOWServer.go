package owserverpkg

import (
	"path/filepath"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hub/bindings/owserver"
	"github.com/hiveot/hub/bindings/owserver/internal"
)

// NewOWServerGateway creates an instance of the OWServer service
//
//	thingID of the binding instance or "" for default
//	storePath is the location to store custom Thing titles. (OWServer doesnt store this)
//	cfg service configuration
func NewOWServerGateway(
	thingID string, storePath string, cfg *owserver.OWServerConfig) (owserver.IOWServer, error) {

	svc, err := internal.NewOWServerBinding(thingID, storePath, cfg)
	return svc, err
}

// Factory method for creating a service instance
// todo handle config
func NewOWServerFactory(f api.ICellFactory) (api.IHiveCell, error) {
	env := f.GetEnvironment()
	thingID := owserver.OWServerCellType
	storePath := filepath.Join(env.StoresDir, thingID)
	cfg := owserver.NewOWServerConfig()
	svc, err := NewOWServerGateway(thingID, storePath, cfg)
	return svc, err
}
