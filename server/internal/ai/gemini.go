package ai

import (
	"context"
	"log/slog"
	"slices"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/genai"
)

const (
	ProviderGemini Provider = "gemini"

	Gemini3Pro    string = "gemini-3-pro-preview"
	Gemini3Flash  string = "gemini-3-flash-preview"
	Gemini25Pro   string = "gemini-2.5.pro"
	Gemini25Flash string = "gemini-2.5-flash"
)

var EmbeddingDimensions int32 = 1536

var GeminiModels = []string{
	Gemini3Pro,
	Gemini25Pro,
	Gemini25Flash,
}

// IsValidGeminiModel checks if a given model name is a valid Gemini AI Model.
func IsValidGeminiModel(model string) bool {
	return slices.Contains(GeminiModels, model)
}

type GeminiAgent struct {
	client          *genai.Client
	model           string
	name            string
	reasoningLevel  ReasoningLevel
	reasponseSchema map[string]any
	systemPrompt    string
	tracingEnabled  bool
	logger          *slog.Logger
}

func NewGeminiEmbedder() (Embedder, error) {
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{})
	if err != nil {
		return nil, err
	}

	return &GeminiAgent{
		client: client,
	}, nil
}

func NewGeminiAgent(opts *AgentOptions) (Agent, error) {
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{})
	if err != nil {
		return nil, err
	}

	agent := &GeminiAgent{
		client:          client,
		model:           opts.Model,
		name:            opts.Name,
		reasoningLevel:  opts.ReasoningLevel,
		reasponseSchema: opts.ResponseSchema.Schema,
		systemPrompt:    opts.SystemPrompt,
		tracingEnabled:  opts.TracingEnabled,
		logger:          slog.With("name", opts.Name, "model", opts.Model),
	}

	return agent, nil
}

func (a *GeminiAgent) Model() string      { return a.model }
func (a *GeminiAgent) Name() string       { return a.name }
func (a *GeminiAgent) Provider() Provider { return ProviderGemini }

func (a *GeminiAgent) createEmbedding(ctx context.Context, text string, taskType string) ([]float32, error) {
	result, err := a.client.Models.EmbedContent(
		ctx,
		"gemini-embedding-001",
		[]*genai.Content{
			genai.NewContentFromText(text, genai.RoleModel),
		},
		&genai.EmbedContentConfig{
			TaskType:             taskType,
			OutputDimensionality: &EmbeddingDimensions,
		},
	)
	if err != nil {
		return nil, err
	}

	return result.Embeddings[0].Values, nil
}

func (a *GeminiAgent) EmbedDocument(ctx context.Context, text string) ([]float32, error) {
	return a.createEmbedding(ctx, text, "RETRIEVAL_DOCUMENT")
}

func (a *GeminiAgent) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	return a.createEmbedding(ctx, text, "RETRIEVAL_QUERY")
}

func (a *GeminiAgent) Run(ctx context.Context, prompt string) (string, error) {
	var traceCtx context.Context
	var span trace.Span

	a.logger.Info("starting agent")
	if a.tracingEnabled {
		traceCtx, span = startAgentTrace(ctx, a, prompt)
		defer span.End()
		ctx = traceCtx
	}

	params := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				{Text: a.systemPrompt},
			},
		},
	}

	if a.reasoningLevel != "" {
		params.ThinkingConfig = &genai.ThinkingConfig{
			ThinkingLevel:   genai.ThinkingLevel(a.reasoningLevel.ToUpper()),
			IncludeThoughts: false,
		}
	}

	if a.reasponseSchema != nil {
		params.ResponseMIMEType = "application/json"
		params.ResponseJsonSchema = a.reasponseSchema
	}

	response, err := a.client.Models.GenerateContent(
		ctx,
		a.model,
		genai.Text(prompt),
		params,
	)
	if err != nil {
		a.logger.Error("agent request failed", "error", err)
		if span != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		return "", err
	}

	output := response.Text()
	if span != nil {
		span.SetAttributes(attribute.String("output", output))
	}
	a.logger.Info("received agent response")
	return output, nil
}
