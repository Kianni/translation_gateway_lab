package engines

import (
	"context"
)

// EngineRequest contains the request for translation
type EngineRequest struct {
	Text       string
	SourceLang string
	TargetLang string
	Glossary   map[string]string
	Options    struct {
		PreserveHTML bool
		RetryOnFail  bool
	}
}

// EngineResponse contains the translation response
type EngineResponse struct {
	Translation string
	RawOutput   string
}

// TranslationEngine defines the interface for translation engines
type TranslationEngine interface {
	Name() string
	Translate(ctx context.Context, req EngineRequest) (EngineResponse, error)
}

