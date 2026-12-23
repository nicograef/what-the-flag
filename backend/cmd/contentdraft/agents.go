package main

import (
	"fmt"
	"io"
	"os"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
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
		ids := leadIDs(c.Leads)
		// Unescaped, as the user message is tagged data.
		raw, err := content.MarshalUnescaped(exportedRequest{
			Country: c.Code, InputsHash: c.InputsHash, Item: c.Item, LeadIDs: ids,
			System: factPrompt, User: c.User, Schema: factSchema(ids),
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

// ingest plans the calls exported to dir again and runs the replies Claude Code agents wrote to <dir>/<CC>.json
// through the batch. It skips a country an earlier run ingested, so an ingest that stopped resumes from its export.
func ingest(w io.Writer, dir, modelID string, files content.Files, cat *country.Catalogue, save func([]byte) error) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	var index exportIndex
	if err := content.ReadStrict(root.FS(), "index.json", &index); err != nil {
		return err
	}
	calls, skipped, err := planCalls(files, cat, index.Countries, index.Redraft)
	if err != nil {
		return err
	}
	if err := printSkipped(w, skipped); err != nil {
		return err
	}
	return runBatch(w, root.FS(), modelID, files, calls, save)
}
