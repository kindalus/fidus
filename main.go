package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"proofs/models"
	"proofs/telemetry"
	"proofs/validators"
)

const (
	serviceName    = "proofs"
	serviceVersion = "1.0.0"
)

var telemetryInstruments *telemetry.Instruments

func main() {
	ctx := context.Background()

	inst, shutdown, err := telemetry.Setup(ctx, serviceName, serviceVersion)
	if err != nil {
		log.Fatalf("failed to configure telemetry: %v", err)
	}
	telemetryInstruments = inst
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdown(shutdownCtx); err != nil {
			log.Printf("telemetry shutdown error: %v", err)
		}
	}()

	// Define flags
	serverMode := flag.Bool("server", false, "Run as HTTP server")
	port := flag.String("port", "8080", "Server port (only used with --server)")
	flag.Parse()

	// Server mode
	if *serverMode {
		StartServer(*port)
		return
	}

	// CLI mode
	if flag.NArg() < 1 {
		printUsage()
		os.Exit(1)
	}

	pdfPath := flag.Arg(0)

	// Check if file exists
	if _, err := os.Stat(pdfPath); os.IsNotExist(err) {
		fmt.Printf("ERROR: File not found: %s\n", pdfPath)
		os.Exit(1)
	}

	// Validate the document
	result := validateDocument(ctx, pdfPath)

	// Display results
	fmt.Println()
	fmt.Println(strings.Repeat("=", 70))

	if result.Validated {
		fmt.Println("VALIDATION SUCCESSFUL")
		fmt.Println(strings.Repeat("=", 70))
		fmt.Printf("Method: %s\n", strings.ToUpper(result.Method))
		fmt.Printf("IBAN: %s\n", result.Data.IBAN)
		fmt.Printf("Amount: %.2f Kz\n", result.Data.Amount)
		fmt.Printf("Date: %s\n", result.Data.Date)
		fmt.Printf("Operation Number: %s\n", result.Data.OperationNumber)
		fmt.Println(strings.Repeat("=", 70))
		os.Exit(0)
	} else {
		fmt.Println("VALIDATION FAILED")
		fmt.Println(strings.Repeat("=", 70))
		fmt.Printf("Error: %s\n", result.Error)
		fmt.Println(strings.Repeat("=", 70))
		os.Exit(1)
	}
}

func validateDocument(ctx context.Context, pdfPath string) models.ValidationResult {
	fmt.Printf("--- Starting Validation for %s ---\n\n", pdfPath)

	result := runValidators(ctx, pdfPath, true)

	if result.Validated {
		displayName := getDisplayName(result.Method)
		fmt.Printf("✓ %s validation successful!\n", displayName)
	} else {
		fmt.Printf("✗ All validation methods failed: %s\n\n", result.Error)
	}

	return result
}

func runValidators(ctx context.Context, pdfPath string, verbose bool) models.ValidationResult {
	tracer := telemetry.Tracer()
	start := time.Now()

	ctx, span := tracer.Start(ctx, "validation.pipeline")
	defer span.End()

	// Create all validators
	// Note: BAI is last because it makes a network request
	allValidators := []validators.Validator{
		validators.NewBCIValidator(),
		validators.NewBCGAValidator(),
		validators.NewBICValidator(),
		validators.NewSBAValidator(),
		validators.NewMCXValidator(),
		validators.NewBAIValidator(), // Last - requires network call
	}

	for _, validator := range allValidators {
		name := validator.Name()
		displayName := getDisplayName(name)

		if verbose {
			fmt.Printf("Attempting %s validation...\n", displayName)
		}

		vCtx, vSpan := tracer.Start(ctx, "validator."+name)
		vSpan.SetAttributes(attribute.String("validator.name", name))

		result := validator.Validate(vCtx, pdfPath)

		if result.Validated {
			vSpan.SetAttributes(attribute.Bool("validation.success", true))
			vSpan.End()
			recordValidationDuration(ctx, time.Since(start), result.Method, true)
			return result
		}

		if result.Error != "" {
			vSpan.RecordError(errors.New(result.Error))
			vSpan.SetAttributes(attribute.String("validation.error", result.Error))
		}

		vSpan.SetAttributes(attribute.Bool("validation.success", false))
		vSpan.End()

		if verbose {
			fmt.Printf("✗ %s validation failed: %s\n\n", displayName, result.Error)
		}
	}

	// All methods failed
	span.SetAttributes(attribute.Bool("validation.success", false))
	recordValidationDuration(ctx, time.Since(start), "none", false)
	return models.NewErrorResult("none", "All validation methods failed")
}

func recordValidationDuration(ctx context.Context, duration time.Duration, method string, success bool) {
	if telemetryInstruments == nil {
		return
	}

	attrs := []attribute.KeyValue{
		attribute.String("method", method),
		attribute.Bool("success", success),
	}

	telemetryInstruments.ValidationDuration.Record(
		ctx,
		duration.Seconds(),
		metric.WithAttributes(attrs...),
	)
}

func getDisplayName(method string) string {
	names := map[string]string{
		"bai":  "BAI",
		"bci":  "BCI",
		"bcga": "BCGA",
		"bic":  "Banco BIC",
		"sba":  "Standard Bank Angola",
		"mcx":  "MULTICAIXA Express",
	}

	if name, ok := names[method]; ok {
		return name
	}
	return method
}

func printUsage() {
	fmt.Println("PDF Bank Transfer Validation Tool")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  CLI mode:    proofs <pdf_file_path>")
	fmt.Println("  Server mode: proofs --server [--port 8080]")
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  --server     Run as HTTP microservice")
	fmt.Println("  --port       Server port (default: 8080)")
	fmt.Println()
	fmt.Println("Supported Banks:")
	fmt.Println("  - Banco BAI (via API validation)")
	fmt.Println("  - BCI - Banco de Comércio e Indústria (mPDF + encryption check)")
	fmt.Println("  - BCGA - BCI via SWIFT BCGAAOLU (mPDF + date matching)")
	fmt.Println("  - Banco BIC (JasperReports/iText metadata validation)")
	fmt.Println("  - Standard Bank de Angola (Lasernet metadata validation)")
	fmt.Println("  - MULTICAIXA Express (digital signature validation)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  proofs document.pdf              # Validate a PDF file")
	fmt.Println("  proofs --server                  # Start HTTP server on port 8080")
	fmt.Println("  proofs --server --port 3000      # Start HTTP server on port 3000")
}
