package validators

import (
	"context"
	"regexp"
	"strings"

	"fidus/models"
	"fidus/utils"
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
	// Try format: "Data - Hora 06-10-2025 17:11:28" (DD-MM-YYYY)
	dateRegex := regexp.MustCompile(`Data[:\s-]+Hora[:\s]+(\d{2})-(\d{2})-(\d{4})`)
	dateMatch := dateRegex.FindStringSubmatch(text)
	if dateMatch == nil {
		// Try format: "Data - Hora 2025-10-06 17:11:28" (YYYY-MM-DD)
		dateRegex = regexp.MustCompile(`Data[:\s-]+Hora[:\s]+(\d{4})-(\d{2})-(\d{2})`)
		dateMatch = dateRegex.FindStringSubmatch(text)
	}
	if dateMatch == nil {
		// Try format: "DD/MM/YYYY"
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
		// We have captured groups - determine if it's DD-MM-YYYY or YYYY-MM-DD
		// Check if first group is 4 digits (year) or 2 digits (day)
		if len(dateMatch[1]) == 4 {
			// Format: YYYY-MM-DD (groups: year, month, day)
			dateStr = dateMatch[1] + "-" + dateMatch[2] + "-" + dateMatch[3]
		} else {
			// Format: DD-MM-YYYY (groups: day, month, year)
			dateStr = dateMatch[3] + "-" + dateMatch[2] + "-" + dateMatch[1]
		}
	} else {
		// Single group match (like DD/MM/YYYY) - use ParseDate utility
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
