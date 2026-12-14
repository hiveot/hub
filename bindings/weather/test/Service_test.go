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

const location1ID = "Vancouver-1"
const location2ID = "Amsterdam-1"
const location3ID = "Berlin-1"

var locations = map[string]weather.LocationConfig{
	location1ID: {
		ID:             location1ID,
		Title:          "Vancouver",
		Latitude:       "49.286",
		Longitude:      "-123.182",
		PollingEnabled: true,
	},
	location2ID: {
		ID:             location2ID,
		Title:          "Amsterdam, NL",
		Latitude:       "52.375009",
		Longitude:      "4.895107",
		PollingEnabled: true,
	},
}
var location3 = weather.LocationConfig{
	ID:              location3ID,
	Title:           "Berlin",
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
	_ = os.RemoveAll(storePath)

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
	svc, err := weather_pkg.NewWeatherService("", storePath, &weatherConfig)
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
	weatherConfig.Locations = locations

	testEnv := testenv.NewTestEnv(true)
	storePath := testEnv.Env.GetStorageDir("weather")

	svc, err := internal.NewWeatherService("", storePath, &weatherConfig)
	require.NoError(t, err)
	// svc.Start()

	locThing, found := svc.GetLocation(location1ID)
	require.True(t, found, "location thing not found")
	locTD := locThing.CreateTD()
	assert.Greater(t, len(locTD.Events), 5, "Expected more weather events in TD")

}

func TestHeartbeat(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	var evCount atomic.Int32

	var weatherConfig = weather.NewWeatherConfig()
	weatherConfig.Locations = locations

	testEnv := testenv.NewTestEnv(true)
	storePath := testEnv.Env.GetStorageDir("weather")

	svc, err := internal.NewWeatherService("", storePath, &weatherConfig)
	require.NoError(t, err)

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

	var weatherConfig = weather.NewWeatherConfig()
	weatherConfig.Locations = locations

	svc, err := internal.NewWeatherService("", storePath, &weatherConfig)

	require.NoError(t, err)

	// give heartbeat time to run
	time.Sleep(time.Millisecond * 1)

	co1 := consumer.NewConsumer("testPollIntervalConsumer", nil, svc)
	defer co1.Stop()

	location3.PollingInterval = 50
	err = co1.InvokeAction(svc.GetID(), weather.UpdateLocationAction, &location3, nil)
	require.NoError(t, err)

	val, err := co1.ReadProperty(location3ID, weather.PropNamePollInterval)
	require.NoError(t, err)
	require.Equal(t, location3.PollingInterval, val.Integer())

	err = svc.Poll()
	assert.NoError(t, err)

	svc.Stop()
}
