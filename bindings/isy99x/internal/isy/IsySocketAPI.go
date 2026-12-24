package isy

import (
	"bufio"
	"bytes"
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

// Send a Soap request with basic authentication
//
//	action is the SOAP action defined in the SDK
//	xmlParams is the optional parameters needed for the action or "" if n/a
//	isyHost is the isy address:port
//	isyUser is the isy admin username
//	isyPassword is the isy admin password
func SendSOAPRequest(action string, xmlParams string, isyHost string, isyUser, isyPassword string) ([]byte, error) {

	// auth := base64.StdEncoding.EncodeToString([]byte(isyUser + ":" + isyPassword))
	// headers := http.Header{}
	// headers.Add("Authorization", "Basic "+auth)
	// headers.Add("Origin", "com.universal-devices.websockets.isy")

	// Construct the exact XML SOAP payload required by the ISY99i
	xmlPayload := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope">
 <s:Body>
  <u:%s xmlns:u="urn:udi-com:service:X_Insteon_Lighting_Service:1">
   %s
  </u:%s>
 </s:Body>
</s:Envelope>`, action, xmlParams, action)

	isyURL := fmt.Sprintf("http://%s/services", isyHost)
	req, err := http.NewRequest(http.MethodPost, isyURL, bytes.NewBufferString(xmlPayload))
	if err != nil {
		return nil, fmt.Errorf("SendSoapRequest: error creating request: %w", err)
	}

	req.SetBasicAuth(isyUser, isyPassword)

	// Content-Type Header. Use text/xml; charset="utf-8" rather than application/soap+xml,
	// as the older ISY99i firmware expects SOAP 1.1 headers.
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)

	// SOAPACTION Header. The ISY99i HTTP parser strictly requires the SOAPACTION header
	// to be enclosed in double quotes (e.g., "urn:udi-com:service:X_Insteon_Lighting_Service:1#DiscoverNodes").
	// Without the literal quotes, the ISY will reject the request with a 400 Bad Request or 500 SOAP fault.
	soapAction := fmt.Sprintf(`"urn:udi-com:service:X_Insteon_Lighting_Service:1#%s"`, action)
	req.Header.Set("SOAPACTION", soapAction)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("SendSoapRequest: error sending request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("SendSoapRequest: error reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		// See ISY user guide page 105 for WS/SOAP status codes
		// status 401 The HTTP Action header (SOAPAction) is invalid
		// status 501 means Could not process the request SOAP message
		// status 715 means invalid control URL
		// status 803 means in-linking-mode
		return body, fmt.Errorf("SendSoapRequest: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// Send a node enabled request
func SetEnabled(nodeID string, isyHost, isyUser, isyPass string) error {
	// Use SOAP SetEnabled command
	slog.Info("SetEnabled")

	// Link Management Options. DiscoverNodes uses the default linking behavior (adding devices
	// and keeping existing links). If you want to erase existing links on the device during
	// linking, pass <flag>0</flag> inside <u:DiscoverNodes> (or <flag>1</flag> to keep
	// existing links, <flag>2</flag> to add devices found in existing links).

	params := fmt.Sprintf(`<id>%s</id>`, nodeID)
	resp, err := SendSOAPRequest("SetEnabled", params, isyHost, isyUser, isyPass)
	if err != nil {
		slog.Warn("SetEnabled: Error", "err", err.Error())
		return err
	}

	slog.Info("SetEnabled", slog.String("response", string(resp)))
	return nil
}

// Subscribe to isy99 using a direct socket connection to receive events.
//
// This opens a socket connection to port 80 on the ISY99 and sends a SOAP subscribe http post.
//
//	ctx is the context passed to the dialer; used to cancel the connection
//	isyHost is the ISY host:port
//	username is the account name on the ISY99x gateway
//	password is the account password on the ISY99x gateway
//	onEvent is the callback invoked when an ISY event is received
//
// This returns when an error occurs or the context is cancelled
func SubscribeWithSocket(ctx context.Context,
	isyHost, isyUser, isyPassword string, onEvent func(ISYEvent)) error {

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
