// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"net/http"

	"github.com/lightheaded/teha/internal/store"
	"github.com/lightheaded/teha/internal/todoist"
)

// serverBatch is the largest number of commands that the sync endpoint takes
// in one request.
const serverBatch = 200

// serverTarget sends the commands of an import to a server that runs, as the
// account of the token. The server applies them as it applies the commands of
// any client, so every device of the account pulls the rows at its next sync.
type serverTarget struct {
	c *client
}

// Existing reads the whole account with one full pull.
func (s serverTarget) Existing() (*todoist.Existing, error) {
	var resp struct {
		Projects []store.Project `json:"projects"`
		Sections []store.Section `json:"sections"`
		Labels   []store.Label   `json:"labels"`
		Tasks    []store.Task    `json:"tasks"`
		Inbox    string          `json:"inbox"`
	}
	body := map[string]any{"since": 0, "commands": []store.Command{}}
	if err := s.c.do(http.MethodPost, "/v1/sync", body, &resp); err != nil {
		return nil, err
	}
	return todoist.NewExisting(resp.Inbox, resp.Projects, resp.Sections, resp.Labels, resp.Tasks), nil
}

// Apply sends one batch and asks for no rows back.
func (s serverTarget) Apply(cmds []store.Command) (int64, []store.Result, error) {
	var resp syncResponse
	body := map[string]any{"since": noPull, "commands": cmds}
	if err := s.c.do(http.MethodPost, "/v1/sync", body, &resp); err != nil {
		return 0, nil, err
	}
	return resp.Version, resp.Applied, nil
}

// Version asks the server for its version with an empty batch.
func (s serverTarget) Version() (int64, error) {
	v, _, err := s.Apply([]store.Command{})
	return v, err
}
