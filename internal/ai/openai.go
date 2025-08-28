package ai

import (
	"context"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/responses"
	"github.com/openai/openai-go/shared"
)

type OpenAIAgent struct {
	client         openai.Client
	model          openai.ChatModel
	name           string
	reasoningLevel ReasoningLevel
	responseSchema *responses.ResponseFormatJSONSchemaJSONSchema
	systemPrompt   string
}

func NewOpenAIAgent(opts *AgentOptions) (*OpenAIAgent, error) {
	agent := &OpenAIAgent{
		client:         openai.NewClient(),
		model:          opts.Model,
		name:           opts.Name,
		reasoningLevel: opts.ReasoningLevel,
		systemPrompt:   opts.SystemPrompt,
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

func (a *OpenAIAgent) Run(ctx context.Context, prompt string) (string, error) {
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
	if err != nil {
		return "", err
	}

	output := response.OutputText()
	return output, nil
}
