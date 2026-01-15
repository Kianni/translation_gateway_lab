package pipeline

import (
	"regexp"
	"strings"
)

var (
	// Placeholder patterns: {SOMETHING} or [[SOMETHING]]
	placeholderPattern1 = regexp.MustCompile(`\{[^}]+\}`)
	placeholderPattern2 = regexp.MustCompile(`\[\[[^\]]+\]\]`)
	// URL pattern
	urlPattern = regexp.MustCompile(`https?://[^\s]+`)
	// Number pattern (integers and decimals)
	numberPattern = regexp.MustCompile(`\b\d+\.?\d*\b`)
)

// PreprocessResult contains the preprocessing results
type PreprocessResult struct {
	MaskedText   string
	Placeholders map[string]string // token -> original
	Numbers      []string
}

// Preprocess masks placeholders and URLs, extracts numbers
func Preprocess(text string) PreprocessResult {
	result := PreprocessResult{
		Placeholders: make(map[string]string),
		Numbers:      []string{},
	}

	maskedText := text
	counter := 1

	// Extract and mask URLs
	urls := urlPattern.FindAllString(maskedText, -1)
	for _, url := range urls {
		token := "__PH_" + formatCounter(counter) + "__"
		result.Placeholders[token] = url
		maskedText = strings.ReplaceAll(maskedText, url, token)
		counter++
	}

	// Extract and mask {SOMETHING} placeholders
	matches1 := placeholderPattern1.FindAllString(maskedText, -1)
	for _, match := range matches1 {
		token := "__PH_" + formatCounter(counter) + "__"
		result.Placeholders[token] = match
		maskedText = strings.ReplaceAll(maskedText, match, token)
		counter++
	}

	// Extract and mask [[SOMETHING]] placeholders
	matches2 := placeholderPattern2.FindAllString(maskedText, -1)
	for _, match := range matches2 {
		token := "__PH_" + formatCounter(counter) + "__"
		result.Placeholders[token] = match
		maskedText = strings.ReplaceAll(maskedText, match, token)
		counter++
	}

	// Extract numbers
	numbers := numberPattern.FindAllString(text, -1)
	result.Numbers = numbers

	result.MaskedText = maskedText
	return result
}

// RestorePlaceholders restores placeholders in the translated text
func RestorePlaceholders(text string, placeholders map[string]string) string {
	restored := text
	for token, original := range placeholders {
		restored = strings.ReplaceAll(restored, token, original)
	}
	return restored
}

func formatCounter(n int) string {
	if n < 10 {
		return "0" + string(rune('0'+n))
	}
	return string(rune('0' + n/10)) + string(rune('0' + n%10))
}

