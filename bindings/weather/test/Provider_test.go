package weather_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/hiveot/hub/bindings/weather"
	"github.com/hiveot/hub/bindings/weather/providers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadCurrentWeather(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	// vancouver
	const lat = "49.286"
	const lon = "-123.182"

	t1 := time.Now()
	meteo := providers.NewOpenMeteoProvider()
	current, err := meteo.ReadCurrentWeather(lat, lon, nil)
	require.NoError(t, err)
	t2 := time.Now()
	duration := t2.Sub(t1)
	fmt.Printf("Duration: %d msec\n", duration.Milliseconds())
	// assert.NotEmpty(t, current[weather.CloudCover])
	assert.NotEmpty(t, current[weather.Humidity])
	assert.NotEmpty(t, current[weather.PressureSealevel])
	assert.NotEmpty(t, current[weather.Precipitation])
	assert.NotEmpty(t, current[weather.Rain])
	assert.NotEmpty(t, current[weather.Temperature])
	assert.NotEmpty(t, current[weather.WindDirection10M])
	assert.NotEmpty(t, current[weather.WindGusts10M])
	assert.NotEmpty(t, current[weather.WindSpeed10M])
}
