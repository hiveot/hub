package isy

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Subscribe to isy99 using a direct socket connection to receive events.
//
// This opens a socket connection to port 80 on the ISY99 and sends a SOAP subscribe http post.
//
//	ctx is the context passed to the dialer; used to cancel the connection
//	subscrURL is the subscription URL
//	username is the account name on the ISY99x gateway
//	password is the account password on the ISY99x gateway
//	onEvent is the callback invoked when an ISY event is received
//
// This returns when an error occurs or the context is cancelled
func SubscribeWithSocket(ctx context.Context,
	isyHost, isyUser, isyPassword string, onEvent func(ISYEvent)) error {

	// headers := http.Header{}
	// headers.Add("Authorization", "Basic "+auth)
	// headers.Add("Origin", "com.universal-devices.websockets.isy")

	// dialer := websocket.Dialer{
	// 	Subprotocols: []string{"ISYSUB"},
	// }

	// 1. Open a raw TCP connection to the ISY99i

	auth := base64.StdEncoding.EncodeToString([]byte(isyUser + ":" + isyPassword))
	headers := http.Header{}
	headers.Add("Authorization", "Basic "+auth)
	headers.Add("Origin", "com.universal-devices.websockets.isy")

	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	conn, err := dialer.DialContext(ctx, "tcp", isyHost)

	// conn, err := net.DialTimeout("tcp", isyHost, 10*time.Second)
	if err != nil {
		err := fmt.Errorf("SubscribeWithSocket: Failed to connect to ISY99i: %w", err)
		slog.Info(err.Error())
		return err
	}
	defer conn.Close()

	// 2. Send the SOAP Subscribe request with <reportURL>REUSE_SOCKET</reportURL>

	// On firmware 3.2, you must use HTTP SOAP Subscriptions (POST /services)
	// with a local HTTP callback server—or use the REUSE_SOCKET mode if you
	// cannot open an inbound port on the machine running your Go code.

	soapBody := `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://w3.org">
  <s:Body>
    <u:Subscribe xmlns:u="urn:udi-com:service:X_Insteon_Lighting_Service:1">
      <reportURL>REUSE_SOCKET</reportURL>
      <duration>infinite</duration>
    </u:Subscribe>
  </s:Body>
</s:Envelope>`

	httpReq := fmt.Sprintf(
		"POST /services HTTP/1.1\r\n"+
			"Host: %s\r\n"+
			"Authorization: Basic %s\r\n"+
			"Content-Type: text/xml; charset=utf-8\r\n"+
			"SOAPACTION: \"urn:udi-com:service:X_Insteon_Lighting_Service:1#Subscribe\"\r\n"+
			"Content-Length: %d\r\n\r\n%s",
		isyHost, auth, len(soapBody), soapBody,
	)

	if _, err := conn.Write([]byte(httpReq)); err != nil {
		err := fmt.Errorf("SubscribeWithSocket: Failed to send Subscribe request: %w", err)
		slog.Info(err.Error())
		return err
	}

	// 3. Parse the initial HTTP 200 OK headers
	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, nil)
	if err != nil {
		err := fmt.Errorf("SubscribeWithSocket: Failed reading HTTP response: %w", err)
		slog.Info(err.Error())
		return err
	}
	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("SubscribeWithSocket: ISY returned HTTP %d", resp.StatusCode)
		slog.Info(err.Error())
		return err
	}
	slog.Info("SubscribeWithSocket: Subscribed via REUSE_SOCKET! Streaming events...")

	// 4. Read the continuous stream of XML elements from the same socket

	SocketReadLoop(ctx, reader, onEvent)

	// end of read loop
	// onConnect(api.StatusLost, nil)
	return nil
}

// SocketReadLoop reads incoming socket messages in a loop, until connection closes or context is cancelled
func SocketReadLoop(ctx context.Context,
	reader *bufio.Reader, onEvent func(ISYEvent)) {

	decoder := xml.NewDecoder(reader)
	for {
		tok, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				log.Println("ISY closed the socket.")
			} else {
				log.Printf("Stream read error: %v", err)
			}
			break
		}

		// Whenever an <Event> start tag arrives, decode the entire element
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "Event" {
			var ev ISYEvent
			if err := decoder.DecodeElement(&ev, &se); err == nil {
				onEvent(ev)
			}
		}
	}

}
