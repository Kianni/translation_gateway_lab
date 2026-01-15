package models

import "time"

// TranslationRequest represents the API request for translation
type TranslationRequest struct {
	Text       string            `json:"text" binding:"required"`
	SourceLang string            `json:"source_lang" binding:"required"`
	TargetLang string            `json:"target_lang" binding:"required"`
	Engine     string            `json:"engine"` // "nmt", "llm", "auto"
	Glossary   map[string]string `json:"glossary,omitempty"`
	Options    struct {
		PreserveHTML bool `json:"preserve_html,omitempty"`
		RetryOnFail  bool `json:"retry_on_fail,omitempty"`
	} `json:"options,omitempty"`
}

// TranslationResponse represents the API response
type TranslationResponse struct {
	Translation string            `json:"translation"`
	EngineUsed  string            `json:"engine_used"`
	TraceID     string            `json:"trace_id"`
	Checks      ValidationChecks  `json:"checks"`
	Warnings    []string          `json:"warnings"`
}

// ValidationChecks represents validation results
type ValidationChecks struct {
	PlaceholdersOK bool `json:"placeholders_ok"`
	GlossaryOK     bool `json:"glossary_ok"`
	NumbersOK      bool `json:"numbers_ok"`
}

// Trace represents the full pipeline trace
type Trace struct {
	ID              string                 `json:"id"`
	Timestamp       time.Time              `json:"timestamp"`
	Request         TranslationRequest     `json:"request"`
	Preprocess      PreprocessTrace        `json:"preprocess"`
	EngineCall      EngineCallTrace        `json:"engine_call"`
	Postprocess     PostprocessTrace       `json:"postprocess"`
	Validation      ValidationTrace        `json:"validation"`
	Result          ResultTrace            `json:"result"`
	RetryCount      int                    `json:"retry_count"`
	FallbackUsed    bool                   `json:"fallback_used"`
}

// PreprocessTrace contains preprocessing information
type PreprocessTrace struct {
	MaskedText      string            `json:"masked_text"`
	Placeholders    map[string]string `json:"placeholders"` // token -> original
	Numbers         []string          `json:"numbers"`
}

// EngineCallTrace contains engine call information
type EngineCallTrace struct {
	Engine          string `json:"engine"`
	Prompt          string `json:"prompt,omitempty"` // For LLM
	RawOutput       string `json:"raw_output"`
	DurationMS      int64  `json:"duration_ms"`
}

// PostprocessTrace contains postprocessing information
type PostprocessTrace struct {
	RestoredText    string `json:"restored_text"`
}

// ValidationTrace contains validation results
type ValidationTrace struct {
	PlaceholdersOK  bool     `json:"placeholders_ok"`
	GlossaryOK      bool     `json:"glossary_ok"`
	NumbersOK       bool     `json:"numbers_ok"`
	Warnings        []string `json:"warnings"`
}

// ResultTrace contains final result information
type ResultTrace struct {
	Translation     string `json:"translation"`
	EngineUsed      string `json:"engine_used"`
	RetryCount      int    `json:"retry_count"`
	FallbackUsed    bool   `json:"fallback_used"`
}

