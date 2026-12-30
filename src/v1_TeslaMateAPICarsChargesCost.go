package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

const (
	// chargeCostLimit is the lowest value that no longer fits the numeric(14,2) cost column once rounded to 2 decimals
	chargeCostLimit = 999999999999.995
	// pgNumericValueOutOfRange is the postgres error code for a value that doesn't fit the column
	pgNumericValueOutOfRange = "22003"
)

// TeslaMateAPICarsChargesCostV1 func
func TeslaMateAPICarsChargesCostV1(c *gin.Context) {

	// check if editing of charge cost is enabled.. if not we need to abort
	if !getEnvAsBool("ENABLE_CHARGE_COST_EDIT", false) {
		log.Println("[warning] TeslaMateAPICarsChargesCostV1 ENABLE_CHARGE_COST_EDIT is not true.. returning 403 forbidden.")
		TeslaMateAPIHandleOtherResponse(c, http.StatusForbidden, "TeslaMateAPICarsChargesCostV1", gin.H{"error": "You are not allowed to edit charge cost"})
		return
	}

	// authentication for the endpoint
	validToken, errorMessage := validateAuthToken(c)
	if !validToken {
		TeslaMateAPIHandleOtherResponse(c, http.StatusUnauthorized, "TeslaMateAPICarsChargesCostV1", gin.H{"error": errorMessage})
		return
	}

	// getting CarID and ChargeID params from URL, bounded by their column types (smallint and integer)
	CarID, err := strconv.ParseInt(c.Param("CarID"), 10, 16)
	if err != nil || CarID <= 0 {
		TeslaMateAPIHandleOtherResponse(c, http.StatusBadRequest, "TeslaMateAPICarsChargesCostV1", gin.H{"error": "CarID invalid"})
		return
	}
	ChargeID, err := strconv.ParseInt(c.Param("ChargeID"), 10, 32)
	if err != nil || ChargeID <= 0 {
		TeslaMateAPIHandleOtherResponse(c, http.StatusBadRequest, "TeslaMateAPICarsChargesCostV1", gin.H{"error": "ChargeID invalid"})
		return
	}

	// getting cost from request body, RawMessage tells a missing key (nil) apart from an explicit null
	var body struct {
		Cost json.RawMessage `json:"cost"`
	}
	reqBody, err := io.ReadAll(c.Request.Body)
	if err == nil {
		err = json.Unmarshal(reqBody, &body)
	}
	if err != nil {
		TeslaMateAPIHandleOtherResponse(c, http.StatusBadRequest, "TeslaMateAPICarsChargesCostV1", gin.H{"error": "request body invalid"})
		return
	}
	if body.Cost == nil {
		TeslaMateAPIHandleOtherResponse(c, http.StatusBadRequest, "TeslaMateAPICarsChargesCostV1", gin.H{"error": "cost is required"})
		return
	}
	var newCost *float64
	if err := json.Unmarshal(body.Cost, &newCost); err != nil {
		TeslaMateAPIHandleOtherResponse(c, http.StatusBadRequest, "TeslaMateAPICarsChargesCostV1", gin.H{"error": "cost must be a number or null"})
		return
	}
	if newCost != nil && (*newCost < 0 || *newCost >= chargeCostLimit) {
		TeslaMateAPIHandleOtherResponse(c, http.StatusBadRequest, "TeslaMateAPICarsChargesCostV1", gin.H{"error": "cost must be between 0 and 999999999999.99"})
		return
	}

	// updating cost in database (rounded to 2 decimals by the column type), TeslaMate
	// calculates the cost itself when a charge ends so only finished charges are updated
	query := `
		UPDATE charging_processes
		SET cost = $1
		WHERE id = $2 AND car_id = $3 AND end_date IS NOT NULL
		RETURNING cost;`
	var storedCost sql.NullFloat64
	err = db.QueryRow(query, newCost, ChargeID, CarID).Scan(&storedCost)
	if errors.Is(err, sql.ErrNoRows) {
		TeslaMateAPIHandleOtherResponse(c, http.StatusNotFound, "TeslaMateAPICarsChargesCostV1", gin.H{"error": "No finished charge found."})
		return
	}
	// older TeslaMate versions have a smaller cost column, numeric(6,2)
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == pgNumericValueOutOfRange {
		TeslaMateAPIHandleOtherResponse(c, http.StatusBadRequest, "TeslaMateAPICarsChargesCostV1", gin.H{"error": "cost is too large for the TeslaMate database"})
		return
	}
	if err != nil {
		log.Println("[error] TeslaMateAPICarsChargesCostV1 unable to update charge cost:", err)
		TeslaMateAPIHandleOtherResponse(c, http.StatusInternalServerError, "TeslaMateAPICarsChargesCostV1", gin.H{"error": "Unable to update charge cost."})
		return
	}

	// creating structs for /cars/<CarID>/charges/<ChargeID>/cost
	// Charge struct - child of Data
	type Charge struct {
		ChargeID  int64   `json:"charge_id"`   // int
		Cost      float64 `json:"cost"`        // float64 (0 if not set, like the other charges endpoints)
		CostIsSet bool    `json:"cost_is_set"` // bool
	}
	// Data struct - child of JSONData
	type Data struct {
		Charge Charge `json:"charge"`
	}
	// JSONData struct - main
	type JSONData struct {
		Data Data `json:"data"`
	}

	// return jsonData
	TeslaMateAPIHandleSuccessResponse(c, "TeslaMateAPICarsChargesCostV1", JSONData{
		Data{
			Charge: Charge{
				ChargeID:  ChargeID,
				Cost:      storedCost.Float64,
				CostIsSet: storedCost.Valid,
			},
		},
	})
}
