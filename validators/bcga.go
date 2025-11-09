package validators

import (
	"context"
	"regexp"
	"strings"

	"proofs/models"
	"proofs/utils"
)

// BCGAValidator validates Banco Caixa Geral Angola documents (SWIFT BCGAAOLU)
type BCGAValidator struct{}

// NewBCGAValidator creates a new BCGA validator
func NewBCGAValidator() *BCGAValidator {
	return &BCGAValidator{}
}

// Name returns the validator name
func (v *BCGAValidator) Name() string {
	return "bcga"
}

// Validate validates a BCGA PDF
func (v *BCGAValidator) Validate(ctx context.Context, pdfPath string) models.ValidationResult {
	// Check metadata
	metadata, err := utils.GetMetadata(pdfPath)
	if err != nil {
		return models.NewErrorResult("bcga", "Failed to read metadata: "+err.Error())
	}

	// Validate producer
	producer := metadata["Producer"]
	if !strings.Contains(producer, "mPDF") {
		return models.NewErrorResult("bcga", "Invalid producer: expected mPDF, got '"+producer+"'")
	}

	// Check encryption
	encrypted, err := utils.IsEncrypted(pdfPath)
	if err != nil {
		return models.NewErrorResult("bcga", "Failed to check encryption: "+err.Error())
	}
	if !encrypted {
		return models.NewErrorResult("bcga", "PDF is not encrypted. BCGA documents should have owner restrictions")
	}

	// Extract text
	text, err := utils.ExtractText(pdfPath)
	if err != nil {
		return models.NewErrorResult("bcga", "Failed to extract text: "+err.Error())
	}

	// Check for SWIFT code
	if !utils.ContainsText(text, "BCGAAOLU") {
		return models.NewErrorResult("bcga", "Document does not contain SWIFT code BCGAAOLU")
	}

	// Parse creation date
	creationDate, err := utils.ParsePDFDate(metadata["CreationDate"])
	if err != nil {
		return models.NewErrorResult("bcga", "Failed to parse creation date: "+err.Error())
	}

	// Extract document date
	dateRegex := regexp.MustCompile(`Data do Movimento[:\s]+(\d{2}/\d{2}/\d{4})`)
	dateMatch := dateRegex.FindStringSubmatch(text)
	if dateMatch == nil {
		return models.NewErrorResult("bcga", "Could not find 'Data do Movimento' in document")
	}

	documentDate, err := utils.ParseDate(dateMatch[1])
	if err != nil {
		return models.NewErrorResult("bcga", "Failed to parse document date: "+err.Error())
	}

	// Validate date matching
	if !utils.CompareDates(creationDate, documentDate) {
		return models.NewErrorResult("bcga", "Creation date ("+creationDate+") does not match document date ("+documentDate+")")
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

	// Extract Operation Number
	opRegex := regexp.MustCompile(`Nº de Operação[:\s]+(\d+)`)
	opMatch := opRegex.FindStringSubmatch(text)

	// Validate required fields
	if ibanMatch == nil || amountMatch == nil {
		missing := []string{}
		if ibanMatch == nil {
			missing = append(missing, "IBAN")
		}
		if amountMatch == nil {
			missing = append(missing, "Amount")
		}
		return models.NewErrorResult("bcga", "Could not find required fields: "+strings.Join(missing, ", "))
	}

	// Clean IBAN
	iban := strings.ReplaceAll(ibanMatch[1], " ", "")
	iban = strings.ReplaceAll(iban, ".", "")
	iban = strings.TrimSpace(iban)

	// Parse amount
	amount, err := utils.ParseAmount(amountMatch[1])
	if err != nil {
		return models.NewErrorResult("bcga", "Failed to parse amount: "+err.Error())
	}

	// Get operation number
	opNumber := ""
	if opMatch != nil && len(opMatch) > 1 {
		opNumber = opMatch[1]
	}

	return models.NewSuccessResult("bcga", &models.TransactionData{
		IBAN:            iban,
		Amount:          amount,
		Date:            documentDate,
		OperationNumber: opNumber,
	})
}
