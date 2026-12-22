package isy

import (
	"context"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"

	"github.com/gorilla/websocket"
)

// Establish a websocket connect to ISY99x to receive events.
//
// Note: this only works for firmware 4.2.3 which is for ISY994i only
// Note: not currently used as IsySocket seems to be sufficient at the moment,
// and I dont have a 994 to test this.
//
// TODO: test this code. I don't have an isy994i though.
// TODO: support TLS socket connections
//
//	ctx is the context passed to the dialer; used to cancel the connection
//	subscrURL is the subscription URL
//	username is the account name on the ISY99x gateway
//	password is the account password on the ISY99x gateway
func SubscribeWithWebsocket(ctx context.Context,
	host, username, password string, onEvent func(ISYEvent)) error {

	auth := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))

	// tlsConfig := &tls.Config{
	// 	RootCAs: nil, // TODO
	// 	// ServerName is only required when InsecureSkipVerify is disabled
	// 	ServerName:         "",
	// 	InsecureSkipVerify: true, // rootCAs == nil,
	// 	// Certificates:       clientCertList,
	// }

	headers := http.Header{}
	headers.Add("Authorization", "Basic "+auth)
	headers.Add("Origin", "com.universal-devices.websockets.isy")

	dialer := websocket.Dialer{
		Subprotocols: []string{"ISYSUB"},
	}

	// On firmware 3.2, you must use HTTP SOAP Subscriptions (POST /services)
	// with a local HTTP callback server—or use the REUSE_SOCKET mode if you
	// cannot open an inbound port on the machine running your Go code.

	wsURL := fmt.Sprintf("ws://%s/rest/subscribe", host)

	wssConn, httpResp, err := dialer.DialContext(ctx, wsURL, headers)
	_ = httpResp
	if err != nil {
		err = fmt.Errorf("IsyAPI: Failed to connect to ISY: %v", err)
		slog.Error(err.Error())
		return err
	}

	slog.Info("IsyAPI: Connected to ISY event stream using websockets")

	// notify the world we're connected
	// onConnect(api.StatusConnected, nil)

	// last, start handling incoming messages
	go func() {
		WSSReadLoop(ctx, wssConn, onEvent)

		// end of read loop
		// onConnect(api.StatusLost, nil)
	}()
	return nil
}

// WSSReadLoop reads incoming websocket messages in a loop, until connection closes or context is cancelled
func WSSReadLoop(ctx context.Context,
	wssConn *websocket.Conn, onMessage func(ev ISYEvent)) {

	var readLoop atomic.Bool
	readLoop.Store(true)

	// close the client when the context ends drops
	go func() {
		// when the context releases close the connection and stop reading
		<-ctx.Done() // remote client connection closed
		slog.Debug("WSSReadLoop: Remote client disconnected")
		// close channel when no-one is writing
		// in the meantime keep reading to prevent deadlock
		_ = wssConn.Close()
		readLoop.Store(false)

	}()

	// read messages from the client until the connection closes
	for readLoop.Load() { // sseMsg := range sseChan {
		_, raw, err := wssConn.ReadMessage()
		if err != nil {
			// avoid further writes
			readLoop.Store(false)
			slog.Info("ConnectWss (client) read loop closed")
			// ending the read loop and returning will close the connection
			break
		}
		// process in the background
		var event ISYEvent
		if err := xml.Unmarshal(raw, &event); err != nil {
			slog.Warn("IsyAPI:handleEvent: Unrecognized XML frame", "raw", string(raw))
			return
		} else {
			go onMessage(event)
		}
	}

}
