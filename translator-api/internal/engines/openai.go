package engines

import (
	"context"
	"fmt"
	"strings"

	"github.com/sashabaranov/go-openai"
)

type OpenAIEngine struct {
	client *openai.Client
	model  string
}

func NewOpenAIEngine(apiKey, model string) (*OpenAIEngine, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("OpenAI API key is required")
	}

	return &OpenAIEngine{
		client: openai.NewClient(apiKey),
		model:  model,
	}, nil
}

func (e *OpenAIEngine) Name() string {
	return "llm"
}

func (e *OpenAIEngine) Translate(ctx context.Context, req EngineRequest) (EngineResponse, error) {
	// Build the prompt
	prompt := e.buildPrompt(req)

	// Create the chat completion request
	chatReq := openai.ChatCompletionRequest{
		Model:       e.model,
		Messages:    []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: "You are a professional translator. Translate the text exactly as requested, preserving all placeholders and formatting.",
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: prompt,
			},
		},
		Temperature: 0, // Deterministic
		MaxTokens:   2000,
	}

	resp, err := e.client.CreateChatCompletion(ctx, chatReq)
	if err != nil {
		return EngineResponse{}, fmt.Errorf("OpenAI API error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return EngineResponse{}, fmt.Errorf("no response from OpenAI")
	}

	translation := strings.TrimSpace(resp.Choices[0].Message.Content)

	return EngineResponse{
		Translation: translation,
		RawOutput:   translation,
	}, nil
}

// BuildPrompt builds the prompt for the given request (public for trace display)
func (e *OpenAIEngine) BuildPrompt(req EngineRequest) string {
	return e.buildPrompt(req)
}

func (e *OpenAIEngine) buildPrompt(req EngineRequest) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Translate the following text from %s to %s.\n\n", req.SourceLang, req.TargetLang))
	sb.WriteString("Requirements:\n")
	sb.WriteString("- Translate accurately and naturally\n")
	sb.WriteString("- Do NOT add or remove any information\n")
	sb.WriteString("- Preserve all placeholders exactly as they appear (e.g., __PH_1__, __PH_2__)\n")
	sb.WriteString("- Preserve all numbers exactly\n")

	if len(req.Glossary) > 0 {
		sb.WriteString("\nGlossary (apply these exact translations):\n")
		for term, translation := range req.Glossary {
			sb.WriteString(fmt.Sprintf("- %s => %s\n", term, translation))
		}
	}

	sb.WriteString("\nText to translate:\n")
	sb.WriteString(req.Text)
	sb.WriteString("\n\nProvide only the translation, nothing else.")

	return sb.String()
}

