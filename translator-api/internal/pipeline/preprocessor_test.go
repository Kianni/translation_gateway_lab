package pipeline

import (
	"reflect"
	"testing"
)

func TestPreprocess(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantMask string
		wantPhs  int
		wantNums int
	}{
		{
			name:     "simple text",
			input:    "Hello world",
			wantMask: "Hello world",
			wantPhs:  0,
			wantNums: 0,
		},
		{
			name:     "with placeholder braces",
			input:    "Hello {USER_NAME}",
			wantMask: "Hello __PH_01__",
			wantPhs:  1,
			wantNums: 0,
		},
		{
			name:     "with placeholder brackets",
			input:    "Hello [[USER_NAME]]",
			wantMask: "Hello __PH_01__",
			wantPhs:  1,
			wantNums: 0,
		},
		{
			name:     "with URL",
			input:    "Visit https://example.com for more",
			wantMask: "Visit __PH_01__ for more",
			wantPhs:  1,
			wantNums: 0,
		},
		{
			name:     "with numbers",
			input:    "The price is 42.99 dollars",
			wantMask: "The price is 42.99 dollars",
			wantPhs:  0,
			wantNums: 2, // "42" and "42.99"
		},
		{
			name:     "complex example",
			input:    "User {NAME} has 5 items. Visit https://site.com/[[ID]]",
			wantMask: "User __PH_01__ has 5 items. Visit __PH_02__/__PH_03__",
			wantPhs:  3,
			wantNums: 1, // "5"
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Preprocess(tt.input)
			if got.MaskedText != tt.wantMask {
				t.Errorf("Preprocess() MaskedText = %v, want %v", got.MaskedText, tt.wantMask)
			}
			if len(got.Placeholders) != tt.wantPhs {
				t.Errorf("Preprocess() Placeholders count = %v, want %v", len(got.Placeholders), tt.wantPhs)
			}
			if len(got.Numbers) != tt.wantNums {
				t.Errorf("Preprocess() Numbers count = %v, want %v", len(got.Numbers), tt.wantNums)
			}
		})
	}
}

func TestRestorePlaceholders(t *testing.T) {
	tests := []struct {
		name         string
		text         string
		placeholders  map[string]string
		want         string
	}{
		{
			name:        "simple restore",
			text:        "Hello __PH_01__",
			placeholders: map[string]string{"__PH_01__": "{USER}"},
			want:        "Hello {USER}",
		},
		{
			name:        "multiple placeholders",
			text:        "Hello __PH_01__, visit __PH_02__",
			placeholders: map[string]string{
				"__PH_01__": "{NAME}",
				"__PH_02__": "https://example.com",
			},
			want: "Hello {NAME}, visit https://example.com",
		},
		{
			name:        "no placeholders",
			text:        "Hello world",
			placeholders: map[string]string{},
			want:        "Hello world",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RestorePlaceholders(tt.text, tt.placeholders)
			if got != tt.want {
				t.Errorf("RestorePlaceholders() = %v, want %v", got, tt.want)
			}
		})
	}
}

