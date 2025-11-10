package utils

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/ledongthuc/pdf"
)

// stripHTTPHeaders removes HTTP headers from PDF files if present
func stripHTTPHeaders(pdfPath string) (string, error) {
	data, err := os.ReadFile(pdfPath)
	if err != nil {
		return pdfPath, err
	}

	// Check if file starts with HTTP headers
	if !bytes.HasPrefix(data, []byte("HTTP/")) {
		return pdfPath, nil
	}

	// Find the start of PDF content (after double newline)
	pdfStart := bytes.Index(data, []byte("\r\n\r\n"))
	if pdfStart == -1 {
		pdfStart = bytes.Index(data, []byte("\n\n"))
	}
	if pdfStart == -1 {
		return pdfPath, fmt.Errorf("could not find PDF content after HTTP headers")
	}

	// Skip past the double newline
	pdfStart += 4
	if bytes.Contains(data[:pdfStart], []byte("\n\n")) && !bytes.Contains(data[:pdfStart], []byte("\r\n\r\n")) {
		pdfStart = bytes.Index(data, []byte("\n\n")) + 2
	}

	// Create a temporary file with clean PDF content
	tmpFile, err := os.CreateTemp("", "cleaned-*.pdf")
	if err != nil {
		return pdfPath, fmt.Errorf("failed to create temp file: %w", err)
	}
	defer tmpFile.Close()

	if _, err := tmpFile.Write(data[pdfStart:]); err != nil {
		os.Remove(tmpFile.Name())
		return pdfPath, fmt.Errorf("failed to write cleaned PDF: %w", err)
	}

	return tmpFile.Name(), nil
}

// ExtractText extracts all text from a PDF file
func ExtractText(pdfPath string) (string, error) {
	// Strip HTTP headers if present
	cleanPath, err := stripHTTPHeaders(pdfPath)
	if err != nil {
		return "", err
	}
	if cleanPath != pdfPath {
		defer os.Remove(cleanPath)
	}

	// Try primary library (ledongthuc/pdf)
	text, err := extractTextPrimary(cleanPath)
	if err == nil && len(strings.TrimSpace(text)) > 0 {
		return text, nil
	}

	// Fallback to pdfcpu if primary fails or returns empty text
	text, err = extractTextFallback(cleanPath)
	if err != nil {
		return "", fmt.Errorf("both PDF extraction methods failed: %w", err)
	}

	return text, nil
}

// extractTextPrimary uses ledongthuc/pdf (fast, but doesn't work with all PDFs)
func extractTextPrimary(pdfPath string) (string, error) {
	f, r, err := pdf.Open(pdfPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var text string
	totalPage := r.NumPage()

	for pageIndex := 1; pageIndex <= totalPage; pageIndex++ {
		p := r.Page(pageIndex)
		if p.V.IsNull() {
			continue
		}

		rows, err := p.GetTextByRow()
		if err != nil {
			continue
		}

		for _, row := range rows {
			for _, word := range row.Content {
				text += word.S + " "
			}
			text += "\n"
		}
	}

	return text, nil
}

// extractTextFallback uses pdftotext command-line tool (handles Lasernet PDFs)
func extractTextFallback(pdfPath string) (string, error) {
	// Try pdftotext command (from poppler-utils)
	cmd := exec.Command("pdftotext", "-layout", pdfPath, "-")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// pdftotext not available or failed
		return "", fmt.Errorf("pdftotext extraction failed (install poppler-utils): %w - %s", err, stderr.String())
	}

	return stdout.String(), nil
}

// IsEncrypted checks if a PDF file is encrypted
func IsEncrypted(pdfPath string) (bool, error) {
	// Strip HTTP headers if present
	cleanPath, err := stripHTTPHeaders(pdfPath)
	if err != nil {
		return false, err
	}
	if cleanPath != pdfPath {
		defer os.Remove(cleanPath)
	}

	// Read the entire file to check for encryption dictionary
	data, err := os.ReadFile(cleanPath)
	if err != nil {
		return false, err
	}

	// Check for /Encrypt in PDF structure
	return bytes.Contains(data, []byte("/Encrypt")), nil
}

// GetMetadata extracts basic metadata from PDF
func GetMetadata(pdfPath string) (map[string]string, error) {
	// Strip HTTP headers if present
	cleanPath, err := stripHTTPHeaders(pdfPath)
	if err != nil {
		return nil, err
	}
	if cleanPath != pdfPath {
		defer os.Remove(cleanPath)
	}

	f, r, err := pdf.Open(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer f.Close()

	metadata := make(map[string]string)

	// Try to extract producer and creator
	trailer := r.Trailer()
	if !trailer.IsNull() {
		info := trailer.Key("Info")
		if !info.IsNull() {
			producer := info.Key("Producer")
			if !producer.IsNull() {
				metadata["Producer"] = producer.String()
			}
			creator := info.Key("Creator")
			if !creator.IsNull() {
				metadata["Creator"] = creator.String()
			}
			creationDate := info.Key("CreationDate")
			if !creationDate.IsNull() {
				metadata["CreationDate"] = creationDate.String()
			}
			modDate := info.Key("ModDate")
			if !modDate.IsNull() {
				metadata["ModDate"] = modDate.String()
			}
		}
	}

	return metadata, nil
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || findInString(s, substr)))
}

func findInString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ContainsText checks if a text contains a substring, handling cases where
// PDF extraction may insert spaces between characters
func ContainsText(text, substr string) bool {
	// First try direct match
	if bytes.Contains([]byte(text), []byte(substr)) {
		return true
	}

	// Try removing all spaces from both strings
	textNoSpaces := removeAllSpaces(text)
	substrNoSpaces := removeAllSpaces(substr)

	return bytes.Contains([]byte(textNoSpaces), []byte(substrNoSpaces))
}

func removeAllSpaces(s string) string {
	return string(bytes.ReplaceAll(bytes.ReplaceAll([]byte(s), []byte(" "), nil), []byte("\n"), nil))
}
