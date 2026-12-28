package weather_test

import (
	"log/slog"
	"os"
	"path"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/cells/consumer"
	"github.com/hiveot/hivekit/go/testenv"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/bindings/weather"
	"github.com/hiveot/hub/bindings/weather/internal"
	weather_pkg "github.com/hiveot/hub/bindings/weather/pkg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// const location3ID = "Berlin-1"

var locationList = []weather.LocationConfig{
	{
		ID:             "vanc1",
		Name:           "Vancouver",
		Enabled:        true,
		Latitude:       "49.286",
		Longitude:      "-123.182",
		PollingEnabled: true,
	},
	{
		// check that ID is taken from the name
		Name:           "Amsterdam, NL",
		Latitude:       "52.375009",
		Longitude:      "4.895107",
		PollingEnabled: true,
	},
}
var location3 = weather.LocationConfig{
	Name:            "Berlin",
	Latitude:        "52.52",
	Longitude:       "13.4",
	PollingEnabled:  true,
	PollingInterval: 123,
}
var storePath string
var tempFolder string

// TestMain run test server and use the project test folder as the home folder.
// All tests are run using the simulation file.
func TestMain(m *testing.M) {
	// setup a clean environment
	tempFolder = path.Join(os.TempDir(), "test-openmeteo")
	storePath = path.Join(tempFolder, "openmeteo-config")
	_ = os.RemoveAll(tempFolder)

	utils.SetLogging("info", "")
	//ts = testenv.StartTestServer(true)

	result := m.Run()

	time.Sleep(time.Millisecond * 10)
	//println("stopping testserver")
	//ts.Stop()
	os.Exit(result)
}

func TestStartStop(t *testing.T) {
	t.Logf("---%s---\n", t.Name())

	var weatherConfig = weather.NewWeatherConfig()
	svc, err := weather_pkg.NewWeatherService("", storePath, weatherConfig)
	require.NoError(t, err)

	// dont blow up
	svc.Start()

	// give heartbeat time to run
	time.Sleep(time.Millisecond * 1)
	svc.Stop()
}

func TestCreateLocationTD(t *testing.T) {
	t.Logf("---%s---\n", t.Name())

	// the default config creates a TD with weather events
	var weatherConfig = weather.NewWeatherConfig()
	weatherConfig.Locations = locationList

	testEnv := testenv.NewTestEnv(true)
	storePath := testEnv.Env.GetStorageDir("weather")

	svc, err := internal.NewWeatherService("", storePath, weatherConfig)
	require.NoError(t, err)

	// svc.Start()
	loc1Cfg := locationList[0]
	// just for testing, mimick the way the service makes location thingIDs
	locID := weatherConfig.DefaultProvider + ":" + loc1Cfg.ID
	locThing, err := svc.GetLocationThing(locID)
	require.NoError(t, err)
	locTD := locThing.CreateTD()
	assert.Equal(t, locID, locTD.ID)
	assert.Greater(t, len(locTD.Events), 5, "Expected more weather events in TD")

}

func TestHeartbeat(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	var evCount atomic.Int32

	var weatherConfig = weather.NewWeatherConfig()
	weatherConfig.Locations = locationList

	testEnv := testenv.NewTestEnv(true)
	storePath := testEnv.Env.GetStorageDir("weather")

	svc, err := internal.NewWeatherService("", storePath, weatherConfig)
	require.NoError(t, err)
	svc.Start()

	// a consumer for receiving weather events
	co := consumer.NewConsumer("", func(notif *msg.NotificationMessage) {
		evCount.Add(1)
	}, svc)
	_ = co
	svc.Start()
	defer svc.Stop()

	// give heartbeat time to run and poll current weather
	time.Sleep(time.Millisecond * 500)

	slog.Info("Test complete", "event count", evCount.Load())

	assert.Greater(t, evCount.Load(), int32(4), "Did not receive weather events")
}

func TestUpdateLocation(t *testing.T) {
	t.Logf("---%s---\n", t.Name())

	// 1. start the service
	var weatherConfig = weather.NewWeatherConfig()
	weatherConfig.Locations = locationList

	svc, err := internal.NewWeatherService("", storePath, weatherConfig)
	svc.Start()

	require.NoError(t, err)

	// give heartbeat time to run
	time.Sleep(time.Millisecond * 1)

	// 2. use a consumer to send requests
	co1 := consumer.NewConsumer("testPollIntervalConsumer", nil, svc)

	// 3. add a location
	location3.PollingInterval = 50
	var location3ID string
	err = co1.InvokeAction(svc.GetID(), weather.UpdateLocationAction, &location3, &location3ID)
	require.NoError(t, err)
	co1.Stop()

	// 4. check if the new location has the expected polling interval
	val, err := co1.ReadProperty(location3ID, weather.PropNamePollInterval)
	require.NoError(t, err)
	require.Equal(t, location3.PollingInterval, val.Integer())

	// 5. stop and start a new instance
	svc.Stop()

	svc2, err := internal.NewWeatherService("", storePath, weatherConfig)
	require.NoError(t, err)

	// 6. location 3 should be saved
	loc3b, err := svc2.GetLocation(location3ID)
	assert.NoError(t, err)
	assert.Equal(t, location3.Latitude, loc3b.Latitude)
	assert.Equal(t, location3.Name, loc3b.Name)
	assert.Equal(t, weatherConfig.DefaultProvider, loc3b.ProviderID)
	loc3Thing, err := svc2.GetLocationThing(location3ID)
	assert.NoError(t, err)
	assert.NotEmpty(t, loc3Thing)

	// 7. Update location 3
	loc3b.Enabled = false
	loc3cID, err := svc2.UpdateLocation(loc3b)
	assert.NoError(t, err)
	assert.Equal(t, location3ID, loc3cID)
	loc3c, err := svc.GetLocation(loc3cID)
	require.NoError(t, err)
	assert.Equal(t, false, loc3c.Enabled)

	// 8. remove location 3
	co2 := consumer.NewConsumer("testRemoveLocationConsumer", nil, svc2)
	co2.Start()
	defer co2.Stop()
	err = co2.InvokeAction(svc2.GetID(), weather.RemoveLocationAction, location3ID, nil)
	require.NoError(t, err)

	// 9. location 3 should be gone
	_, err = svc2.GetLocation(location3ID)
	assert.Error(t, err)
	_, err = svc2.GetLocationThing(location3ID)
	assert.Error(t, err)

}
