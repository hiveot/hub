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
const DefaultWeatherServiceID = "weather"

// WeatherService is the hub protocol binding plugin for integrating with Open-Meteo weather provider.
type WeatherService struct {
	*thing.ExposedThing

	// configuration of providers and locations
	cfg *weather.WeatherConfig

	// active locations by thingID
	locations map[string]weather.IWeatherLocation

	// protect r/w of current weather
	mux sync.RWMutex

	// Supported weather providers
	providers map[string]weather.IWeatherProvider

	// stop the heartbeat
	stopFn func()

	// storage directory of the binding configuration files
	storageDir string
}

// Create a weather location Thing instance with the given ID and configuration
// and include it in the location thing map.
// Call location.Start() to enable the location.
func (svc *WeatherService) CreateLocationThing(
	locID string, locConfig weather.LocationConfig) (*WeatherLocation, error) {

	slog.Info("CreateLocationThing", "locID", locID)

	if locConfig.ProviderID == "" {
		locConfig.ProviderID = svc.cfg.DefaultProvider
	}
	provider, found := svc.providers[locConfig.ProviderID]
	if !found {
		return nil, fmt.Errorf("UpdateLocation: Provider '%s' not found", locConfig.ProviderID)
	}
	locThing := NewWeatherLocation(locConfig, provider)

	svc.mux.Lock()
	svc.locations[locID] = locThing
	svc.cfg.Locations[locID] = locConfig
	locThing.SetNotificationSink(svc)
	svc.mux.Unlock()
	return locThing, nil
}

// Return a location Thing
// This returns nil if the location isn't active
func (svc *WeatherService) GetLocationThing(thingID string) (locThing weather.IWeatherLocation, err error) {
	svc.mux.RLock()
	defer svc.mux.RUnlock()
	locThing, found := svc.locations[thingID]
	if !found {
		err = fmt.Errorf("GetLocation: Location with ID '%s' not found", thingID)
	}
	return locThing, err
}

func (svc *WeatherService) GetLocation(thingID string) (cfg weather.LocationConfig, err error) {
	svc.mux.RLock()
	defer svc.mux.RUnlock()
	locConfig, found := svc.cfg.Locations[thingID]
	if !found {
		err = fmt.Errorf("GetLocation: Location with ID '%s' not found", thingID)
	}
	return locConfig, err
}

// Return a list of location configurations
func (svc *WeatherService) GetLocations() []weather.LocationConfig {
	svc.mux.RLock()
	defer svc.mux.RUnlock()
	cfgList := make([]weather.LocationConfig, 0, len(svc.cfg.Locations))
	for _, locConfig := range svc.cfg.Locations {
		cfgList = append(cfgList, locConfig)
	}
	return cfgList
}

// GetProvider returns the provider with the given ID or the default provider when no ID is given
// If the ID is invalid then this returns nil
func (svc *WeatherService) GetProvider(providerID string) (weather.IWeatherProvider, string) {
	if providerID == "" {
		providerID = svc.cfg.DefaultProvider
	}
	svc.mux.RLock()
	defer svc.mux.RUnlock()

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
		locThing, err := svc.GetLocationThing(req.ThingID)
		if err == nil {
			return locThing.HandleRequest(req, replyTo)
		} else {
			err = fmt.Errorf("HandleRequest: Location '%s' not found", req.ThingID)
			resp := req.CreateErrorResponse(err)
			return replyTo(resp)
		}

	}

	switch req.Operation {
	case wot.OpInvokeAction:
		var output any
		// TODO: authorization
		switch req.Name {

		case weather.GetLocationAction:
			locID := utils.DecodeAsString(req.Input, 0)
			output, err = svc.GetLocation(locID)

		case weather.GetLocationsAction:
			output = svc.GetLocations()

		case weather.UpdateLocationAction:
			locInfo := weather.LocationConfig{}
			err = utils.DecodeAsObject(req.Input, &locInfo)
			if err == nil {
				output, err = svc.UpdateLocation(locInfo)
			}

		case weather.RemoveLocationAction:
			locID := utils.DecodeAsString(req.Input, 0)
			err = svc.RemoveLocation(locID)

		default:
			err = fmt.Errorf("HandleBindingRequest: unknown action '%s' for thing '%s'", req.Name, req.ThingID)
		}
		resp := req.CreateResponse(output, err)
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

// LoadConfig loads and merges the saved binding configuration with the current configuration.
// The loaded configuration replaces existing configuration.
// This must only be used before starting the service.
func (svc *WeatherService) LoadConfig() error {

	configFile := filepath.Join(svc.storageDir, svc.GetID()+".yaml")
	configYaml, err := os.ReadFile(configFile)
	if err != nil {
		return err
	}
	slog.Info("LoadConfig: Config loaded successfully", "configFile", configFile)
	err = yaml.Unmarshal(configYaml, &svc.cfg)
	return err
}

// Return the location thingID
func (svc *WeatherService) MakeLocationID(locConfig *weather.LocationConfig) string {
	providerID := locConfig.ProviderID
	if providerID == "" {
		providerID = svc.cfg.DefaultProvider
	}
	locID := fmt.Sprintf("%s:%s", providerID, locConfig.Name)
	return locID
}

// Force a poll for current and forecast weather updates and publish events.
// The recommended interval to call poll at is 1 minute.
//
// This uses the timestamp of the last poll for each location adds the configured interval
// and compares it with the current time.
func (svc *WeatherService) Poll() error {
	var err error
	t1 := time.Now()
	// fixme: concurrency safe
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
func (svc *WeatherService) RemoveLocation(thingID string) (err error) {
	slog.Info("RemoveLocation", "thingID", thingID)

	svc.mux.Lock()
	locThing, found := svc.locations[thingID]
	if !found {
		err = fmt.Errorf("RemoveLocation, location thing '%s' not found", thingID)
	} else {
		locThing.Stop()
		delete(svc.locations, thingID)
		delete(svc.cfg.Locations, thingID)
	}
	svc.mux.Unlock()
	svc.SaveConfig()
	return nil
}

// SaveConfig persists the updated configuration in the service's store
// Once saved, this supersedes the configuration from the config directory.
func (svc *WeatherService) SaveConfig() error {
	slog.Info("SaveConfig")
	svc.mux.RLock()
	configYaml, err := yaml.Marshal(svc.cfg)
	svc.mux.RUnlock()
	if err != nil {
		return err
	}
	configFile := filepath.Join(svc.storageDir, svc.GetID()+".yaml")
	os.MkdirAll(svc.storageDir, 0755)
	err = os.WriteFile(configFile, configYaml, 0600)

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
// This returns the location ThingID.
//
// locConfig is the reference to the location to update. This is intentional.
func (svc *WeatherService) UpdateLocation(locConfig weather.LocationConfig) (string, error) {

	// make sure the location has a providerID
	if locConfig.ProviderID == "" {
		locConfig.ProviderID = svc.cfg.DefaultProvider
	}
	// location thingID is provider:name
	locID := svc.MakeLocationID(&locConfig)
	locThing, err := svc.GetLocationThing(locID)

	slog.Info("UpdateLocation", "locID", locID)
	if err != nil {
		locThing, err = svc.CreateLocationThing(locID, locConfig)
		if err == nil {
			locThing.Start()
		}
	} else {
		// update the existing configuration and thing
		// note that the thing references the configuration. Updating the configuration
		// in the thing updates it in the global config and vice versa.
		svc.mux.Lock()
		svc.cfg.Locations[locID] = locConfig
		locThing.UpdateLocation(locConfig, nil)
		svc.mux.Unlock()
	}
	if err == nil {
		err = svc.SaveConfig()
	}
	return locID, err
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

	// instantiate the available providers; currently only one is available
	provList[providers.OpenMeteoProviderID] = providers.NewOpenMeteoProvider()
	cfg.DefaultProvider = providers.OpenMeteoProviderID

	// load the configured locations
	locThings := make(map[string]weather.IWeatherLocation)

	// these are from hub configuration
	svc := &WeatherService{
		ExposedThing: thing.NewExposedThing(serviceID, nil),
		cfg:          cfg,
		locations:    locThings,
		providers:    provList,
		stopFn:       nil,
		storageDir:   storageDir, // for saving locations
	}

	// load a config if available
	_ = svc.LoadConfig()

	locList := svc.GetLocations()
	for _, locConfig := range locList {
		locID := svc.MakeLocationID(&locConfig)
		locThing, err := svc.CreateLocationThing(locID, locConfig)
		_ = locThing
		if err != nil {
			slog.Error("NewWeatherService: failed", "err", err.Error())
		}
	}
	var _ weather.IWeatherService = svc
	return svc, nil
}
