package internal

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/thing"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/hiveot/hub/bindings/weather"
	"github.com/hiveot/hub/bindings/weather/providers"
	"gopkg.in/yaml.v3"
)

// the key under which custom Thing titles are stored in the state service
const weatherLocationsKey = "weatherLocations"
const DefaultWeatherProvider = providers.OpenMeteoProviderID
const LocationsFileName = "locations.yaml"
const DefaultWeatherServiceID = "weather"

// WeatherService is the hub protocol binding plugin for integrating with Open-Meteo weather provider.
type WeatherService struct {
	*thing.ExposedThing

	// configuration of providers and locations
	cfg *weather.WeatherConfig

	// active locations
	locations map[string]*WeatherLocation

	// protect r/w of current weather
	mux sync.RWMutex

	// Supported weather providers
	providers map[string]weather.IWeatherProvider

	// stop the heartbeat
	stopFn func()

	// storage directory of the binding configuration files
	storageDir string
}

// Return a location Thing
// This returns nil if the location isn't active
func (svc *WeatherService) GetLocation(thingID string) (locThing weather.IWeatherLocation, found bool) {
	svc.mux.RLock()
	defer svc.mux.RUnlock()
	locThing, found = svc.locations[thingID]
	return locThing, found
}

// GetProvider returns the provider with the given ID or the default provider when no ID is given
// If the ID is invalid then this returns nil
func (svc *WeatherService) GetProvider(providerID string) (weather.IWeatherProvider, string) {
	if providerID == "" {
		providerID = svc.cfg.DefaultProvider
	}
	provider := svc.providers[providerID]
	return provider, providerID
}

// HandleRequest passes the action and config request to the associated Thing.
func (svc *WeatherService) HandleRequest(
	req *msg.RequestMessage, replyTo msg.ResponseHandler) (err error) {

	slog.Info("HandleRequest",
		slog.String("op", req.Operation),
		slog.String("thingID", req.ThingID),
		slog.String("name", req.Name))
	if req.ThingID != svc.GetID() {

		// the request is for one of the locations
		locThing, found := svc.GetLocation(req.ThingID)
		if found {
			return locThing.HandleRequest(req, replyTo)
		} else {
			err = fmt.Errorf("HandleRequest: Location '%s' not found", req.ThingID)
			resp := req.CreateErrorResponse(err)
			return replyTo(resp)
		}

	}

	switch req.Operation {
	case wot.OpInvokeAction:
		// TODO: authorization
		if req.Name == weather.UpdateLocationAction {
			locInfo := weather.LocationConfig{}
			err = utils.DecodeAsObject(req.Input, &locInfo)
			if err == nil {
				err = svc.UpdateLocation(&locInfo)
			}
		} else if req.Name == weather.RemoveLocationAction {
			// err = fmt.Errorf("remove location '%s' is not yet supported", req.ThingID)
			svc.RemoveLocation(req.ThingID)
		} else {
			err = fmt.Errorf("HandleBindingRequest: unknown operation '%s' for thing '%s'", req.Operation, req.ThingID)
		}
		resp := req.CreateResponse(nil, err)
		err = replyTo(resp)

	case wot.OpWriteProperty:
		err = fmt.Errorf("HandleBindingRequest: unknown operation '%s' for property '%s'", req.Operation, req.Name)
		slog.Warn(err.Error())
		resp := req.CreateErrorResponse(err)
		err = replyTo(resp)

	default:
		err = svc.ForwardRequest(req, replyTo)
	}
	if err != nil {
		slog.Warn(err.Error())
	}
	return err
}

// heartbeat runs every second and publishes value updates at the right interval
func (svc *WeatherService) HeartBeat() {
	for _, locThing := range svc.locations {
		locThing.HeartBeat()
	}
}

// LoadConfig loads and merges the binding configuration with the configuration from file
func (svc *WeatherService) LoadConfig() error {
	locationsFile := filepath.Join(svc.storageDir, LocationsFileName)
	locationsYaml, err := os.ReadFile(locationsFile)
	if err != nil {
		return err
	}
	err = yaml.Unmarshal(locationsYaml, &svc.cfg.Locations)
	return err
}

// Force a poll for current and forecast weather updates and publish events.
// The recommended interval to call poll at is 1 minute.
//
// This uses the timestamp of the last poll for each location adds the configured interval
// and compares it with the current time.
func (svc *WeatherService) Poll() error {
	var err error
	t1 := time.Now()
	for _, locThing := range svc.locations {
		locThing.Poll()
	}
	d1 := time.Since(t1)
	slog.Info("Poll",
		slog.Int("Nr locations", len(svc.locations)),
		slog.Duration("duration", d1),
	)
	return err
}

// PublishBindingProperties publish attributes and configuration of the binding itself
func (svc *WeatherService) PublishBindingProperties() error {
	propMap := map[string]any{
		weather.PropNameWeatherProvider: svc.cfg.DefaultProvider,
	}
	svc.PubProperties(propMap, true)
	return nil
}

// // LocationStore access intended for testing
// func (svc *WeatherService) LocationStore() *LocationStore {
// 	return svc.locationStore
// }

// RemoveLocation removes a location
func (svc *WeatherService) RemoveLocation(thingID string) {
	svc.mux.Lock()
	defer svc.mux.Unlock()

	locThing, found := svc.locations[thingID]
	if !found {
		// return an error?
		return
	}
	locThing.Stop()
	delete(svc.locations, thingID)
	svc.SaveConfig()
	// todo: svc.RemoveTD
}

// SaveConfig persists the updated configuration in the service store
func (svc *WeatherService) SaveConfig() error {
	locationsYaml, err := yaml.Marshal(svc.cfg.Locations)
	if err != nil {
		return err
	}
	locationsFile := filepath.Join(svc.storageDir, LocationsFileName)
	err = os.WriteFile(locationsFile, locationsYaml, 0600)

	return err
}

// Start the weather binding using the given agent
func (svc *WeatherService) Start() {

	for _, weatherLoc := range svc.locations {
		weatherLoc.Start()
	}

	svc.PublishBindingTD()
	svc.PublishLocationTDs()
	svc.PublishBindingProperties()

	slog.Info("Starting heartBeat")
	svc.stopFn = utils.StartHeartbeat(time.Second*60, svc.HeartBeat)

}

// Stop the service and heartbeat
func (svc *WeatherService) Stop() {
	if svc.stopFn != nil {
		svc.stopFn()
	}

	for _, weatherLoc := range svc.locations {
		weatherLoc.Stop()
	}
	// svc.locationStore.Close()
}

// UpdateLocation updates and saves a location and publishes its TD.
// If the location doesnt exist, it is created.
func (svc *WeatherService) UpdateLocation(locConfig *weather.LocationConfig) error {
	locThing, found := svc.GetLocation(locConfig.ID)
	if !found {
		provider := svc.providers[providers.OpenMeteoProviderID]
		locThing := NewWeatherLocation(locConfig, provider)

		svc.mux.Lock()
		svc.locations[locConfig.ID] = locThing
		locThing.SetNotificationSink(svc)
		defer svc.mux.Unlock()

		locThing.Start()
		return nil
	}
	locThing.UpdateLocation(locConfig, nil)
	svc.cfg.Locations[locConfig.ID] = *locConfig
	err := svc.SaveConfig()
	return err
}

// NewWeatherService creates a new weather service binding
//
//	serviceID is the thingID of the weather service, "" for default
//	storeDir storage directory to store weather locations
//	cfg weather configuration
func NewWeatherService(
	serviceID string, storageDir string, cfg *weather.WeatherConfig) (
	*WeatherService, error) {

	if serviceID == "" {
		serviceID = DefaultWeatherServiceID
	}

	provList := make(map[string]weather.IWeatherProvider)
	// instantiate the available providers
	provList[providers.OpenMeteoProviderID] = providers.NewOpenMeteoProvider()

	// load the configured locations
	locThings := make(map[string]*WeatherLocation)

	// these are from hub configuration
	svc := &WeatherService{
		ExposedThing: thing.NewExposedThing(serviceID, nil),
		cfg:          cfg,
		locations:    locThings,
		providers:    provList,
		stopFn:       nil,
		storageDir:   storageDir,
	}
	for _, loc := range cfg.Locations {
		svc.UpdateLocation(&loc)
	}

	return svc, nil
}
