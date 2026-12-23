package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/nicograef/what-the-flag/internal/content"
)

// exportedRequest holds a call's request. InputsHash binds the agent's reply to the inputs it was drafted from.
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

// export refuses a directory that holds files, as an old reply there would answer a new request.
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
		// Unescaped, as the user message is tagged data.
		raw, err := content.MarshalUnescaped(exportedRequest{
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
	raw, err := content.MarshalUnescaped(exportIndex{Countries: countries, Redraft: redraft})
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

type exportIndex struct {
	Countries []string `json:"countries"`
	Redraft   bool     `json:"redraft"`
}

// replyFiles drafts an ingest's calls from the replies Claude Code agents wrote to <dir>/<CC>.json.
type replyFiles struct {
	dir string
}

// newReplyFiles requires each planned call to be exported and each exported country to be planned or skipped. A
// skipped one was ingested by an earlier run, so an ingest that stopped resumes from the same export.
func newReplyFiles(dir string, calls, skipped []call, redraft bool) (replyFiles, error) {
	var index exportIndex
	if err := readExport(dir, "index.json", &index); err != nil {
		return replyFiles{}, err
	}
	if index.Redraft != redraft {
		return replyFiles{}, fmt.Errorf("the export in %s has redraft %t, the ingest %t; ingest as exported", dir, index.Redraft, redraft)
	}
	for _, c := range calls {
		if !slices.Contains(index.Countries, c.Code) {
			return replyFiles{}, fmt.Errorf("%s does not export %s; ingest the export's scope or re-export", dir, c.Code)
		}
	}
	for _, code := range index.Countries {
		isCode := func(c call) bool { return c.Code == code }
		if !slices.ContainsFunc(calls, isCode) && !slices.ContainsFunc(skipped, isCode) {
			return replyFiles{}, fmt.Errorf("the scope leaves out %s, which %s exports; ingest the export's scope", code, dir)
		}
	}
	return replyFiles{dir: dir}, nil
}

func readExportFile(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(name)
}

func readExport(dir, name string, v any) error {
	raw, err := readExportFile(dir, name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// draft fails when the inputs changed since export, as the reply would be recorded under inputs it was not drafted
// from.
func (m replyFiles) draft(c call) ([]byte, error) {
	var exported exportedRequest
	if err := readExport(m.dir, c.Code+".request.json", &exported); err != nil {
		return nil, err
	}
	if exported.InputsHash != c.InputsHash {
		return nil, errors.New("inputs changed since export; re-export")
	}
	return readExportFile(m.dir, c.Code+".json")
}
