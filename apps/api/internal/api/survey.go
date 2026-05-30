package api

import (
	"encoding/json"
	"net/http"
)

// SurveyResponse is the payload from the frontend survey flow.
// Each field is an index into the step's options array.
type SurveyResponse struct {
	ExtractType int `json:"extractType"`
	UseCase     int `json:"useCase"`
	PriceRange  int `json:"priceRange"`
	CarrierOil  int `json:"carrierOil"`
}

// SubmitSurvey handles POST /api/survey/response
// Increments aggregate counters — no PII stored.
func (h *Handler) SubmitSurvey(w http.ResponseWriter, r *http.Request) {
	var resp SurveyResponse
	if err := json.NewDecoder(r.Body).Decode(&resp); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}

	// TODO: use sqlc to INCREMENT survey_counts rows
	// Each submission is 4 counter increments, nothing else.
	_ = resp

	JSON(w, http.StatusOK, map[string]string{"status": "recorded"})
}

// GetSurveyResults handles GET /api/survey/results
func (h *Handler) GetSurveyResults(w http.ResponseWriter, r *http.Request) {
	// TODO: SELECT step_key, option_index, option_text, count FROM survey_counts
	JSON(w, http.StatusOK, map[string]any{
		"results":        map[string]any{},
		"total_responses": 0,
	})
}
