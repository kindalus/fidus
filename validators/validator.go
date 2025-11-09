package validators

import (
	"context"

	"proofs/models"
)

// Validator is the interface that all bank validators must implement
type Validator interface {
	Validate(ctx context.Context, pdfPath string) models.ValidationResult
	Name() string
}
