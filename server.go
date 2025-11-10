package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"fidus/models"
	"fidus/telemetry"
)

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	written    int64
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.written += int64(n)
	return n, err
}

// ValidationResponse is the JSON response structure
type ValidationResponse struct {
	Success bool                     `json:"success"`
	Result  *models.ValidationResult `json:"result,omitempty"`
	Error   string                   `json:"error,omitempty"`
}

// HealthResponse is the health check response
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version"`
}

// loggingMiddleware logs HTTP requests to stdout
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap response writer to capture status code
		rw := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK, // default status
			written:        0,
		}

		// Call the next handler
		next.ServeHTTP(rw, r)

		// Log request details to stdout
		duration := time.Since(start)
		timestamp := start.Format("2006-01-02 15:04:05")

		// Format: [timestamp] method path status duration bytes
		fmt.Printf("[%s] %s %s %d %dms %db\n",
			timestamp,
			r.Method,
			r.URL.Path,
			rw.statusCode,
			duration.Milliseconds(),
			rw.written,
		)
	})
}

// StartServer starts the HTTP server
func StartServer(port string) {
	// Wrap handlers with both telemetry and logging middleware
	http.Handle("/health", loggingMiddleware(telemetry.HTTPHandler("health", http.HandlerFunc(healthHandler))))
	http.Handle("/validate", loggingMiddleware(telemetry.HTTPHandler("validate", http.HandlerFunc(validateHandler))))
	http.Handle("/", loggingMiddleware(telemetry.HTTPHandler("root", http.HandlerFunc(rootHandler))))

	addr := ":" + port
	log.Printf("🚀 Starting PDF Validation Microservice on http://0.0.0.0%s\n", addr)
	log.Printf("📋 Endpoints:")
	log.Printf("   GET  /health     - Health check")
	log.Printf("   POST /validate   - Validate PDF (multipart/form-data)")
	log.Printf("   GET  /           - API documentation")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// healthHandler handles GET /health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := HealthResponse{
		Status:  "healthy",
		Service: "PDF Validation Service",
		Version: serviceVersion,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// rootHandler handles GET / - API documentation
func rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	doc := map[string]interface{}{
		"service": "PDF Validation Microservice",
		"version": serviceVersion,
		"endpoints": map[string]interface{}{
			"GET /health": "Health check endpoint",
			"POST /validate": map[string]interface{}{
				"description":  "Validate bank transfer PDF",
				"method":       "POST",
				"content-type": "multipart/form-data",
				"body": map[string]string{
					"file": "PDF file to validate (form field name: 'file')",
				},
				"response": map[string]interface{}{
					"success": "boolean - true if validation succeeded",
					"result": map[string]interface{}{
						"validated": "boolean",
						"method":    "string (bai, bci, bcga, bic, sba, mcx)",
						"data": map[string]string{
							"iban":             "string",
							"amount":           "number",
							"date":             "string (YYYY-MM-DD)",
							"operation_number": "string",
						},
					},
					"error": "string - error message if validation failed",
				},
			},
		},
		"supported_banks": []string{
			"BAI - Banco BAI",
			"BCI - Banco de Comércio e Indústria",
			"BCGA - BCI via SWIFT BCGAAOLU",
			"BIC - Banco BIC",
			"SBA - Standard Bank Angola",
			"MCX - MULTICAIXA Express",
		},
	}
	json.NewEncoder(w).Encode(doc)
}

// validateHandler handles POST /validate
func validateHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	if r.Method != http.MethodPost {
		respondError(w, "Method not allowed. Use POST.", http.StatusMethodNotAllowed)
		recordRequestMetrics(ctx, r, http.StatusMethodNotAllowed, false, start)
		return
	}

	// Parse multipart form (32 MB max)
	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		respondError(w, "Failed to parse multipart form: "+err.Error(), http.StatusBadRequest)
		recordRequestMetrics(ctx, r, http.StatusBadRequest, false, start)
		return
	}

	// Get the file from form data
	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, "Missing or invalid 'file' field in form data", http.StatusBadRequest)
		recordRequestMetrics(ctx, r, http.StatusBadRequest, false, start)
		return
	}
	defer file.Close()

	// Validate file extension
	ext := filepath.Ext(header.Filename)
	if ext != ".pdf" {
		respondError(w, "File must be a PDF (got: "+ext+")", http.StatusBadRequest)
		recordRequestMetrics(ctx, r, http.StatusBadRequest, false, start)
		return
	}

	// Create temporary file
	tempFile, err := os.CreateTemp("", "upload-*.pdf")
	if err != nil {
		respondError(w, "Failed to create temporary file: "+err.Error(), http.StatusInternalServerError)
		recordRequestMetrics(ctx, r, http.StatusInternalServerError, false, start)
		return
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	// Copy uploaded file to temp file
	_, err = io.Copy(tempFile, file)
	tempFile.Close()
	if err != nil {
		respondError(w, "Failed to save uploaded file: "+err.Error(), http.StatusInternalServerError)
		recordRequestMetrics(ctx, r, http.StatusInternalServerError, false, start)
		return
	}

	// Validate the PDF
	result := validateDocumentQuiet(ctx, tempPath)

	// Send response
	respondJSON(w, ValidationResponse{
		Success: result.Validated,
		Result:  &result,
	})
	recordRequestMetrics(ctx, r, http.StatusOK, result.Validated, start)
}

// validateDocumentQuiet validates without printing to console
func validateDocumentQuiet(ctx context.Context, pdfPath string) models.ValidationResult {
	return runValidators(ctx, pdfPath, false)
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

// respondError sends an error response
func respondError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ValidationResponse{
		Success: false,
		Error:   message,
	})
}

func recordRequestMetrics(ctx context.Context, r *http.Request, statusCode int, success bool, start time.Time) {
	if telemetryInstruments == nil {
		return
	}

	attrs := []attribute.KeyValue{
		attribute.String("http.method", r.Method),
		attribute.String("http.route", r.URL.Path),
		attribute.Int("http.status_code", statusCode),
		attribute.Bool("validation.success", success),
	}

	telemetryInstruments.RequestCount.Add(ctx, 1, metric.WithAttributes(attrs...))
	telemetryInstruments.ValidationLatency.Record(
		ctx,
		time.Since(start).Seconds(),
		metric.WithAttributes(attrs...),
	)
}
