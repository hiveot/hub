package session

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/bucketstore"
	"github.com/hiveot/hivekit/go/cells/consumer"
	"github.com/hiveot/hivekit/go/cells/directory"
	"github.com/hiveot/hivekit/go/utils"
)

type NotifyType string

// the key under which client session data is stored
const HiveOViewDataKey = "hiveoview"
const dashboardsStorageKey = "dashboards"
const ConnectionChangedNotifyID = "connchanged"

const (
	NotifyInfo    NotifyType = "info"
	NotifySuccess NotifyType = "success"
	NotifyError   NotifyType = "error"
	NotifyWarning NotifyType = "warning"
)

type SSEEvent struct {
	Event   string
	Payload string
	ID      string
}

// DefaultExpiryHours TODO: set default expiry in config
const DefaultExpiryHours = 72

// WebClientSession manages the connection and state of a web client session
// and link it to the hub.
//
// This uses a custom SessionRecipe which has a hub connection, a directory client
// with cache for reading a TD, and a value cache for reading values.
type WebClientSession struct {
	// This is a consumer representing the web client on the hub
	co *consumer.Consumer

	// The client connection to the hub used by this session
	// cc api.ITransportClient

	// connection-id as provided by the client
	cid string

	// the clientID+cidf this client for correlating requests
	clcid string

	// clientID of the authenticated client
	clientID string

	// Client session data
	clientData *SessionData

	// the error is used to retry loading if the client state is requested
	clientStateError error

	// Holder of consumed things for this session
	// ctDir *consumedthing.ConsumedThingsDirectory

	// The directory client with TD cache
	// dirClient directory.IDirectoryClient

	// flag, this session is active and can be used to send messages to
	// the hub. If sseChan is set then the return channel is active too.
	isActive atomic.Bool

	// RemoteAddr of the user
	remoteAddr string

	// The recipe for communicating with the hub
	recipe *SessionRecipe

	lastActivity time.Time
	//lastError    error

	// The consumer client for talking to the hub
	//co *consumer.Consumer

	// session mutex for updating sse and activity
	mux sync.RWMutex

	// SSE event channel for calling back to the remote client
	// This is nil if no-one is listening.
	// Only use with mux
	sseChan chan SSEEvent

	// session manager callback
	onClosed func(*WebClientSession)
}

// Consume is short for consumedThingSession.Consume()
// This returns nil with an error if the thing TD cannot be found
// func (sess *WebClientSession) Consume(
// 	thingID string) (ct *consumer.ConsumedThing, err error) {
// 	return sess.ctDir.Consume(thingID)
// }

// GetClientID returns the ID of this session's client
func (sess *WebClientSession) GetClientID() string {
	return sess.clientID
}

// GetCLCID returns the client-connection-id of this session
func (sess *WebClientSession) GetCLCID() string {
	return sess.clcid
}

// GetCID returns the connection-id of this session provided by the remote client
func (sess *WebClientSession) GetCID() string {
	return sess.cid
}

// GetClientData returns the hiveoview data model of this client
func (sess *WebClientSession) GetClientData() *SessionData {
	return sess.clientData
}

// GetConsumer returns the Thing consumer
func (sess *WebClientSession) GetConsumer() *consumer.Consumer {
	return sess.co
}

// GetConsumedThing returns the consumed thing.
// This loads it from a cache or creates a new one if not found.
func (sess *WebClientSession) GetConsumedThing(thingID string) (*consumer.ConsumedThing, error) {
	tdoc, err := sess.GetTD(thingID)
	if err != nil {
		return nil, err
	}
	ct, err := sess.co.Consume(tdoc)
	return ct, err
}

// GetDirectory returns the session directory of known things
func (sess *WebClientSession) GetDirectory() directory.IDirectoryClient {
	return sess.recipe.GetDirectory()
}

// GetOutput returns the interaction output of a thing value
// This gets the consumed thing from the session consumer and asks it for
// the interaction output.
func (sess *WebClientSession) GetOutput(
	thingID string, affType msg.AffordanceType, name string) (
	iout *consumer.InteractionOutput, err error) {

	ct, err := sess.GetConsumedThing(thingID)
	if err != nil {
		return iout, err
	}
	iout = ct.GetIOutput(affType, name)
	return iout, nil
}

// GetTD returns the TD using the directory
func (sess *WebClientSession) GetTD(thingID string) (*wot.TD, error) {
	dirCl := sess.GetDirectory()
	tdoc, err := dirCl.GetTD(thingID)
	return tdoc, err
}

// GetLastError returns the most recent error, if any
func (sess *WebClientSession) GetLastError() error {
	return sess.clientStateError
}

// GetRecipe returns the recipe for communication with the hub
func (sess *WebClientSession) GetRecipe() *SessionRecipe {
	return sess.recipe
}

// GetConsumedThingsDirectory returns the directory of consumed things of this client
// func (sess *WebClientSession) GetConsumedThingsDirectory() *consumer.ConsumedThingsDirectory {
// 	return sess.ctDir
// }

// GetViewModel returns the hiveoview view model of this client
//func (sess *WebClientSession) GetViewModel() *ClientViewModel {
//	return sess.viewModel
//}

// HandleWebConnectionClosed is called by the web server when a
// web client sse connection closes.
// Note this locks for writing so run as goroutine.
//
// This closes the SSE channel and removes it.
//
// If after 5 seconds a new SSE session has not been re-established, then
// this will close the hub connection, which in turn will end this session.
//
// Note that refreshing the browser page will cause it to disconnect.
// However, if the browser immediately reconnects using the same cid, then
// this session will continue to operate.
func (sess *WebClientSession) HandleWebConnectionClosed() {
	slog.Debug("HandleWebConnectionClosed - web client disconnected",
		slog.String("ClientID", sess.GetClientID()),
		slog.String("cid", sess.cid),
		slog.String("remoteAddr", sess.remoteAddr),
	)

	// Two options.
	// A: F5 should create a new cid (connection-id), ... as this is a new connection (duh)
	// B: Use the same CID and don't close the session and hub connection. Pro is that
	//  session data will be available.
	//   A new CID is required for each tab so can it even be re-used?
	//  how to create a unique CID? web client can use header in sse connection

	sess.mux.Lock()
	// cleanup the channel
	if sess.sseChan != nil {
		close(sess.sseChan)
		sess.sseChan = nil
	}
	sess.mux.Unlock()

	//go func() {
	sess.mux.RLock()
	if sess.sseChan == nil {
		// disconnect from the hub. This will call back into 'HandleHubConnectionClosed'
		// which will end the session.
		sess.recipe.Stop()
	}
	sess.mux.RUnlock()
	//}()
}

// HandleHubConnectionClosed is called when the http connection to the hub has closed.
// This will deactivate this session, remove it and notify a callback.
// This will notify the browser client before disconnecting.
// This can happen if the runtime restarts or if the user logs out from the hub.
func (sess *WebClientSession) HandleHubConnectionClosed() {
	slog.Debug("HandleHubConnectionClosed",
		slog.String("ClientID", sess.GetClientID()),
		slog.String("cid", sess.cid),
		slog.String("remoteAddr", sess.remoteAddr),
	)
	if sess.isActive.Swap(false) {

		// notify session manager to remove this session
		if sess.onClosed != nil {
			sess.onClosed(sess)
		}

		// Shutting down this session should first kill the hub so there might
		// still be a web connection. Attempt to notify.
		// TODO: these notifications should be in JS using sse

		// FIXME: connect/reconnect should use the same messageID so a reconnect removes the connect lost
		sess.SendNotify(NotifyWarning, ConnectionChangedNotifyID, "Disconnected from the Hub")

		sess.SendSSE("connectStatus", "Disconnected from the Hub")

		// this will call back into HandleWebConnectionClosed, which will not do
		// anything since the channel was already cleaned up.
		sess.mux.Lock()
		defer sess.mux.Unlock()
		if sess.sseChan != nil {
			close(sess.sseChan)
		}
		sess.sseChan = nil
	}
}

// IsActive returns whether the session has a connection to the Hub or is in the process of connecting.
// This will be deprecated as the session is removed as soon as the hub or browser connection closes.
// Right now it is useful to detect an internal state discrepancy.
func (sess *WebClientSession) IsActive() bool {
	return sess.isActive.Load()
}

// IsConnected returns the 'connected' status of hub connection
func (sess *WebClientSession) IsConnected() bool {
	isConnected := sess.recipe.IsConnected()

	return isConnected
}

func (sess *WebClientSession) Logout() {
	// FIXME
	panic("TODO")
}

// NewSseChan creates a new SSE return channel to send notifications to the UI.
//
// Intended for use by the sse connection handler.
func (sess *WebClientSession) NewSseChan() chan SSEEvent {
	slog.Debug("NewSseChan", "clientID", sess.GetClientID(),
		"cid", sess.cid, "remoteAddr", sess.remoteAddr)
	sess.mux.Lock()
	defer sess.mux.Unlock()
	if !sess.isActive.Load() {
		slog.Error("Adding a SSE channel to an inactive session. This is unexpected.")
		return nil
	}
	if sess.sseChan != nil {
		// this can happen if two client connects with the same cid.
		// Disconnect the first and let the second one take over
		close(sess.sseChan)
		slog.Error("The session already has a return channel. Disconnecting the initial connection.")
	}
	// need 1+ deep so that writing isn't blocked before reading it
	sess.sseChan = make(chan SSEEvent, 1)

	// use the channel to send a notification to the UI
	go sess.SendNotify(NotifySuccess, ConnectionChangedNotifyID, "Connection restablished with the Hub")

	return sess.sseChan
}

// onHubConnectionChange is invoked on hub client disconnect/reconnect
// func (sess *WebClientSession) onHubConnectionChange(connected bool, err error, c api.IConnection) {
func (sess *WebClientSession) onHubConnectionChange(
	newStatus api.ConnectionStatus, c api.ITransportClient) {
	lastErrText := ""

	slog.Debug("onHubConnectionChange",
		//slog.String("clientID", stat.SenderID),
		slog.String("newStatus", string(newStatus)),
		slog.String("lastError", lastErrText))

	if newStatus == api.StatusConnected {
		sess.SendNotify(NotifySuccess, ConnectionChangedNotifyID, "Connection established with the Hub")
		// } else if err != nil {
		// 	//  a normal disconnect?
		// 	sess.SendNotify(NotifyWarning, ConnectionChangedNotifyID, "Connection with Hub failed: "+err.Error())
		// 	// notify the client and close session
		// 	sess.HandleHubConnectionClosed()
	} else {
		sess.SendNotify(NotifyWarning, ConnectionChangedNotifyID, "Connection with Hub lost")
		// notify the client and close session
		sess.HandleHubConnectionClosed()
	}
}

// onHubNotification notifies SSE clients of incoming notifications from the Hub
// This is intended for notifying the client UI of the update to props or events.
// The other cells in the recipe are already updated.
func (sess *WebClientSession) onHubNotification(notif *msg.NotificationMessage) {

	//slog.Debug("received notification",
	//	slog.String("operation", notif.Operation),
	//		slog.String("thingID", notif.ThingID),
	//		slog.String("name", notif.Name),
	//		//slog.Any("data", notif.Data),
	//		slog.String("senderID", notif.SenderID),
	//		slog.String("receiver cid", sess.cid),
	//	)

	// update the clients
	if notif.AffordanceType == msg.AffordanceTypeProperty {
		// Notify the UI of the property value change:
		//    hx-trigger="sse:{{.AffordanceType}}/{{.ThingID}}/{{.Name}}"
		// TODO: can htmx work with the ResponseMessage or InteractionOutput object?
		propID := fmt.Sprintf("%s/%s/%s",
			msg.AffordanceTypeProperty, notif.ThingID, notif.Name)
		propVal := utils.DecodeAsString(notif.Data, 0)
		sess.SendSSE(propID, propVal)
		// also notify of a change to updated timestamp
		propID = fmt.Sprintf("%s/%s/%s/updated",
			msg.AffordanceTypeProperty, notif.ThingID, notif.Name)
		sess.SendSSE(propID, utils.FormatDateTime(notif.Timestamp))
	} else if notif.AffordanceType == msg.AffordanceTypeEvent {
		// Publish sse event indicating the event affordance or value has changed.
		// The UI that displays this event can use this as a trigger to reload the
		// fragment that displays this event:
		//    hx-trigger="sse:{{.Thing.ThingID}}/{{$k}}"
		// where $k is the event ID
		eventID := fmt.Sprintf("%s/%s/%s",
			msg.AffordanceTypeEvent, notif.ThingID, notif.Name)
		sess.SendSSE(eventID, notif.ToString(0))
		eventID = fmt.Sprintf("%s/%s/%s/updated",
			msg.AffordanceTypeEvent, notif.ThingID, notif.Name)
		sess.SendSSE(eventID, utils.FormatDateTime(notif.Timestamp))
	}
}

// ReplaceConnection replaces the hub client connection for this client session.
// This closes the old connection and ignores the callback it gives.
func (sess *WebClientSession) ReplaceConnection(newCc *SessionRecipe) {
	oldCc := sess.recipe
	oldCc.Stop()
	sess.recipe = newCc
	cl := newCc.GetConnection()
	cl.SetConnectHandler(sess.onHubConnectionChange)
	// cl.SetNotificationSink(sess.co)
}

// SendNotify sends a 'notify' event for showing in a toast popup.
// To send an SSE event use SendSSE()
//
// The msgID is optional. If provided then a followup message with the same ID
// will update the toast instead of adding a new one.
//
//	ntype is the toast notification type: "info", "error", "warning"
//	msgID is the notification message ID.
//	text to include in the notification
func (sess *WebClientSession) SendNotify(ntype NotifyType, msgID string, text string) {
	sess.mux.RLock()
	defer sess.mux.RUnlock()
	if sess.sseChan != nil {
		sess.sseChan <- SSEEvent{Event: "notify",
			Payload: string(ntype) + ":" + msgID + ":" + text}
	} else {
		// not necessarily an error as a notification can be sent after the channel closes
		// FIXME: sess.cid holds a token!?
		slog.Warn("SendNotify. SSE channel was closed",
			"clientID", sess.clientID,
			"cid", sess.cid,
			"type", ntype,
			"msgID", msgID,
			"text", text)
	}
}

// SendSSE encodes and sends an SSE event to the browser UI client.
func (sess *WebClientSession) SendSSE(event string, content string) {

	// the browser htmx sse handler matches 'event' with htmx hx-trigger name
	// as the triggers are based on thingID/name, the event types are
	// really the ID's. While this is fine, it is unfortunately not compatible
	// with HttpSSEClient, which expects the type to contain event|property|action
	// and the ID the thingID/name/...
	sess.mux.RLock()
	defer sess.mux.RUnlock()
	if sess.sseChan != nil {
		sess.sseChan <- SSEEvent{Event: event, Payload: content, ID: event}
	} else {
		// not neccesarily an error as a notification can be sent after the channel closes
		//slog.Error("SendSSE. SSE channel is closed")
	}
}

// WriteError handles reporting of an error in this session
//
// This logs the error, sends a SSE notification.
// If err is nil then write the httpCode result
// If no httpCode is given then this renders an error message
// If an httpCode is given then this returns the status code
func (sess *WebClientSession) WriteError(w http.ResponseWriter, err error, httpCode int) {
	if err == nil {
		w.WriteHeader(httpCode)
		return
	}
	slog.Error(err.Error())
	sess.SendNotify(NotifyError, "", err.Error())

	if httpCode == 0 {
		output := "Oops: " + err.Error()
		// Write returns http OK
		_, _ = w.Write([]byte(output))
		return
	}

	http.Error(w, err.Error(), httpCode)
}

// WritePage writes a rendered html page or reports the error
// Errors are sent to the UI with the notify event.
func (sess *WebClientSession) WritePage(w http.ResponseWriter, buff *bytes.Buffer, err error) {
	if err != nil {
		sess.WriteError(w, err, http.StatusInternalServerError)
	} else {
		// when writing fragments ensure it is not cached
		// caching wouldn't be useful anyways as sensor data changes.
		// https://github.com/bigskysoftware/htmx/issues/497
		w.Header().Add("Cache-Control", "no-store, max-age=0")
		_, _ = buff.WriteTo(w)
	}
}

// NewWebClientSession creates a new webclient session for the given Hub consumer.
//
// A Web Client session is created on the first request from a web browser, after
// establishing a hub connection using its credentials.
//
// At this point there is not yet a browser SSE return channel. A 'cid' will be
// necessary to link this connection with the expected incoming SSE connection.
//
// This session manages both an outgoing hub connection and an incoming web
// browser SSE connection .
//
// This session closes when A) the hub connection closes, or B) more likely, the web
// browser SSE connection closes. This will result in a call to onClosed.
// The call to onClosed takes place within a locked section, so it should never
// call back into the session or a deadlock will occur.
//
// If no SSE connection is established within 3 seconds then this session
// closes itself to avoid being orphaned. Normally this session is cleaned up
// after the SSE connection closes but if it is never established then it
// can hang around indefinitely.
//
//	recipe handles the connection to the hub for reading TD's and values.
//	cid is the web client provided connectionID used to associate http request with SSE clients
//	co is the consumer connected to the Hub
//	remoteAddr is the web client remote address
//	configBucket to store dashboards. This will be closed when this session is removed.
//	onClose is the callback to invoke when this session is closed.
func NewWebClientSession(
	recipe *SessionRecipe,
	cid string,
	remoteAddr string,
	configBucket bucketstore.IBucket,
	onClosed func(*WebClientSession)) (*WebClientSession, error) {
	var err error

	// Each web client session has their own connection to the Hub through
	// a consumed things directory.
	//
	// The consumed things directory holds the consumed thing instances for use
	// by the web client. Consumed things are automatically updated when Thing
	// subscription updates are received.
	// coDir := consumer.NewConsumedThingsDirectory(cc)
	cc := recipe.GetConnection()
	clientID := cc.GetClientID()
	webSess := &WebClientSession{
		co:           recipe.Consumer,
		cid:          cid,
		clcid:        clientID + "-" + cid,
		clientID:     clientID,
		remoteAddr:   remoteAddr,
		lastActivity: time.Now(),
		clientData:   NewClientDataModel(configBucket),
		recipe:       recipe,
		onClosed:     onClosed,
	}
	cc.SetConnectHandler(webSess.onHubConnectionChange)

	// onNotification is called with async responses to requests
	// cc.SetNotificationSink(webSess.co)

	isConnected := cc.GetConnectionStatus() == api.StatusConnected
	webSess.isActive.Store(isConnected)

	// TODO: selectively subscribe instead of everything, but, based on what?
	err = recipe.Subscribe("", "")
	if err == nil {
		err = recipe.ObserveProperty("", "")
	}
	if err != nil {
		//webSess.lastError = err
	}

	// prevent orphaned sessions. Cleanup after 3 sec
	// the number is arbitrary and not sensitive.
	go func() {
		time.Sleep(time.Second * 5) // for testing change from 3 to 30
		webSess.mux.RLock()
		hasSSE := webSess.sseChan != nil
		webSess.mux.RUnlock()

		if !hasSSE && webSess.IsActive() {
			slog.Info("Removing orphaned web-session (no sse connection) within 3 seconds", "cid", webSess.cid)
			recipe.Stop()
		}
	}()

	return webSess, nil
}
