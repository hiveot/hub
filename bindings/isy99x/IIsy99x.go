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
	ActionRemoveLink   = "remove-link"
	ActionStartLinking = "start-linking"
)

// IIsyThing is the interface implemented by nodes that are things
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
}
