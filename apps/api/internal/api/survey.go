package api

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5"
)

// SurveyResponse is the payload from the frontend survey flow.
// Each field is an index into the step's options array.
type SurveyResponse struct {
	ExtractType int `json:"extractType"`
	UseCase     int `json:"useCase"`
	PriceRange  int `json:"priceRange"`
	CarrierOil  int `json:"carrierOil"`
}

// surveyBounds defines the valid [0, max] option index for each step.
// Mirrors the seeded rows in migration 012_survey.sql.
var surveyBounds = map[string]int{
	"extractType": 3,
	"useCase":     5,
	"priceRange":  3,
	"carrierOil":  4,
}

// SubmitSurvey handles POST /api/survey/response
// Increments aggregate counters — no PII stored.
func (h *Handler) SubmitSurvey(w http.ResponseWriter, r *http.Request) {
	var resp SurveyResponse
	if err := json.NewDecoder(r.Body).Decode(&resp); err != nil {
		Error(w, http.StatusBadRequest, "invalid payload")
		return
	}

	// Validate every index is in range before touching the DB.
	choices := []struct {
		step string
		idx  int
	}{
		{"extractType", resp.ExtractType},
		{"useCase", resp.UseCase},
		{"priceRange", resp.PriceRange},
		{"carrierOil", resp.CarrierOil},
	}
	for _, c := range choices {
		if c.idx < 0 || c.idx > surveyBounds[c.step] {
			Error(w, http.StatusBadRequest, "option index out of range for "+c.step)
			return
		}
	}

	// One transaction, four counter increments. Nothing else is recorded.
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not record response")
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck

	for _, c := range choices {
		if _, err := tx.Exec(r.Context(),
			`UPDATE survey_counts SET count = count + 1 WHERE step_key = $1 AND option_index = $2`,
			c.step, c.idx,
		); err != nil {
			Error(w, http.StatusInternalServerError, "could not record response")
			return
		}
	}

	if err := tx.Commit(r.Context()); err != nil {
		Error(w, http.StatusInternalServerError, "could not record response")
		return
	}

	JSON(w, http.StatusOK, map[string]string{"status": "recorded"})
}

// GetSurveyResults handles GET /api/survey/results
func (h *Handler) GetSurveyResults(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT step_key, option_index, option_text, count
		FROM survey_counts
		ORDER BY step_key, option_index`)
	if err != nil {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}
	defer rows.Close()

	type option struct {
		Option string `json:"option"`
		Count  int64  `json:"count"`
	}

	results := map[string][]option{}
	var totalResponses int64
	for rows.Next() {
		var stepKey, optionText string
		var optionIndex int
		var count int64
		if err := rows.Scan(&stepKey, &optionIndex, &optionText, &count); err != nil {
			continue
		}
		results[stepKey] = append(results[stepKey], option{Option: optionText, Count: count})
		// Each submission increments exactly one row per step, so summing a single
		// step's counts gives the total number of responses.
		if stepKey == "extractType" {
			totalResponses += count
		}
	}
	if err := rows.Err(); err != nil && err != pgx.ErrNoRows {
		Error(w, http.StatusInternalServerError, "query failed")
		return
	}

	JSON(w, http.StatusOK, map[string]any{
		"results":         results,
		"total_responses": totalResponses,
	})
}
