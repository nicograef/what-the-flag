package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	maxTokens = 4000 // per call, thinking included
	effort    = anthropic.OutputConfigEffortMedium
)

// request carries the country it drafts for, which the model never receives.
type request struct {
	Code   string
	System string
	User   string
	Schema map[string]any
}

// anthropicModel's methods are passed as funcs, so tests fake the external, paid model with plain functions.
type anthropicModel struct {
	client anthropic.Client
	id     string
}

// countTokens uses the free token-counting endpoint.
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

// draft fails on any stop reason but end_turn, as there is no server-side fallback. It never retries: a rerun resumes
// after the recorded calls.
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

func outputConfig(req request) anthropic.OutputConfigParam {
	return anthropic.OutputConfigParam{Effort: effort, Format: anthropic.JSONOutputFormatParam{Schema: req.Schema}}
}
