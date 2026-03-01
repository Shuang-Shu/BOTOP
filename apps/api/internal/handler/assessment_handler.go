package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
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
		slog.Error("failed to decode assessment start request", slog.String("error", err.Error()))
		writeJSONError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	result, err := h.assessmentService.StartAsync(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAssessmentInput) {
			slog.Warn("invalid assessment input", slog.String("user_id", req.UserID), slog.String("domain", req.Domain))
			writeJSONError(w, http.StatusBadRequest, "invalid_assessment_input")
			return
		}
		if errors.Is(err, service.ErrLLMNotConfigured) {
			slog.Warn("llm not configured", slog.String("user_id", req.UserID))
			writeJSONError(w, http.StatusBadRequest, "llm_not_configured")
			return
		}
		slog.Error("failed to start assessment", slog.String("error", err.Error()), slog.String("user_id", req.UserID))
		writeJSONError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	slog.Info("assessment started", slog.String("session_id", result.SessionID), slog.String("user_id", req.UserID))
	writeJSON(w, http.StatusAccepted, result)
}

func (h AssessmentHandler) GetProgress(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	result, err := h.assessmentService.GetAssessmentProgress(r.Context(), sessionID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAssessmentInput):
			slog.Warn("invalid session id for progress", slog.String("session_id", sessionID))
			writeJSONError(w, http.StatusBadRequest, "invalid_assessment_input")
		case errors.Is(err, service.ErrAssessmentNotFound):
			slog.Warn("assessment not found", slog.String("session_id", sessionID))
			writeJSONError(w, http.StatusNotFound, "assessment_not_found")
		default:
			slog.Error("failed to get assessment progress", slog.String("error", err.Error()), slog.String("session_id", sessionID))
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
		slog.Error("failed to decode submit answer request", slog.String("error", err.Error()), slog.String("session_id", sessionID))
		writeJSONError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	req.SessionID = sessionID

	result, err := h.assessmentService.Submit(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAssessmentInput):
			slog.Warn("invalid answer input", slog.String("session_id", sessionID))
			writeJSONError(w, http.StatusBadRequest, "invalid_answer_input")
		case errors.Is(err, service.ErrAssessmentGenerating):
			slog.Warn("assessment still generating", slog.String("session_id", sessionID))
			writeJSONError(w, http.StatusConflict, "assessment_generating")
		case errors.Is(err, service.ErrAssessmentGenFailed):
			slog.Error("assessment generation failed", slog.String("session_id", sessionID))
			writeJSONError(w, http.StatusConflict, "assessment_generation_failed")
		case errors.Is(err, service.ErrAssessmentNotFound):
			slog.Warn("assessment not found for submit", slog.String("session_id", sessionID))
			writeJSONError(w, http.StatusNotFound, "assessment_not_found")
		case errors.Is(err, service.ErrAssessmentCompleted):
			slog.Warn("assessment already completed", slog.String("session_id", sessionID))
			writeJSONError(w, http.StatusConflict, "assessment_completed")
		default:
			slog.Error("failed to submit answer", slog.String("error", err.Error()), slog.String("session_id", sessionID))
			writeJSONError(w, http.StatusInternalServerError, "internal_error")
		}
		return
	}

	slog.Info("answer submitted", slog.String("session_id", sessionID), slog.String("question_id", req.QuestionID), slog.Bool("completed", result.Completed))
	writeJSON(w, http.StatusOK, result)
}

func (h AssessmentHandler) GetBaselinesByUserID(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	items, err := h.assessmentService.GetBaselinesByUserID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAssessmentInput) {
			slog.Warn("invalid user id for baselines", slog.String("user_id", userID))
			writeJSONError(w, http.StatusBadRequest, "invalid_user_id")
			return
		}
		slog.Error("failed to get baselines", slog.String("error", err.Error()), slog.String("user_id", userID))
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
			slog.Warn("invalid user id for baseline reports", slog.String("user_id", userID))
			writeJSONError(w, http.StatusBadRequest, "invalid_user_id")
			return
		}
		slog.Error("failed to get baseline reports", slog.String("error", err.Error()), slog.String("user_id", userID))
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
