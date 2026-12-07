// SPDX-License-Identifier: AGPL-3.0-or-later

package todoist

import (
	"fmt"
	"sort"
	"strings"
)

// ScopeReport says what a scope kept, for the summary.
type ScopeReport struct {
	// Named are the projects that a --project flag matched, as Todoist names
	// them.
	Named []string
	// Children are the child projects that came in with a named project.
	Children []string
	// LeftOut counts the live projects outside the scope.
	LeftOut int
}

// Scope keeps the projects with the given names, their child projects, and
// every section, task, label and comment that belongs to them. A name matches
// with no regard to case. A name that matches no project is an error that
// lists the names Todoist sent, so the import stops before a write.
//
// The mapper runs on the result as it runs on a whole account. So the rules
// for a task stay in one place, and a scope only takes rows away.
func Scope(data *Sync, names []string) (*Sync, ScopeReport, error) {
	var rep ScopeReport
	if len(names) == 0 {
		return data, rep, nil
	}
	live := map[string]Project{}
	children := map[string][]string{}
	for _, p := range data.Projects {
		if bool(p.IsDeleted) {
			continue
		}
		live[p.ID.String()] = p
		children[p.ParentID.String()] = append(children[p.ParentID.String()], p.ID.String())
	}

	in := map[string]bool{}
	var missing []string
	for _, want := range names {
		key := strings.ToLower(strings.TrimSpace(want))
		found := false
		for _, p := range data.Projects {
			if bool(p.IsDeleted) || strings.ToLower(strings.TrimSpace(p.Name)) != key {
				continue
			}
			found = true
			if !in[p.ID.String()] {
				in[p.ID.String()] = true
				rep.Named = append(rep.Named, strings.TrimSpace(p.Name))
			}
		}
		if !found {
			missing = append(missing, want)
		}
	}
	if len(missing) > 0 {
		all := make([]string, 0, len(live))
		for _, p := range live {
			all = append(all, strings.TrimSpace(p.Name))
		}
		sort.Strings(all)
		return nil, rep, fmt.Errorf("no project is called %s. The projects are: %s",
			quoteList(missing), strings.Join(all, ", "))
	}

	// A child project of a project in scope is in scope too.
	queue := make([]string, 0, len(in))
	for id := range in {
		queue = append(queue, id)
	}
	sort.Strings(queue)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, child := range children[id] {
			if in[child] {
				continue
			}
			in[child] = true
			rep.Children = append(rep.Children, strings.TrimSpace(live[child].Name))
			queue = append(queue, child)
		}
	}
	rep.LeftOut = len(live) - len(in)

	out := &Sync{SyncToken: data.SyncToken, FullSync: data.FullSync}
	for _, p := range data.Projects {
		if in[p.ID.String()] {
			out.Projects = append(out.Projects, p)
		}
	}
	for _, sec := range data.Sections {
		if in[sec.ProjectID.String()] {
			out.Sections = append(out.Sections, sec)
		}
	}
	task := map[string]bool{}
	used := map[string]bool{}
	for _, it := range data.Items {
		if !in[it.ProjectID.String()] {
			continue
		}
		out.Items = append(out.Items, it)
		task[it.ID.String()] = true
		for _, l := range it.Labels {
			used[strings.ToLower(strings.TrimSpace(l))] = true
		}
	}
	for _, n := range data.Notes {
		if t := n.Task().String(); t != "" {
			if task[t] {
				out.Notes = append(out.Notes, n)
			}
		} else if in[n.ProjectID.String()] {
			out.Notes = append(out.Notes, n)
		}
	}
	for _, n := range data.ProjectNotes {
		if in[n.ProjectID.String()] {
			out.ProjectNotes = append(out.ProjectNotes, n)
		}
	}
	// A label is a row of the account, so only the labels that a task in scope
	// carries come along. A saved filter is not about one project, so none do.
	for _, l := range data.Labels {
		if used[strings.ToLower(strings.TrimSpace(l.Name))] {
			out.Labels = append(out.Labels, l)
		}
	}
	for _, c := range data.CompletedInfo {
		if in[c.ProjectID.String()] {
			out.CompletedInfo = append(out.CompletedInfo, c)
		}
	}
	return out, rep, nil
}

func quoteList(list []string) string {
	q := make([]string, len(list))
	for i, s := range list {
		q[i] = fmt.Sprintf("%q", s)
	}
	return strings.Join(q, " or ")
}
