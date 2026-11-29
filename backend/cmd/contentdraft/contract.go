package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"slices"
)

//go:embed prompts/facts.md
var factsPrompt string

// factPrompt returns the system prompt of a fact call: the prompt contract and the editorial rules it quotes.
func factPrompt() string {
	return factsPrompt
}

// factSchema returns the reply schema of a fact call; a draft's lead is one of the call's lead ids, or empty for none.
func factSchema(leadIDs []string) map[string]any {
	str := map[string]any{"type": "string"}
	text := map[string]any{"type": "string", "minLength": 1}
	object := func(props map[string]any) map[string]any {
		required := make([]string, 0, len(props))
		for k := range props {
			required = append(required, k)
		}
		slices.Sort(required)
		return map[string]any{"type": "object", "additionalProperties": false, "required": required, "properties": props}
	}
	draft := object(map[string]any{
		"anchor": str,
		"text":   object(map[string]any{"de": text, "en": text}),
		"refs": map[string]any{
			"type": "array", "minItems": 1,
			"items": object(map[string]any{"subject": str, "property": str, "value": str}),
		},
		"lead": map[string]any{"type": "string", "enum": append([]string{""}, leadIDs...)},
	})
	return object(map[string]any{"drafts": map[string]any{"type": "array", "items": draft}})
}

// contractVersion returns the first 12 hex characters of the SHA-256 over the fact prompt and its reply schema,
// so a prompt or schema edit redrafts every call.
func contractVersion() string {
	schema, err := json.Marshal(factSchema(nil))
	if err != nil {
		panic(err) // a literal map of strings always marshals
	}
	sum := sha256.Sum256(append([]byte(factPrompt()+"\x00"), schema...))
	return hex.EncodeToString(sum[:])[:12]
}
