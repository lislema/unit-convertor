package api

import (
	"encoding/json"
	"net/http"

	"unit-convertor/backend/engine"
	"unit-convertor/backend/models"
)

// ConvertHandler handles HTTP POST requests for unit conversion.
// It expects a JSON body matching models.ConversionRequest and returns models.ConversionResponse.
func ConvertHandler(w http.ResponseWriter, r *http.Request) {

	var req models.ConversionRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := engine.Convert(req.From, req.To, req.Value)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := models.ConversionResponse{
		Result: result,
	}

	json.NewEncoder(w).Encode(resp)
}
