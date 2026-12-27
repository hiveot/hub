package isy

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/huin/goupnp"
)

// GET /rest/config
type ISYConfiguration struct {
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
	//} `xml:"configuration"`
}

// IsyAPI manages the connection to the ISY99x gateway
// This supports publishing REST and Soap requests.
// Use of WebSockets is tbd
type IsyAPI struct {
	// address contains the address|hostname:port  of the ISY gateway.
	// if address starts with file:// then this is used to read from a
	// (simulation) file named <address>/<restPath>.xml
	address  string
	login    string // Basic Auth login name
	password string // Basic Auth password
	// subscrURL string // websocket connection URL for event subscription
	//simulation map[string]string // map used when in simulation

	// the cancel function for the websocket connection
	cancelFn func()

	isConnected atomic.Bool

	// the ISY connect gateway device config, if isConnected is true
	isyConfig ISYConfiguration

	// mutex to protect reconnection
	mux sync.RWMutex

	// Event Handlers
	// A node property reports a change
	onPropChange func(nodeID string, name string, newValue string)
	// Gateway added a new node
	onNodeAdded func(nodeID string)
	// Gateway removed a node
	onNodeRemoved func(nodeID string)
}

// Add a node when the ID is known
func (isyAPI *IsyAPI) AddNode(nodeID string) (err error) {

	// Add a node directly to the gateway using its 6-digit Insteon hex address.
	// There is no need to start linking.
	linkFlag := 2
	xmlParams := fmt.Sprintf(`<nodeAddress>%s</nodeAddress>
      <nodeName>%s</nodeName>
      <nodeType>0</nodeType>
      <flag>%d</flag>`, nodeID, nodeID, linkFlag)

	_, err = SendSOAPRequest("AddNode", xmlParams, isyAPI.address, isyAPI.login, isyAPI.password)
	return err
}

// Send a CancelNodesDiscovery SOAP command.
// This returns an error if the request could not be delivered.
func (isyAPI *IsyAPI) CancelNodesDiscovery() error {
	slog.Info("CancelNodesDiscovery")

	// 2. Stop Linking Mode (equivalent to clicking "Finish" in the Admin Console)
	resp, err := SendSOAPRequest("CancelNodesDiscovery", "", isyAPI.address, isyAPI.login, isyAPI.password)
	if err != nil {
		slog.Warn("Error stopping linking", "err", err.Error())
		return err
	}
	slog.Info("CancelNodesDiscovery", slog.String("response", string(resp)))
	return nil
}

// Connect to the ISY gateway and read its configuration.
//
// Use Subscribe() to start receiving events.
//
// if gwAddr is empty then discover the ISY99x.
// if gwAddr starts with file:// then this is a path to a simulation file
//
//	gwAddr the address:port if the ISY99x; port is required
//	login with the ISY username
//	password with the ISY user password
//	onEvent with the callback when events are received
//
// This returns the connection, a cancel function to disconnect,
// or an error if discovery or connection fails
func (isyAPI *IsyAPI) Connect(gwAddr string, login string, password string,
	onEvent func(ISYEvent)) (err error) {

	isyAPI.address = gwAddr
	isyAPI.login = login
	isyAPI.password = password

	if gwAddr == "" {
		gwAddr, _, _, err = isyAPI.Discover(time.Second * 3)
		isyAPI.address = gwAddr
		if err != nil {
			isyAPI.isConnected.Store(false)
			return err
		}
	}
	isyAPI.mux.Lock()
	defer isyAPI.mux.Unlock()

	// get the ISY gateway ID and test if it is reachable
	err = isyAPI.SendRequest("GET", "/rest/config", "", &isyAPI.isyConfig)
	if err != nil {
		// connection failed
		isyAPI.isConnected.Store(false)
	}

	isyAPI.isConnected.Store(true)
	return err
}

// Disconnect from the ISY99 device
func (isyAPI *IsyAPI) Disconnect() {
	isyAPI.isConnected.Store(false)
	if isyAPI.cancelFn != nil {
		isyAPI.cancelFn()
	}
}

// Discover any ISY99x gateway on the local network for 3 seconds.
// If successful this returns the ISY99x gateway address, the control base URL
// and the websocket event URL, otherwise an error is returned.
func (isyAPI *IsyAPI) Discover(timeout time.Duration) (
	baseURL string, controlURL, subscribeURL string, err error) {

	slog.Info("Starting discovery")
	insteonDeviceType := "urn:udi-com:device:X_Insteon_Lighting_Device:1"
	ctx, cancelFn := context.WithTimeout(context.Background(), timeout)
	devices, err := goupnp.DiscoverDevicesCtx(ctx, insteonDeviceType /*ssdp.SSDPAll*/)
	cancelFn()

	if len(devices) == 0 {
		slog.Info("No ISY99x device found")
		return "", "", "", fmt.Errorf("no ISY99x device found")
	}
	// success!
	d0 := devices[0]
	slog.Info("Success! Found ISY99x device.",
		"addr", d0.Location.Host,
		"name", d0.Root.Device.FriendlyName,
		"manufacturer", d0.Root.Device.Manufacturer,
		"modelName", d0.Root.Device.ModelName,
		"modelNumber", d0.Root.Device.ModelNumber,
	)
	// the port is needed and cannot be assumed
	hostAddr := d0.Location.Host + ":80"
	urlBase := d0.Root.URLBaseStr
	_ = urlBase
	// this is the primary service
	service0 := d0.Root.Device.Services[0]
	if service0.ServiceType == "urn:udi-com:service:X_Insteon_Lighting_Service:1" {
		// controlURL = service0.ControlURL.URL.String()
		controlURL = service0.ControlURL.URL.String()
		// FIXME websocket URL
		subscribeURL = service0.EventSubURL.URL.String()
		subscribeURL = hostAddr
	}

	return hostAddr, controlURL, subscribeURL, err
}

// Send a discover nodes SOAP command
// This must be followed by a CancelNodesDsicovery command when ended.
// TODO: should adding cancel automatically when a device is found?
//
// Linking progress can be tracked using events with control _3 and action SN when started
// and action SC when completed.
func (isyAPI *IsyAPI) DiscoverNodes() (err error) {
	// Use SOAP DiscoverNodes command
	slog.Info("DiscoverNodes")

	// Link Management Options. DiscoverNodes uses the default linking behavior (adding devices
	// and keeping existing links). If you want to erase existing links on the device during
	// linking, pass <flag>0</flag> inside <u:DiscoverNodes> (or <flag>1</flag> to keep
	// existing links, <flag>2</flag> to add devices found in existing links).
	resp, err := SendSOAPRequest("DiscoverNodes", "", isyAPI.address, isyAPI.login, isyAPI.password)
	if err != nil {
		slog.Warn("StartLinking: Error", "err", err.Error())
		return err
	}

	slog.Info("StartLinking", slog.String("response", string(resp)))
	return nil
}

// GetID returns the ISY Gateway ID
func (isyAPI *IsyAPI) GetID() string {
	// Use the 'app' field as the gateway ID
	return isyAPI.isyConfig.App
}

func (isyAPI *IsyAPI) IsConnected() bool {
	return isyAPI.isConnected.Load()
}

// ReadNodes reads the ISY Node list
func (isyAPI *IsyAPI) ReadNodes() (*IsyNodes, error) {
	isyNodes := IsyNodes{}
	err := isyAPI.SendRequest("GET", "/rest/nodes", "", &isyNodes)

	return &isyNodes, err
}

func (isyAPI *IsyAPI) ReadNodeInfo(id string) (IsyNodeInfo, error) {
	var nodeInfo IsyNodeInfo

	err := isyAPI.SendRequest("GET", "/rest/nodes/"+id, "", &nodeInfo)
	return nodeInfo, err
}

// Rename sets a new friendly name of the ISY device
func (isyAPI *IsyAPI) Rename(nodeID string, newName string) error {
	// Post a SOAP message as no REST api exists for this
	soapTemplate := `<s:Envelope><s:Body>
  <u:RenameNode xmlns:u="urn:udi-com:service:X_Insteon_Lighting_Service:1">
    <id>%s</id>
    <name>%s</name>
  </u:RenameNode>
</s:Body></s:Envelope>
`
	msgBody := fmt.Sprintf(soapTemplate, nodeID, newName)
	reply := make(map[string]interface{})
	isyAPI.mux.Lock()
	defer isyAPI.mux.Unlock()
	err := isyAPI.SendRequest("POST", "/services", msgBody, &reply)
	return err
}

// SendRequest sends a GET or PUT request to the ISY device
//
//	method is the GET or POST method to use.
//	restPath contains REST or /services SOAP path to send the request to.
//	body optional body for post
//	 If it starts with file:// then read from (simulation) file named <address>/<restPath>.xml
func (isyAPI *IsyAPI) SendRequest(method string, restPath string, body string, response interface{}) error {
	// if address is a file then load content from file. Intended for testing
	if strings.HasPrefix(isyAPI.address, "file://") {
		filename := path.Join(isyAPI.address[7:], restPath+".xml")
		buffer, err := os.ReadFile(filename)
		if err != nil {
			slog.Error("IsyAPI.SendRequest: Unable to read ISY data from file", "filename", filename, "err", err)
			return err
		}
		err = xml.Unmarshal(buffer, &response)
		return err
	}

	// not a file, continue with http request
	//isyURL := "http://" + isyAPI.address + restPath
	isyURL, _ := url.JoinPath("http://", isyAPI.address, restPath)
	var reqBody io.Reader
	if body != "" {
		reqBody = bytes.NewReader([]byte(body))
	}
	req, err := http.NewRequest(method, isyURL, reqBody)
	//req.Header.Set ("Content-Type", "application/json")

	if err != nil {
		return err
	}
	req.SetBasicAuth(isyAPI.login, isyAPI.password)
	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		slog.Error("IsyAPI.SendRequest: Unable to read ISY device", "URL", isyURL, "err", err)
		return err
	} else if resp.StatusCode == 401 {
		msg := fmt.Sprintf("IsyAPI.SendRequest: login failed. User '%s' is Unauthorized", isyAPI.login)
		slog.Warn(msg)
		err = errors.New(msg)
		return err
	} else if resp.StatusCode != 200 {
		msg := fmt.Sprintf("IsyAPI.SendRequest: Error code return by ISY device %s: %v", isyURL, resp.Status)
		slog.Warn(msg)
		err = errors.New(msg)
		return err
	}

	// Decode the response into XML
	if response != nil {
		data, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		_ = data
		_ = err
		//dec := xml.NewDecoder(resp.Body)
		//err = dec.Decode(&response)
		err = xml.Unmarshal(data, response)
		//err = dec.Decode(response)
		_ = resp.Body.Close()
	}

	return err
}

// Remove a node from the gateway
func (isyAPI *IsyAPI) RemoveNode(nodeID string) error {
	xmlParams := fmt.Sprintf(`<nodeAddress>%s</nodeAddress>`, nodeID)

	_, err := SendSOAPRequest("RemoveNode", xmlParams, isyAPI.address, isyAPI.login, isyAPI.password)
	return err
}

// Enable/disable a node
func (isyAPI *IsyAPI) SetEnabled(nodeID string, enabled bool) (err error) {
	state := "0"
	if enabled {
		state = "1"
	}
	xmlParams := fmt.Sprintf(`<node>%s</node><flag>%s</flag>`, nodeID, state)
	_, err = SendSOAPRequest("SetNodeEnabled", xmlParams, isyAPI.address, isyAPI.login, isyAPI.password)
	return err
}

// Subscribe to the ISY to receive events
// Call the cancelFn to unsubscribe and disconnect.
func (isyAPI *IsyAPI) Subscribe(onEvent func(ISYEvent)) (cancelFn func(), err error) {

	// use context to disconnect the subscription
	ctx, cancelCtx := context.WithCancel(context.Background())
	isyAPI.cancelFn = func() {
		cancelCtx()
	}

	// start handling incoming events
	go func() {
		err = SubscribeWithSocket(ctx,
			isyAPI.address, isyAPI.login, isyAPI.password, onEvent)
		if err != nil {
			cancelCtx()
		}
	}()
	return cancelFn, nil
}

// NewIsyAPI create an ISY connection handler instance using the rest api.
func NewIsyAPI() *IsyAPI {
	isy := &IsyAPI{}
	//isy.simulation = make(map[string]string)
	return isy
}
