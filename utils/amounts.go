package utils

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseAmount converts Portuguese-formatted amounts to float64
// Handles formats like "169.311,09" or "871865.00"
func ParseAmount(amountStr string) (float64, error) {
	// Remove currency symbols
	cleaned := strings.ReplaceAll(amountStr, "AOA", "")
	cleaned = strings.ReplaceAll(cleaned, "Kz", "")
	cleaned = strings.TrimSpace(cleaned)

	// Remove spaces
	cleaned = strings.ReplaceAll(cleaned, " ", "")

	// Handle negative amounts
	isNegative := strings.HasPrefix(cleaned, "-")
	if isNegative {
		cleaned = strings.TrimPrefix(cleaned, "-")
	}

	// Handle Portuguese format: 169.311,09
	if strings.Contains(cleaned, ",") {
		parts := strings.Split(cleaned, ",")
		if len(parts) == 2 {
			// Remove dots from integer part
			integerPart := strings.ReplaceAll(parts[0], ".", "")
			cleaned = integerPart + "." + parts[1]
		} else {
			cleaned = strings.ReplaceAll(cleaned, ".", "")
		}
	} else {
		// Check for multiple dots (thousand separators)
		dotCount := strings.Count(cleaned, ".")
		if dotCount > 1 {
			cleaned = strings.ReplaceAll(cleaned, ".", "")
		}
	}

	value, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse amount '%s': %w", amountStr, err)
	}

	if isNegative {
		value = -value
	}

	return value, nil
}
