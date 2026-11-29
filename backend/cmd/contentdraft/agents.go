package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"unicode/utf8"
)

// exportedRequest is a call's request as a Claude Code agent reads it: system, user and schema are what the paid
// call sends.
type exportedRequest struct {
	Country   string         `json:"country"`
	Item      string         `json:"item"`
	LeadIDs   []string       `json:"leadIds"`
	System    string         `json:"system"`
	User      string         `json:"user"`
	Schema    map[string]any `json:"schema"`
	MaxTokens int            `json:"maxTokens"`
}

// export writes each call's request to <dir>/<CC>.request.json and the calls' country codes to <dir>/index.json.
// It makes no call.
func export(w io.Writer, dir string, calls, skipped []call) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	countries := make([]string, len(calls))
	for i, c := range calls {
		countries[i] = c.Code
		raw, err := marshalExport(exportedRequest{
			Country: c.Code, Item: c.Item, LeadIDs: leadIDs(c.Leads),
			System: c.Request.System, User: c.Request.User, Schema: c.Request.Schema, MaxTokens: maxTokens,
		})
		if err != nil {
			return err
		}
		if err := root.WriteFile(c.Code+".request.json", raw, 0o600); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "export %s\n", c.Code); err != nil {
			return err
		}
	}
	raw, err := marshalExport(map[string][]string{"countries": countries})
	if err != nil {
		return err
	}
	if err := root.WriteFile("index.json", raw, 0o600); err != nil {
		return err
	}
	for _, c := range skipped {
		if _, err := fmt.Fprintf(w, skipLine, c.Code); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(w, "%d calls exported to %s, %d skipped\n", len(calls), dir, len(skipped))
	return err
}

// marshalExport indents with two spaces and keeps <, > and & as they are, as the user message is tagged data.
func marshalExport(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// replyFiles is the model of an ingest: Claude Code agents wrote each call's reply to <dir>/<CC>.json.
type replyFiles struct {
	dir string
}

func (replyFiles) countTokens(context.Context, request) (int64, error) {
	return 0, errors.New("an ingest counts no tokens")
}

// draft returns the call's reply file. A missing file or a reply outside the request's schema fails the call, as the
// API enforces the schema on a paid call and an agent's reply has no such guarantee.
func (m replyFiles) draft(_ context.Context, req request) (string, error) {
	raw, err := fs.ReadFile(os.DirFS(m.dir), req.Code+".json")
	if err != nil {
		return "", err
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", fmt.Errorf("the reply is no JSON: %w", err)
	}
	if err := conform(req.Schema, v, "reply"); err != nil {
		return "", fmt.Errorf("the reply leaves the schema: %w", err)
	}
	return string(raw), nil
}

// conform reports where v, decoded JSON, leaves schema. It knows the keywords factSchema uses and fails on any other,
// so a schema edit never goes unchecked.
func conform(schema map[string]any, v any, at string) error {
	for k := range schema {
		if !slices.Contains([]string{"type", "properties", "required", "additionalProperties", "items", "minItems", "minLength", "enum"}, k) {
			return fmt.Errorf("%s: the schema keyword %q has no check", at, k)
		}
	}
	switch schema["type"] {
	case "object":
		obj, ok := v.(map[string]any)
		if !ok {
			return fmt.Errorf("%s is no object", at)
		}
		props, _ := schema["properties"].(map[string]any)
		required, _ := schema["required"].([]string)
		for _, k := range required {
			if _, ok := obj[k]; !ok {
				return fmt.Errorf("%s lacks %q", at, k)
			}
		}
		for k, val := range obj {
			sub, ok := props[k].(map[string]any)
			if !ok {
				if schema["additionalProperties"] == false {
					return fmt.Errorf("%s holds the unknown key %q", at, k)
				}
				continue
			}
			if err := conform(sub, val, at+"."+k); err != nil {
				return err
			}
		}
	case "array":
		arr, ok := v.([]any)
		if !ok {
			return fmt.Errorf("%s is no array", at)
		}
		if minItems, ok := schema["minItems"].(int); ok && len(arr) < minItems {
			return fmt.Errorf("%s holds %d items, fewer than %d", at, len(arr), minItems)
		}
		items, _ := schema["items"].(map[string]any)
		for i, val := range arr {
			if err := conform(items, val, fmt.Sprintf("%s[%d]", at, i)); err != nil {
				return err
			}
		}
	case "string":
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("%s is no string", at)
		}
		if minLength, ok := schema["minLength"].(int); ok && utf8.RuneCountInString(s) < minLength {
			return fmt.Errorf("%s is shorter than %d characters", at, minLength)
		}
		if enum, ok := schema["enum"].([]string); ok && !slices.Contains(enum, s) {
			return fmt.Errorf("%s is %q, none of %q", at, s, enum)
		}
	default:
		return fmt.Errorf("%s: the schema type %v has no check", at, schema["type"])
	}
	return nil
}
