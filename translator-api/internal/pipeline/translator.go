package pipeline

import (
	"context"
	"fmt"
	"time"

	"translation-gateway/translator-api/internal/engines"
	"translation-gateway/translator-api/internal/models"
)

// Translator orchestrates the translation pipeline
type Translator struct {
	nmtEngine engines.TranslationEngine
	llmEngine engines.TranslationEngine
	traceStore *TraceStore
}

// NewTranslator creates a new translator
func NewTranslator(nmtEngine, llmEngine engines.TranslationEngine) *Translator {
	return &Translator{
		nmtEngine:  nmtEngine,
		llmEngine:  llmEngine,
		traceStore: NewTraceStore(30 * time.Minute),
	}
}

// Translate executes the full translation pipeline
func (t *Translator) Translate(ctx context.Context, req models.TranslationRequest) (*models.TranslationResponse, *models.Trace, error) {
	trace := &models.Trace{
		ID:        generateTraceID(),
		Timestamp: time.Now(),
		Request:   req,
	}

	// Step 1: Preprocess
	preprocessResult := Preprocess(req.Text)
	trace.Preprocess = models.PreprocessTrace{
		MaskedText:   preprocessResult.MaskedText,
		Placeholders: preprocessResult.Placeholders,
		Numbers:      preprocessResult.Numbers,
	}

	// Step 2: Build engine request
	engineReq := engines.EngineRequest{
		Text:       preprocessResult.MaskedText,
		SourceLang: req.SourceLang,
		TargetLang: req.TargetLang,
		Glossary:   req.Glossary,
		Options: struct {
			PreserveHTML bool
			RetryOnFail  bool
		}{
			PreserveHTML: req.Options.PreserveHTML,
			RetryOnFail:  req.Options.RetryOnFail,
		},
	}

	// Step 3: Engine call
	var engineResponse engines.EngineResponse
	var engineUsed string
	var engineCallStart time.Time

	// Determine which engine to use
	useLLM := req.Engine == "llm" || req.Engine == "auto"
	useNMT := req.Engine == "nmt" || (req.Engine == "auto" && !useLLM)

	if useLLM && t.llmEngine != nil {
		engineCallStart = time.Now()
		var err error
		engineResponse, err = t.llmEngine.Translate(ctx, engineReq)
		duration := time.Since(engineCallStart).Milliseconds()

		if err != nil {
			if req.Engine == "auto" {
				// Fallback to NMT
				useLLM = false
				useNMT = true
				trace.FallbackUsed = true
			} else {
				return nil, nil, fmt.Errorf("LLM translation failed: %w", err)
			}
		} else {
			engineUsed = "llm"
			trace.EngineCall = models.EngineCallTrace{
				Engine:     "llm",
				RawOutput:  engineResponse.RawOutput,
				DurationMS: duration,
			}
			// Try to extract prompt if possible (for OpenAI engine)
			if oaiEngine, ok := t.llmEngine.(*engines.OpenAIEngine); ok {
				trace.EngineCall.Prompt = oaiEngine.BuildPrompt(engineReq)
			}
		}
	}

	if useNMT {
		if !useLLM {
			engineCallStart = time.Now()
		}
		var err error
		engineResponse, err = t.nmtEngine.Translate(ctx, engineReq)
		duration := time.Since(engineCallStart).Milliseconds()

		if err != nil {
			return nil, nil, fmt.Errorf("NMT translation failed: %w", err)
		}

		engineUsed = "nmt"
		trace.EngineCall = models.EngineCallTrace{
			Engine:     "nmt",
			RawOutput:  engineResponse.RawOutput,
			DurationMS: duration,
		}
	}

	// Step 4: Postprocess
	restoredText := RestorePlaceholders(engineResponse.Translation, preprocessResult.Placeholders)
	trace.Postprocess = models.PostprocessTrace{
		RestoredText: restoredText,
	}

	// Step 5: Validate
	validationResult := Validate(req.Text, restoredText, preprocessResult.Placeholders, req.Glossary, preprocessResult.Numbers)
	trace.Validation = models.ValidationTrace{
		PlaceholdersOK: validationResult.PlaceholdersOK,
		GlossaryOK:     validationResult.GlossaryOK,
		NumbersOK:      validationResult.NumbersOK,
		Warnings:       validationResult.Warnings,
	}

	// Retry logic if LLM failed validation and retry_on_fail is true
	if req.Options.RetryOnFail && engineUsed == "llm" && (!validationResult.PlaceholdersOK || !validationResult.NumbersOK || !validationResult.GlossaryOK) {
		trace.RetryCount++
		// Retry with stricter prompt
		engineCallStart = time.Now()
		retryResponse, err := t.llmEngine.Translate(ctx, buildStricterRequest(engineReq, validationResult))
		duration := time.Since(engineCallStart).Milliseconds()

		if err == nil {
			restoredText = RestorePlaceholders(retryResponse.Translation, preprocessResult.Placeholders)
			validationResult = Validate(req.Text, restoredText, preprocessResult.Placeholders, req.Glossary, preprocessResult.Numbers)
			trace.Validation = models.ValidationTrace{
				PlaceholdersOK: validationResult.PlaceholdersOK,
				GlossaryOK:     validationResult.GlossaryOK,
				NumbersOK:      validationResult.NumbersOK,
				Warnings:       validationResult.Warnings,
			}
			trace.EngineCall.RawOutput = retryResponse.RawOutput
			trace.EngineCall.DurationMS += duration
		}
	}

	// Final fallback to NMT if auto mode and still failing
	if req.Engine == "auto" && engineUsed == "llm" && (!validationResult.PlaceholdersOK || !validationResult.NumbersOK) && !trace.FallbackUsed {
		trace.FallbackUsed = true
		engineCallStart = time.Now()
		nmtResponse, err := t.nmtEngine.Translate(ctx, engineReq)
		duration := time.Since(engineCallStart).Milliseconds()

		if err == nil {
			restoredText = RestorePlaceholders(nmtResponse.Translation, preprocessResult.Placeholders)
			validationResult = Validate(req.Text, restoredText, preprocessResult.Placeholders, req.Glossary, preprocessResult.Numbers)
			trace.Validation = models.ValidationTrace{
				PlaceholdersOK: validationResult.PlaceholdersOK,
				GlossaryOK:     validationResult.GlossaryOK,
				NumbersOK:      validationResult.NumbersOK,
				Warnings:       validationResult.Warnings,
			}
			engineUsed = "nmt"
			trace.EngineCall = models.EngineCallTrace{
				Engine:     "nmt",
				RawOutput:  nmtResponse.RawOutput,
				DurationMS: duration,
			}
		}
	}

	// Step 6: Store trace
	t.traceStore.Store(trace)

	// Build response
	response := &models.TranslationResponse{
		Translation: restoredText,
		EngineUsed:  engineUsed,
		TraceID:     trace.ID,
		Checks: models.ValidationChecks{
			PlaceholdersOK: validationResult.PlaceholdersOK,
			GlossaryOK:     validationResult.GlossaryOK,
			NumbersOK:      validationResult.NumbersOK,
		},
		Warnings: validationResult.Warnings,
	}

	trace.Result = models.ResultTrace{
		Translation:  restoredText,
		EngineUsed:   engineUsed,
		RetryCount:   trace.RetryCount,
		FallbackUsed: trace.FallbackUsed,
	}

	return response, trace, nil
}

// GetTrace retrieves a trace by ID
func (t *Translator) GetTrace(traceID string) (*models.Trace, bool) {
	return t.traceStore.Get(traceID)
}

func buildStricterRequest(req engines.EngineRequest, validationResult ValidationResult) engines.EngineRequest {
	// For now, just return the same request
	// In a more sophisticated implementation, you could modify the prompt
	return req
}

func generateTraceID() string {
	return fmt.Sprintf("trace_%d", time.Now().UnixNano())
}

