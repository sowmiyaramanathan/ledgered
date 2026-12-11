package middlewares

import (
	"log/slog"
	"net/http"
	"time"
)

// statusRecorder wraps http.ResponseWriter to capture the HTTP status code
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader intercepts the status code before passing it to the underlying ResponseWriter
func (rec *statusRecorder) WriteHeader(code int) {
	rec.statusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

// loggingMiddleware logs the URL hit along with the captured status code
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Initialize recorder with 200 OK as default (Go's implicit default if WriteHeader isn't called)
		recorder := &statusRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Pass the custom recorder instead of the raw ResponseWriter
		next.ServeHTTP(recorder, r)

		// Log the URL hit and status code
		slog.Info("URL hit",
			"status", recorder.statusCode,
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr,
			"duration", time.Since(start),
		)
	})
}
