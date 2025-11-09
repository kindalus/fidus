package models

// ValidationResult represents the result of a PDF validation
type ValidationResult struct {
	Validated bool             `json:"validated"`
	Method    string           `json:"method"`
	Data      *TransactionData `json:"data,omitempty"`
	Error     string           `json:"error,omitempty"`
}

// TransactionData contains the extracted transaction information
type TransactionData struct {
	IBAN            string  `json:"iban"`
	Amount          float64 `json:"amount"`
	Date            string  `json:"date"`
	OperationNumber string  `json:"operation_number"`
}

// NewSuccessResult creates a successful validation result
func NewSuccessResult(method string, data *TransactionData) ValidationResult {
	return ValidationResult{
		Validated: true,
		Method:    method,
		Data:      data,
	}
}

// NewErrorResult creates a failed validation result
func NewErrorResult(method, error string) ValidationResult {
	return ValidationResult{
		Validated: false,
		Method:    method,
		Error:     error,
	}
}
