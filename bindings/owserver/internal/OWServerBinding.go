package internal

import (
	"log/slog"
	"sync"
	"time"

	"github.com/hiveot/hivekit/go/api/vocab"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/bucketstore"
	"github.com/hiveot/hivekit/go/cells/bucketstore/kvbtreestore"
	"github.com/hiveot/hivekit/go/cells/thing"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/bindings/owserver"
	"github.com/hiveot/hub/bindings/owserver/internal/eds"
)

const bindingValuePollIntervalID = "valuePollInterval"
const bindingValuePublishIntervalID = "valueRepublishInterval"
const bindingOWServerAddressID = "owServerAddress"
const bindingMake = "make"

// the key under which custom Thing titles are stored in the state service
const customTitlesKey = "customTitles"

// OWServerBinding is the 1-wire gateway for capturing 1-wire OWServerBinding V2 Data
type OWServerBinding struct {
	*thing.ExposedThing

	// Configuration of this protocol binding
	config *owserver.OWServerConfig

	// EDS OWServer client API
	edsAPI *eds.EdsAPI

	// The 1-wire Things discovered via the gateway
	owThings map[string]*StandardOWThing

	// Service ID under which it is connected
	// used as binding thingID and as the base for node thingIDs
	bindingID string

	// persistent store with device titles
	store bucketstore.IBucketStore
	// the user edited node names
	customTitles bucketstore.IBucket

	// nodes by thingID. Used in handling action requests
	// nodes map[string]*eds.OneWireNode

	// stop the heartbeat
	stopFn func()

	// lock value updates
	mux sync.RWMutex
}

// CreateBindingTD generates a TD document for this service. Its thingID is the same as its agentID
func (svc *OWServerBinding) CreateBindingTD() *wot.TD {
	// This binding exposes the TD of itself.
	// Currently its configuration comes from file.
	tdi := wot.NewTD(svc.GetID(), "OWServer binding", vocab.DeviceTypeService)
	tdi.Description = "Driver for the OWServer V2 Gateway 1-wire interface"

	prop := tdi.AddProperty(bindingMake, "Developer", "", wot.DataTypeString).
		SetAtType(vocab.PropDeviceMake)

	// these are configured through the configuration file.
	prop = tdi.AddProperty(bindingValuePollIntervalID, "Poll Interval", "Value polling", wot.DataTypeInteger).
		SetAtType(vocab.PropDevicePollinterval)
	prop.Unit = vocab.UnitSecond

	prop = tdi.AddProperty(bindingValuePublishIntervalID, "Value Republish Interval",
		"Interval the values are published even if they haven't changed.",
		wot.DataTypeInteger)
	prop.Unit = vocab.UnitSecond

	prop = tdi.AddProperty(bindingOWServerAddressID, "IP Address", "OWServer gateway IP address",
		wot.DataTypeString).SetAtType(vocab.PropNetAddress)
	return tdi
}

// GetBindingPropValues generates a properties map for attribute and config properties of this binding
func (svc *OWServerBinding) GetBindingPropValues() map[string]any {
	pv := make(map[string]any)
	pv[bindingValuePollIntervalID] = svc.config.PollInterval
	pv[bindingValuePublishIntervalID] = svc.config.RepublishInterval
	pv[bindingOWServerAddressID] = svc.config.OWServerURL
	pv[bindingMake] = "HiveOT"
	return pv
}

func (svc *OWServerBinding) GetOWThing(thingID string) (*StandardOWThing, bool) {
	svc.mux.RLock()
	defer svc.mux.RUnlock()
	owt, found := svc.owThings[thingID]
	return owt, found
}

// One place to define Node IDs
func (svc *OWServerBinding) Node2ThingID(node *eds.OneWireNode) string {

	thingID := utils.CleanString(svc.bindingID+":"+node.ROMId, true)
	return thingID
}

// Start the OWServer protocol binding
// This publishes a TD for this binding, starts a background heartbeat.
//
//	ag is the agent connection for receiving requests and sending responses.
func (svc *OWServerBinding) Start() {

	// publish this binding TD
	tdoc := svc.CreateBindingTD()
	tdoc.ID = svc.GetID()
	tdoc.SetType(owserver.OWServerCellType)
	svc.WriteTD(tdoc)

	// publish the binding props
	props := svc.GetBindingPropValues()
	svc.PubProperties(props, false)

	// poll the nodes and publish their TDs and props too.
	// the heartbeat will publish the nodes and their values
	// svc.UpdateNodeThings(false)
	// svc.UpdateNodeValues(false)

	// last, start polling heartbeat
	svc.stopFn = svc.startHeartBeat()
	// give the heartbeat time to start
	time.Sleep(time.Millisecond)
}

// heartbeat polls the EDS server every X seconds and publishes TD and value updates
func (svc *OWServerBinding) startHeartBeat() (stopFn func()) {
	slog.Info("Starting heartBeat",
		slog.Int("TD publish interval sec", svc.config.TDInterval),
		slog.Int("polling interval sec", svc.config.PollInterval),
		slog.Int("republish interval sec", svc.config.RepublishInterval),
	)
	var tdCountDown = 0
	var pollCountDown = 0
	var republishCountDown = 0

	stopFn = utils.StartHeartbeat(time.Second, func() {
		tdCountDown--
		pollCountDown--
		republishCountDown--
		if pollCountDown <= 0 {

			// polling nodes and values takes one call.
			// Since this can take some time, check if client is closed before using it.
			if tdCountDown <= 0 {
				// Every TDInterval publish the full TD's
				svc.UpdateNodeThings(false)
				tdCountDown = svc.config.TDInterval
			}
			// publish changed values or periodically for publishing all values
			onlyChanges := true
			if republishCountDown <= 0 {
				republishCountDown = svc.config.RepublishInterval
				onlyChanges = false
			}
			err := svc.UpdateNodeValues(onlyChanges)

			pollCountDown = svc.config.PollInterval
			// slow down if polling fails
			if err != nil {
				pollCountDown = svc.config.PollInterval * 5
			}
		}
	})
	return stopFn
}

// Stop the heartbeat and remove subscriptions
// This does not close the given hubclient connection.
func (svc *OWServerBinding) Stop() {
	slog.Info("Stopping OWServer binding")

	if svc.stopFn != nil {
		svc.stopFn()
	}
	_ = svc.customTitles.Close()
	_ = svc.store.Close()
	slog.Info("OWServer binding stopped")
}

// UpdateNodeThings polls the OWServer gateway for nodes and updates the list of discovered
// 1-wire things on the gateway.
// This writes the TD's of all newly found nodes to the directory. If forceRepublish
// is set then publish the TDs of all known nodes instead.
// This returns a list of newly discovered 1-wire devices Things or an error
// if polling the EDS device failed.
func (svc *OWServerBinding) UpdateNodeThings(onlyChanges bool) error {
	// newThings := make([]*StandardOWThing, 0)
	tdsToPublish := make([]*wot.TD, 0)

	slog.Info("UpdateThings start")
	nodes, err := svc.edsAPI.PollNodes()
	if err != nil {
		return err
	}
	svc.mux.Lock()
	for _, node := range nodes {
		// This uses gwID:ROMId as the thingID
		thingID := svc.Node2ThingID(node)
		owt, found := svc.owThings[thingID]
		if !found {
			owt = NewStandardOWThing(thingID, node, svc.edsAPI)
			// pass thing notifications to this service
			// things dont send requests
			owt.SetNotificationSink(svc)
			svc.owThings[thingID] = owt
			// newThings = append(newThings, owt)

			tdoc := owt.CreateTD()
			tdsToPublish = append(tdsToPublish, tdoc)
		} else if !onlyChanges {
			tdoc := owt.CreateTD()
			tdsToPublish = append(tdsToPublish, tdoc)
		}
	}
	svc.mux.Unlock()

	// step 2 publish the TDs
	for _, tdoc := range tdsToPublish {
		err = svc.WriteTD(tdoc)
		if err != nil {
			slog.Error(err.Error())
			return err
		}
	}
	slog.Info("UpdateThings complete")
	return nil
}

// UpdateNodeValues polls the OWServer hub for changed Thing values.
// Set 'onlyChanges' to only publish changed values.
func (svc *OWServerBinding) UpdateNodeValues(onlyChanges bool) error {

	nodes, err := svc.edsAPI.PollNodes()
	if err == nil {
		for _, node := range nodes {
			thingID := svc.Node2ThingID(node)
			owt, found := svc.owThings[thingID]
			if found {
				title, err := svc.customTitles.Get(thingID)
				titleStr := ""
				if err == nil && title != nil {
					titleStr = string(title)
				}
				owt.UpdateProperties(node, titleStr, onlyChanges)
			}
		}
	}
	return err
}

// NewOWServerBinding creates a new OWServer gateway binding that serves
// multiple 1-wire devices connected to a OW-Server gateway.
//
// This returns a HiveKit cell that can be linked to a HiveKit transport or included
// as part of a hivekit recipe.
//
// For testing this support the use of a simulation file instead of a OWServer URL.
//
//	bindingID is the binding ThingID. Typically the app clientID.
//	 Use "" for the cell type default if only a single instance is used.
//	storePath is the location to store custom Thing titles. (OWServer doesnt store this)
//	 Use "" for in-memory storage.
//	config holds the configuration of the service
func NewOWServerBinding(
	bindingID string, storePath string, config *owserver.OWServerConfig) (*OWServerBinding, error) {

	if bindingID == "" {
		bindingID = owserver.OWServerCellType
	}
	slog.Info("New OWServer binding")

	store, err := kvbtreestore.OpenKVBTreeStore(storePath)
	if err != nil {
		return nil, err
	}

	// Create the adapter for communicating with the OWServer 1-wire device
	edsAPI := eds.NewEdsAPI(
		config.OWServerURL, config.OWServerLogin, config.OWServerPassword)
	titlesBucket, err := store.GetBucket(customTitlesKey)

	// these are from hub configuration
	svc := &OWServerBinding{
		ExposedThing: thing.NewExposedThing(bindingID, nil),
		bindingID:    bindingID, // base for thingIDs
		config:       config,
		customTitles: titlesBucket,
		store:        store,
		owThings:     make(map[string]*StandardOWThing),
		// values:       make(map[string]map[string]NodeValueStamp),
		// nodes:        make(map[string]*eds.OneWireNode),
		// things:       make(map[string]*wot.TD),
		edsAPI: edsAPI,
	}

	var _ owserver.IOWServer = svc // interface check
	return svc, err
}
