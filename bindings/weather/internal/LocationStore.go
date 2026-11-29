package internal

import (
	"fmt"
	"sync"

	"github.com/hiveot/hivekit/go/cells/bucketstore"
	"github.com/hiveot/hivekit/go/cells/bucketstore/kvbtreestore"
	"github.com/hiveot/hub/bindings/weather"
	jsoniter "github.com/json-iterator/go"
)

// LocationStore stores weather locations in a bucket store
type LocationStore struct {
	bucketStore     bucketstore.IBucketStore
	locationsBucket bucketstore.IBucket
	locations       []weather.WeatherLocation
	// lock location updates
	mux sync.RWMutex
}

// Add a location to the store
// If the location exists then it is updated.
func (svc *LocationStore) Add(loc weather.WeatherLocation) error {
	svc.mux.Lock()
	defer svc.mux.Unlock()
	if loc.Latitude == "" || loc.Longitude == "" || loc.ID == "" {
		return fmt.Errorf("missing location or ID")
	}
	locJSON, err := jsoniter.Marshal(loc)
	if err != nil {
		return err
	}
	// update if location exists
	for i, loc2 := range svc.locations {
		if loc2.ID == loc.ID {
			svc.locations[i] = loc
			err = svc.locationsBucket.Set(loc.ID, locJSON)
			return err
		}
	}
	// add new location
	svc.locations = append(svc.locations, loc)
	err = svc.locationsBucket.Set(loc.ID, locJSON)
	return err
}

// Close the location store
func (svc *LocationStore) Close() {
	svc.mux.Lock()
	defer svc.mux.Unlock()
	if svc.locationsBucket != nil {
		_ = svc.locationsBucket.Close()
		_ = svc.bucketStore.Close()
	}
}

// Get returns the configuration of a location
func (svc *LocationStore) Get(id string) (loc weather.WeatherLocation, found bool) {
	for _, loc = range svc.locations {
		if loc.ID == id {
			return loc, true
		}
	}
	return loc, false
}

// ForEach invokes the callback for each enabled location
// this is concurrent safe
func (svc *LocationStore) ForEach(cb func(location weather.WeatherLocation)) {
	svc.mux.RLock()
	iter := append([]weather.WeatherLocation{}, svc.locations...)
	svc.mux.RUnlock()
	for _, cfg := range iter {
		cb(cfg)
	}
}

// Remove a location from the store
func (svc *LocationStore) Remove(id string) {
	svc.mux.Lock()
	defer svc.mux.Unlock()
	panic("remove not yet implemented")
}

// Update a location in the store
func (svc *LocationStore) Update(loc weather.WeatherLocation) {
	_ = svc.Add(loc)
}

// Location store for weather locations
func NewLocationStore(storePath string) (*LocationStore, error) {
	bucketStore, err := kvbtreestore.OpenKVBTreeStore(storePath)
	locationsBucket, err := bucketStore.GetBucket(weatherLocationsKey)
	if err != nil {
		return nil, err
	}

	store := &LocationStore{
		bucketStore:     bucketStore,
		locations:       make([]weather.WeatherLocation, 0),
		locationsBucket: locationsBucket,
	}

	// iterate the store to load the locations in memory
	cursor, err := locationsBucket.Cursor()
	if err != nil {
		return nil, err
	}
	for _, v, valid := cursor.First(); valid; _, v, valid = cursor.Next() {
		var weatherLocation weather.WeatherLocation
		err = jsoniter.Unmarshal(v, &weatherLocation)
		store.locations = append(store.locations, weatherLocation)
	}

	return store, err
}
