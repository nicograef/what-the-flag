package main

import (
	"context"
	"errors"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// The call settings of every fact call.
const (
	maxTokens = 4000 // per call, thinking included
	effort    = anthropic.OutputConfigEffortMedium
)

// request is one fact call as the model receives it.
type request struct {
	System string
	User   string
	Schema map[string]any
}

// model is the drafting model; tests fake it, as it is external and paid.
type model interface {
	// countTokens returns the input tokens of a request from the free token-counting endpoint.
	countTokens(ctx context.Context, req request) (int64, error)
	// draft sends a request as a paid call.
	draft(ctx context.Context, req request) (string, error)
}

// anthropicModel calls the Claude API with the key from the environment.
type anthropicModel struct {
	client anthropic.Client
	id     string
}

func (m anthropicModel) countTokens(ctx context.Context, req request) (int64, error) {
	res, err := m.client.Messages.CountTokens(ctx, anthropic.MessageCountTokensParams{
		Model:    m.id,
		System:   anthropic.MessageCountTokensParamsSystemUnion{OfString: anthropic.String(req.System)},
		Messages: []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(req.User))},
		Thinking: anthropic.ThinkingConfigParamUnion{OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{}},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: effort,
			Format: anthropic.JSONOutputFormatParam{Schema: req.Schema},
		},
	})
	if err != nil {
		return 0, err
	}
	return res.InputTokens, nil
}

func (m anthropicModel) draft(context.Context, request) (string, error) {
	return "", errors.New("the paid batch is not built yet")
}
