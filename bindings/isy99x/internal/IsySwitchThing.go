package internal

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/vocab"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/bindings/isy99x/internal/isy"
)

// IsySwitchThing is a general-purpose on/off switch
type IsySwitchThing struct {
	*IsyThing
}

// Get the switch status
func (it *IsySwitchThing) GetStatus() bool {
	v := it.node.Property.Value
	return v == "255"
}

// HandleRequest handles request to execute an action on this device
// actionID string as defined in the action affordance
// newValue is not used as these actions do not carry a parameter
func (it *IsySwitchThing) HandleRequest(
	req *msg.RequestMessage, replyTo msg.ResponseHandler) error {

	var input bool
	var output bool

	// base handles read requests
	if req.Operation != wot.OpInvokeAction && req.Operation != wot.OpWriteProperty {
		return it.ExposedThing.HandleRequest(req, replyTo)
	}

	nodeAddr := it.GetNode().Address

	// supported actions: on, off
	if req.Name == "ST" {
		onoff := utils.DecodeAsBool(req.Input)
		err := it.SetStatus(onoff)
		if err != nil {
			resp := req.CreateErrorResponse(err)
			return replyTo(resp)
		}
	} else {
		// unknown request
		err := fmt.Errorf("HandleRequest. Unknown req: %s", req.Name)
		resp := req.CreateErrorResponse(err)
		return replyTo(resp)
	}

	// read the result. As this takes a while, retry every second for 5 seconds
	// return a 'running' status while reading back the result
	//send a 'running' ActionStatus message
	//ag.PubActionStatus(req)

	// in the background poll for status update until completed
	go func() {
		var resp *msg.ResponseMessage
		hasUpdated := false
		// TODO: clean this up. Use websocket instead of repeated polling.
		for i := 0; i < 5; i++ {
			nodeInfo, err := it.isyAPI.ReadNodeInfo(nodeAddr)
			if err == nil {
				// TODO: repeat a few times in the background and send a response
				// last response is completed
				time.Sleep(time.Millisecond) // wait for processing request
				slog.Info("Switch action (waiting for change)",
					slog.Bool("input", input),
					slog.String("current output", nodeInfo.Properties.Property.Value),
				)
				// on/off returns 0 when off
				output = (nodeInfo.Properties.Property.Value != "0")
				if output == input {
					// confirmed property change
					_ = it.HandleValueUpdate(req.Name,
						nodeInfo.Properties.Property.Value)
					hasUpdated = true
					break
				}
			}
			time.Sleep(time.Second)
		}
		if !hasUpdated {
			// no update, consider this failed
			err := fmt.Errorf("No response from device")
			resp = req.CreateResponse(output, err)
		} else {
			// completed
			resp = req.CreateResponse(output, nil)
			// FIXME: send notification in the background for all subscribers.
			//go it.PublishAllThingValues()
		}
		replyTo(resp)

	}()
	// send the response async when done
	return nil
}

// HandleValueUpdate receives a new value for the given property
func (it *IsySwitchThing) HandleValueUpdate(propName string, newValue string) error {
	it.mux.Lock()
	defer it.mux.Unlock()
	// convert the switch value to a boolean
	if propName == "ST" {
		boolValue := false
		if newValue == "1" || newValue == "255" {
			boolValue = true
		}
		it.PubProperty(propName, boolValue, true)
		// it.propValues.SetValueBool(propName, boolValue)
	} else if propName != "" {
		it.PubProperty(propName, newValue, true)
		// it.propValues.SetValue(propName, newValue)
	}
	return nil
}

func (it *IsySwitchThing) MakeTD() *wot.TD {
	tdoc := it.IsyThing.MakeTD()
	// value of switch property ID "ST" is "0" or "255"
	// TODO: support for switch events
	//td.AddEvent("ST", "On/Off", "",
	//	&tdd.DataSchema{Type: vocab.DataTypeBool}).
	//	SetAtType(vocab.ActionSwitchOnOff)

	action := tdoc.AddAction("ST", "Switch on/off", "",
		&wot.DataSchema{
			AtType: vocab.ActionSwitchSet,
			Type:   wot.DataTypeBool,
			Enum:   []interface{}{"on", "off"},
		})
	// output data same as input
	action.Output = action.Input

	// add a corresponding property for the switch state
	tdoc.AddProperty("ST", "Switch on/off", "On/Off switch", wot.DataTypeBool)

	//td.AddSwitchAction(vocab.ActionSwitchOff, "Switch off")
	//td.AddSwitchAction(vocab.ActionSwitchToggle, "Toggle switch")

	return tdoc
}

// Handle the ISY switch status update and publish its property
func (it *IsySwitchThing) OnEvent(ev isy.ISYEvent) {
	propName := ev.Action.UOM
	newValue := ev.Action.Value
	// An On Level event indicates the status of the switch "ST" property
	if propName == "" && (ev.Control == "OL" || ev.Control == "ST") {
		propName = "ST"
	}
	// FIXME: indicate an error status on the Thing; maybe a 'connected' property?
	it.HandleValueUpdate(propName, newValue)
}

// RefreshProperties reloads the state of the device and publish changes
func (it *IsySwitchThing) RefreshProperties(onlyChanges bool) {
	// TODO: load device
}

// Set the switch status
func (it *IsySwitchThing) SetStatus(onoff bool) error {

	nodeAddr := it.GetNode().Address
	newValue := "DOF"
	if onoff {
		newValue = "DON"
	}
	// Post the new value
	restPath := fmt.Sprintf("/rest/nodes/%s/cmd/%s", nodeAddr, newValue)
	err := it.isyAPI.SendRequest("GET", restPath, "", nil)
	return err
}

// NewIsySwitchThing creates a new instance of an ISY switch.
func NewIsySwitchThing(
	ic *isy.IsyAPI, thingID string, node *isy.IsyNode, prodInfo InsteonProduct, hwVersion string,
) *IsySwitchThing {

	isySwitch := &IsySwitchThing{
		IsyThing: NewIsyThing(ic, thingID, node, prodInfo, hwVersion),
	}
	isySwitch.tdoc = isySwitch.MakeTD()

	return isySwitch
}
