package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"unicode/utf8"
)

// exportedRequest is a call's request as a Claude Code agent reads it: system, user and schema are what the paid
// call sends. InputsHash binds the agent's reply to the inputs it was drafted from.
type exportedRequest struct {
	Country    string         `json:"country"`
	InputsHash string         `json:"inputsHash"`
	Item       string         `json:"item"`
	LeadIDs    []string       `json:"leadIds"`
	System     string         `json:"system"`
	User       string         `json:"user"`
	Schema     map[string]any `json:"schema"`
	MaxTokens  int            `json:"maxTokens"`
}

// export writes each call's request to <dir>/<CC>.request.json and the calls' country codes to <dir>/index.json.
// It makes no call, and refuses a directory that holds files, as an old reply there would answer a new request.
func export(w io.Writer, dir string, calls, skipped []call, redraft bool) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	if entries, err := os.ReadDir(dir); err != nil {
		return err
	} else if len(entries) > 0 {
		return fmt.Errorf("%s already holds files; export into an empty directory", dir)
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
			Country: c.Code, InputsHash: c.InputsHash, Item: c.Item, LeadIDs: leadIDs(c.Leads),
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
	raw, err := marshalExport(exportIndex{Countries: countries, Redraft: redraft})
	if err != nil {
		return err
	}
	if err := root.WriteFile("index.json", raw, 0o600); err != nil {
		return err
	}
	if err := printSkipped(w, skipped); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%d calls exported to %s, %d skipped\n", len(calls), dir, len(skipped))
	return err
}

// exportIndex lists an export's countries in call order, and whether it ignored the recorded-call skip.
type exportIndex struct {
	Countries []string `json:"countries"`
	Redraft   bool     `json:"redraft"`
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

// replyFiles drafts an ingest's calls: Claude Code agents wrote each call's reply to <dir>/<CC>.json, beside the
// request export wrote. hashes holds each planned call's current inputs hash.
type replyFiles struct {
	dir    string
	hashes map[string]string
}

// newReplyFiles binds an ingest to the export in dir: both redraft or neither, and the planned calls must be exactly
// the countries of its index.json, so no exported country is left out silently and no unexported one is ingested.
func newReplyFiles(dir string, calls []call, redraft bool) (replyFiles, error) {
	var index exportIndex
	if err := readExport(dir, "index.json", &index); err != nil {
		return replyFiles{}, err
	}
	if index.Redraft != redraft {
		return replyFiles{}, fmt.Errorf("the export in %s has redraft %t, the ingest %t; ingest as exported", dir, index.Redraft, redraft)
	}
	planned := make([]string, len(calls))
	hashes := make(map[string]string, len(calls))
	for i, c := range calls {
		planned[i] = c.Code
		hashes[c.Code] = c.InputsHash
	}
	slices.Sort(planned)
	exported := slices.Sorted(slices.Values(index.Countries))
	if !slices.Equal(planned, exported) {
		return replyFiles{}, fmt.Errorf("the planned calls %v are not the exported countries %v of %s; ingest the export's scope or re-export",
			planned, exported, dir)
	}
	return replyFiles{dir: dir, hashes: hashes}, nil
}

// readExport decodes the JSON file name of dir.
func readExport(dir, name string, v any) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	raw, err := root.ReadFile(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// draft returns the call's reply file. It fails the call when the call's inputs changed since export, as the reply
// would be recorded under inputs it was not drafted from, or when the reply is missing or outside the request's schema,
// as the API enforces the schema on a paid call and an agent's reply has no such guarantee.
func (m replyFiles) draft(_ context.Context, req request) (string, error) {
	var exported exportedRequest
	if err := readExport(m.dir, req.Code+".request.json", &exported); err != nil {
		return "", err
	}
	if exported.InputsHash != m.hashes[req.Code] {
		return "", errors.New("inputs changed since export; re-export")
	}
	root, err := os.OpenRoot(m.dir)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	raw, err := root.ReadFile(req.Code + ".json")
	if err != nil {
		return "", err
	}
	schema, err := compileSchema(req.Schema, "schema")
	if err != nil {
		return "", err
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", fmt.Errorf("the reply is no JSON: %w", err)
	}
	if err := schema.conform(v, "reply"); err != nil {
		return "", fmt.Errorf("the reply leaves the schema: %w", err)
	}
	return string(raw), nil
}

// schemaNode is a compiled reply schema: the subset of JSON Schema factSchema uses.
type schemaNode struct {
	typ        string
	properties map[string]*schemaNode
	required   []string
	closed     bool // additionalProperties is false
	items      *schemaNode
	minItems   int
	minLength  int
	enum       []string
}

// compileSchema walks the whole schema and fails on a keyword it has no check for, or on a keyword value of another
// type than factSchema gives it, so no part of a schema edit goes unchecked, even where no reply reaches.
func compileSchema(schema map[string]any, at string) (*schemaNode, error) {
	n := &schemaNode{}
	for k, v := range schema {
		ok, err := n.compileKeyword(k, v, at)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("%s: the schema keyword %q has a value of type %T", at, k, v)
		}
	}
	switch {
	case n.typ != "object" && n.typ != "array" && n.typ != "string":
		return nil, fmt.Errorf("%s: the schema type %q has no check", at, n.typ)
	case n.typ == "array" && n.items == nil:
		return nil, fmt.Errorf("%s: an array schema without items", at)
	}
	return n, nil
}

// compileKeyword sets the keyword k of n from v and reports whether v has the type the keyword takes.
func (n *schemaNode) compileKeyword(k string, v any, at string) (ok bool, err error) {
	ok = true
	switch k {
	case "type":
		n.typ, ok = v.(string)
	case "properties":
		var props map[string]any
		if props, ok = v.(map[string]any); ok {
			n.properties = make(map[string]*schemaNode, len(props))
			for name, p := range props {
				if n.properties[name], err = compileSubschema(p, at+"."+name); err != nil {
					return false, err
				}
			}
		}
	case "required":
		n.required, ok = v.([]string)
	case "additionalProperties":
		var additional bool
		additional, ok = v.(bool)
		n.closed = !additional
	case "items":
		if n.items, err = compileSubschema(v, at+"[]"); err != nil {
			return false, err
		}
	case "minItems":
		n.minItems, ok = v.(int)
	case "minLength":
		n.minLength, ok = v.(int)
	case "enum":
		n.enum, ok = v.([]string)
	default:
		return false, fmt.Errorf("%s: the schema keyword %q has no check", at, k)
	}
	return ok, nil
}

func compileSubschema(v any, at string) (*schemaNode, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s: a subschema of type %T", at, v)
	}
	return compileSchema(m, at)
}

// conform reports where v, decoded JSON, leaves the schema.
func (n *schemaNode) conform(v any, at string) error {
	switch n.typ {
	case "object":
		return n.conformObject(v, at)
	case "array":
		return n.conformArray(v, at)
	case "string":
		return n.conformString(v, at)
	}
	return nil
}

func (n *schemaNode) conformObject(v any, at string) error {
	obj, ok := v.(map[string]any)
	if !ok {
		return fmt.Errorf("%s is no object", at)
	}
	for _, k := range n.required {
		if _, ok := obj[k]; !ok {
			return fmt.Errorf("%s lacks %q", at, k)
		}
	}
	for k, val := range obj {
		sub, ok := n.properties[k]
		if !ok {
			if n.closed {
				return fmt.Errorf("%s holds the unknown key %q", at, k)
			}
			continue
		}
		if err := sub.conform(val, at+"."+k); err != nil {
			return err
		}
	}
	return nil
}

func (n *schemaNode) conformArray(v any, at string) error {
	arr, ok := v.([]any)
	if !ok {
		return fmt.Errorf("%s is no array", at)
	}
	if len(arr) < n.minItems {
		return fmt.Errorf("%s holds %d items, fewer than %d", at, len(arr), n.minItems)
	}
	for i, val := range arr {
		if err := n.items.conform(val, fmt.Sprintf("%s[%d]", at, i)); err != nil {
			return err
		}
	}
	return nil
}

func (n *schemaNode) conformString(v any, at string) error {
	s, ok := v.(string)
	if !ok {
		return fmt.Errorf("%s is no string", at)
	}
	if utf8.RuneCountInString(s) < n.minLength {
		return fmt.Errorf("%s is shorter than %d characters", at, n.minLength)
	}
	if n.enum != nil && !slices.Contains(n.enum, s) {
		return fmt.Errorf("%s is %q, none of %q", at, s, n.enum)
	}
	return nil
}
