package validators

import (
	"context"
	"regexp"
	"strings"

	"proofs/models"
	"proofs/utils"
)

// BCIValidator validates BCI documents
type BCIValidator struct{}

// NewBCIValidator creates a new BCI validator
func NewBCIValidator() *BCIValidator {
	return &BCIValidator{}
}

// Name returns the validator name
func (v *BCIValidator) Name() string {
	return "bci"
}

// Validate validates a BCI PDF
func (v *BCIValidator) Validate(ctx context.Context, pdfPath string) models.ValidationResult {
	// Check metadata
	metadata, err := utils.GetMetadata(pdfPath)
	if err != nil {
		return models.NewErrorResult("bci", "Failed to read metadata: "+err.Error())
	}

	// Validate producer
	producer := metadata["Producer"]
	if !strings.Contains(producer, "mPDF") {
		return models.NewErrorResult("bci", "Invalid producer: expected mPDF, got '"+producer+"'")
	}

	// Check encryption
	encrypted, err := utils.IsEncrypted(pdfPath)
	if err != nil {
		return models.NewErrorResult("bci", "Failed to check encryption: "+err.Error())
	}
	if !encrypted {
		return models.NewErrorResult("bci", "PDF is not encrypted. BCI documents should have owner restrictions")
	}

	// Extract text
	text, err := utils.ExtractText(pdfPath)
	if err != nil {
		return models.NewErrorResult("bci", "Failed to extract text: "+err.Error())
	}

	// Check for BCI markers
	if !utils.ContainsText(text, "BCI") && !utils.ContainsText(text, "Banco de Comércio e Indústria") {
		return models.NewErrorResult("bci", "Document does not appear to be from BCI")
	}

	// Check for transfer request
	if !utils.ContainsText(text, "Pedido Transferência") {
		return models.NewErrorResult("bci", "Document does not appear to be a transfer request")
	}

	// Extract IBAN
	ibanRegex := regexp.MustCompile(`Conta do Bene[fﬁ]ciário[:\s]+([AO0-9\s]+)`)
	ibanMatch := ibanRegex.FindStringSubmatch(text)
	if ibanMatch == nil {
		ibanRegex = regexp.MustCompile(`(AO\d{2}[\s\d]{21,30})`)
		ibanMatch = ibanRegex.FindStringSubmatch(text)
	}

	// Extract Amount
	amountRegex := regexp.MustCompile(`Montante[:\s]+([\d.,\s]+)\s*AOA`)
	amountMatch := amountRegex.FindStringSubmatch(text)

	// Extract Date
	dateRegex := regexp.MustCompile(`Data do Movimento[:\s]+(\d{2}[-/]\d{2}[-/]\d{4})`)
	dateMatch := dateRegex.FindStringSubmatch(text)

	// Extract Transfer Number
	txRegex := regexp.MustCompile(`Número de Transferência[:\s]+(\d+)`)
	txMatch := txRegex.FindStringSubmatch(text)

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
		return models.NewErrorResult("bci", "Could not find required fields: "+strings.Join(missing, ", "))
	}

	// Clean IBAN
	iban := strings.ReplaceAll(ibanMatch[1], " ", "")
	iban = strings.ReplaceAll(iban, ".", "")
	iban = strings.TrimSpace(iban)

	// Parse amount
	amount, err := utils.ParseAmount(amountMatch[1])
	if err != nil {
		return models.NewErrorResult("bci", "Failed to parse amount: "+err.Error())
	}

	// Parse date
	dateStr, err := utils.ParseDate(dateMatch[1])
	if err != nil {
		return models.NewErrorResult("bci", "Failed to parse date: "+err.Error())
	}

	// Get transfer number
	txNumber := ""
	if txMatch != nil && len(txMatch) > 1 {
		txNumber = txMatch[1]
	}

	return models.NewSuccessResult("bci", &models.TransactionData{
		IBAN:            iban,
		Amount:          amount,
		Date:            dateStr,
		OperationNumber: txNumber,
	})
}
