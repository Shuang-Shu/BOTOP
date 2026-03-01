package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"botop/apps/api/internal/service"
)

type GoalHandler struct {
	goalService service.GoalService
}

func NewGoalHandler(goalService service.GoalService) GoalHandler {
	return GoalHandler{goalService: goalService}
}

func (h GoalHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req service.CreateGoalInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	goal, err := h.goalService.Create(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidGoalInput) {
			writeJSONError(w, http.StatusBadRequest, "invalid_goal_input")
			return
		}

		writeJSONError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	writeJSON(w, http.StatusCreated, goal)
}

func (h GoalHandler) ListByUserID(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("userId")
	goals, err := h.goalService.ListByUserID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidGoalInput) {
			writeJSONError(w, http.StatusBadRequest, "invalid_user_id")
			return
		}

		writeJSONError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": goals})
}

func (h GoalHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	var id int64
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_goal_id")
		return
	}

	if err := h.goalService.Delete(r.Context(), id); err != nil {
		if errors.Is(err, service.ErrInvalidGoalInput) {
			writeJSONError(w, http.StatusBadRequest, "invalid_goal_id")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
