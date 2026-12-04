// SPDX-License-Identifier: AGPL-3.0-or-later

package todoist

import (
	"bytes"
	"sort"
	"strings"
	"testing"
)

// The fixture holds Inbox, Home, Work, "Work follow-up" (a child of Work) and
// an archived "Old trip".

func titles(t *testing.T, data *Sync) []string {
	t.Helper()
	var out []string
	for _, it := range data.Items {
		out = append(out, it.ID.String())
	}
	sort.Strings(out)
	return out
}

func TestScopeKeepsTheNamedProjectsAndTheirChildren(t *testing.T) {
	data := readFixture(t, fixtureServer(t).URL)
	got, rep, err := Scope(data, []string{"WORK"})
	if err != nil {
		t.Fatal(err)
	}
	if ids := titles(t, got); strings.Join(ids, ",") != "5006,5007,5008,5009,5012" {
		t.Errorf("tasks in scope = %v, want the four of Work and the one of its child", ids)
	}
	if len(got.Sections) != 1 || got.Sections[0].Name != "Next actions" {
		t.Errorf("sections in scope = %+v, want Next actions only", got.Sections)
	}
	if len(got.Labels) != 1 || got.Labels[0].Name != "deep-work" {
		t.Errorf("labels in scope = %+v, want deep-work only", got.Labels)
	}
	if len(got.Notes) != 0 || len(got.ProjectNotes) != 1 {
		t.Errorf("comments in scope: %d task, %d project, want 0 and 1", len(got.Notes), len(got.ProjectNotes))
	}
	if len(got.Filters) != 0 {
		t.Error("a saved filter came along with a scope")
	}
	if strings.Join(rep.Named, ",") != "Work" || strings.Join(rep.Children, ",") != "Work follow-up" {
		t.Errorf("report = %+v", rep)
	}
	if rep.LeftOut != 3 {
		t.Errorf("projects left out = %d, want 3", rep.LeftOut)
	}
}

func TestScopeTakesTheFlagMoreThanOnce(t *testing.T) {
	data := readFixture(t, fixtureServer(t).URL)
	got, rep, err := Scope(data, []string{"home", "Inbox"})
	if err != nil {
		t.Fatal(err)
	}
	if ids := titles(t, got); strings.Join(ids, ",") != "5001,5002,5003,5004,5005,5010,5011,5099" {
		t.Errorf("tasks in scope = %v", ids)
	}
	if len(rep.Named) != 2 {
		t.Errorf("named = %v, want two", rep.Named)
	}
}

func TestScopeWithAWrongNameStopsAndListsTheNames(t *testing.T) {
	data := readFixture(t, fixtureServer(t).URL)
	_, _, err := Scope(data, []string{"Work", "Garden"})
	if err == nil {
		t.Fatal("a name that matches nothing did not stop the import")
	}
	for _, want := range []string{`"Garden"`, "Home", "Inbox", "Work follow-up"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the message %q does not name %s", err, want)
		}
	}
}

func TestScopedImportWritesNoOtherTask(t *testing.T) {
	data := readFixture(t, fixtureServer(t).URL)
	st := openTestStore(t)
	scoped, rep, err := Scope(data, []string{"Work"})
	if err != nil {
		t.Fatal(err)
	}
	sum, err := Import(st, scoped, Options{})
	if err != nil {
		t.Fatal(err)
	}
	sum.Scope = &rep
	delta, err := st.Pull(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range delta.Tasks {
		src := ""
		if task.SourceRef != nil {
			src = *task.SourceRef
		}
		switch src {
		case "todoist:5006", "todoist:5007", "todoist:5008", "todoist:5009", "todoist:5012":
		default:
			t.Errorf("a task outside the scope arrived: %s %q", src, task.Title)
		}
	}
	var out bytes.Buffer
	sum.Write(&out)
	for _, want := range []string{"Scope: Work.", "Child projects that came with them: Work follow-up.", "Projects left out: 3."} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the summary does not say %q:\n%s", want, out.String())
		}
	}

	// A wider scope later writes only the rows of the new project.
	wider, _, err := Scope(data, []string{"Work", "Home"})
	if err != nil {
		t.Fatal(err)
	}
	again, err := Import(st, wider, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if again.Tasks != 4 || again.TasksPresent != 5 || again.Projects != 1 {
		t.Errorf("the wider run wrote %d tasks and %d projects and found %d tasks, want 4, 1 and 5",
			again.Tasks, again.Projects, again.TasksPresent)
	}
}
