package ai

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/responses"
	"github.com/openai/openai-go/shared"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const (
	ProviderOpenAI Provider = "openai"

	GPT51    = "gpt-5.1"
	GPT5Pro  = "gpt-5-pro"
	GPT50    = "gpt-5"
	GPT5Mini = "gpt-5-mini"
	GPT5Nano = "gpt-5-nano"
)

var OpenAIModels = []string{
	GPT51,
	GPT5Pro,
	GPT50,
	GPT5Mini,
	GPT5Nano,
}

// IsValidOpenAIModel checks if a given model name is a valid OpenAI Model.
func IsValidOpenAIModel(model string) bool {
	return slices.Contains(OpenAIModels, model)
}

type OpenAIAgent struct {
	client         openai.Client
	model          openai.ChatModel
	name           string
	reasoningLevel ReasoningLevel
	responseSchema *responses.ResponseFormatJSONSchemaJSONSchema
	systemPrompt   string
	tracingEnabled bool
}

func NewOpenAIAgent(opts *AgentOptions) (Agent, error) {
	agent := &OpenAIAgent{
		client:         openai.NewClient(),
		model:          opts.Model,
		name:           opts.Name,
		reasoningLevel: opts.ReasoningLevel,
		systemPrompt:   opts.SystemPrompt,
		tracingEnabled: opts.TracingEnabled,
	}

	if opts.ResponseSchema != nil {
		agent.responseSchema = &responses.ResponseFormatJSONSchemaJSONSchema{
			Name:        opts.ResponseSchema.Name,
			Description: opts.ResponseSchema.Description,
			Schema:      opts.ResponseSchema.Schema,
			Strict:      true,
		}
	}

	return agent, nil
}

func (a *OpenAIAgent) Model() string {
	return a.model
}

func (a *OpenAIAgent) Name() string {
	return a.name
}

func (a *OpenAIAgent) Provider() Provider {
	return ProviderOpenAI
}

func (a *OpenAIAgent) createEmbedding(ctx context.Context, text string) ([]float32, error) {
	response, err := a.client.Embeddings.New(
		ctx,
		openai.EmbeddingNewParams{
			Model: "text-embedding-3-small",
			Input: openai.EmbeddingNewParamsInputUnion{
				OfString: openai.String(text),
			},
		},
	)
	if err != nil {
		return nil, err
	}

	return castToFloat32(response.Data[0].Embedding), nil
}

func (a *OpenAIAgent) EmbedDocument(ctx context.Context, text string) ([]float32, error) {
	return a.createEmbedding(ctx, text)
}

func (a *OpenAIAgent) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	return a.createEmbedding(ctx, text)
}

func (a *OpenAIAgent) Run(ctx context.Context, prompt string) (string, error) {
	var traceCtx context.Context
	var span trace.Span
	if a.tracingEnabled {
		traceCtx, span = startAgentTrace(ctx, a, prompt)
		defer span.End()
		ctx = traceCtx
	}

	params := responses.ResponseNewParams{
		Model:        a.model,
		Instructions: openai.String(a.systemPrompt),
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String(prompt),
		},
	}

	if a.reasoningLevel != "" {
		params.Reasoning = shared.ReasoningParam{
			Effort: shared.ReasoningEffort(a.reasoningLevel),
		}
	}

	if a.responseSchema != nil {
		params.Text = responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigParamOfJSONSchema(
				a.responseSchema.Name,
				a.responseSchema.Schema,
			),
		}
	}

	response, err := a.client.Responses.New(ctx, params)
	if span != nil && response != nil {
		usage, _ := json.Marshal(response.Usage)
		span.SetAttributes(attribute.String("usage", string(usage)))
	}

	if err != nil {
		if span != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		return "", err
	}

	output := response.OutputText()
	if span != nil {
		span.SetAttributes(attribute.String("output", output))
	}
	return output, nil
}
