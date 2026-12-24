package runtime_test

import (
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	authn_client "github.com/hiveot/hivekit/go/cells/authn/client"
	"github.com/hiveot/hivekit/go/cells/thing"
	"github.com/hiveot/hivekit/go/cells/transport/clients"
	consumer_recipe "github.com/hiveot/hivekit/go/factory/recipes/consumer"
	rcdevice_recipe "github.com/hiveot/hivekit/go/factory/recipes/rcdevice"
	"github.com/hiveot/hivekit/go/testenv"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/runtime/pkg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testEnv *testenv.TestEnv

// start the test runtime
func startRuntime() (*pkg.HubRuntime, *api.AppEnvironment) {
	utils.SetLogging("info", "")
	testEnv = testenv.NewTestEnv(true)
	rt, f, err := pkg.NewHubRuntime(testEnv.Env)
	rt.Start()

	_ = f
	_ = err
	return rt, testEnv.Env
}

// create a consumer with a hub connection
// this creates an account on the server
func createConnectedConsumer(rt *pkg.HubRuntime, clientID string) (
	co *consumer_recipe.ConsumerRecipe, token string, err error) {
	// the consumer account must exist first
	token, _, err = rt.AddAccount(clientID, "Consumer 1", api.ClientRoleOperator, true, false)

	gwFactory := rt.GetFactory()
	rtenv := gwFactory.GetEnvironment()
	caCert, caKey, _ := rtenv.GetCACert()

	coenv := api.NewAppEnvironment(rtenv.HomeDir, false)
	coenv.SetCACert(caCert, caKey)
	coenv.ClientID = clientID
	coenv.ServerURL = rt.GetConnectURLs()[0]
	// recipe router loads the saved authtoken from env based on the client ID
	cor, _, err := consumer_recipe.NewConsumerRecipe(coenv, false)
	cor.Start()
	return cor, token, err
}

// create a reverse connected exposed thing
// call recipe Stop to disconnect.
func createRCThing(rt *pkg.HubRuntime, clientID string) (
	r *rcdevice_recipe.RCDeviceRecipe, eThing *thing.ExposedThing, err error) {

	token, _, err := rt.AddAccount(clientID, "Thing 1", api.ClientRoleDevice, false, true)
	_ = token
	if err != nil {
		return nil, nil, err
	}
	eThing = thing.NewExposedThing(clientID, nil)
	gwFactory := rt.GetFactory()
	rtenv := gwFactory.GetEnvironment()
	caCert, caKey, _ := rtenv.GetCACert()
	// rc device client loads client certificate from env for authentication
	rcenv := api.NewAppEnvironment(rtenv.HomeDir, false)
	rcenv.SetCACert(caCert, caKey)
	rcenv.ClientID = clientID
	rcenv.ServerURL = rt.GetConnectURLs()[0]
	r, f, err := rcdevice_recipe.CreateRCDeviceRecipe(rcenv, eThing)
	_ = f
	return r, eThing, err
}

// TestMain for all authn tests, setup of default folders and filenames
func TestMain(m *testing.M) {

	res := m.Run()
	os.Exit(res)
}

func TestStartStop(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	r, env := startRuntime()
	require.NotNil(t, r)
	require.NotEmpty(t, env)
	r.Start()
	r.Stop()
	//time.Sleep(time.Millisecond * 100)
}

func TestLoginAsAgent(t *testing.T) {
	const agentID = "agent1"
	t.Logf("---%s---\n", t.Name())

	r, env := startRuntime()
	defer r.Stop()
	deviceToken, _, err := r.AddAccount(agentID, agentID, api.ClientRoleDevice, true, false)
	require.NoError(t, err)
	require.NotEmpty(t, deviceToken)

	// Share the same environment for testing but with the device client
	deviceEnv := *env
	deviceEnv.ClientID = agentID
	rcDevice, _, err := rcdevice_recipe.CreateRCDeviceRecipe(&deviceEnv, nil)
	rcDevice.Start()
	defer rcDevice.Stop()
	cc := rcDevice.GetClient()
	cc.SetAuthToken(agentID, deviceToken, wot.SecSchemeBearer)
	time.Sleep(time.Millisecond * 10)
	// Create a refresh token using the auth client
	authCl := authn_client.NewAuthnUserClient("", rcDevice)
	t2, err := authCl.RefreshToken(deviceToken)
	assert.NoError(t, err)
	assert.NotEmpty(t, t2)
	time.Sleep(time.Millisecond * 10)

	// use the refresh token
	t3, err := authCl.RefreshToken(t2)
	_ = t3
	time.Sleep(time.Millisecond * 10)
	assert.NoError(t, err)
}

func TestLoginAsConsumer(t *testing.T) {
	const clientID = "user1"
	t.Logf("---%s---\n", t.Name())

	rt, _ := startRuntime()
	defer rt.Stop()

	co1, token, err := createConnectedConsumer(rt, clientID)
	require.NoError(t, err)
	defer co1.Stop()

	authCl := authn_client.NewAuthnUserClient("", co1)
	t2, err := authCl.RefreshToken(token)

	require.NoError(t, err)
	assert.NotEmpty(t, t2)

	// use the refresh token
	t3, err := authCl.RefreshToken(t2)
	require.NoError(t, err)
	require.NotEmpty(t, t3)

	//time.Sleep(time.Millisecond * 100)
}

// test many connections from a single consumer and confirm they open close and receive messages properly.
func TestMultiConnectSingleClient(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	const clientID1 = "user1"
	const agentID = "agent1"
	const thing1ID = "thing1"
	const testConnections = int32(3)
	const eventName = "event1"
	var testClients = make([]api.ITransportClient, 0)
	var connectCount atomic.Int32
	var disConnectCount atomic.Int32
	var messageCount atomic.Int32
	const waitafterconnect = time.Millisecond * 10

	// 1: setup: start a runtime and connect N clients
	rt, env := startRuntime()
	_ = env
	rcDevice, eThing, err := createRCThing(rt, agentID)
	require.NoError(t, err)
	defer rcDevice.Stop()

	// td1 := testEnv.AddTD(agentID, nil)
	co1, token1, err := createConnectedConsumer(rt, clientID1)
	assert.NoError(t, err)
	defer co1.Stop()
	serverURL := co1.GetEnv().ServerURL
	rootCAs := co1.GetEnv().GetRootCAs()

	onConnection := func(newStatus api.ConnectionStatus, c api.ITransportClient) {
		if newStatus == api.StatusConnected {
			connectCount.Add(1)
		} else if newStatus == api.StatusClosed || newStatus == api.StatusLost {
			disConnectCount.Add(1)
		}
	}
	//onRequest := func(req *transports.RequestMessage) transports.ResponseMessage {
	//	messageCount.Add(1)
	//	return req.CreateResponse()
	//}
	onNotification := func(notif *msg.NotificationMessage) {
		messageCount.Add(1)
	}
	// 2: connect and subscribe clients and verify
	for range testConnections {
		// create a connected client that forwards notifications to the counter
		cc, err := clients.NewTransportClientFromURL(serverURL, "", rootCAs)
		require.NoError(t, err)
		cc.SetConnectHandler(onConnection)
		co1.SetNotificationHook(onNotification)
		err = cc.SetAuthToken(clientID1, token1, wot.SecSchemeBearer)
		require.NoError(t, err)
		cc.Connect()

		// allow server to register its connection
		time.Sleep(waitafterconnect)
		err = co1.Subscribe("", "")
		require.NoError(t, err)
		testClients = append(testClients, cc)
	}
	// connection notification should have been received N times
	time.Sleep(waitafterconnect)
	require.Equal(t, testConnections, connectCount.Load(), "connect count mismatch")
	//require.Equal(t, testConnections, ts.Runtime.TransportsMgr.GetNrConnections(), "ts connect count mismatch")

	// 3: agent publishes an event, which should be received N times
	eThing.PubThingEvent(thing1ID, eventName, "a value")
	//err := ag1.PubEvent(td1.ID, eventName, "a value", "message1")
	// require.NoError(t, err)

	// event should have been received N times (in debug mode this can be rather slow)
	time.Sleep(time.Millisecond * 500)
	require.Equal(t, testConnections, messageCount.Load(), "missing events")

	// 4: disconnect the clients
	for _, c := range testClients {
		c.Close()
	}
	// cc1.Stop()
	// disconnection notification should have been received N times
	time.Sleep(waitafterconnect * 3)
	require.Equal(t, testConnections, disConnectCount.Load(), "disconnect count mismatch")

	// 5: no more messages should be received after disconnecting
	rcDevice.Stop()

	time.Sleep(time.Millisecond * 10)
	messageCount.Store(0)
	eThing.PubThingEvent(thing1ID, eventName, "a value")

	// zero events should have been received
	time.Sleep(time.Millisecond * 100)
	assert.Equal(t, int32(0), messageCount.Load(), "still receiving events after disconnect")

	// last, the runtime connection manager should only have no connections
	//count, _ := r.TransportsMgr.GetNrConnections()
	//assert.Equal(t, 0, count)
	rt.Stop()
	//time.Sleep(time.Millisecond * 100)
}

// test that regular users don't have admin access to authn, authz
func TestAccess(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	const clientID = "user1"

	r, env := startRuntime()
	_ = env
	defer r.Stop()

	// create a connected client that forwards notifications to the counter
	serverURL := r.GetConnectURLs()[0]
	rootCAs := env.GetRootCAs()
	cc1, err := clients.NewTransportClientFromURL(serverURL, "", rootCAs)
	require.NoError(t, err)

	// cc1, token := testEnv.NewTestClient(clientID, api.ClientRoleAdmin)
	cc1.Connect()
	defer cc1.Close()

	//f := r.GetForm(wot.OpInvokeAction, hc.GetProtocolType())

	// regulars users should not have authn and authz admin access
	authnAdmin := authn_client.NewAuthnAdminClient("", cc1)
	clientProfiles, err := authnAdmin.GetProfiles()

	require.Error(t, err, "regular users should not have access to authn.Admin")
	require.Empty(t, clientProfiles)
	//time.Sleep(time.Millisecond * 100)
	prof, err := authnAdmin.GetProfile(clientID)
	require.Error(t, err, "regular users should not have access to authn.Admin")
	require.Empty(t, prof.Role)
	//time.Sleep(time.Millisecond * 100)
}
