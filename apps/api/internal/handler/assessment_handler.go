package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"botop/apps/api/internal/service"
)

type AssessmentHandler struct {
	assessmentService service.AssessmentService
}

func NewAssessmentHandler(assessmentService service.AssessmentService) AssessmentHandler {
	return AssessmentHandler{assessmentService: assessmentService}
}

func (h AssessmentHandler) Start(w http.ResponseWriter, r *http.Request) {
	var req service.StartAssessmentInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	result, err := h.assessmentService.StartAsync(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAssessmentInput) {
			writeJSONError(w, http.StatusBadRequest, "invalid_assessment_input")
			return
		}
		if errors.Is(err, service.ErrLLMNotConfigured) {
			writeJSONError(w, http.StatusBadRequest, "llm_not_configured")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	writeJSON(w, http.StatusAccepted, result)
}

func (h AssessmentHandler) GetProgress(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	result, err := h.assessmentService.GetAssessmentProgress(r.Context(), sessionID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAssessmentInput):
			writeJSONError(w, http.StatusBadRequest, "invalid_assessment_input")
		case errors.Is(err, service.ErrAssessmentNotFound):
			writeJSONError(w, http.StatusNotFound, "assessment_not_found")
		default:
			writeJSONError(w, http.StatusInternalServerError, "internal_error")
		}
		return
	}
	progress := 0
	if result.Total > 0 {
		progress = int(float64(result.Generated) / float64(result.Total) * 100)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sessionId":         result.SessionID,
		"total":             result.Total,
		"minQuestionCount":  result.MinQuestionCount,
		"generated":         result.Generated,
		"progress":          progress,
		"status":            result.Status,
		"error":             result.Error,
		"question":          result.Question,
		"currentDifficulty": result.CurrentDifficulty,
		"stableGroupCount":  result.StableGroupCount,
		"confidence":        result.Confidence,
		"canStopEarly":      result.CanStopEarly,
		"groupLoadStates":   result.GroupLoadStates,
	})
}

func (h AssessmentHandler) SubmitAnswer(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	var req service.SubmitAnswerInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	req.SessionID = sessionID

	result, err := h.assessmentService.Submit(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAssessmentInput):
			writeJSONError(w, http.StatusBadRequest, "invalid_answer_input")
		case errors.Is(err, service.ErrAssessmentGenerating):
			writeJSONError(w, http.StatusConflict, "assessment_generating")
		case errors.Is(err, service.ErrAssessmentGenFailed):
			writeJSONError(w, http.StatusConflict, "assessment_generation_failed")
		case errors.Is(err, service.ErrAssessmentNotFound):
			writeJSONError(w, http.StatusNotFound, "assessment_not_found")
		case errors.Is(err, service.ErrAssessmentCompleted):
			writeJSONError(w, http.StatusConflict, "assessment_completed")
		default:
			writeJSONError(w, http.StatusInternalServerError, "internal_error")
		}
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h AssessmentHandler) GetBaselinesByUserID(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	items, err := h.assessmentService.GetBaselinesByUserID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAssessmentInput) {
			writeJSONError(w, http.StatusBadRequest, "invalid_user_id")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h AssessmentHandler) GetBaselineReportsByUserID(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	items, err := h.assessmentService.GetBaselineReportsByUserID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAssessmentInput) {
			writeJSONError(w, http.StatusBadRequest, "invalid_user_id")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h AssessmentHandler) DeleteBaselineReport(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if err := h.assessmentService.DeleteBaselineReportBySessionID(r.Context(), sessionID); err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAssessmentInput):
			writeJSONError(w, http.StatusBadRequest, "invalid_session_id")
		case errors.Is(err, service.ErrBaselineReportNotFound):
			writeJSONError(w, http.StatusNotFound, "baseline_report_not_found")
		default:
			writeJSONError(w, http.StatusInternalServerError, "internal_error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"deleted":   true,
		"sessionId": sessionID,
	})
}
