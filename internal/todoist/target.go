// SPDX-License-Identifier: AGPL-3.0-or-later

package todoist

import "github.com/lightheaded/teha/internal/store"

// Target is where an import writes: a database file, or a server that runs.
//
// The mapper needs two things from it. Existing gives the rows of the account
// that are already there, so a second run reuses them. Apply writes one batch
// of commands. Each command carries a uuid that comes from the Todoist id, so
// a target that saw the command before applies nothing.
type Target interface {
	Existing() (*Existing, error)
	Apply(cmds []store.Command) (version int64, results []store.Result, err error)
	Version() (int64, error)
}

// DB writes into a database file directly. The server must not run on the
// same file at the same time.
type DB struct {
	Store *store.Store
}

// Existing reads the live rows of the owner.
func (d DB) Existing() (*Existing, error) {
	projects, err := d.Store.Projects()
	if err != nil {
		return nil, err
	}
	labels, err := d.Store.Labels()
	if err != nil {
		return nil, err
	}
	sections, err := d.Store.Sections()
	if err != nil {
		return nil, err
	}
	delta, err := d.Store.Pull(0)
	if err != nil {
		return nil, err
	}
	return NewExisting(store.InboxID, projects, sections, labels, delta.Tasks), nil
}

// Apply writes one batch in one transaction.
func (d DB) Apply(cmds []store.Command) (int64, []store.Result, error) {
	return d.Store.Apply(cmds)
}

// Version reads the version of the file.
func (d DB) Version() (int64, error) {
	return d.Store.Version()
}
