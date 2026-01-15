package pipeline

import (
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name         string
		original     string
		translated   string
		placeholders map[string]string
		glossary     map[string]string
		numbers      []string
		wantPhOK     bool
		wantGlossOK  bool
		wantNumsOK   bool
		wantWarnings int
	}{
		{
			name:         "all valid",
			original:     "Hello {USER}",
			translated:   "Привет __PH_01__",
			placeholders: map[string]string{"__PH_01__": "{USER}"},
			glossary:     map[string]string{},
			numbers:      []string{},
			wantPhOK:     true,
			wantGlossOK:  true,
			wantNumsOK:   true,
			wantWarnings: 0,
		},
		{
			name:         "missing placeholder",
			original:     "Hello {USER}",
			translated:   "Привет",
			placeholders: map[string]string{"__PH_01__": "{USER}"},
			glossary:     map[string]string{},
			numbers:      []string{},
			wantPhOK:     false,
			wantGlossOK:  true,
			wantNumsOK:   true,
			wantWarnings: 1,
		},
		{
			name:         "missing number",
			original:     "Price is 42.99",
			translated:   "Цена",
			placeholders: map[string]string{},
			glossary:     map[string]string{},
			numbers:      []string{"42", "42.99"},
			wantPhOK:     true,
			wantGlossOK:  true,
			wantNumsOK:   false,
			wantWarnings: 2, // Both numbers missing
		},
		{
			name:         "glossary missing",
			original:     "Hello world",
			translated:   "Привет мир",
			placeholders: map[string]string{},
			glossary:     map[string]string{"world": "вселенная"},
			numbers:      []string{},
			wantPhOK:     true,
			wantGlossOK:  false,
			wantNumsOK:   true,
			wantWarnings: 1,
		},
		{
			name:         "glossary present",
			original:     "Hello world",
			translated:   "Привет вселенная",
			placeholders: map[string]string{},
			glossary:     map[string]string{"world": "вселенная"},
			numbers:      []string{},
			wantPhOK:     true,
			wantGlossOK:  true,
			wantNumsOK:   true,
			wantWarnings: 0,
		},
		{
			name:         "numbers present",
			original:     "Price is 42.99",
			translated:   "Цена 42.99",
			placeholders: map[string]string{},
			glossary:     map[string]string{},
			numbers:      []string{"42", "42.99"},
			wantPhOK:     true,
			wantGlossOK:  true,
			wantNumsOK:   true,
			wantWarnings: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Validate(tt.original, tt.translated, tt.placeholders, tt.glossary, tt.numbers)
			if got.PlaceholdersOK != tt.wantPhOK {
				t.Errorf("Validate() PlaceholdersOK = %v, want %v", got.PlaceholdersOK, tt.wantPhOK)
			}
			if got.GlossaryOK != tt.wantGlossOK {
				t.Errorf("Validate() GlossaryOK = %v, want %v", got.GlossaryOK, tt.wantGlossOK)
			}
			if got.NumbersOK != tt.wantNumsOK {
				t.Errorf("Validate() NumbersOK = %v, want %v", got.NumbersOK, tt.wantNumsOK)
			}
			if len(got.Warnings) != tt.wantWarnings {
				t.Errorf("Validate() Warnings count = %v, want %v", len(got.Warnings), tt.wantWarnings)
			}
		})
	}
}

