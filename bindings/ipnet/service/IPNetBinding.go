package service

import (
	"log/slog"
	"time"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/cells/thing"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/bindings/ipnet/config"
)

type IPNetBinding struct {
	*thing.ExposedThing

	config *config.IPNetConfig

	// discovered devices
	devicesMap      map[string]*IPDeviceInfo
	stopHeartbeatFn func()
}

// ActionHandler handle action requests
// func (svc *IPNetBinding) HandleRequest(req *msg.RequestMessage, replyTo msg.ResponseHandler) (err error) {

// 	resp = req.CreateResponse(nil, fmt.Errorf("unknown action '%s'", req.Name))
// 	slog.Warn(resp.Error.String())
// 	return resp
// }

// Start the binding
func (svc *IPNetBinding) Start() {
	if svc.config.LogLevel != "" {
		utils.SetLogging(svc.config.LogLevel, "")
	}
	slog.Info("Starting the IpNet binding", "logLevel", svc.config.LogLevel)

	// publish this binding's TD document
	tdoc := svc.MakeBindingTD()
	svc.WriteTD(tdoc)

	svc.PubBindingProps(false)

	// start polling in the background
	svc.stopHeartbeatFn = svc.startHeartbeat()

	// slog.Info("ipnet started")
}

// heartbeat polls the network every X seconds and publishes updates.
// This returns a stop function that ends the loop
func (svc *IPNetBinding) startHeartbeat() (stopFn func()) {
	interval := time.Duration(svc.config.PollInterval) * time.Second
	stopFn = utils.StartHeartbeat(interval, func() {
		svc.Poll()
	})
	return stopFn
}

// Stop the binding
func (svc *IPNetBinding) Stop() {
	slog.Info("Stopping the IPNet binding")
	if svc.stopHeartbeatFn != nil {
		svc.stopHeartbeatFn()
		svc.stopHeartbeatFn = nil
	}
}

// NewIpNetBinding creates a new binding instance
func NewIPNetBinding(thingID string, cfg *config.IPNetConfig) *IPNetBinding {

	if thingID == "" {
		thingID = config.IPNetCellType
	}
	svc := &IPNetBinding{
		ExposedThing: thing.NewExposedThing(thingID, nil),
		config:       cfg,
		devicesMap:   make(map[string]*IPDeviceInfo),
	}
	return svc
}

// Create a weather service instance with the given environment and config
func NewIPNetBindingFactory(f api.ICellFactory, def *api.CellDefinition) (api.IHiveCell, error) {
	env := f.GetEnvironment()
	var cfg *config.IPNetConfig
	if def.Config != nil {
		cfg = def.Config.(*config.IPNetConfig)
	}

	svc := NewIPNetBinding(env.ClientID, cfg)
	return svc, nil
}
