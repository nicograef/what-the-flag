package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// The call settings of every fact call.
const (
	maxTokens = 4000 // per call, thinking included
	effort    = anthropic.OutputConfigEffortMedium
)

// request is one fact call as the model receives it, and the country it drafts for, which the model never receives.
type request struct {
	Code   string
	System string
	User   string
	Schema map[string]any
}

// model is the drafting model; tests fake it, as it is external and paid.
type model interface {
	// countTokens returns the input tokens of a request from the free token-counting endpoint.
	countTokens(ctx context.Context, req request) (int64, error)
	// draft sends a request as a paid call and returns the reply's text.
	draft(ctx context.Context, req request) (string, error)
}

// anthropicModel calls the Claude API with the key from the environment.
type anthropicModel struct {
	client anthropic.Client
	id     string
}

func (m anthropicModel) countTokens(ctx context.Context, req request) (int64, error) {
	res, err := m.client.Messages.CountTokens(ctx, anthropic.MessageCountTokensParams{
		Model:        m.id,
		System:       anthropic.MessageCountTokensParamsSystemUnion{OfString: anthropic.String(req.System)},
		Messages:     []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(req.User))},
		Thinking:     thinking(),
		OutputConfig: outputConfig(req),
	})
	if err != nil {
		return 0, err
	}
	return res.InputTokens, nil
}

// draft returns the reply's text. Any stop reason but end_turn, a refusal or a max_tokens cut among them, fails the call,
// as there is no server-side fallback. It never retries: a failed call stops the batch, and a rerun resumes after the
// recorded calls.
func (m anthropicModel) draft(ctx context.Context, req request) (string, error) {
	msg, err := m.client.Messages.New(ctx, messageParams(m.id, req), option.WithMaxRetries(0)) // a retry after a lost response would bill the call twice
	if err != nil {
		return "", err
	}
	if msg.StopReason != anthropic.StopReasonEndTurn {
		return "", fmt.Errorf("stop reason %s", msg.StopReason)
	}
	var text strings.Builder
	for _, b := range msg.Content {
		if b.Type == "text" {
			text.WriteString(b.Text)
		}
	}
	return text.String(), nil
}

// messageParams is the paid call of a request.
func messageParams(modelID string, req request) anthropic.MessageNewParams {
	return anthropic.MessageNewParams{
		Model:        modelID,
		MaxTokens:    maxTokens,
		System:       []anthropic.TextBlockParam{{Text: req.System}},
		Messages:     []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(req.User))},
		Thinking:     thinking(),
		OutputConfig: outputConfig(req),
	}
}

// thinking is adaptive, as the model always thinks.
func thinking() anthropic.ThinkingConfigParamUnion {
	return anthropic.ThinkingConfigParamUnion{OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{}}
}

// outputConfig sets the effort and constrains the reply to the request's schema.
func outputConfig(req request) anthropic.OutputConfigParam {
	return anthropic.OutputConfigParam{Effort: effort, Format: anthropic.JSONOutputFormatParam{Schema: req.Schema}}
}
