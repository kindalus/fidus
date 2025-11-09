package utils

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// ParseDate converts various date formats to YYYY-MM-DD
func ParseDate(dateStr string) (string, error) {
	dateStr = strings.TrimSpace(dateStr)

	// Try DD/MM/YYYY format
	if matched, _ := regexp.MatchString(`^\d{2}/\d{2}/\d{4}$`, dateStr); matched {
		parts := strings.Split(dateStr, "/")
		if len(parts) == 3 {
			return fmt.Sprintf("%s-%s-%s", parts[2], parts[1], parts[0]), nil
		}
	}

	// Try DD-MM-YYYY format
	if matched, _ := regexp.MatchString(`^\d{2}-\d{2}-\d{4}$`, dateStr); matched {
		parts := strings.Split(dateStr, "-")
		if len(parts) == 3 {
			return fmt.Sprintf("%s-%s-%s", parts[2], parts[1], parts[0]), nil
		}
	}

	// Try YYYY-MM-DD format (already correct)
	if matched, _ := regexp.MatchString(`^\d{4}-\d{2}-\d{2}$`, dateStr); matched {
		return dateStr, nil
	}

	return "", fmt.Errorf("unrecognized date format: %s", dateStr)
}

// ParsePDFDate converts PDF metadata date format to YYYY-MM-DD
// Format: D:YYYYMMDDHHmmSS+TZ or YYYYMMDDHHmmSS+TZ
func ParsePDFDate(pdfDate string) (string, error) {
	// Remove D: prefix if present
	pdfDate = strings.TrimPrefix(pdfDate, "D:")

	// Remove any quotes
	pdfDate = strings.Trim(pdfDate, "'\"")

	// Extract YYYYMMDD (first 8 characters)
	if len(pdfDate) < 8 {
		return "", fmt.Errorf("invalid PDF date format: %s", pdfDate)
	}

	dateStr := pdfDate[:8]

	// Parse YYYYMMDD
	t, err := time.Parse("20060102", dateStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse PDF date %s: %w", dateStr, err)
	}

	return t.Format("2006-01-02"), nil
}

// CompareDates checks if two dates are the same
func CompareDates(date1, date2 string) bool {
	return date1 == date2
}
