package http

import (
	"log/slog"
	"net/http"
	"time"

	"botop/apps/api/internal/handler"
)

func NewRouter(goalHandler handler.GoalHandler, assessmentHandler handler.AssessmentHandler, settingsHandler handler.SettingsHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("POST /api/v1/goals", goalHandler.Create)
	mux.HandleFunc("GET /api/v1/goals", goalHandler.ListByUserID)
	mux.HandleFunc("DELETE /api/v1/goals/{id}", goalHandler.Delete)
	mux.HandleFunc("POST /api/v1/assessments", assessmentHandler.Start)
	mux.HandleFunc("GET /api/v1/assessments/{id}/progress", assessmentHandler.GetProgress)
	mux.HandleFunc("POST /api/v1/assessments/{id}/answers", assessmentHandler.SubmitAnswer)
	mux.HandleFunc("GET /api/v1/baselines/{userId}", assessmentHandler.GetBaselinesByUserID)
	mux.HandleFunc("GET /api/v1/baseline-reports/{userId}", assessmentHandler.GetBaselineReportsByUserID)
	mux.HandleFunc("DELETE /api/v1/baseline-reports/{sessionId}", assessmentHandler.DeleteBaselineReport)
	mux.HandleFunc("GET /api/v1/settings/llm", settingsHandler.GetLLMSettings)
	mux.HandleFunc("GET /api/v1/settings/llm/system", settingsHandler.GetSystemPreset)
	mux.HandleFunc("PUT /api/v1/settings/llm", settingsHandler.PutLLMSettings)
	mux.HandleFunc("POST /api/v1/settings/llm/test", settingsHandler.TestLLMSettings)

	return withCORS(withLogging(mux))
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		
		next.ServeHTTP(wrapped, r)
		
		duration := time.Since(start)
		slog.Info("http request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", wrapped.statusCode),
			slog.Duration("duration", duration),
		)
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
