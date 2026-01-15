package pipeline

import (
	"strings"
)

// numberPattern is declared in preprocessor.go (same package)

// ValidationResult contains validation results
type ValidationResult struct {
	PlaceholdersOK bool
	GlossaryOK     bool
	NumbersOK      bool
	Warnings       []string
}

// Validate performs validation checks
func Validate(originalText, translatedText string, placeholders map[string]string, glossary map[string]string, numbers []string) ValidationResult {
	result := ValidationResult{
		PlaceholdersOK: true,
		GlossaryOK:     true,
		NumbersOK:      true,
		Warnings:       []string{},
	}

	// Check placeholders
	for token, original := range placeholders {
		if !strings.Contains(translatedText, token) {
			result.PlaceholdersOK = false
			result.Warnings = append(result.Warnings, "Missing placeholder: "+token+" (original: "+original+")")
		}
	}

	// Check numbers
	translatedNumbers := numberPattern.FindAllString(translatedText, -1)
	translatedNumbersMap := make(map[string]bool)
	for _, num := range translatedNumbers {
		translatedNumbersMap[num] = true
	}

	for _, num := range numbers {
		if !translatedNumbersMap[num] {
			result.NumbersOK = false
			result.Warnings = append(result.Warnings, "Missing number: "+num)
		}
	}

	// Check glossary
	if len(glossary) > 0 {
		translatedLower := strings.ToLower(translatedText)
		for term, requiredTranslation := range glossary {
			if !strings.Contains(translatedLower, strings.ToLower(requiredTranslation)) {
				result.GlossaryOK = false
				result.Warnings = append(result.Warnings, "Glossary term '"+term+"' not found with required translation '"+requiredTranslation+"'")
			}
		}
	}

	return result
}

