package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"botop/apps/api/internal/domain"
	"botop/apps/api/internal/service"
)

type SettingsHandler struct {
	service service.SettingsService
}

func NewSettingsHandler(s service.SettingsService) SettingsHandler {
	return SettingsHandler{service: s}
}

func (h SettingsHandler) GetLLMSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.service.GetLLMSettings(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

func (h SettingsHandler) PutLLMSettings(w http.ResponseWriter, r *http.Request) {
	var req domain.LLMSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	settings, err := h.service.UpsertLLMSettings(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidSettingsInput) {
			writeJSONError(w, http.StatusBadRequest, "invalid_settings_input")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	writeJSON(w, http.StatusOK, settings)
}

func (h SettingsHandler) TestLLMSettings(w http.ResponseWriter, r *http.Request) {
	var req domain.LLMSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	if err := h.service.TestLLMSettings(r.Context(), req); err != nil {
		if errors.Is(err, service.ErrInvalidSettingsInput) {
			writeJSONError(w, http.StatusBadRequest, "invalid_settings_input")
			return
		}
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": "connection_ok",
	})
}

func (h SettingsHandler) GetSystemPreset(w http.ResponseWriter, r *http.Request) {
	provider := domain.LLMProvider(r.URL.Query().Get("provider"))
	settings, err := h.service.GetSystemPreset(r.Context(), provider)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_settings_input")
		return
	}
	writeJSON(w, http.StatusOK, settings)
}
