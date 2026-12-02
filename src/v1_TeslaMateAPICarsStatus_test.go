package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
)

type testMQTTMessage struct {
	topic   string
	payload []byte
}

func (m testMQTTMessage) Duplicate() bool   { return false }
func (m testMQTTMessage) Qos() byte         { return 0 }
func (m testMQTTMessage) Retained() bool    { return false }
func (m testMQTTMessage) Topic() string     { return m.topic }
func (m testMQTTMessage) MessageID() uint16 { return 0 }
func (m testMQTTMessage) Payload() []byte   { return m.payload }
func (m testMQTTMessage) Ack()              {}

func TestStatusCacheMQTTMessages(t *testing.T) {
	cache := &statusCache{
		topicScan: "teslamate/test/cars/%d/%s",
		cache:     make(map[int]*statusInfo),
	}
	messages := []testMQTTMessage{
		{"teslamate/test/cars/1/display_name", []byte("Roadster")},
		{"teslamate/test/cars/1/battery_level", []byte("82")},
		{"teslamate/test/cars/1/locked", []byte("true")},
		{"teslamate/test/cars/1/inside_temp", []byte("21.5")},
		{"teslamate/test/cars/1/charging_state", []byte("Charging")},
		{"teslamate/test/cars/1/location", []byte(`{"latitude":59.3,"longitude":18.1}`)},
		{"teslamate/test/cars/1/active_route", []byte(`{"destination":"Home","miles_to_arrival":10,"energy_at_arrival":70,"location":{"latitude":59.4,"longitude":18.2}}`)},
		{"teslamate/test/cars/2/display_name", []byte("Second")},
		{"teslamate/other/cars/3/display_name", []byte("Ignored")},
	}
	for _, message := range messages {
		cache.newMessage(nil, message)
	}
	first := cache.cache[1]
	if first == nil {
		t.Fatal("no cache entry for car 1")
	}
	if first.MQTTDataDisplayName != "Roadster" || first.MQTTDataBatteryLevel != 82 ||
		!first.MQTTDataLocked || first.MQTTDataInsideTemp != 21.5 || first.MQTTDataChargingState != "charging" {
		t.Errorf("unexpected scalar status: %+v", first)
	}
	if first.MQTTDataLocation != (statusInfoLocation{Latitude: 59.3, Longitude: 18.1}) {
		t.Errorf("location = %+v", first.MQTTDataLocation)
	}
	route := first.MQTTDataActiveRoute
	if route.Destination != "Home" || route.EnergyAtArrival != 70 ||
		math.Abs(route.DistanceToArrival-16.09344) > 0.00001 ||
		route.Location != (statusInfoLocation{Latitude: 59.4, Longitude: 18.2}) {
		t.Errorf("active route = %+v", route)
	}
	if cache.cache[2] == nil || cache.cache[2].MQTTDataDisplayName != "Second" || cache.cache[3] != nil {
		t.Errorf("messages were not isolated by car or namespace: %+v", cache.cache)
	}
}

func TestStatusCacheNonFiniteMQTTValues(t *testing.T) {
	cache := &statusCache{
		topicScan: "teslamate/cars/%d/%s",
		cache:     make(map[int]*statusInfo),
	}
	messages := []testMQTTMessage{
		{"teslamate/cars/1/inside_temp", []byte("NaN")},
		{"teslamate/cars/1/odometer", []byte("+Inf")},
		{"teslamate/cars/1/tpms_pressure_fl", []byte("-Inf")},
		{"teslamate/cars/1/outside_temp", []byte("12.5")},
	}
	for _, message := range messages {
		cache.newMessage(nil, message)
	}
	stat := cache.cache[1]
	if stat == nil {
		t.Fatal("no cache entry for car 1")
	}
	if stat.MQTTDataInsideTemp != 0 || stat.MQTTDataOdometer != 0 ||
		stat.MQTTDataTpmsPressureFL != 0 || stat.MQTTDataOutsideTemp != 12.5 {
		t.Errorf("unexpected scalar status: %+v", stat)
	}
	if _, err := json.Marshal(stat); err != nil {
		t.Fatalf("status cannot be encoded as JSON: %v", err)
	}
	cache.newMessage(nil, testMQTTMessage{"teslamate/cars/1/inside_temp", []byte("20.5")})
	if stat.MQTTDataInsideTemp != 20.5 {
		t.Errorf("inside temperature after valid update = %v, want 20.5", stat.MQTTDataInsideTemp)
	}
}

func TestStatusCacheConcurrentMessages(t *testing.T) {
	cache := &statusCache{
		topicScan: "teslamate/cars/%d/%s",
		cache:     make(map[int]*statusInfo),
	}
	var wg sync.WaitGroup
	for id := 1; id <= 20; id++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			cache.newMessage(nil, testMQTTMessage{
				topic:   fmt.Sprintf("teslamate/cars/%d/battery_level", id),
				payload: []byte("75"),
			})
		}(id)
	}
	wg.Wait()
	for id := 1; id <= 20; id++ {
		if cache.cache[id] == nil || cache.cache[id].MQTTDataBatteryLevel != 75 {
			t.Errorf("missing battery level for car %d", id)
		}
	}
}

func TestStatusCacheUnavailableResponses(t *testing.T) {
	tests := []struct {
		name       string
		cache      *statusCache
		wantStatus int
		wantError  string
	}{
		{"disabled", &statusCache{mqttDisabled: true}, http.StatusNotImplemented, "mqtt disabled.. status not accessible!"},
		{"disconnected", &statusCache{}, http.StatusInternalServerError, "mqtt disconnected.. status not accessible!"},
		{"unknown car", &statusCache{mqttConnected: true, cache: make(map[int]*statusInfo)}, http.StatusOK, "no info on this car ID"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/cars/:CarID/status", tt.cache.TeslaMateAPICarsStatusV1)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/cars/1/status", nil))
			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			var body struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Error != tt.wantError {
				t.Errorf("error = %q, want %q", body.Error, tt.wantError)
			}
		})
	}
}
