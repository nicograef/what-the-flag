package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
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
		if err := os.WriteFile(filepath.Join(dir, c.Code+".request.json"), raw, 0o644); err != nil {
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
	if err := os.WriteFile(filepath.Join(dir, "index.json"), raw, 0o644); err != nil {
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
