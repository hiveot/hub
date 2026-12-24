package internal

import (
	"errors"
	"fmt"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/vocab"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/bindings/isy99x/internal/isy"
)

// IsyDimmerThing is a general-purpose dimmer switch.
// This is untested as no dimmer is available for testing.
type IsyDimmerThing struct {
	*IsyThing
}

// Get the switch status
func (it *IsyDimmerThing) GetStatus() int {

	v := utils.DecodeAsInt(it.node.Property.Value)
	return v
}

// GetValues returns the property and event values for publication
// func (it *IsyDimmerThing) GetValues(onlyChanges bool) map[string]any {
// 	propValues := it.IsyThing.GetPropValues(onlyChanges)
// 	propValues[vocab.PropSwitchDimmer] = propValues[vocab.PropSwitchDimmer]
// 	return propValues
// }

func (it *IsyDimmerThing) MakeTD() *wot.TD {
	tdi := it.IsyThing.MakeTD()
	// AddSwitchEvent is short for adding an event for a switch
	// TODO: add dimmer change events
	//td.AddDimmerEvent(vocab.PropSwitchDimmer)

	a := tdi.AddAction(vocab.ActionDimmerSet, "Set Dimmer", "",
		&wot.DataSchema{Type: wot.DataTypeInteger},
	)
	a.SetAtType(vocab.ActionDimmer)

	a.Input.Unit = vocab.UnitPercent
	a.Input.Minimum = 0
	a.Input.Maximum = 100
	// TODO: increment and decrement
	//a = td.AddDimmerAction(vocab.VocabActionDecrement)
	//a.Input.Unit = vocab.UnitNamePercent
	//a.Input.NumberMinimum = 0
	//a.Input.NumberMaximum = 100
	//a = td.AddDimmerAction(vocab.VocabActionIncrement)
	//a.Input.Unit = vocab.UnitNamePercent
	//a.Input.NumberMinimum = 0
	//a.Input.NumberMaximum = 100

	return tdi
}

// HandleActionRequest handles request to execute an action on this device
// actionID string as defined in the action affordance
// newValue is not used as these actions do not carry a parameter
func (it *IsyDimmerThing) HandleActionRequest(
	req *msg.RequestMessage, replyTo msg.ResponseHandler) (err error) {

	var restPath = ""
	var newValue = ""
	var node = it.GetNode()

	// FIXME: req keys are node attributes keys, not vocab @types (or are they?)
	// supported actions: on, off
	if req.Name == vocab.ActionDimmerSet {
		newValue = req.ToString(0)
		restPath = fmt.Sprintf("/rest/nodes/%s/cmd/%s", node.Address, newValue)

		//} else if req.Name == vocab.VocabActionDecrement {
		//	restPath = fmt.Sprintf("/rest/nodes/%s/cmd/%s", it.nodeID, newValue)
		//} else if req.Name == vocab.VocabActionIncrement {
		//	restPath = fmt.Sprintf("/rest/nodes/%s/cmd/%s", it.nodeID, newValue)

		err = it.isyAPI.SendRequest("GET", restPath, "", nil)
	} else {
		// unknown req
		err = fmt.Errorf("HandleRequest. Unknown req: '%s'", req.Name)
	}

	if err == nil {
		resp := req.CreateResponse(nil, err)
		err = replyTo(resp)

		// TODO: handle event from gateway using websockets. For now just assume this worked.
		err = it.HandleValueUpdate(req.Name, newValue)
	}
	return err
}

func (it *IsyDimmerThing) HandleConfigRequest(
	req *msg.RequestMessage, replyTo msg.ResponseHandler) (err error) {

	return errors.New("unknown config: " + req.Name)
}

// Handle the ISY dimmer status update and publish its property
func (it *IsyDimmerThing) OnEvent(ev isy.ISYEvent) {
	propName := ev.Action.UOM
	newValue := ev.Action.Value

	// TODO: indicate an error status on the Thing; maybe a 'connected' property?
	// TODO: handle Fade Up/Down, Brighten and Dim events
	it.HandleValueUpdate(propName, newValue)
}

// Set the dimmer value
func (it *IsyDimmerThing) SetStatus(value int) error {

	nodeAddr := it.GetNode().Address
	// Post the new value
	restPath := fmt.Sprintf("/rest/nodes/%s/cmd/%d", nodeAddr, value)
	err := it.isyAPI.SendRequest("GET", restPath, "", nil)
	return err
}

// Start using the ISY dimmer.
//
// This publishes the Thing TD and its static properties.
func (it *IsyDimmerThing) Start() {

	it.IsyThing.Start()

}

// NewIsyDimmerThing creates a new instance of an ISY dimmer.
// Call Init() before use
func NewIsyDimmerThing(ic *isy.IsyAPI,
	thingID string, node *isy.IsyNode, prodInfo InsteonProduct, hwVersion string,
) *IsyDimmerThing {

	isyDimmer := &IsyDimmerThing{
		IsyThing: NewIsyThing(ic, thingID, node, prodInfo, hwVersion),
	}
	isyDimmer.tdoc = isyDimmer.MakeTD()
	return isyDimmer
}
