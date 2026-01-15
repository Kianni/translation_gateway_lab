package engines

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type NMTEngine struct {
	serviceURL string
	client     *http.Client
}

func NewNMTEngine(serviceURL string) *NMTEngine {
	return &NMTEngine{
		serviceURL: serviceURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (e *NMTEngine) Name() string {
	return "nmt"
}

func (e *NMTEngine) Translate(ctx context.Context, req EngineRequest) (EngineResponse, error) {
	requestBody := map[string]interface{}{
		"text":        req.Text,
		"source_lang": req.SourceLang,
		"target_lang": req.TargetLang,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return EngineResponse{}, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", e.serviceURL+"/nmt/translate", bytes.NewBuffer(jsonData))
	if err != nil {
		return EngineResponse{}, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(httpReq)
	if err != nil {
		return EngineResponse{}, fmt.Errorf("failed to call NMT service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return EngineResponse{}, fmt.Errorf("NMT service returned status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Translation string `json:"translation"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return EngineResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return EngineResponse{
		Translation: result.Translation,
		RawOutput:   result.Translation,
	}, nil
}

