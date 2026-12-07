// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/lightheaded/teha/internal/api"
	"github.com/lightheaded/teha/internal/store"
)

// importRig is a teha server that runs on a test port, and a Todoist that
// answers with the recorded payload of the importer tests.
type importRig struct {
	store    *store.Store
	server   *httptest.Server
	mu       sync.Mutex
	requests int
}

func newImportRig(t *testing.T) *importRig {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "server.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	rig := &importRig{store: st}
	routes := api.New(st, "owner-token", slog.New(slog.DiscardHandler)).Routes()
	rig.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rig.mu.Lock()
		rig.requests++
		rig.mu.Unlock()
		routes.ServeHTTP(w, r)
	}))
	t.Cleanup(rig.server.Close)

	payload, err := os.ReadFile(filepath.Join("..", "..", "internal", "todoist", "testdata", "sync.json"))
	if err != nil {
		t.Fatal(err)
	}
	todoist := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	}))
	t.Cleanup(todoist.Close)

	t.Setenv("TEHA_TODOIST_ENDPOINT", todoist.URL)
	t.Setenv("TEHA_TOKEN", "owner-token")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Chdir(t.TempDir())
	return rig
}

func (r *importRig) importedTasks(t *testing.T) []string {
	t.Helper()
	delta, err := r.store.Pull(0)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, task := range delta.Tasks {
		if task.SourceRef != nil && strings.HasPrefix(*task.SourceRef, "todoist:") {
			out = append(out, *task.SourceRef)
		}
	}
	return out
}

func TestImportToAServerThatRuns(t *testing.T) {
	rig := newImportRig(t)
	if code := runImport([]string{"--token", "test", "--server", rig.server.URL, "--project", "Work"}); code != 0 {
		t.Fatalf("the import exited with %d", code)
	}
	got := rig.importedTasks(t)
	if len(got) != 5 {
		t.Errorf("the server holds %d imported tasks, want the 5 of Work and its child: %v", len(got), got)
	}
	if _, err := os.Stat("teha.db"); err == nil {
		t.Error("the import opened a database file next to the server")
	}

	// A second run writes nothing: the version of the server stays.
	before, err := rig.store.Version()
	if err != nil {
		t.Fatal(err)
	}
	if code := runImport([]string{"--token", "test", "--server", rig.server.URL, "--project", "Work"}); code != 0 {
		t.Fatalf("the second import exited with %d", code)
	}
	after, err := rig.store.Version()
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Errorf("the second run moved the version from %d to %d", before, after)
	}
}

func TestImportToAServerRefusesABadToken(t *testing.T) {
	rig := newImportRig(t)
	t.Setenv("TEHA_TOKEN", "wrong")
	if code := runImport([]string{"--token", "test", "--server", rig.server.URL}); code == 0 {
		t.Fatal("the import went on with a token that the server refused")
	}
	if got := rig.importedTasks(t); len(got) != 0 {
		t.Errorf("rows arrived with a bad token: %v", got)
	}
}

func TestImportWithDBAndServerStopsBeforeAWrite(t *testing.T) {
	rig := newImportRig(t)
	db := filepath.Join(t.TempDir(), "other.db")
	if code := runImport([]string{"--token", "test", "--db", db, "--server", rig.server.URL}); code != 2 {
		t.Fatalf("the import exited with %d, want 2", code)
	}
	if _, err := os.Stat(db); err == nil {
		t.Error("the import made the database file")
	}
	if rig.requests != 0 {
		t.Errorf("the import sent %d requests to the server", rig.requests)
	}
}
