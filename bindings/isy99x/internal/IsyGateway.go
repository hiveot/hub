package internal

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/vocab"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/thing"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/bindings/isy99x"
	"github.com/hiveot/hub/bindings/isy99x/config"
	"github.com/hiveot/hub/bindings/isy99x/internal/isy"
)

// Non-vocab property IDs
const (
	PropIDDHCP       = "DHCP"
	PropIDDSTEnabled = "DSTEnabled"
	PropIDLogin      = "login"
	PropIDNTPHost    = "NTPHost"
	PropIDNTPEnabled = "NTPEnabled"
	PropIDPassword   = "password"
	PropIDSunrise    = "sunrise"
	PropIDSunset     = "sunset"
	PropIDDeviceTime = "time"
	PropIDTMZOffset  = "TMZOffset"
)

// IsyGateway is a Thing representing the ISY gateway device.
// This implements IThing interface.
type IsyGateway struct {
	*thing.ExposedThing

	// Configuration of this gateway thing
	config *config.Isy99xConfig

	// REST/SOAP/WS connection to the ISY hub
	isyAPI *isy.IsyAPI

	// The base ID of this gateway to include in thingIDs
	baseID string

	// product identification map by {cat}.{subcat}
	prodMap map[string]InsteonProduct

	// The isyThings that this gateway manages by thingID
	isyThings map[string]isy99x.IIsyThing

	// protect access to the 'isyThings' map
	mux sync.RWMutex

	// flag, a new node was discovered when reading values. Trigger a scan for new nodes.
	newNodeFound bool

	//
	stopHeartbeatFn func()

	// current property values of this thing
	// propValues *ThingValues

	// callback handler for events
	evHandler IsyEventHandler

	//=== ISY Gateway Settings ===

	// GET /rest/config
	Configuration struct {
		DeviceSpecs struct {
			Make      string `xml:"make"`            // Universal Devices Inc.
			Manuf     string `xml:"manufacturerURL"` // http://www.universal-devices.com
			Model     string `xml:"model"`           // Insteon Web Controller
			Icon      string `xml:"icon"`            // /web/udlogo.jpg
			Archive   string `xml:"archive"`         // /web/insteon.jar
			Chart     string `xml:"chart"`           // /web/chart.jar
			QueryInit bool   `xml:"queryOnInit"`     // true
			OneNode   bool   `xml:"oneNodeAtATime"`  // true
		} `xml:"deviceSpecs"`
		App            string `xml:"app"`             // Insteon_UD99
		AppVersion     string `xml:"app_version"`     // 3.2.6
		Platform       string `xml:"platform"`        // ISY-C-99
		BuildTimestamp string `xml:"build_timestamp"` // 2012-05-04-00:26:24

		Root struct {
			ID   string `xml:"nodeID"` // MAC  aa:bb:cc:dd:ee:ff
			Name string `xml:"name"`   // ISY gateway name customizable (might affect programs)
		} `xml:"root"`
		Product struct {
			ID          string `xml:"nodeID"` // 1020
			Description string `xml:"desc"`   // ISY 99i 256
		} `xml:"product"`

		// controls describe the Value ID's (types)
		Controls struct {
			Control []struct {
				// control type; name field in controls
				ControlType string `xml:"name"`
				Label       string `xml:"label,omitempty"`
				// ReadOnly true fields show the status of the control: define as event
				// ReadOnly false fields can be set: define as action
				// Value is readonly(true)  or writable (false)
				ReadOnly    bool   `xml:"readOnly,omitempty"`    // default true
				IsQueryAble bool   `xml:"isQueryAble,omitempty"` // default false
				IsNumeric   bool   `xml:"isNumeric,omitempty"`
				NumericUnit string `xml:"numericUnit,omitempty"`
				Min         string `xml:"min,omitempty"`
				Max         string `xml:"max,omitempty"`
				IsGlobal    bool   `xml:"isGlobal,omitempty"`
				Actions     struct {
					Action []struct {
						Name        string `xml:"name"`  // name of the action
						Label       string `xml:"label"` // Human readable
						Description string `xml:"description,omitempty"`
						ReadOnly    bool   `xml:"readOnly,omitempty"`
					} `xml:"action,omitempty"`
				} `xml:"actions,omitempty"`
			} `xml:"control,omitempty"`
		} `xml:"controls,omitempty"`
	} `xml:"configuration"`

	// GET /rest/sys
	System struct {
		MailTo          string `xml:"MailTo"`
		HTMLRole        int    `xml:"HTMLRole"`
		CompactEmail    bool   `xml:"CompactEmail"`
		QueryOnInit     bool   `xml:"QueryOnInit"`
		PCatchUp        bool   `xml:"PCatchUp"`
		PGracePeriod    int    `xml:"PGracePeriod"`
		WaitBusyReading bool   `xml:"WaitBusyReading"`
		NTPHost         string `xml:"NTPHost"`
		NTPActive       bool   `xml:"NTPActive"`
		NTPEnabled      bool   `xml:"NTPEnabled"`
		NTPInterval     int    `xml:"NTPInterval"`
	} `xml:"SystemOptions"`

	// GET /rest/time
	Time struct {
		NTP       int  `xml:"NTP"`
		TMZOffset int  `xml:"TMZOffset"`
		DST       bool `xml:"DST"`
		Sunrise   int  `xml:"Sunrise"`
		Sunset    int  `xml:"Sunset"`
	} `xml:"DT"`

	// GET /rest/network
	Network struct {
		Interface struct {
			IsDHCP  bool   `xml:"isDHCP,attr"` //
			IP      string `xml:"ip"`
			Mask    string `xml:"mask"`
			Gateway string `xml:"gateway"`
			DNS     string `xml:"dns"`
		} `xml:"Interface"`
		WebServer struct {
			HttpPort  string `xml:"HttpPort"`
			HttpsPort string `xml:"HttpsPort"`
		} `xml:"WebServer"`
	} `xml:"NetworkConfig"`
}

// // derive a thingID from a ISY nodeID
// // ISY node IDs have spaces in them, which are not allowed in Thing IDs
// func nodeID2ThingID(nodeID string) string {
// 	thingID := strings.ReplaceAll(nodeID, " ", "-")
// 	return thingID
// }

// Add a known isy node to the ISY gateway.
// The node must be plugged in.
func (igw *IsyGateway) AddNode(nodeID string) error {
	err := igw.isyAPI.AddNode(nodeID)
	return err
}

// CreatesIsyThing creates a new 'Thing' connected to this gateway.
func (igw *IsyGateway) CreateIsyThing(node *isy.IsyNode) (isy99x.IIsyThing, error) {
	var isyThing isy99x.IIsyThing
	var err error

	parts := strings.Split(node.Type, ".")
	if len(parts) < 4 {
		return nil, fmt.Errorf("AddIsyThing: expected 4 parts in node type: '%s'", node.Type)
	}
	cat, _ := strconv.ParseInt(parts[0], 10, 16)
	subCat, _ := strconv.ParseInt(parts[1], 10, 16)
	productID := fmt.Sprintf("0x%02X.0x%02X", cat, subCat)
	prodInfo := igw.prodMap[productID]
	hwVersion := parts[3]
	thingID := igw.Node2ThingID(node.Address)

	// determine what device this is using: <category.subcat.description.version>
	//the category determines the high level device type
	switch cat {
	case 0: // general controller, tabletop/remote/touch panel
		isyThing = NewIsyThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	case 1: // dimmer control
		isyThing = NewIsyDimmerThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	case 2: // OnOff switch
		isyThing = NewIsySwitchThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	case 3: // network bridge
		isyThing = NewIsyThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	case 4: // irrigation control
		isyThing = NewIsyThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	case 5: // climate control
		isyThing = NewIsyThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	case 6: // pool/spa control
		isyThing = NewIsyThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	case 7: // sensor switch
		isyThing = NewIsySensorThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	case 9: // energy meter/management
		isyThing = NewIsyThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	case 14: // window/blinds
		isyThing = NewIsyThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	case 15: // access control/ door lock
		isyThing = NewIsyThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	default: // unknown general purpose thing
		isyThing = NewIsyThing(igw.isyAPI, thingID, node, prodInfo, hwVersion)
	}
	return isyThing, err
}

// CreateTD returns the Gateway TD document
func (igw *IsyGateway) CreateTD() *wot.TD {

	tdoc := wot.NewTD(igw.GetID(), igw.Configuration.DeviceSpecs.Model, vocab.DeviceGateway)
	tdoc.Description = igw.Configuration.DeviceSpecs.Make + "-" + igw.Configuration.DeviceSpecs.Model

	//--- connection and polling info
	prop := tdoc.AddProperty(vocab.PropNetConnection, "Connected", "Device is connected", wot.DataTypeBool).
		SetAtType(vocab.PropNetConnection)
	prop.Description = "Whether the a connection to the ISY gateway exists"

	prop = tdoc.AddProperty(vocab.PropDevicePollinterval,
		"Poll Interval", "Poll for updates in seconds", wot.DataTypeInteger).
		SetAtType(vocab.PropDevicePollinterval)
	prop.Description = "Interval the binding polls the gateway for data value updates."
	prop.Unit = vocab.UnitSecond
	prop.ReadOnly = false

	// TBD: these are preconfigured or discovered
	// prop = tdoc.AddPropertyAsString("loginName", "Login name", "ISY99x gateway login name.")
	// prop.ReadOnly = false

	// prop = tdoc.AddPropertyAsString("password", "Password", "ISY99x gateway password")
	// prop.ReadOnly = false
	// prop.WriteOnly = true

	// prop = tdoc.AddProperty(vocab.PropNetAddress, "Network Address", "", wot.DataTypeString).
	// 	SetAtType(vocab.PropNetAddress)
	// prop.Description = "ISY99x gateway IP address; empty to auto discover."
	// prop.ReadOnly = false

	// events
	tdoc.AddEvent(vocab.PropNetConnection,
		"Connection changed", "Connection with ISY gateway device has changed",
		&wot.DataSchema{Type: wot.DataTypeBool},
	).SetAtType(vocab.PropNetConnection)

	//--- device read-only attributes
	tdoc.AddPropertyAsString(vocab.PropDeviceMake, "Manufacturer", "").
		SetAtType(vocab.PropDeviceMake) // Universal Devices Inc.
	tdoc.AddPropertyAsString(vocab.PropDeviceModel, "Model", "").
		SetAtType(vocab.PropDeviceModel) // ISY-C-99
	tdoc.AddPropertyAsString(vocab.PropDeviceSoftwareVersion, "AppVersion", "").
		SetAtType(vocab.PropDeviceSoftwareVersion) // 3.2.6
	tdoc.AddPropertyAsString(vocab.PropNetMAC, "MAC", "").
		SetAtType(vocab.PropNetMAC) // 00:21:xx:yy:... (mac)
	tdoc.AddPropertyAsString(vocab.PropDeviceDescription, "Product description", "").
		SetAtType(vocab.PropDeviceDescription) // ISY 99i 256
	tdoc.AddPropertyAsString("productID", "Product ID", "") // 1020
	prop = tdoc.AddPropertyAsString(PropIDDeviceTime, "Time", "Device time").
		SetAtType(PropIDDeviceTime)
	prop = tdoc.AddPropertyAsString(PropIDSunrise, "Sunrise", "Current sunrise time").
		SetAtType(PropIDSunrise)
	prop = tdoc.AddPropertyAsString(PropIDSunset, "Sunset", "Current sunset time").
		SetAtType(PropIDSunset)

	//--- device configuration
	// custom name
	prop = tdoc.AddPropertyAsString(vocab.PropDeviceTitle, "Title", "").
		SetAtType(vocab.PropDeviceTitle)

	prop.ReadOnly = false

	// network config
	prop = tdoc.AddPropertyAsBool(PropIDDHCP, "DHCP enabled", "")
	prop.ReadOnly = false
	prop = tdoc.AddPropertyAsString(vocab.PropNetIP4, "IP4 address", "")
	prop.Description = "Configure gateway fix IP address"
	prop.ReadOnly = igw.Network.Interface.IsDHCP == false
	prop = tdoc.AddPropertyAsString(vocab.PropNetPort, "Port", "Gateway connection port")
	prop.ReadOnly = igw.Network.Interface.IsDHCP == false
	// prop = tdoc.AddPropertyAsString(PropIDLogin, "Login Name", "Gateway login name")
	// prop.ReadOnly = false
	// prop = tdoc.AddPropertyAsString(PropIDPassword, "Password", "Gateway password (hidden)")
	// prop.ReadOnly = false
	// prop.WriteOnly = true

	// time config
	prop = tdoc.AddPropertyAsString(PropIDNTPHost, "Network time host", "")
	prop.ReadOnly = false
	prop.Default = "pool.ntp.org"
	prop = tdoc.AddPropertyAsBool(PropIDNTPEnabled, "Use network time", "")
	prop.ReadOnly = false
	prop = tdoc.AddPropertyAsInt(PropIDTMZOffset, "Timezone Offset", "")
	prop.ReadOnly = false
	prop.Unit = vocab.UnitSecond
	prop = tdoc.AddPropertyAsBool(PropIDDSTEnabled, "DST Enabled", "")
	prop.ReadOnly = false

	// TODO: any events?

	// TODO: other actions?
	action := tdoc.AddAction(isy99x.ActionAddNode, "Add Node",
		"Add a known ISY node by providing its number as labelled on the device.\n"+
			"Plug the node into an outlet first.", &wot.DataSchema{
			Title: "Node ID",
			Type:  wot.DataTypeString,
		})

	_ = action

	action = tdoc.AddAction(isy99x.ActionRemoveNode, "Remove Node",
		"1. Press and hold the 'Set' button on the Insteon device to unlink, for 3-5 seconds.\n"+
			"2. Repeat step 1 for as many devices as you would like to remove.\n"+
			"3. When done, select 'Finish' on the menu.", nil)
	_ = action

	action = tdoc.AddAction(isy99x.ActionStartDiscovery, "Start Node Discovery",
		"1. Press and hold the 'Set' button on your Insteon device for 3-5 seconds.\n"+
			"2. Repeat step 1 for as many devices as you would like to link.\n"+
			"3. When done, select 'Finish' on the menu.", nil)
	_ = action

	action = tdoc.AddAction(isy99x.ActionStopDiscovery, "Stop Node Discovery",
		"End a running discovery session", nil)
	_ = action

	return tdoc
}

// GetIsyThing returns the ISY device Thing with the given ThingID
// Returns nil of a thing with this ID doesn't exist
func (igw *IsyGateway) GetIsyThing(thingID string) isy99x.IIsyThing {
	igw.mux.RLock()
	defer igw.mux.RUnlock()
	it, _ := igw.isyThings[thingID]
	return it
}

// GetIsyThingByNodeID returns the ISY device Thing with the given Node address
// Returns nil if a thing with this address doesn't exist
func (igw *IsyGateway) GetIsyThingByNodeID(nodeAddr string) isy99x.IIsyThing {
	thingID := igw.Node2ThingID(nodeAddr)
	igw.mux.RLock()
	defer igw.mux.RUnlock()
	it, _ := igw.isyThings[thingID]
	return it
}

// GetIsyThings returns a list of ISY devices for publishing TD or values as updated in
// the last call to ReadIsyThings().
func (igw *IsyGateway) GetIsyThings() []isy99x.IIsyThing {
	igw.mux.RLock()
	defer igw.mux.RUnlock()
	thingList := make([]isy99x.IIsyThing, 0, len(igw.isyThings))
	for _, it := range igw.isyThings {
		thingList = append(thingList, it)
	}
	return thingList
}

// HandleRequest passes the request to the associated Thing.
// This distributes the requests to the thing identified in the thingID
func (igw *IsyGateway) HandleRequest(
	req *msg.RequestMessage, replyTo msg.ResponseHandler) (err error) {

	// request is either for this gateway or gateway nodes
	if req.ThingID == igw.GetID() || req.ThingID == isy99x.Isy99xCellType {
		// gateway/binding request
		switch req.Operation {
		case wot.OpInvokeAction:
			switch req.Name {

			case isy99x.ActionAddNode:
				var nodeID string
				req.DecodeInput(&nodeID)
				err = igw.AddNode(nodeID)

			case isy99x.ActionRemoveNode:
				var nodeID string
				req.DecodeInput(&nodeID)
				err = igw.RemoveNode(nodeID)

			case isy99x.ActionStartDiscovery:
				var timeout int
				req.DecodeInput(&timeout)
				err = igw.StartDiscovery(timeout)

			case isy99x.ActionStopDiscovery:
				err = igw.StopDiscovery()
			default:
				err = fmt.Errorf("HandleGatewayRequest: Unknown action '%s'", req.Name)
			}
		case wot.OpWriteProperty:
			err = igw.HandleConfigRequest(req, replyTo)
		default:
			// handle property read operations
			err = igw.ExposedThing.HandleRequest(req, replyTo)
		}
		return err
	} else {
		// child device request
		isyThing := igw.GetIsyThing(req.ThingID)
		if isyThing == nil {
			err := fmt.Errorf("HandleRequest: thing '%s' not found", req.ThingID)
			slog.Warn(err.Error())
			return err
		}
		return isyThing.HandleRequest(req, replyTo)
	}
}

// Handle property request for this device
func (igw *IsyGateway) HandleConfigRequest(
	req *msg.RequestMessage, replyTo msg.ResponseHandler) (err error) {

	slog.Info("HandleConfigRequest",
		slog.String("op", req.Operation),
		slog.String("thingID", req.ThingID),
		slog.String("name", req.Name),
		slog.String("senderID", req.SenderID),
	)

	// FIXME: persist this configuration
	switch req.Name {
	case vocab.PropDevicePollinterval:
		err = fmt.Errorf("HandleConfigRequest: not implemented '%s'", req.Name)

	case vocab.PropNetAddress:
		igw.config.IsyAddress = req.ToString(0)
		_ = igw.isyAPI.Connect(igw.config.IsyAddress,
			igw.config.LoginName, igw.config.Password, igw.onEvent)

	case "loginName":
		igw.config.LoginName = req.ToString(0)
		_ = igw.isyAPI.Connect(igw.config.IsyAddress,
			igw.config.LoginName, igw.config.Password, igw.onEvent)

	case "password":
		igw.config.Password = req.ToString(0)
		_ = igw.isyAPI.Connect(igw.config.IsyAddress,
			igw.config.LoginName, igw.config.Password, igw.onEvent)

	default:
		err = fmt.Errorf("HandleConfigRequest: Unknown config '%s'", req.Name)
	}
	return err
}

// derive a thingID from a ISY nodeID
// ISY node IDs have spaces in them, which are not allowed in Thing IDs
func (igw *IsyGateway) Node2ThingID(nodeAddr string) string {
	nodeID := strings.ReplaceAll(nodeAddr, " ", "-")

	return igw.baseID + ":" + nodeID
}

// Receive an event from the gateway
func (igw *IsyGateway) onEvent(ev isy.ISYEvent) {

	if ev.Control == "_0" {
		// ISY99x heartbeat
		return
	}
	slog.Info("onEvent", slog.String("control", ev.Control),
		slog.String("Node", ev.Node), slog.String("value", ev.Action.Value))
	switch ev.Control {
	case "_1":
		// event status
		return
	case "_3": // node change
		// action SC=discovery complete, SN=discovering nodes
	case "_4": // system configuration updated
		// action 0=time changed, 1=time config changed, 2=ntp updated, ...
		// we're not tracking any of these
	case "_5": // system status change
		// action 0=not busy, 1=busy, 2=idle, 3=safe mode

	case "_7":
		// progress report
		// action 1=update
		return
	}
	if ev.Node == "" {
		// not node events
		return
	}

	// a node ID is provided
	// determine the thingID and property name
	thingID := igw.Node2ThingID(ev.Node)
	name := ev.Action.UOM
	actionValue := ev.Action.Value
	isyThing := igw.GetIsyThing(thingID)
	if isyThing == nil {
		slog.Info("Received an event from an unknown Thing",
			"nodeID", ev.Node, "actionValue", actionValue, "UOM", name)
	} else {
		isyThing.OnEvent(ev)
	}
}

//
//// PubPropValues gets the thing properties and publish them
//func (svc *IsyGatewayThing) PubPropValues(hc hubclient.IAgent, onlyChanges bool) (err error) {
//	props := svc.GetPropValues(onlyChanges)
//	err = hc.PubMultipleProperties(svc.thingID, props)
//	return err
//}

// ReadIsyThings reads the ISY Node list and update the collection of ISY Things
func (igw *IsyGateway) ReadIsyThings() error {
	if !igw.isyAPI.IsConnected() {
		return fmt.Errorf("No ISY connection")
	}
	// read all nodes from the 99x gateway device
	isyNodes, err := igw.isyAPI.ReadNodes()

	if err != nil {
		return err
	}
	// create a Thing for each node and link it to the sink
	for _, node := range isyNodes.Nodes {
		it := igw.GetIsyThingByNodeID(node.Address)
		if it == nil {
			it, err = igw.CreateIsyThing(node)
			if it != nil {
				igw.mux.Lock()
				igw.isyThings[it.GetID()] = it
				igw.mux.Unlock()

				// enable it to publish its notifications
				it.SetNotificationSink(igw.GetNotificationSink())

				// start it right away
				it.Start()
			}
			if err != nil {
				slog.Error("Error adding ISY device. Ignored.", "err", err)
			} else {
				// publish the device TD (nodes dont send requests)
				// igw.WriteTD(it.MakeTD())
			}
		}
	}
	return nil
}

// RefreshProperties reads ISY gateway properties and publish changes.
// This loads the gateway 'Configuration', 'System', 'Time' and 'Network' data.
// See also: https://wiki.universal-devices.com/index.php?title=ISY_Developers:API:REST_Interface#Return_Values_/_Codes
func (igw *IsyGateway) RefreshProperties(onlyChanges bool) (err error) {
	if !igw.isyAPI.IsConnected() {
		return fmt.Errorf("No gateway connection")
	}

	const NTP_OFFSET = 2208988800

	err = igw.isyAPI.SendRequest("GET", "/rest/config", "", &igw.Configuration)
	if err == nil {
		err = igw.isyAPI.SendRequest("GET", "/rest/sys", "", &igw.System)
	}
	if err == nil {
		err = igw.isyAPI.SendRequest("GET", "/rest/time", "", &igw.Time)
	}
	if err == nil {
		err = igw.isyAPI.SendRequest("GET", "/rest/network", "", &igw.Network)
	}

	sunrise := int64(igw.Time.Sunrise-igw.Time.TMZOffset) - NTP_OFFSET
	sunset := int64(igw.Time.Sunset-igw.Time.TMZOffset) - NTP_OFFSET
	deviceTime := int64(igw.Time.NTP-igw.Time.TMZOffset) - NTP_OFFSET

	props := map[string]any{
		vocab.PropDeviceMake:            igw.Configuration.DeviceSpecs.Make,
		vocab.PropDeviceModel:           igw.Configuration.Platform,
		vocab.PropDeviceSoftwareVersion: igw.Configuration.AppVersion,
		vocab.PropNetMAC:                igw.Configuration.Root.ID,
		vocab.PropDeviceDescription:     igw.Configuration.Product.Description,
		wot.WoTTitle:                    igw.Configuration.Root.Name, // custom name
		vocab.PropNetIP4:                igw.Network.Interface.IP,
		vocab.PropNetPort:               igw.Network.WebServer.HttpPort,

		PropIDDHCP: strconv.FormatBool(igw.Network.Interface.IsDHCP), // true or false
		//pv.SetValue(PropIDLogin, igw.Configuration.LoginName)

		// isy provides NTP stamp in local time, not in GMT!
		PropIDSunrise: time.Unix(sunrise, 0).Format(time.TimeOnly),
		PropIDSunset:  time.Unix(sunset, 0).Format(time.TimeOnly), // seconds since epoc

		PropIDNTPHost:    igw.System.NTPHost,
		PropIDNTPEnabled: strconv.FormatBool(igw.System.NTPEnabled),
		PropIDTMZOffset:  strconv.FormatInt(int64(igw.Time.TMZOffset), 10),
		PropIDDSTEnabled: strconv.FormatBool(igw.Time.DST),
	}
	// time always changes so exclude it when onlyChanges is set
	if !onlyChanges {
		props[vocab.PropDeviceTime] = time.Unix(deviceTime, 0).Format(time.RFC3339)
	}
	igw.PubProperties(props, onlyChanges)

	return err
}

// RefreshStatus reads the ISY Node status values and updates the nodes.
//
// This requests the status from the gateway and parses the response into a struct with
// xml properties as follows:
//
//	<node nodeID="13 55 D3 1">
//	    <property nodeID="ST" value="255" formatted="On" uom="on/off"/>
//	</node>
//
// Each ISY Thing will be updated with the latest status. It is up to them
// to notify their uses with an event if the status has changed.
func (igw *IsyGateway) RefreshStatus() error {
	if !igw.isyAPI.IsConnected() {
		return fmt.Errorf("No ISY connection")
	}

	isyStatus := isy.IsyStatus{}
	err := igw.isyAPI.SendRequest("GET", "/rest/status", "", &isyStatus)
	for _, node := range isyStatus.Nodes {
		propName := node.Prop.ID
		newValue := node.Prop.Value
		// uom := node.Prop.UOM

		it := igw.GetIsyThingByNodeID(node.Address)
		if it != nil {
			err = it.HandleValueUpdate(propName, newValue)
		} else {
			// new node found, refresh the node list
			igw.newNodeFound = true
		}
	}
	return err
}

// Remove a isy node link.
// This removes an ISY node from the gateway, its thing instance and its TD.
func (igw *IsyGateway) RemoveNode(nodeID string) error {
	err := igw.isyAPI.RemoveNode(nodeID)
	return err
}

// Start the discovery process to link new devices.
// This returns when the linking has commenced, after which an event is sent
// and again when linking has ended.
//
//	timeout is the time in seconds linking remains running. 0 for default.
func (igw *IsyGateway) StartDiscovery(timeout int) error {
	err := igw.isyAPI.DiscoverNodes()

	return err
}

// End the linking process
func (igw *IsyGateway) StopDiscovery() error {
	err := igw.isyAPI.CancelNodesDiscovery()
	return err
}

// Start publishes the gateway TD, its properties and start the heartbeat
func (igw *IsyGateway) Start() {

	// Load the available Things
	err := igw.ReadIsyThings()
	if err == nil {
		// read the gateway properties for use in the TD
		igw.RefreshProperties(true)

		// subscribe to events from the ISY99x
		igw.isyAPI.Subscribe(igw.onEvent)
	}
	// igw.ReadIsyThings()

	// publish the gateway TD
	tdoc := igw.CreateTD()
	igw.WriteTD(tdoc)

	// // publish the TD of discovered Things
	// isyThings := igw.GetIsyThings()

	// heartbeat periodically publishes all TDs
	igw.stopHeartbeatFn = igw.startHeartbeat()
}

// heartbeat polls the gateway device every X seconds and publishes updates
// This returns a stop function that can be used to end the loop
func (igw *IsyGateway) startHeartbeat() (stopFn func()) {

	var tdCountDown = 0
	var pollCountDown = 0
	var republishCountDown = 0
	var isConnected = false
	var forceRepublish bool
	var err error
	var wasConnected bool

	stopFn = utils.StartHeartbeat(time.Second, func() {
		tdCountDown--
		pollCountDown--
		republishCountDown--
		forceRepublish = false

		// if no gateway connection exists, try to reestablish a connection to the gateway
		isConnected = igw.isyAPI.IsConnected()
		if !isConnected {
			// if the connection dropped, send an event
			if wasConnected {
				igw.PubEvent(vocab.PropNetConnection, isConnected, true)
			}
			err = igw.isyAPI.Connect(
				igw.config.IsyAddress, igw.config.LoginName, igw.config.Password,
				igw.onEvent)
			// if err == nil {
			// 	// re-establish the gateway device connection
			// 	svc.IsyGW.Init(svc.isyAPI)
			// }
			isConnected = igw.isyAPI.IsConnected()
			if isConnected {
				igw.PubEvent(vocab.PropNetConnection, isConnected, true)
			}
		}
		wasConnected = isConnected

		// publish node TDs and values
		if isConnected && tdCountDown <= 0 {
			tdoc := igw.CreateTD()
			tdoc.ID = igw.GetID()
			tdoc.SetType(vocab.DeviceGateway)
			igw.WriteTD(tdoc)
			tdCountDown = igw.config.TDInterval
			// after publishing the TD, republish all values
			forceRepublish = true
		}
		// publish changes to sensor/actuator values
		if isConnected && pollCountDown <= 0 {
			// publish changed values or periodically for publishing all values
			if republishCountDown <= 0 {
				republishCountDown = igw.config.RepublishInterval
				forceRepublish = true
			}
			err = igw.RefreshProperties(!forceRepublish)
			for _, thing := range igw.isyThings {
				thing.RefreshProperties(!forceRepublish)
			}
			pollCountDown = igw.config.PollInterval
			// slow down if this fails. Don't flood the logs
			if err != nil {
				pollCountDown = igw.config.PollInterval * 5
			}
		}
	})
	return stopFn
}

// Stop the heartbeat
func (igw *IsyGateway) Stop() {
	slog.Info("Stopping the ISY99x gateway service")
	//svc.isRunning.Store(false)
	igw.mux.Lock()
	defer igw.mux.Unlock()
	if igw.stopHeartbeatFn != nil {
		igw.stopHeartbeatFn()
		igw.stopHeartbeatFn = nil
	}
	// let processes finish
	time.Sleep(time.Millisecond)
}

// NewIsyGateway creates a new instance of the ISY gateway device.
// This connects to the gateway and returns an error if the gateway is unreachable.
// The gateway serviceID is that of the device API 'App' field.
//
//	thingID of the binding instance, "" for default isy99x
//	cfg for the gateway device access (required)
func NewIsyGateway(thingID string, cfg *config.Isy99xConfig) (*IsyGateway, error) {

	if thingID == "" {
		thingID = isy99x.Isy99xCellType
	}

	prodMap, err := LoadProductMapCSV("")
	_ = err

	// connect to the ISY99x gateway, if possible.
	// this can fail so let it run.
	isyAPI := isy.NewIsyAPI()
	isyGW := &IsyGateway{
		ExposedThing: thing.NewExposedThing(thingID, nil),
		baseID:       thingID,
		config:       cfg,
		prodMap:      prodMap,
		isyThings:    make(map[string]isy99x.IIsyThing),
		isyAPI:       isyAPI,
	}
	// connect but wait with subscribing to events until Start
	err = isyGW.isyAPI.Connect(cfg.IsyAddress, cfg.LoginName, cfg.Password, isyGW.onEvent)

	if err != nil {
		slog.Warn("Connection with isy99x gateway failed", "err", err.Error())
	}
	var _ isy99x.IIsyGatewayThing = isyGW
	return isyGW, nil
}
