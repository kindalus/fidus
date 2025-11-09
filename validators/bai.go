package validators

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"proofs/models"
	"proofs/utils"
)

// BAIValidator validates Banco BAI documents via API
type BAIValidator struct {
	apiURL string
}

// NewBAIValidator creates a new BAI validator
func NewBAIValidator() *BAIValidator {
	return &BAIValidator{
		apiURL: "https://validador.bancobai.ao/api/comprovative",
	}
}

// Name returns the validator name
func (v *BAIValidator) Name() string {
	return "bai"
}

// APIResponse represents the API response structure
type APIResponse struct {
	StatusCode int    `json:"statusCode"`
	Document   string `json:"document"`
}

// Validate validates a BAI PDF
func (v *BAIValidator) Validate(ctx context.Context, pdfPath string) models.ValidationResult {
	// Extract text to find keys
	text, err := utils.ExtractText(pdfPath)
	if err != nil {
		return models.NewErrorResult("bai", "Failed to extract text: "+err.Error())
	}

	// Extract CHAVE (key) and PIN (reference)
	keyRegex := regexp.MustCompile(`CHAVE[:\s]+(\w+)`)
	pinRegex := regexp.MustCompile(`PIN[:\s]+(\w+)`)

	keyMatch := keyRegex.FindStringSubmatch(text)
	pinMatch := pinRegex.FindStringSubmatch(text)

	if keyMatch == nil || pinMatch == nil {
		return models.NewErrorResult("bai", "Could not find CHAVE or PIN in document text")
	}

	key := strings.TrimSpace(keyMatch[1])
	pin := strings.TrimSpace(pinMatch[1])

	// Encode keys
	encodedKey := base64.StdEncoding.EncodeToString([]byte(key))
	encodedPin := base64.StdEncoding.EncodeToString([]byte(pin))

	// Build API URL
	url := fmt.Sprintf("%s?reference=%s&key=%s", v.apiURL, encodedPin, encodedKey)

	// Call API
	client := &http.Client{
		Timeout:   15 * time.Second,
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return models.NewErrorResult("bai", "Failed to create API request: "+err.Error())
	}

	resp, err := client.Do(req)
	if err != nil {
		return models.NewErrorResult("bai", "API request failed: "+err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return models.NewErrorResult("bai", "Failed to read API response: "+err.Error())
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return models.NewErrorResult("bai", "Failed to parse API response: "+err.Error())
	}

	if apiResp.StatusCode != 200 || apiResp.Document == "" {
		return models.NewErrorResult("bai", "API returned non-OK status or missing document field")
	}

	// Download the final document
	docReq, err := http.NewRequestWithContext(ctx, http.MethodGet, apiResp.Document, nil)
	if err != nil {
		return models.NewErrorResult("bai", "Failed to create document download request: "+err.Error())
	}

	docResp, err := client.Do(docReq)
	if err != nil {
		return models.NewErrorResult("bai", "Failed to download validated document: "+err.Error())
	}
	defer docResp.Body.Close()

	docBody, err := io.ReadAll(docResp.Body)
	if err != nil {
		return models.NewErrorResult("bai", "Failed to read validated document: "+err.Error())
	}

	// Save downloaded PDF to temporary file
	tmpFile, err := os.CreateTemp("", "bai-validated-*.pdf")
	if err != nil {
		return models.NewErrorResult("bai", "Failed to create temp file: "+err.Error())
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.Write(docBody); err != nil {
		tmpFile.Close()
		return models.NewErrorResult("bai", "Failed to write temp PDF: "+err.Error())
	}
	tmpFile.Close()

	// Extract text from validated PDF document
	docText, err := utils.ExtractText(tmpPath)
	if err != nil {
		return models.NewErrorResult("bai", "Failed to extract text from validated document: "+err.Error())
	}

	// Extract IBAN
	ibanRegex := regexp.MustCompile(`Conta\s*/\s*IBAN[:\s]*([AO\s0-9]+)`)
	ibanMatch := ibanRegex.FindStringSubmatch(docText)

	// Extract Amount
	amountRegex := regexp.MustCompile(`Montante[:\s]+(Kz\s*[\d\s,]+)`)
	amountMatch := amountRegex.FindStringSubmatch(docText)

	// Extract Date
	dateRegex := regexp.MustCompile(`Data[:\s]+(\d{2}/\d{2}/\d{4})`)
	dateMatch := dateRegex.FindStringSubmatch(docText)

	// Extract Operation Number
	opRegex := regexp.MustCompile(`Número de Operação[:\s]+(\d+)`)
	opMatch := opRegex.FindStringSubmatch(docText)

	if ibanMatch == nil || amountMatch == nil || dateMatch == nil {
		return models.NewErrorResult("bai", "Could not extract required fields from validated document")
	}

	// Clean IBAN
	iban := strings.ReplaceAll(ibanMatch[1], " ", "")
	iban = strings.ReplaceAll(iban, ".", "")
	iban = strings.TrimSpace(iban)

	// Parse amount
	amount, err := utils.ParseAmount(amountMatch[1])
	if err != nil {
		return models.NewErrorResult("bai", "Failed to parse amount: "+err.Error())
	}

	// Parse date
	dateStr, err := utils.ParseDate(dateMatch[1])
	if err != nil {
		return models.NewErrorResult("bai", "Failed to parse date: "+err.Error())
	}

	// Get operation number
	opNumber := ""
	if opMatch != nil && len(opMatch) > 1 {
		opNumber = opMatch[1]
	}

	return models.NewSuccessResult("bai", &models.TransactionData{
		IBAN:            iban,
		Amount:          amount,
		Date:            dateStr,
		OperationNumber: opNumber,
	})
}
