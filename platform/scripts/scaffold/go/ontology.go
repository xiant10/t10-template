package main

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/xiant10/t10-modkit/module"
	"github.com/xiant10/t10-modkit/ontology"
	"github.com/xiant10/t10-modkit/ontology/search"
)

// The module's ontology (platform/docs/module.md, "Model its ontology"): its records as object
// types, and what may be done to them as action types, each over the module's own reads and
// commands. t10-modkit builds the descriptor at /v1/ontology, the object, action and proposal
// routes, and the __id___describe, _search, _get and _propose agent tools from them, so they
// can't drift apart. Agents only draft (tier propose); a person confirms each draft.
//
// The example is notes, kept in memory, whose state moves by declared transitions. Replace it
// with the module's own records, read and written through its own tables. Drafts and undo
// entries are in the module's database already (main.go).

// useAction is the permission the example's actions need; a tenant admin holds every one.
const useAction = "__id__:use"

// ontologyVersion is the core's version: raise it whenever an object or action type changes.
const ontologyVersion = 1

type note struct {
	ID, Title, Body, State, Author string
	// Shared notes are for everyone in the company with __id__:use; the rest only for their author.
	Shared   bool
	Revision int64
	Updated  time.Time
}

// notes is the example's store: each tenant's notes.
type notes struct {
	mu      sync.Mutex
	tenants map[string][]*note
	seed    bool
}

// newNotes keeps notes in memory. With seed, each tenant starts with example notes, so the app
// and make contract have something to show when the module runs alone.
func newNotes(seed bool) *notes { return &notes{tenants: map[string][]*note{}, seed: seed} }

func (n *notes) tenant(id string) []*note {
	if _, ok := n.tenants[id]; !ok && n.seed {
		at := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
		n.tenants[id] = []*note{
			{ID: "n_welcome", Title: "Welcome", Body: "An example note.", State: "open", Author: "usr_example", Shared: true, Revision: 1, Updated: at},
			{ID: "n_second", Title: "Second note", State: "open", Author: "usr_example", Shared: true, Revision: 1, Updated: at.Add(time.Hour)},
			{ID: "n_third", Title: "Third note", State: "open", Author: "usr_example", Shared: true, Revision: 1, Updated: at.Add(2 * time.Hour)},
			{ID: "n_private", Title: "Someone's own note", State: "open", Author: "usr_example", Revision: 1, Updated: at.Add(3 * time.Hour)},
			{ID: "n_archived", Title: "An archived note", State: "archived", Author: "usr_example", Shared: true, Revision: 1, Updated: at.Add(-time.Hour)},
			// The person a module running alone signs in as writes these, so they may archive and
			// reopen them, and make contract finds both steps.
			{ID: "n_mine", Title: "My own note", State: "open", Author: "usr_alone", Revision: 1, Updated: at.Add(-2 * time.Hour)},
			{ID: "n_mine_archived", Title: "My archived note", State: "archived", Author: "usr_alone", Revision: 1, Updated: at.Add(-3 * time.Hour)},
		}
	}
	return n.tenants[id]
}

func canUse(c module.Caller) bool { return c.TenantAdmin || slices.Contains(c.Permissions, useAction) }

// visible is the example's scope: who may read a note. A module's own store puts it in its
// query, before sorting and paging, so a search never sees what a get would refuse.
func visible(c module.Caller, r note) bool { return canUse(c) && (r.Shared || r.Author == c.UserID) }

// noteSteps are the note's lifecycle: how its state moves. note.move takes one by its ID, and the
// library offers only those open from the note's state, so the list and the refusal can't disagree.
// Only people reopen a note: an agent never sees that step.
var noteSteps = []ontology.Transition{
	{ID: "archive", Label: "Archive", LabelZh: "归档", From: []string{"open"}, To: "archived"},
	{ID: "reopen", Label: "Reopen", LabelZh: "重新打开", From: []string{"archived"}, To: "open", Agent: ontology.Never},
}

// facts are a note's properties as a reader sees them: what View answers and what a search
// filters, sorts and pages on, named once.
func facts(r note) map[string]any {
	return map[string]any{"title": r.Title, "body": r.Body, "state": r.State, "shared": r.Shared, "updated_at": r.Updated.UTC().Format(time.RFC3339)}
}

// newOntology declares the module's object and action types on s.Module, with its drafts and
// undo entries in p and u: proposals.Postgres and undo.Postgres in the module's database
// (main.go), the memory stores in tests.
func newOntology(s *Server, store *notes, p ontology.ProposalStore, u ontology.UndoStore) {
	reg := s.NewOntology(ontology.Options[module.Caller]{Version: ontologyVersion, Proposals: p, Undo: u})
	ontology.AddObject(reg, ontology.ObjectType[module.Caller, note]{
		Name: "note", Label: "Note", LabelZh: "笔记", Description: "A note someone in the company wrote.",
		Title: "title",
		Properties: map[string]ontology.Property{
			"title":      {Type: ontology.String, Name: "Title", NameZh: "标题"},
			"body":       {Type: ontology.Text, Name: "Text", NameZh: "内容"},
			"state":      {Type: ontology.Enum, Name: "State", NameZh: "状态", Values: []string{"open", "archived"}},
			"shared":     {Type: ontology.Boolean, Name: "Shared", NameZh: "共享"},
			"updated_at": {Type: ontology.Timestamp, Name: "Updated", NameZh: "更新时间"},
		},
		Transitions: map[string][]ontology.Transition{"state": noteSteps},
		DefaultSort: ontology.Sort{Property: "updated_at", Desc: true},
		TextSearch:  []string{"title", "body"},
		Search:      store.search,
		Get:         store.get,
		View: func(_ context.Context, _ module.Caller, r note) ontology.Object {
			return ontology.Object{ID: r.ID, Title: r.Title, Revision: r.Revision, Properties: facts(r)}
		},
	})
	ontology.AddAction(reg, ontology.ActionType[module.Caller, struct{}]{
		Name: "note.create", Label: "New note", LabelZh: "新建笔记", Description: "Write a new note.",
		Permission: useAction, Agent: ontology.Propose,
		Params: map[string]ontology.Param{
			"title":  {Type: ontology.String, Name: "Title", NameZh: "标题", Required: true},
			"body":   {Type: ontology.Text, Name: "Text", NameZh: "内容"},
			"shared": {Type: ontology.Boolean, Name: "Shared", NameZh: "共享"},
		},
		Apply: func(_ context.Context, c module.Caller, _ struct{}, in ontology.Input) (ontology.Result, error) {
			shared, _ := in.Params["shared"].(bool)
			id := store.create(c, str(in.Params["title"]), str(in.Params["body"]), shared)
			return ontology.Result{Type: "note", ID: id}, nil
		},
	})
	// When is the state an action needs: the library refuses any other with wrong_state and
	// names what it needs, before Apply runs, and describe shows it.
	ontology.AddAction(reg, ontology.ActionType[module.Caller, note]{
		Name: "note.edit", On: "note", Label: "Edit", LabelZh: "编辑", Description: "Change an open note's title or text.",
		Permission: useAction, Agent: ontology.Propose,
		When: &ontology.When{Property: "state", In: []string{"open"}},
		Params: map[string]ontology.Param{
			"title": {Type: ontology.String, Name: "Title", NameZh: "标题"},
			"body":  {Type: ontology.Text, Name: "Text", NameZh: "内容"},
		},
		Apply: func(_ context.Context, c module.Caller, r note, in ontology.Input) (ontology.Result, error) {
			return ontology.Result{}, store.update(c, r.ID, in.Revision, func(n *note) {
				if t, ok := in.Params["title"]; ok {
					n.Title = str(t)
				}
				if b, ok := in.Params["body"]; ok {
					n.Body = str(b)
				}
			})
		},
	})
	// A transition parameter: "to" is one of noteSteps' IDs. Available keeps the rule that isn't
	// the note's state, who may move it; the library checks after Apply that the state ended at
	// the step's To.
	ontology.AddAction(reg, ontology.ActionType[module.Caller, note]{
		Name: "note.move", On: "note", Label: "Move", LabelZh: "变更状态", Description: "Archive an open note, or reopen an archived one. Only its author may.",
		Permission: useAction, Agent: ontology.Propose,
		Params: map[string]ontology.Param{
			"to": {Type: ontology.Enum, Name: "Step", NameZh: "操作", Required: true, Transition: "state"},
		},
		Available: func(_ context.Context, c module.Caller, r note) string {
			if r.Author != c.UserID {
				return "forbidden"
			}
			return ""
		},
		Apply: func(_ context.Context, c module.Caller, r note, in ontology.Input) (ontology.Result, error) {
			i := slices.IndexFunc(noteSteps, func(t ontology.Transition) bool { return t.ID == str(in.Params["to"]) })
			if i < 0 {
				return ontology.Result{}, ontology.ErrWrongState
			}
			return ontology.Result{}, store.update(c, r.ID, in.Revision, func(n *note) { n.State = noteSteps[i].To })
		},
	})
}

func str(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case time.Time:
		return v.UTC().Format(time.RFC3339)
	}
	return fmt.Sprint(v)
}

// search answers the caller's tenant's notes, scope first, then filtered, sorted and paged by
// t10-modkit's ontology/search. A module's own table does the same in SQL with search.Compile,
// its scope in its own WHERE beside what Compile answers.
func (n *notes) search(_ context.Context, c module.Caller, q ontology.Query) ([]note, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	var mine []note
	for _, r := range n.tenant(c.TenantID) {
		if visible(c, *r) {
			mine = append(mine, *r)
		}
	}
	return search.Rows(mine, func(r note) string { return r.ID }, facts, q), nil
}

func (n *notes) get(_ context.Context, c module.Caller, id string) (note, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, r := range n.tenant(c.TenantID) {
		if r.ID == id && visible(c, *r) {
			return *r, nil
		}
	}
	return note{}, ontology.ErrNotFound
}

func (n *notes) create(c module.Caller, title, body string, shared bool) string {
	n.mu.Lock()
	defer n.mu.Unlock()
	id := fmt.Sprintf("n_%d", time.Now().UnixNano())
	n.tenants[c.TenantID] = append(n.tenant(c.TenantID), &note{ID: id, Title: title, Body: body, State: "open", Author: c.UserID, Shared: shared, Revision: 1, Updated: time.Now().UTC()})
	return id
}

// update changes one note at the revision the caller read, as a module's command does in one
// transaction.
func (n *notes) update(c module.Caller, id string, revision int64, change func(*note)) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, r := range n.tenant(c.TenantID) {
		if r.ID != id {
			continue
		}
		if revision != r.Revision {
			return ontology.ErrStaleRevision
		}
		change(r)
		r.Revision++
		r.Updated = time.Now().UTC()
		return nil
	}
	return ontology.ErrNotFound
}
