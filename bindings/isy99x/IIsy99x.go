package isy99x

import (
	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hub/bindings/isy99x/internal/isy"
)

const Isy99xCellType = "isy99x"

// properties, events and actions
const (
	// properties
	// most of these ae  vocab defined properties
	PropNameProductID = "productID"

	// events

	// actions
	// Add a known node: request name = nodeID
	ActionAddNode = "add-node"
	// Remove a node request name = input: nodeID
	ActionRemoveNode = "remove-node"

	// StartDiscovery discover and add new nodes
	//	input: timeoutSec - timeout in seconds after which to stop automatically
	ActionStartDiscovery = "start-discover-nodes"
	//	StopDiscovery stop the discovery process if it is still running
	ActionStopDiscovery = "stop-discover-nodes"
)

// IIsyThing is the interface implemented by all nodes that are things
type IIsyThing interface {
	// *thing.ExposedThing
	api.IHiveCell

	// HandleActionRequest passes incoming actions to the Thing for execution
	// HandleActionRequest(req *msg.RequestMessage, replyTo msg.ResponseHandler) error
	// HandleConfigRequest passes configuration changes to the Thing for execution
	// HandleConfigRequest(req *msg.RequestMessage, replyTo msg.ResponseHandler) error

	// HandleValueUpdate updates the Thing properties with value obtained via the ISY gateway
	HandleValueUpdate(propName string, newValue string) error

	// Init assigns the ISY connection and node this Thing represents
	// Init(ic *isy.IsyAPI, thingID string, node *isy.IsyNode, prodInfo InsteonProduct, hwVersion string)
	// MakeTD returns the generated TD document describing the Thing
	MakeTD() *wot.TD

	// Handle an event received from the ISY99x
	OnEvent(event isy.ISYEvent)

	// RefreshProperties loads and publishes node property values
	RefreshProperties(onlyChanges bool)

	// Enable/Disable an ISY device; this updates the enabled configuration.
	SetEnabled(enabled bool) error
}

// IIsyGatewayThing is the interface implemented by the ISY gateway Thing
type IIsyGatewayThing interface {
	// AddNode adds a known node without the need to run discovery
	//
	//	nodeID is the ISY node ID in hex format "aa bb cc dd"
	//
	// This returns the thingID of the node, or an error if the request cannot
	// be passed to the gateway.
	AddNode(nodeID string) error

	// RemoveNode removes an existing node from the ISY gateway
	//
	//	nodeID is the ISY node ID in hex format "aa bb cc dd"
	//
	// This returns an error if the request cannot be passed to the gateway
	RemoveNode(nodeID string) error

	// StartDiscovery starts the process of discovering and adding nodes
	// The user has to press the pairing button on the node for 5 seconds
	//
	//	timeoutSec is the maximum time to run the discovery process
	//
	// This returns an error if the request cannot be passed to the gateway
	StartDiscovery(timeoutSec int) error

	// StopDiscovery ends the discovery process, if it is running
	//
	// This returns an error if the request cannot be passed to the gateway
	StopDiscovery() error
}
