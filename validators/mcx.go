package validators

import (
	"context"
	"regexp"
	"strings"

	"proofs/models"
	"proofs/utils"
)

// MCXValidator validates MULTICAIXA Express documents
type MCXValidator struct{}

// NewMCXValidator creates a new MULTICAIXA Express validator
func NewMCXValidator() *MCXValidator {
	return &MCXValidator{}
}

// Name returns the validator name
func (v *MCXValidator) Name() string {
	return "mcx"
}

// Validate validates a MULTICAIXA Express PDF
func (v *MCXValidator) Validate(ctx context.Context, pdfPath string) models.ValidationResult {
	// Extract text
	text, err := utils.ExtractText(pdfPath)
	if err != nil {
		return models.NewErrorResult("mcx", "Failed to extract text: "+err.Error())
	}

	// Check for MULTICAIXA markers
	if !utils.ContainsText(text, "MULTICAIXA") && !utils.ContainsText(text, "MCX") {
		return models.NewErrorResult("mcx", "Document does not appear to be from MULTICAIXA Express")
	}

	// Extract IBAN
	ibanRegex := regexp.MustCompile(`IBAN[:\s]+([AO0-9.\s]+)`)
	ibanMatch := ibanRegex.FindStringSubmatch(text)
	if ibanMatch == nil {
		// Try alternative pattern
		ibanRegex = regexp.MustCompile(`\b(AO\d{21,23})\b`)
		ibanMatch = ibanRegex.FindStringSubmatch(text)
	}

	// Extract Amount
	amountRegex := regexp.MustCompile(`Montante[:\s]+([\d.,\s]+)\s*Kz`)
	amountMatch := amountRegex.FindStringSubmatch(text)

	// Extract Date
	dateRegex := regexp.MustCompile(`Data[:\s-]+Hora[:\s]+(\d{4})-(\d{2})-(\d{2})`)
	dateMatch := dateRegex.FindStringSubmatch(text)
	if dateMatch == nil {
		dateRegex = regexp.MustCompile(`(\d{2}/\d{2}/\d{4})`)
		dateMatch = dateRegex.FindStringSubmatch(text)
	}

	// Extract Transaction ID
	txRegex := regexp.MustCompile(`Transacção[:\s]+(\d+)`)
	txMatch := txRegex.FindStringSubmatch(text)
	if txMatch == nil {
		txRegex = regexp.MustCompile(`Transação[:\s]+(\d+)`)
		txMatch = txRegex.FindStringSubmatch(text)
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
		return models.NewErrorResult("mcx", "Could not find required fields: "+strings.Join(missing, ", "))
	}

	// Clean IBAN
	iban := strings.ReplaceAll(ibanMatch[1], " ", "")
	iban = strings.ReplaceAll(iban, ".", "")
	iban = strings.TrimSpace(iban)

	// Parse amount
	amount, err := utils.ParseAmount(amountMatch[1])
	if err != nil {
		return models.NewErrorResult("mcx", "Failed to parse amount: "+err.Error())
	}

	// Parse date
	var dateStr string
	if len(dateMatch) >= 4 && dateMatch[1] != "" && dateMatch[2] != "" && dateMatch[3] != "" {
		// Format: YYYY-MM-DD
		dateStr = dateMatch[1] + "-" + dateMatch[2] + "-" + dateMatch[3]
	} else {
		parsedDate, err := utils.ParseDate(dateMatch[1])
		if err != nil {
			return models.NewErrorResult("mcx", "Failed to parse date: "+err.Error())
		}
		dateStr = parsedDate
	}

	// Get transaction number
	txNumber := ""
	if txMatch != nil && len(txMatch) > 1 {
		txNumber = txMatch[1]
	}

	return models.NewSuccessResult("mcx", &models.TransactionData{
		IBAN:            iban,
		Amount:          amount,
		Date:            dateStr,
		OperationNumber: txNumber,
	})
}
