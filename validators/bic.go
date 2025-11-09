package validators

import (
	"context"
	"regexp"
	"strings"

	"proofs/models"
	"proofs/utils"
)

// BICValidator validates Banco BIC documents
type BICValidator struct{}

// NewBICValidator creates a new Banco BIC validator
func NewBICValidator() *BICValidator {
	return &BICValidator{}
}

// Name returns the validator name
func (v *BICValidator) Name() string {
	return "bic"
}

// Validate validates a Banco BIC PDF
func (v *BICValidator) Validate(ctx context.Context, pdfPath string) models.ValidationResult {
	// Check metadata
	metadata, err := utils.GetMetadata(pdfPath)
	if err != nil {
		return models.NewErrorResult("bic", "Failed to read metadata: "+err.Error())
	}

	// Validate creator (should be JasperReports)
	creator := metadata["Creator"]
	if !strings.Contains(creator, "JasperReports") {
		return models.NewErrorResult("bic", "Invalid creator: expected JasperReports, got '"+creator+"'")
	}

	// Validate producer (should be iText)
	producer := metadata["Producer"]
	if !strings.Contains(producer, "iText") {
		return models.NewErrorResult("bic", "Invalid producer: expected iText, got '"+producer+"'")
	}

	// Extract text
	text, err := utils.ExtractText(pdfPath)
	if err != nil {
		return models.NewErrorResult("bic", "Failed to extract text: "+err.Error())
	}

	// Check for Banco BIC markers
	if !utils.ContainsText(text, "Banco BIC") && !utils.ContainsText(text, "BIC S.A") {
		return models.NewErrorResult("bic", "Document does not appear to be from Banco BIC")
	}

	// Extract IBAN (Conta a creditar)
	ibanRegex := regexp.MustCompile(`Conta a creditar\s+([AO0-9]+)`)
	ibanMatch := ibanRegex.FindStringSubmatch(text)

	// Extract Amount (positive amount for recipient)
	amountRegex := regexp.MustCompile(`Montante\s+([-]?[\d.,]+)\s*(?:AKZ)?`)
	amountMatches := amountRegex.FindAllStringSubmatch(text, -1)

	var amountMatch []string
	// Find positive amount (recipient's credit)
	for _, match := range amountMatches {
		if len(match) > 1 && !strings.HasPrefix(match[1], "-") {
			amountMatch = match
			break
		}
	}
	// Fallback: take absolute value of first match
	if amountMatch == nil && len(amountMatches) > 0 {
		amountMatch = amountMatches[0]
	}

	// Extract Transfer Date (note: uses hyphens, not slashes)
	dateRegex := regexp.MustCompile(`Data da transferência\s+(\d{2}-\d{2}-\d{4})`)
	dateMatch := dateRegex.FindStringSubmatch(text)

	// Extract Operation Number (prefer operation number, fallback to document number)
	opRegex := regexp.MustCompile(`Número da operação\s+(\d+)`)
	opMatch := opRegex.FindStringSubmatch(text)
	if opMatch == nil {
		opRegex = regexp.MustCompile(`Número do documento\s+(\d+)`)
		opMatch = opRegex.FindStringSubmatch(text)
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
		return models.NewErrorResult("bic", "Could not find required fields: "+strings.Join(missing, ", "))
	}

	// Clean IBAN
	iban := strings.ReplaceAll(ibanMatch[1], " ", "")
	iban = strings.ReplaceAll(iban, ".", "")
	iban = strings.TrimSpace(iban)

	// Parse amount
	amount, err := utils.ParseAmount(amountMatch[1])
	if err != nil {
		return models.NewErrorResult("bic", "Failed to parse amount: "+err.Error())
	}

	// Parse date
	dateStr, err := utils.ParseDate(dateMatch[1])
	if err != nil {
		return models.NewErrorResult("bic", "Failed to parse date: "+err.Error())
	}

	// Get operation number
	opNumber := ""
	if opMatch != nil && len(opMatch) > 1 {
		opNumber = opMatch[1]
	}

	return models.NewSuccessResult("bic", &models.TransactionData{
		IBAN:            iban,
		Amount:          amount,
		Date:            dateStr,
		OperationNumber: opNumber,
	})
}
