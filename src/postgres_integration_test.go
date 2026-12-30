//go:build integration

package main

import (
	"database/sql"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestPostgresEndpoints(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("TEST_DATABASE_URL must point to a disposable database migrated by TeslaMate")
	}
	testDB, err := sql.Open("postgres", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	testDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = testDB.Close() })
	if err := testDB.Ping(); err != nil {
		t.Fatalf("connect to integration database: %v", err)
	}
	if _, err := testDB.Exec("BEGIN"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := testDB.Exec("ROLLBACK"); err != nil {
			t.Errorf("rollback integration fixtures: %v", err)
		}
	})

	// Temporary tables preserve the migrated column types without touching real data.
	_, err = testDB.Exec(`
		CREATE TEMP TABLE cars (LIKE public.cars INCLUDING DEFAULTS) ON COMMIT DROP;
		CREATE TEMP TABLE car_settings (LIKE public.car_settings INCLUDING DEFAULTS) ON COMMIT DROP;
		CREATE TEMP TABLE drives (LIKE public.drives INCLUDING DEFAULTS) ON COMMIT DROP;
		CREATE TEMP TABLE positions (LIKE public.positions INCLUDING DEFAULTS) ON COMMIT DROP;
		CREATE TEMP TABLE settings (LIKE public.settings INCLUDING DEFAULTS) ON COMMIT DROP;
		CREATE TEMP TABLE addresses (LIKE public.addresses INCLUDING DEFAULTS) ON COMMIT DROP;
		CREATE TEMP TABLE geofences (LIKE public.geofences INCLUDING DEFAULTS) ON COMMIT DROP;
		CREATE TEMP TABLE charging_processes (LIKE public.charging_processes INCLUDING DEFAULTS) ON COMMIT DROP;
		CREATE TEMP TABLE updates (LIKE public.updates INCLUDING DEFAULTS) ON COMMIT DROP;
		INSERT INTO car_settings (id) VALUES (1), (2);
		INSERT INTO cars (id, settings_id, eid, vid, vin, name, model, efficiency, inserted_at, updated_at)
		VALUES (1, 1, 101, 201, 'TESTVIN1', 'First', '3', 0.15, '2025-01-01', '2025-01-01'),
		       (2, 2, 102, 202, 'TESTVIN2', 'Second', 'Y', 0.16, '2025-01-01', '2025-01-01');
		INSERT INTO settings (id, inserted_at, updated_at, unit_of_length, unit_of_temperature, base_url, grafana_url)
		VALUES (1, '2025-01-01', '2025-01-01', 'km', 'C', 'https://teslamate.example', 'https://grafana.example');
		INSERT INTO geofences (id, name, latitude, longitude, inserted_at, updated_at)
		VALUES (1, 'Home', 59, 18, '2025-01-01', '2025-01-01'),
		       (2, 'Work', 59, 18, '2025-01-01', '2025-01-01');
		INSERT INTO positions (id, car_id, date, latitude, longitude, battery_level, usable_battery_level, odometer)
		VALUES (1, 1, '2025-01-01', 59, 18, 90, 90, 100),
		       (2, 1, '2025-01-01', 59, 18, 80, 80, 110),
		       (3, 2, '2025-01-01', 59, 18, 90, 90, 200),
		       (4, 2, '2025-01-01', 59, 18, 80, 80, 220);
		INSERT INTO drives (id, car_id, start_date, end_date, start_km, end_km, distance, duration_min,
		                    speed_max, power_max, power_min, start_ideal_range_km, end_ideal_range_km,
		                    start_rated_range_km, end_rated_range_km, start_position_id, end_position_id,
		                    start_geofence_id, end_geofence_id)
		VALUES (1, 1, '2025-01-01 10:00:00', '2025-01-01 10:30:00', 100, 110, 10, 30,
		        80, 50, -10, 400, 390, 350, 340, 1, 2, 1, 2),
		       (2, 1, '2025-01-02 10:00:00', '2025-01-02 11:00:00', 110, 140, 30, 60,
		        100, 60, -15, 390, 360, 340, 310, 1, 2, 2, 1),
		       (3, 2, '2025-01-03 10:00:00', '2025-01-03 10:30:00', 200, 220, 20, 30,
		        90, 50, -10, 400, 380, 350, 330, 3, 4, 1, 2),
		       (4, 1, '2025-01-04 10:00:00', NULL, 140, NULL, NULL, NULL,
		        NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL);
		INSERT INTO charging_processes (id, car_id, position_id, geofence_id, start_date, end_date,
		                               charge_energy_added, charge_energy_used, cost, start_ideal_range_km,
		                               end_ideal_range_km, start_rated_range_km, end_rated_range_km,
		                               start_battery_level, end_battery_level, duration_min, outside_temp_avg)
		VALUES (1, 1, 1, 1, '2025-01-01 12:00:00', '2025-01-01 13:00:00', 20, 22, 5,
		        200, 300, 180, 280, 40, 70, 60, 10),
		       (2, 1, 2, 2, '2025-01-02 12:00:00', '2025-01-02 12:30:00', 10, 8, NULL,
		        300, 350, 280, 330, 70, 85, 30, 20),
		       (3, 2, 3, 1, '2025-01-03 12:00:00', '2025-01-03 13:00:00', 15, 16, 3,
		        200, 250, 180, 230, 40, 60, 60, 10),
		       (4, 1, 2, 1, '2025-01-04 12:00:00', NULL, NULL, NULL, NULL,
		        NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL);
		INSERT INTO updates (id, car_id, start_date, end_date, version)
		VALUES (1, 1, '2025-01-01 01:00:00', '2025-01-01 02:00:00', '2025.1'),
		       (2, 1, '2025-01-02 01:00:00', '2025-01-02 02:00:00', '2025.2'),
		       (3, 1, '2025-01-03 01:00:00', NULL, '2025.3'),
		       (4, 1, '2025-01-04 01:00:00', '2025-01-04 02:00:00', NULL),
		       (5, 2, '2025-01-05 01:00:00', '2025-01-05 02:00:00', '2025.5');
	`)
	if err != nil {
		t.Fatalf("load integration fixtures: %v", err)
	}

	previousDB, previousTimezone := db, appUsersTimezone
	db, appUsersTimezone = testDB, time.UTC
	t.Cleanup(func() { db, appUsersTimezone = previousDB, previousTimezone })

	router := gin.New()
	router.GET("/api/v1/cars", TeslaMateAPICarsV1)
	router.GET("/api/v1/cars/:CarID", TeslaMateAPICarsV1)
	router.GET("/api/v1/cars/:CarID/drives", TeslaMateAPICarsDrivesV1)
	router.GET("/api/v1/cars/:CarID/drives/:DriveID", TeslaMateAPICarsDrivesDetailsV1)
	router.GET("/api/v1/cars/:CarID/charges", TeslaMateAPICarsChargesV1)
	router.GET("/api/v1/cars/:CarID/charges/current", TeslaMateAPICarsChargesCurrentV1)
	router.GET("/api/v1/cars/:CarID/charges/:ChargeID", TeslaMateAPICarsChargesDetailsV1)
	router.PUT("/api/v1/cars/:CarID/charges/:ChargeID/cost", TeslaMateAPICarsChargesCostV1)
	router.GET("/api/v1/cars/:CarID/updates", TeslaMateAPICarsUpdatesV1)
	router.GET("/api/v1/globalsettings", TeslaMateAPIGlobalsettingsV1)

	t.Run("nullable charge detail strings", func(t *testing.T) {
		if _, err := testDB.Exec("SAVEPOINT nullable_charge_strings"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := testDB.Exec("ROLLBACK TO SAVEPOINT nullable_charge_strings"); err != nil {
				t.Error(err)
			}
		})
		_, err := testDB.Exec(`
			CREATE TEMP TABLE charges (LIKE public.charges INCLUDING DEFAULTS) ON COMMIT DROP;
			INSERT INTO charges (id, charging_process_id, date, charge_energy_added, charger_power,
			                     ideal_battery_range_km, conn_charge_cable, fast_charger_type)
			VALUES (1, 1, '2025-01-01 12:00:00', 0, 0, 0, NULL, NULL),
			       (2, 1, '2025-01-01 12:01:00', 0, 0, 0, '', ''),
			       (3, 1, '2025-01-01 12:02:00', 0, 0, 0, 'IEC', 'Tesla');
		`)
		if err != nil {
			t.Fatal(err)
		}
		var response struct {
			Data struct {
				Charge struct {
					Details []struct {
						Cable json.RawMessage `json:"conn_charge_cable"`
						Fast  struct {
							Type json.RawMessage `json:"fast_charger_type"`
						} `json:"fast_charger_info"`
					} `json:"charge_details"`
				} `json:"charge"`
			} `json:"data"`
			Error string `json:"error"`
		}
		readIntegrationResponse(t, router, "/api/v1/cars/1/charges/1", &response)
		details := response.Data.Charge.Details
		if response.Error != "" || len(details) != 3 {
			t.Fatalf("unexpected charge details: %+v", response)
		}
		for i, want := range [][2]string{{"null", "null"}, {`""`, `""`}, {`"IEC"`, `"Tesla"`}} {
			if string(details[i].Cable) != want[0] || string(details[i].Fast.Type) != want[1] {
				t.Errorf("detail %d: cable = %s, type = %s; want %s, %s",
					i, details[i].Cable, details[i].Fast.Type, want[0], want[1])
			}
		}
	})

	t.Run("nullable drive position fields", func(t *testing.T) {
		if _, err := testDB.Exec("SAVEPOINT nullable_drive_positions"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := testDB.Exec("ROLLBACK TO SAVEPOINT nullable_drive_positions"); err != nil {
				t.Error(err)
			}
		})
		_, err := testDB.Exec(`
			UPDATE positions SET drive_id = 1, power = NULL, odometer = NULL, battery_level = NULL WHERE id = 1;
			UPDATE positions SET drive_id = 1, power = 42, odometer = 110, battery_level = 80 WHERE id = 2;
			INSERT INTO positions (id, car_id, drive_id, date, latitude, longitude, power, odometer, battery_level)
			VALUES (5, 1, 1, '2025-01-01', 59, 18, 0, 0, 0);
		`)
		if err != nil {
			t.Fatal(err)
		}

		for _, tt := range []struct {
			unit         string
			wantOdometer float64
		}{
			{"km", 110},
			{"mi", 68.3508311461063},
		} {
			t.Run(tt.unit, func(t *testing.T) {
				if _, err := testDB.Exec("UPDATE settings SET unit_of_length = $1 WHERE id = 1", tt.unit); err != nil {
					t.Fatal(err)
				}
				var response struct {
					Data struct {
						Drive struct {
							Details []struct {
								ID       int             `json:"detail_id"`
								Power    json.RawMessage `json:"power"`
								Odometer json.RawMessage `json:"odometer"`
								Battery  json.RawMessage `json:"battery_level"`
							} `json:"drive_details"`
						} `json:"drive"`
					} `json:"data"`
					Error string `json:"error"`
				}
				readIntegrationResponse(t, router, "/api/v1/cars/1/drives/1", &response)
				details := response.Data.Drive.Details
				if response.Error != "" || len(details) != 3 {
					t.Fatalf("unexpected drive details: %+v", response)
				}
				if details[0].ID != 1 || string(details[0].Power) != "null" ||
					string(details[0].Odometer) != "null" || string(details[0].Battery) != "null" {
					t.Errorf("missing position values were not null: %+v", details[0])
				}
				var odometer float64
				if err := json.Unmarshal(details[1].Odometer, &odometer); err != nil {
					t.Fatalf("decode odometer: %v", err)
				}
				if details[1].ID != 2 || string(details[1].Power) != "42" ||
					string(details[1].Battery) != "80" || math.Abs(odometer-tt.wantOdometer) > 1e-9 {
					t.Errorf("unexpected populated position: %+v, odometer = %v", details[1], odometer)
				}
				if details[2].ID != 5 || string(details[2].Power) != "0" ||
					string(details[2].Odometer) != "0" || string(details[2].Battery) != "0" {
					t.Errorf("zero position values were not preserved: %+v", details[2])
				}
			})
		}
	})

	t.Run("nullable drive battery levels", func(t *testing.T) {
		if _, err := testDB.Exec("SAVEPOINT nullable_drive_battery"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := testDB.Exec("ROLLBACK TO SAVEPOINT nullable_drive_battery"); err != nil {
				t.Error(err)
			}
		})
		if _, err := testDB.Exec("UPDATE positions SET drive_id = 1, power = 0 WHERE id IN (1, 2)"); err != nil {
			t.Fatal(err)
		}
		eighty, ninety := 80, 90
		type batteryDetails struct {
			Start       *int `json:"start_battery_level"`
			StartUsable *int `json:"start_usable_battery_level"`
			End         *int `json:"end_battery_level"`
			EndUsable   *int `json:"end_usable_battery_level"`
			Precise     bool `json:"is_sufficiently_precise"`
		}
		tests := []struct {
			name   string
			update string
			want   batteryDetails
		}{
			{"missing end battery with usable level", "UPDATE positions SET battery_level = NULL, usable_battery_level = 80 WHERE id = 2", batteryDetails{&ninety, &ninety, nil, &eighty, false}},
			{"missing end battery levels", "UPDATE positions SET battery_level = NULL, usable_battery_level = NULL WHERE id = 2", batteryDetails{&ninety, &ninety, nil, nil, true}},
			{"missing start battery levels", "UPDATE positions SET battery_level = CASE id WHEN 1 THEN NULL ELSE 80 END, usable_battery_level = CASE id WHEN 1 THEN NULL ELSE 80 END WHERE id IN (1, 2)", batteryDetails{nil, nil, &eighty, &eighty, true}},
			{"missing usable level with battery fallback", "UPDATE positions SET battery_level = CASE id WHEN 1 THEN 90 ELSE 80 END, usable_battery_level = CASE id WHEN 1 THEN NULL ELSE 80 END WHERE id IN (1, 2)", batteryDetails{&ninety, &ninety, &eighty, &eighty, true}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if _, err := testDB.Exec(tt.update); err != nil {
					t.Fatal(err)
				}
				var list struct {
					Data struct {
						Drives []struct {
							ID      int            `json:"drive_id"`
							Battery batteryDetails `json:"battery_details"`
						} `json:"drives"`
					} `json:"data"`
					Error string `json:"error"`
				}
				readIntegrationResponse(t, router, "/api/v1/cars/1/drives", &list)
				var battery *batteryDetails
				for _, drive := range list.Data.Drives {
					if drive.ID == 1 {
						b := drive.Battery
						battery = &b
					}
				}
				if list.Error != "" || battery == nil || !reflect.DeepEqual(*battery, tt.want) {
					t.Fatalf("unexpected list battery details: %+v, error: %s", battery, list.Error)
				}
				var details struct {
					Data struct {
						Drive struct {
							Battery batteryDetails `json:"battery_details"`
							Details []struct {
								ID      int  `json:"detail_id"`
								Battery *int `json:"battery_level"`
							} `json:"drive_details"`
						} `json:"drive"`
					} `json:"data"`
					Error string `json:"error"`
				}
				readIntegrationResponse(t, router, "/api/v1/cars/1/drives/1", &details)
				if details.Error != "" || !reflect.DeepEqual(details.Data.Drive.Battery, *battery) ||
					len(details.Data.Drive.Details) != 2 || details.Data.Drive.Details[0].ID != 1 ||
					!reflect.DeepEqual(details.Data.Drive.Details[0].Battery, tt.want.Start) ||
					details.Data.Drive.Details[1].ID != 2 ||
					!reflect.DeepEqual(details.Data.Drive.Details[1].Battery, tt.want.End) {
					t.Fatalf("unexpected drive details: %+v", details)
				}
			})
		}
	})

	t.Run("cars list and selection", func(t *testing.T) {
		tests := []struct {
			path string
			want []int
		}{
			{"/api/v1/cars", []int{1, 2}},
			{"/api/v1/cars/2", []int{2}},
			{"/api/v1/cars/999", nil},
		}
		for _, tt := range tests {
			t.Run(tt.path, func(t *testing.T) {
				var response struct {
					Data struct {
						Cars []struct {
							ID    int    `json:"car_id"`
							Name  string `json:"name"`
							Stats struct {
								Drives int `json:"total_drives"`
							} `json:"teslamate_stats"`
						} `json:"cars"`
					} `json:"data"`
					Error string `json:"error"`
				}
				readIntegrationResponse(t, router, tt.path, &response)
				if response.Error != "" {
					t.Fatalf("API error: %s", response.Error)
				}
				var ids []int
				for _, car := range response.Data.Cars {
					ids = append(ids, car.ID)
					if car.ID == 1 && (car.Name != "First" || car.Stats.Drives != 3) {
						t.Errorf("first car: %+v", car)
					}
				}
				if !reflect.DeepEqual(ids, tt.want) {
					t.Errorf("car IDs = %v, want %v", ids, tt.want)
				}
			})
		}
	})

	t.Run("drive filtering and pagination", func(t *testing.T) {
		tests := []struct {
			path string
			want []int
		}{
			{"/api/v1/cars/1/drives", []int{2, 1}},
			{"/api/v1/cars/2/drives", []int{3}},
			{"/api/v1/cars/1/drives?show=1&page=2", []int{1}},
			{"/api/v1/cars/1/drives?minDistance=15&maxDistance=35", []int{2}},
			{"/api/v1/cars/1/drives?startDate=2025-01-02T00:00:00Z", []int{2}},
			{"/api/v1/cars/1/drives?endDate=2025-01-02T00:00:00Z", []int{1}},
			{"/api/v1/cars/1/drives?location=work", []int{2, 1}},
			{"/api/v1/cars/1/drives?location=unknown", nil},
		}
		for _, tt := range tests {
			t.Run(tt.path, func(t *testing.T) {
				var response struct {
					Data struct {
						Drives []struct {
							ID           int     `json:"drive_id"`
							StartAddress string  `json:"start_address"`
							EndAddress   string  `json:"end_address"`
							Duration     string  `json:"duration_str"`
							Energy       float64 `json:"energy_consumed_net"`
						} `json:"drives"`
						Units struct {
							Length      string `json:"unit_of_length"`
							Temperature string `json:"unit_of_temperature"`
						} `json:"units"`
					} `json:"data"`
					Error string `json:"error"`
				}
				readIntegrationResponse(t, router, tt.path, &response)
				if response.Error != "" {
					t.Fatalf("API error: %s", response.Error)
				}
				var ids []int
				for _, drive := range response.Data.Drives {
					ids = append(ids, drive.ID)
					if drive.ID == 2 && (drive.StartAddress != "Work" || drive.EndAddress != "Home" ||
						drive.Duration != "01:00" || drive.Energy != 4.5 ||
						response.Data.Units.Length != "km" || response.Data.Units.Temperature != "C") {
						t.Errorf("unexpected drive or units: %+v, %+v", drive, response.Data.Units)
					}
				}
				if !reflect.DeepEqual(ids, tt.want) {
					t.Errorf("drive IDs = %v, want %v", ids, tt.want)
				}
			})
		}
	})

	t.Run("charge filtering and pagination", func(t *testing.T) {
		tests := []struct {
			path string
			want []int
		}{
			{"/api/v1/cars/1/charges", []int{2, 1}},
			{"/api/v1/cars/2/charges", []int{3}},
			{"/api/v1/cars/99/charges", nil},
			{"/api/v1/cars/1/charges?show=1&page=2", []int{1}},
			{"/api/v1/cars/1/charges?startDate=2025-01-02T00:00:00Z", []int{2}},
			{"/api/v1/cars/1/charges?endDate=2025-01-02T00:00:00Z", []int{1}},
			{"/api/v1/cars/1/charges?location=home", []int{1}},
			{"/api/v1/cars/1/charges?location=unknown", nil},
		}
		for _, tt := range tests {
			t.Run(tt.path, func(t *testing.T) {
				var response struct {
					Data struct {
						Charges []struct {
							ID       int     `json:"charge_id"`
							Address  string  `json:"address"`
							Added    float64 `json:"charge_energy_added"`
							Used     float64 `json:"charge_energy_used"`
							Cost     float64 `json:"cost"`
							Duration string  `json:"duration_str"`
						} `json:"charges"`
					} `json:"data"`
					Error string `json:"error"`
				}
				readIntegrationResponse(t, router, tt.path, &response)
				if response.Error != "" {
					t.Fatalf("API error: %s", response.Error)
				}
				var ids []int
				for _, charge := range response.Data.Charges {
					ids = append(ids, charge.ID)
					if charge.ID == 2 && (charge.Address != "Work" || charge.Added != 10 ||
						charge.Used != 10 || charge.Cost != 0 || charge.Duration != "00:30") {
						t.Errorf("unexpected charge: %+v", charge)
					}
				}
				if !reflect.DeepEqual(ids, tt.want) {
					t.Errorf("charge IDs = %v, want %v", ids, tt.want)
				}
			})
		}
		var invalid struct {
			Error string `json:"error"`
		}
		readIntegrationResponse(t, router, "/api/v1/cars/1/charges?startDate=invalid", &invalid)
		if invalid.Error != "Invalid date format." {
			t.Errorf("invalid date error = %q", invalid.Error)
		}
	})

	t.Run("set charge cost", func(t *testing.T) {
		t.Setenv("ENABLE_CHARGE_COST_EDIT", "true")
		t.Setenv("API_TOKEN_DISABLE", "true")
		type chargeCost struct {
			ID    int     `json:"charge_id"`
			Cost  float64 `json:"cost"`
			IsSet bool    `json:"cost_is_set"`
		}
		tests := []struct {
			name       string
			setup      string
			path       string
			body       string
			wantStatus int
			want       chargeCost
		}{
			{"set", "", "/api/v1/cars/1/charges/2", `{"cost": 12.34}`, http.StatusOK, chargeCost{2, 12.34, true}},
			{"overwrite", "", "/api/v1/cars/1/charges/1", `{"cost": 7.5}`, http.StatusOK, chargeCost{1, 7.5, true}},
			{"zero", "", "/api/v1/cars/1/charges/2", `{"cost": 0}`, http.StatusOK, chargeCost{2, 0, true}},
			{"null", "", "/api/v1/cars/1/charges/1", `{"cost": null}`, http.StatusOK, chargeCost{1, 0, false}},
			{"rounded", "", "/api/v1/cars/1/charges/2", `{"cost": 1.005}`, http.StatusOK, chargeCost{2, 1.01, true}},
			{"maximum", "", "/api/v1/cars/1/charges/2", `{"cost": 999999999999.994}`, http.StatusOK, chargeCost{2, 999999999999.99, true}},
			{"too large for older schema", "ALTER TABLE pg_temp.charging_processes ALTER COLUMN cost TYPE numeric(6,2)",
				"/api/v1/cars/1/charges/2", `{"cost": 10000}`, http.StatusBadRequest, chargeCost{}},
			{"wrong car", "", "/api/v1/cars/2/charges/1", `{"cost": 7.5}`, http.StatusNotFound, chargeCost{}},
			{"unknown charge", "", "/api/v1/cars/1/charges/999", `{"cost": 7.5}`, http.StatusNotFound, chargeCost{}},
			{"unfinished charge", "", "/api/v1/cars/1/charges/4", `{"cost": 7.5}`, http.StatusNotFound, chargeCost{}},
		}
		// costs of all charges, to verify that only the requested charge is changed
		readCosts := func(t *testing.T) map[int]sql.NullFloat64 {
			t.Helper()
			rows, err := testDB.Query("SELECT id, cost FROM charging_processes")
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			costs := map[int]sql.NullFloat64{}
			for rows.Next() {
				var id int
				var cost sql.NullFloat64
				if err := rows.Scan(&id, &cost); err != nil {
					t.Fatal(err)
				}
				costs[id] = cost
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			return costs
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if _, err := testDB.Exec("SAVEPOINT charge_cost"); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if _, err := testDB.Exec("ROLLBACK TO SAVEPOINT charge_cost"); err != nil {
						t.Error(err)
					}
				})
				if _, err := testDB.Exec(tt.setup); err != nil {
					t.Fatal(err)
				}
				wantCosts := readCosts(t)
				if _, err := testDB.Exec("SAVEPOINT charge_cost_request"); err != nil {
					t.Fatal(err)
				}

				recorder := httptest.NewRecorder()
				router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPut, tt.path+"/cost", strings.NewReader(tt.body)))
				if recorder.Code != tt.wantStatus {
					t.Fatalf("status = %d, want %d: %s", recorder.Code, tt.wantStatus, recorder.Body.String())
				}
				if tt.wantStatus == http.StatusOK {
					var response, details struct {
						Data struct {
							Charge chargeCost `json:"charge"`
						} `json:"data"`
					}
					if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
						t.Fatal(err)
					}
					if response.Data.Charge != tt.want {
						t.Errorf("response = %+v, want %+v", response.Data.Charge, tt.want)
					}
					readIntegrationResponse(t, router, tt.path, &details)
					if details.Data.Charge != tt.want {
						t.Errorf("details = %+v, want %+v", details.Data.Charge, tt.want)
					}
					wantCosts[tt.want.ID] = sql.NullFloat64{Float64: tt.want.Cost, Valid: tt.want.IsSet}
				} else if tt.wantStatus == http.StatusBadRequest {
					// a statement rejected by postgres aborts the surrounding transaction
					if _, err := testDB.Exec("ROLLBACK TO SAVEPOINT charge_cost_request"); err != nil {
						t.Fatal(err)
					}
				}
				if costs := readCosts(t); !reflect.DeepEqual(costs, wantCosts) {
					t.Errorf("costs = %v, want %v", costs, wantCosts)
				}
			})
		}
	})

	t.Run("charge cost is set", func(t *testing.T) {
		if _, err := testDB.Exec("SAVEPOINT charge_cost_is_set"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := testDB.Exec("ROLLBACK TO SAVEPOINT charge_cost_is_set"); err != nil {
				t.Error(err)
			}
		})
		type chargeCost struct {
			ID    int     `json:"charge_id"`
			Cost  float64 `json:"cost"`
			IsSet *bool   `json:"cost_is_set"`
		}
		for _, tt := range []struct {
			name      string
			cost      interface{}
			wantCost  float64
			wantIsSet bool
		}{
			{"null", nil, 0, false},
			{"zero", 0, 0, true},
			{"positive", 4.2, 4.2, true},
		} {
			t.Run(tt.name, func(t *testing.T) {
				if _, err := testDB.Exec("UPDATE charging_processes SET cost = $1", tt.cost); err != nil {
					t.Fatal(err)
				}
				check := func(endpoint string, charge chargeCost) {
					t.Helper()
					if charge.IsSet == nil || *charge.IsSet != tt.wantIsSet || charge.Cost != tt.wantCost {
						t.Errorf("%s: unexpected cost: %+v", endpoint, charge)
					}
				}
				var list struct {
					Data struct {
						Charges []chargeCost `json:"charges"`
					} `json:"data"`
				}
				readIntegrationResponse(t, router, "/api/v1/cars/1/charges", &list)
				if len(list.Data.Charges) != 2 {
					t.Fatalf("unexpected charges: %+v", list)
				}
				for _, charge := range list.Data.Charges {
					check("list", charge)
				}
				for endpoint, wantID := range map[string]int{"1": 1, "current": 4} {
					var single struct {
						Data struct {
							Charge chargeCost `json:"charge"`
						} `json:"data"`
					}
					readIntegrationResponse(t, router, "/api/v1/cars/1/charges/"+endpoint, &single)
					if single.Data.Charge.ID != wantID {
						t.Errorf("%s: charge ID = %d, want %d", endpoint, single.Data.Charge.ID, wantID)
					}
					check(endpoint, single.Data.Charge)
				}
			})
		}
	})

	t.Run("completed updates and pagination", func(t *testing.T) {
		tests := []struct {
			path string
			want []string
		}{
			{"/api/v1/cars/1/updates", []string{"2025.2", "2025.1"}},
			{"/api/v1/cars/1/updates?show=1&page=2", []string{"2025.1"}},
			{"/api/v1/cars/2/updates", []string{"2025.5"}},
			{"/api/v1/cars/99/updates", nil},
		}
		for _, tt := range tests {
			t.Run(tt.path, func(t *testing.T) {
				var response struct {
					Data struct {
						Updates []struct {
							Version string `json:"version"`
						} `json:"updates"`
					} `json:"data"`
					Error string `json:"error"`
				}
				readIntegrationResponse(t, router, tt.path, &response)
				if response.Error != "" {
					t.Fatalf("API error: %s", response.Error)
				}
				var versions []string
				for _, update := range response.Data.Updates {
					versions = append(versions, update.Version)
				}
				if !reflect.DeepEqual(versions, tt.want) {
					t.Errorf("update versions = %v, want %v", versions, tt.want)
				}
			})
		}
	})

	t.Run("global settings", func(t *testing.T) {
		var response struct {
			Data struct {
				Settings struct {
					ID    int `json:"setting_id"`
					Units struct {
						Length      string `json:"unit_of_length"`
						Temperature string `json:"unit_of_temperature"`
					} `json:"teslamate_units"`
					URLs struct {
						BaseURL    string `json:"base_url"`
						GrafanaURL string `json:"grafana_url"`
					} `json:"teslamate_urls"`
				} `json:"settings"`
			} `json:"data"`
			Error string `json:"error"`
		}
		readIntegrationResponse(t, router, "/api/v1/globalsettings", &response)
		settings := response.Data.Settings
		if response.Error != "" || settings.ID != 1 || settings.Units.Length != "km" ||
			settings.Units.Temperature != "C" || settings.URLs.BaseURL != "https://teslamate.example" ||
			settings.URLs.GrafanaURL != "https://grafana.example" {
			t.Errorf("unexpected settings response: %+v", response)
		}
	})

	t.Run("missing global settings", func(t *testing.T) {
		if _, err := testDB.Exec("SAVEPOINT missing_settings"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := testDB.Exec("ROLLBACK TO SAVEPOINT missing_settings"); err != nil {
				t.Errorf("restore settings: %v", err)
			}
		})
		if _, err := testDB.Exec("DELETE FROM settings"); err != nil {
			t.Fatal(err)
		}
		var response struct {
			Error string `json:"error"`
		}
		readIntegrationResponse(t, router, "/api/v1/globalsettings", &response)
		if response.Error != "No rows were returned!" {
			t.Errorf("missing settings error = %q", response.Error)
		}
	})

	t.Run("imperial distance and temperature", func(t *testing.T) {
		if _, err := testDB.Exec("SAVEPOINT imperial_units"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := testDB.Exec("ROLLBACK TO SAVEPOINT imperial_units"); err != nil {
				t.Errorf("restore units: %v", err)
			}
		})
		if _, err := testDB.Exec("UPDATE settings SET unit_of_length = 'mi', unit_of_temperature = 'F'"); err != nil {
			t.Fatal(err)
		}
		var drives struct {
			Data struct {
				Drives []struct {
					ID       int `json:"drive_id"`
					Odometer struct {
						Distance float64 `json:"odometer_distance"`
					} `json:"odometer_details"`
				} `json:"drives"`
			} `json:"data"`
			Error string `json:"error"`
		}
		readIntegrationResponse(t, router, "/api/v1/cars/1/drives?minDistance=12&maxDistance=20", &drives)
		if drives.Error != "" || len(drives.Data.Drives) != 1 || drives.Data.Drives[0].ID != 2 {
			t.Fatalf("unexpected filtered drives: %+v", drives)
		}
		if got := drives.Data.Drives[0].Odometer.Distance; math.Abs(got-18.64113577) > 0.00001 {
			t.Errorf("distance = %v miles, want 18.64113577", got)
		}
		var charges struct {
			Data struct {
				Charges []struct {
					ID          int     `json:"charge_id"`
					OutsideTemp float64 `json:"outside_temp_avg"`
				} `json:"charges"`
			} `json:"data"`
			Error string `json:"error"`
		}
		readIntegrationResponse(t, router, "/api/v1/cars/1/charges?location=work", &charges)
		if charges.Error != "" || len(charges.Data.Charges) != 1 ||
			charges.Data.Charges[0].ID != 2 || charges.Data.Charges[0].OutsideTemp != 68 {
			t.Errorf("unexpected converted charges: %+v", charges)
		}
	})
}

func readIntegrationResponse(t *testing.T, router *gin.Engine, path string, response interface{}) {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("%s returned status %d: %s", path, recorder.Code, recorder.Body.String())
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), response); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
}
