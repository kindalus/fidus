package validators

import (
	"context"
	"regexp"
	"strings"

	"fidus/models"
	"fidus/utils"
)

// SBAValidator validates Standard Bank Angola documents
type SBAValidator struct{}

// NewSBAValidator creates a new Standard Bank Angola validator
func NewSBAValidator() *SBAValidator {
	return &SBAValidator{}
}

// Name returns the validator name
func (v *SBAValidator) Name() string {
	return "sba"
}

// Validate validates a Standard Bank Angola PDF
func (v *SBAValidator) Validate(ctx context.Context, pdfPath string) models.ValidationResult {
	// Check metadata
	metadata, err := utils.GetMetadata(pdfPath)
	if err != nil {
		return models.NewErrorResult("sba", "Failed to read metadata: "+err.Error())
	}

	// Validate creator (should be Lasernet)
	creator := metadata["Creator"]
	if !strings.Contains(creator, "Lasernet") {
		return models.NewErrorResult("sba", "Invalid creator: expected Lasernet, got '"+creator+"'")
	}

	// Validate producer (should be Lasernet PDF Engine)
	producer := metadata["Producer"]
	if !strings.Contains(producer, "Lasernet") {
		return models.NewErrorResult("sba", "Invalid producer: expected Lasernet PDF Engine, got '"+producer+"'")
	}

	// Extract text
	text, err := utils.ExtractText(pdfPath)
	if err != nil {
		return models.NewErrorResult("sba", "Failed to extract text: "+err.Error())
	}

	// Check for Standard Bank markers
	if !utils.ContainsText(text, "Standard Bank") {
		return models.NewErrorResult("sba", "Document does not appear to be from Standard Bank")
	}

	// Check for transfer receipt
	if !utils.ContainsText(text, "COMPROVATIVO") && !utils.ContainsText(text, "TRANSFERÊNCIA") {
		return models.NewErrorResult("sba", "Document does not appear to be a transfer receipt")
	}

	// Extract IBAN
	ibanRegex := regexp.MustCompile(`Conta\s+Creditada/IBAN[:\s]+([AO0-9]+)`)
	ibanMatch := ibanRegex.FindStringSubmatch(text)
	if ibanMatch == nil {
		ibanRegex = regexp.MustCompile(`IBAN[:\s]+([AO0-9]+)`)
		ibanMatch = ibanRegex.FindStringSubmatch(text)
	}
	if ibanMatch == nil {
		ibanRegex = regexp.MustCompile(`\b(AO\d{21,23})\b`)
		ibanMatch = ibanRegex.FindStringSubmatch(text)
	}

	// Extract Amount
	amountRegex := regexp.MustCompile(`Montante.*?([\d.,]+)`)
	amountMatch := amountRegex.FindStringSubmatch(text)

	// Extract Date
	dateRegex := regexp.MustCompile(`Data[:\s]+(\d{2}/\d{2}/\d{4})`)
	dateMatch := dateRegex.FindStringSubmatch(text)
	if dateMatch == nil {
		dateRegex = regexp.MustCompile(`(\d{2}/\d{2}/\d{4})`)
		dateMatch = dateRegex.FindStringSubmatch(text)
	}

	// Extract Operation Number (after "Referência do Movimento")
	refRegex := regexp.MustCompile(`Referência\s+do\s+Movimento[:\s]+(\S+)`)
	refMatch := refRegex.FindStringSubmatch(text)
	if refMatch == nil {
		// Try alternative pattern without accents
		refRegex = regexp.MustCompile(`Referencia\s+do\s+Movimento[:\s]+(\S+)`)
		refMatch = refRegex.FindStringSubmatch(text)
	}

	// Validate required fields
	if ibanMatch == nil || amountMatch == nil || dateMatch == nil {
		missing := []string{}
		if ibanMatch == nil {
			missing = append(missing, "IBAN")
		}
		if amountMatch == nil {
			missing = append(missing, "Amount")
		}
		if dateMatch == nil {
			missing = append(missing, "Date")
		}
		return models.NewErrorResult("sba", "Could not find required fields: "+strings.Join(missing, ", "))
	}

	// Clean IBAN
	iban := strings.ReplaceAll(ibanMatch[1], " ", "")
	iban = strings.ReplaceAll(iban, ".", "")
	iban = strings.TrimSpace(iban)

	// Parse amount
	amount, err := utils.ParseAmount(amountMatch[1])
	if err != nil {
		return models.NewErrorResult("sba", "Failed to parse amount: "+err.Error())
	}

	// Parse date
	dateStr, err := utils.ParseDate(dateMatch[1])
	if err != nil {
		return models.NewErrorResult("sba", "Failed to parse date: "+err.Error())
	}

	// Get reference
	reference := ""
	if refMatch != nil && len(refMatch) > 1 {
		reference = refMatch[1]
	}

	return models.NewSuccessResult("sba", &models.TransactionData{
		IBAN:            iban,
		Amount:          amount,
		Date:            dateStr,
		OperationNumber: reference,
	})
}
