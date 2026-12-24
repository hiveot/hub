package isy

import (
	"encoding/xml"
	"fmt"
	"log/slog"
)

// ISYEvent maps incoming websocket XML events from /rest/subscribe
type ISYEvent struct {
	XMLName xml.Name  `xml:"Event"`
	SeqNum  string    `xml:"seqnum,attr"`
	Control string    `xml:"control"`
	Action  ISYAction `xml:"action"`
	Node    string    `xml:"node"`

	// EventInfo holds raw inner XML so it can be decoded based on Control type
	EventInfo EventInfo `xml:"eventInfo"`
}

// ISYAction captures the value plus ISY 5.x+ precision and unit attributes
type ISYAction struct {
	Value string `xml:",chardata"`
	UOM   string `xml:"uom,attr"`
	Prec  string `xml:"prec,attr"`
}

// EventInfo holds raw inner XML so it can be decoded based on Control type
type EventInfo struct {
	InnerXML []byte `xml:",innerxml"`
}

// VariableEvent maps <eventInfo><var type="1" id="2">...</var></eventInfo>
type VariableEvent struct {
	Var struct {
		Type int    `xml:"type,attr"` // 1 = Integer, 2 = State
		ID   int    `xml:"id,attr"`
		Val  int    `xml:"val"`
		Init int    `xml:"init"`
		TS   string `xml:"ts"`
	} `xml:"var"`
}

// ProgramEvent maps <eventInfo><id>000A</id><s r="10" f="20"/>...</eventInfo>
type ProgramEvent struct {
	ID     string `xml:"id"`
	Status string `xml:"status"`
}

// Handle a received event from the ISY - not used
// The event has the same format regardless if it received through websockets
// from the isy994i, or via the soap callback on the isy99i.
func (isyAPI *IsyAPI) onEvent(event ISYEvent) {

	switch event.Control {
	case "_0": // Program Status Change
		// heartbeat  (action is duration in seconds)
		// Optional: reset a watchdog timer here to detect if ISY stops sending events

	case "_1": // Trigger: Variable or Program Status Change
		// action 0: Event status (no node, eventInfo=text)
		// action 1 -> get status (notifies subscribers to refresh)
		// action 2 -> key changed (node=key)
		// action 3 -> info string (node=key, eventInfo=text)
		// action 4 -> ?
		// action 5 -> schedule (schedule status changed) (node=key)

		var v VariableEvent
		if err := xml.Unmarshal([]byte("<eventInfo>"+string(event.EventInfo.InnerXML)+"</eventInfo>"), &v); err == nil {
			varType := "Integer"
			if v.Var.Type == 2 {
				varType = "State"
			}
			eventMsg := fmt.Sprintf("[Variable] %s ID %d -> Val: %d (Init: %d)",
				varType, v.Var.ID, v.Var.Val, v.Var.Init)
			slog.Info("IsyAPI:handleEvent" + eventMsg)
		}

	// case "_2": // Driver Specific Events
	case "_3": // Node Changed (this is where interesting stuff happens)
		switch event.Action.Value {
		// case "MV": // Node moved (into a scene)
		// node=address of the scene to which the node was moved ot
		// eventInfo <movedNode> address of moved Node, <linkType> controller
		// case "CL": // Link changed (in a scene)
		// not supported
		// case "DI": // Device ID Changed
		// not implemented
		case "DP", "Device Property": // Device Property Changed
			// action=property value?
			if isyAPI.onPropChange != nil {
				name := event.Action.UOM
				value := event.Action.Value
				isyAPI.onPropChange(event.Node, name, value)
			}
		// UPB only
		// case "EN": // Enabled
		// node = address of the enabled node
		// eventInfo: <enabled> true|false
		// TODO: update TD
		// case "FN": // Folder renamed
		// node = address of the folder
		// eventInfo <newName> new name of the folder
		// case "FR": // Folder removed
		// node = address of the group removed
		// case "FD": // Folder added
		// case "GD": // Group Added
		// node = address of the node added
		// eventInfo: <groupName>, <groupType>
		// case "GN": // Group Renamed
		// node = address of the group
		// eventInfo: <newName>new group name
		// case "GR": // Group removed
		// node = address of the group
		// node = address of the folder added
		case "ND": // Node Added
			// node=address
			if isyAPI.onNodeAdded != nil {
				isyAPI.onNodeAdded(event.Node)
			}
		// case "NR": // Node Revised (documentation typo)
		case "NE": // Node Error (comms error)
			// node = address of the node with communication error
			// TODO: notify so the status on the IsyThing can be set
			slog.Warn("handleEvent: Node unreachable", "nodeID", event.Node,
				"seq", event.SeqNum, "value", event.Action.Value)
		// case "NN": // Node Renamed
		// node=address
		// eventInfo <newName>new name
		case "NR": // Node Removed
			// node=address of removed node
			if isyAPI.onNodeRemoved != nil {
				isyAPI.onNodeRemoved(event.Node)
			}
		// case "PC": // Parent Changed
		// node=address of the node whose parent changed
		// <eventInfo>
		//   <node>address of the node
		//   <nodeType>see 3.5.1
		//   <parent>address of the new parent
		//	 <parentType>see 3.5.1
		// case "PI": // Power Info changed
		// node address of the node whose power info changed
		// eventInfo: <deviceClass>, <wattage>, <dcPeriod>

		// case "RG": // Removed from group (scene, eventInfo)
		// node: address of the group/scene
		// eventInfo: <removedNode> address of the removed node
		// case "SN": // Discovering Nodes (linking)
		// case "SC": // Node discover completed
		// case "WR": // Network renamed
		// node = the new name for network
		// case "WD": // Programming Device
		// node = address of the node to which programming/write operations are carried out
		// case "WH": // Pending Device Operation
		// node = address of the node for which there is a pending operation
		default:
			slog.Info("handleEvent: Unhandled event",
				"control", event.Control,
				"nodeID", event.Node, "seq", event.SeqNum, "value", event.Action.Value)
		}
	case "_4": // System Configuration Updated
		//Not used here. FYI these are the values:
		switch event.Action.Value {
		// case "0": // Time changed
		// case "1": // Time Configuration Changed
		// case "2": // NTP Settings updated
		// case "3": // Notification settings updated
		// case "4": // NTP Communications Error
		// case "5": // Batch Mode updated
		// 	// eventInfo <status>1|0
		// case "6": // Battery Mode Programming Updated
		// 	// eventInfo <status> 1|0
		default:
			slog.Info("handleEvent: Unhandled event",
				"control", event.Control,
				"nodeID", event.Node, "seq", event.SeqNum, "value", event.Action.Value)
		}

	case "_5": // System Statys Updated (eg linking)
		switch event.Action.Value {
		case "0": // Not Busy
		case "1": // Busy
		case "2": // Idle
		case "3": // Safe Mode?
		}
	// case "_6": // Internet access status
	// 0: disabled, 1 enabled, 2 failed
	// case "_7": // Progress report
	// case "_8": // Security system event
	// case "_9": // system alert event
	// not implemented, should be ignored
	// case "_10": // power events
	// case "_11": // climate events
	// case "_12": // AMI/SEP events
	// case "_13": // External energy monitoring
	// case "_19": // Internal system event; ELK events
	// case "BRT":    // Brighten
	// case "DFOF":   // Fast off
	// case "DFON":   // Fast on
	// case "DIM":    // Dimmer value
	// case "DON":    // Device On
	// case "DOF":    // Device Off
	case "ERR": // error state
		slog.Warn("handleEvent: Error event",
			"control", event.Control, "nodeID", event.Node, "action", event.Action.Value)
	// case "OL":     // On Level; target brightness 0-255
	// case "RR":     // Ramp Rate; speed of dimmer fades up or down
	case "ST": // switch status change
		value := event.Action.Value
		if isyAPI.onPropChange != nil {
			isyAPI.onPropChange(event.Node, event.Control, value)
		}
	case "UOM": //

	default:
		// Catch-all for other controls (DON, DOF, CLIMD, Z-Wave, Node Servers)
		eventMsg := fmt.Sprintf("[Event] Node: %s | Control: %s | Action: %s | Extra: %s",
			event.Node, event.Control, event.Action.Value, string(event.EventInfo.InnerXML))
		slog.Info("IsyAPI:handleEvent" + eventMsg)
	}
}
