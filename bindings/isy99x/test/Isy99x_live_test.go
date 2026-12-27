package isy99x_test

import (
	"testing"
	"time"

	"github.com/hiveot/hub/bindings/isy99x/internal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// For testing, IsyGW.isyRequest simulates reading isy from file using the path:
//
//	gatewayaddress[7:]/restpath.xml, where restpath is the isy REST api path and
//
// .xml is appended   path of the simulation test files with
// For example reading the isy gateway: ../test/rest/config.xml

// NodeID of a switch on the test device
var testSwitchID = "13 57 73 1"

// start the live test; set these values to the test device
func startLive() {
	appConfig.IsyAddress = "" // empty URL to enable discovery
	appConfig.LoginName = ""  // change this to the test device admin login
	appConfig.Password = ""   // change this to the test device admin password
}

// This controls a switch on the live gateway
func TestSwitchLive(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	const name = "value"

	startLive()

	// appconfig, read from test/isy99.yaml, contains simulated gateway file
	svc, err := internal.NewIsyGateway("test", appConfig)
	require.NoError(t, err)
	svc.Start()
	defer svc.Stop()

	err = svc.ReadIsyThings()
	assert.NoError(t, err)
	// some time to publish stuff
	time.Sleep(1 * time.Second)

	// toggle the switch
	isyThing := svc.GetIsyThingByNodeID(testSwitchID)
	require.NotNil(t, isyThing)
	switchThing, ok := isyThing.(*internal.IsySwitchThing)
	require.True(t, ok)
	status := switchThing.GetStatus()
	err = switchThing.SetStatus(!status)
	require.NoError(t, err)
	err = switchThing.SetStatus(status)
	require.NoError(t, err)

	// throw a switch
	//cl := hc.HandleActionFlow("isy", nodeID, vocab.VocabValue, "true")
	// things := svc.GetIsyThings()
	// things[0].Set
	// svc.SwitchOnOff(deckThingLightsID, name, "true")
	// deckSwitch := svc.GetIsyThing(deckThingLightsID)
	// require.NotNilf(t, deckSwitch, "Switch %s not found", deckLightsID)
	//
	//switchInput := svc.GetInputByNodeHWID(deckSwitch.HWID, types.InputTypeSwitch, types.DefaultInputInstance)
	//require.NotNil(t, switchInput, "Input of switch node not found on address %s", deckSwitch.Address)
	//// switchInput := deckSwitch.GetInput(types.InputTypeSwitch)
	//
	//t.Logf("TestSwitch: --- Switching deck switch %s OFF", deckSwitch.Address)
	//
	//svc.PublishSetInput(switchInput.Address, "false")
	//assert.NoError(t, err)
	//time.Sleep(2 * time.Second)
	//
	//// fetch result
	//switchOutput := pub.GetOutputByNodeHWID(deckLightsID, types.OutputTypeSwitch, types.DefaultOutputInstance)
	//// switchOutput := deckSwitch.GetOutput(types.InputTypeSwitch)
	//require.NotNilf(t, switchOutput, "Value switch of node %s not found", deckLightsID)
	//
	//outputValue := pub.GetOutputValueByNodeHWID(switchOutput.NodeHWID, types.OutputTypeSwitch, types.DefaultOutputInstance)
	//assert.Equal(t, "false", outputValue.Value)
	//
	//t.Logf("TestSwitch: --- Switching deck switch %s ON", deckSwitch.Address)
	//require.NotNil(t, switchInput, "Input switch of node %s not found", deckSwitch.NodeID)
	//svc.PublishSetInput(switchInput.Address, "true")
	//
	//time.Sleep(3 * time.Second)
	//outputValue = pub.GetOutputValueByNodeHWID(switchOutput.NodeHWID, types.OutputTypeSwitch, types.DefaultOutputInstance)
	//assert.Equal(t, "true", outputValue.Value)
	//
	//// be nice and turn the light back off
	//svc.PublishSetInput(switchInput.Address, "false")

	svc.Stop()

}

// This starts and stop linking (discovery)
func TestLinkingLive(t *testing.T) {
	t.Logf("---%s---\n", t.Name())

	startLive()

	// appconfig, read from test/isy99.yaml, contains simulated gateway file
	svc, err := internal.NewIsyGateway("test", appConfig)
	require.NoError(t, err)
	svc.Start()
	defer svc.Stop()

	time.Sleep(time.Millisecond * 100)

	err = svc.StartDiscovery(10)
	assert.NoError(t, err)

	// event control=_5, action=0 (not busy), 1 (busy), 2 (idle), 3 (safe mode)

	// this should open a window on the admin panel
	time.Sleep(time.Millisecond * 2000)

	err = svc.StopDiscovery()
	assert.NoError(t, err)

	time.Sleep(time.Millisecond * 500)
}

func TestEnable(t *testing.T) {
	t.Logf("---%s---\n", t.Name())

	startLive()

	// appconfig, read from test/isy99.yaml, contains simulated gateway file
	svc, err := internal.NewIsyGateway("test", appConfig)
	require.NoError(t, err)
	svc.Start()
	defer svc.Stop()

	time.Sleep(time.Millisecond * 100)

	isySwitch := svc.GetIsyThingByNodeID(testSwitchID)
	require.NotNil(t, isySwitch)

	err = isySwitch.SetEnabled(false)
	assert.NoError(t, err)

	time.Sleep(time.Millisecond * 300)

	err = isySwitch.SetEnabled(true)
	assert.NoError(t, err)

}

// TODO: Test adding/removing a node directly
func TestAddRemove(t *testing.T) {
	t.Logf("---%s---\n", t.Name())

	startLive()

	// appconfig, read from test/isy99.yaml, contains simulated gateway file
	svc, err := internal.NewIsyGateway("test", appConfig)
	require.NoError(t, err)
	svc.Start()
	defer svc.Stop()

	time.Sleep(time.Millisecond * 100)

	// err = svc.RemoveNode(testSwitchID)
	// assert.NoError(t, err)

	// svc.AddNode(testSwitchID)
	// assert.NoError(t, err)
}
