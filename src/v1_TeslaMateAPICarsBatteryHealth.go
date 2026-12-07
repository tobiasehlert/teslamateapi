package main

import (
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// TeslaMateAPICarsBatteryHealthV1 func
func TeslaMateAPICarsBatteryHealthV1(c *gin.Context) {
	var CarsBatteryHealthError1 = "Unable to load battery health data."
	CarID := convertStringToInteger(c.Param("CarID"))

	// creating structs for /cars/<CarID>/battery-health
	// Car struct - child of Data
	type Car struct {
		CarID   int        `json:"car_id"`   // smallint
		CarName NullString `json:"car_name"` // text (nullable)
	}
	// BatteryHealth struct - child of Data
	type BatteryHealth struct {
		MaxRange                float64 `json:"max_range"`                 // float64
		CurrentRange            float64 `json:"current_range"`             // float64
		MaxCapacity             float64 `json:"max_capacity"`              // float64
		CurrentCapacity         float64 `json:"current_capacity"`          // float64
		RatedEfficiency         float64 `json:"rated_efficiency"`          // float64
		BatteryHealthPercentage float64 `json:"battery_health_percentage"` // float64
	}
	// TeslaMateUnits struct - child of Data
	type TeslaMateUnits struct {
		UnitsLength      string `json:"unit_of_length"`      // string
		UnitsTemperature string `json:"unit_of_temperature"` // string
	}
	// Data struct - child of JSONData
	type Data struct {
		Car            Car            `json:"car"`
		BatteryHealth  BatteryHealth  `json:"battery_health"`
		TeslaMateUnits TeslaMateUnits `json:"units"`
	}
	// JSONData struct - main
	type JSONData struct {
		Data Data `json:"data"`
	}

	// creating required vars
	var (
		CarName                       NullString
		Efficiency                    float64
		MaxRangeRated                 float64
		MaxRangeIdeal                 float64
		CurrentRangeRated             float64
		CurrentRangeIdeal             float64
		MaxCapacity                   float64
		CurrentCapacity               float64
		PreferredRange                string
		UnitsLength, UnitsTemperature string
	)

	query := `
	WITH Aux AS MATERIALIZED (
		SELECT 
			car_id,
			COALESCE(derived_efficiency, car_efficiency) AS efficiency
		FROM (
			SELECT
				ROUND((charge_energy_added / NULLIF(end_rated_range_km - start_rated_range_km, 0))::numeric, 3) * 100 AS derived_efficiency,
				COUNT(*) as count,
				cars.id as car_id,
				cars.efficiency * 100 AS car_efficiency
			FROM cars
				LEFT JOIN charging_processes ON
					cars.id = charging_processes.car_id 
					AND duration_min > 10
					AND end_battery_level <= 95
					AND start_rated_range_km IS NOT NULL
					AND end_rated_range_km IS NOT NULL
					AND charge_energy_added > 0
			WHERE cars.id = $1
			GROUP BY 1, 3, 4
			ORDER BY 2 DESC
			LIMIT 1
		) AS Efficiency
	),
	CarCP AS MATERIALIZED (
		SELECT
			cp.id,
			cp.end_date,
			aux.efficiency,
			(cp.end_date IS NOT NULL AND cp.charge_energy_added >= aux.efficiency) AS eligible
		FROM charging_processes cp
			LEFT JOIN aux ON cp.car_id = aux.car_id
		WHERE cp.car_id = $1
	),
	CarCharges AS MATERIALIZED (
		SELECT
			cp.id AS cp_id,
			cp.end_date,
			cp.efficiency,
			cp.eligible,
			c.date,
			c.usable_battery_level,
			c.rated_battery_range_km,
			c.ideal_battery_range_km
		FROM CarCP cp
			INNER JOIN charges c ON c.charging_process_id = cp.id
	),
	CurrentCapacity AS (
		SELECT
			AVG(Capacity) AS Capacity
		FROM (
			SELECT
				rated_battery_range_km * efficiency / usable_battery_level AS Capacity
			FROM CarCharges
			WHERE
				eligible
				AND usable_battery_level > 0
			ORDER BY end_date DESC, date DESC
			LIMIT 100
		) AS lastCharges
	),
	MaxCapacity AS (
		SELECT
			MAX(cc.rated_battery_range_km * cc.efficiency / cc.usable_battery_level) AS Capacity
		FROM CarCharges cc
			INNER JOIN (
				SELECT
					cp_id,
					MAX(date) AS max_date
				FROM CarCharges
				WHERE eligible AND usable_battery_level > 0
				GROUP BY cp_id
			) g ON cc.cp_id = g.cp_id AND cc.date = g.max_date
		WHERE cc.eligible
	),
	CurrentRanges AS (
		SELECT
			(range * 100.0 / usable_battery_level) AS rated_range,
			(ideal_range * 100.0 / usable_battery_level) AS ideal_range
		FROM (
			(
				SELECT
					date,
					rated_battery_range_km AS range,
					ideal_battery_range_km AS ideal_range,
					usable_battery_level AS usable_battery_level
				FROM positions
				WHERE
					car_id = $1
					AND ideal_battery_range_km IS NOT NULL
					AND usable_battery_level > 0 
				ORDER BY date DESC
				LIMIT 1
			)
			UNION ALL
			(
				SELECT date,
					rated_battery_range_km AS range,
					ideal_battery_range_km AS ideal_range,
					usable_battery_level as usable_battery_level
				FROM charges c
					INNER JOIN charging_processes p ON p.id = c.charging_process_id
				WHERE
					p.car_id = $1
					AND usable_battery_level > 0
				ORDER BY date DESC
				LIMIT 1
			)
		) AS data
		ORDER BY date DESC
		LIMIT 1
	),
	MaxRanges AS (
		SELECT
			CASE WHEN bool_or(rated_range IS NULL) THEN NULL ELSE max(rated_range) END AS rated_range,
			CASE WHEN bool_or(ideal_range IS NULL) THEN NULL ELSE max(ideal_range) END AS ideal_range
		FROM (
			SELECT
				CASE
					WHEN sum(usable_battery_level) = 0 THEN sum(rated_battery_range_km) * 100
					ELSE sum(rated_battery_range_km) / sum(usable_battery_level) * 100
				END AS rated_range,
				CASE
					WHEN sum(usable_battery_level) = 0 THEN sum(ideal_battery_range_km) * 100
					ELSE sum(ideal_battery_range_km) / sum(usable_battery_level) * 100
				END AS ideal_range
			FROM CarCharges
			WHERE usable_battery_level IS NOT NULL
			GROUP BY date::date
		) AS data
	)
	SELECT
		COALESCE(MaxRanges.rated_range, 0) as max_range_rated,
		COALESCE(MaxRanges.ideal_range, 0) as max_range_ideal,
		COALESCE(CurrentRanges.rated_range, 0) as current_range_rated,
		COALESCE(CurrentRanges.ideal_range, 0) as current_range_ideal,
		COALESCE(MaxCapacity.Capacity, 0) as max_capacity,
		COALESCE(CurrentCapacity.Capacity, 0) as current_capacity,
		COALESCE(aux.efficiency, 0) as efficiency,
		(SELECT preferred_range FROM settings LIMIT 1) as preferred_range,
		(SELECT unit_of_length FROM settings LIMIT 1) as unit_of_length,
		(SELECT unit_of_temperature FROM settings LIMIT 1) as unit_of_temperature,
		cars.name
	FROM cars
		LEFT JOIN MaxRanges ON true
		LEFT JOIN CurrentRanges ON true
		LEFT JOIN Aux ON cars.id = aux.car_id
		LEFT JOIN MaxCapacity ON true
		LEFT JOIN CurrentCapacity ON true
	WHERE cars.id = $1;`

	// execute query
	err := db.QueryRow(query, CarID).Scan(
		&MaxRangeRated,
		&MaxRangeIdeal,
		&CurrentRangeRated,
		&CurrentRangeIdeal,
		&MaxCapacity,
		&CurrentCapacity,
		&Efficiency,
		&PreferredRange,
		&UnitsLength,
		&UnitsTemperature,
		&CarName,
	)

	// checking for errors in query
	if err != nil {
		TeslaMateAPIHandleErrorResponse(c, "TeslaMateAPICarsBatteryHealthV1", CarsBatteryHealthError1, err.Error())
		return
	}

	// Create battery health object
	batteryHealth := BatteryHealth{
		CurrentCapacity:         CurrentCapacity,
		MaxCapacity:             MaxCapacity,
		RatedEfficiency:         Efficiency,
		BatteryHealthPercentage: 0,
	}

	// Select the correct range based on preferred_range setting
	if PreferredRange == "ideal" {
		batteryHealth.MaxRange = MaxRangeIdeal
		batteryHealth.CurrentRange = CurrentRangeIdeal
	} else {
		batteryHealth.MaxRange = MaxRangeRated
		batteryHealth.CurrentRange = CurrentRangeRated
	}

	// Calculate battery health percentage
	if MaxCapacity > 0 {
		batteryHealth.BatteryHealthPercentage = (CurrentCapacity / MaxCapacity) * 100
	}

	// converting values based on settings UnitsLength
	if UnitsLength == "mi" {
		batteryHealth.MaxRange = kilometersToMiles(batteryHealth.MaxRange)
		batteryHealth.CurrentRange = kilometersToMiles(batteryHealth.CurrentRange)
	}

	jsonData := JSONData{
		Data{
			Car: Car{
				CarID:   CarID,
				CarName: CarName,
			},
			BatteryHealth: batteryHealth,
			TeslaMateUnits: TeslaMateUnits{
				UnitsLength:      UnitsLength,
				UnitsTemperature: UnitsTemperature,
			},
		},
	}

	TeslaMateAPIHandleSuccessResponse(c, "TeslaMateAPICarsBatteryHealthV1", jsonData)
}
