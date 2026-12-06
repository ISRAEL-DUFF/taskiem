package api

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/saved"
)

// Smartos, phase 4 (docs/spec/saved-smart-objects.md, "As built: phase
// 4"): saved things of one owner whose titles name the same person
// ("Adeyemi GTB", "Adeyemi") are offered for grouping on the Saved page,
// never grouped by themselves (saved.Suggest has the rule). Group makes
// the Smarto as grouping on a taken name does (§5.1): it takes the name,
// its parts are renamed by their labels (@adeyemi-gtb); one Smarto among
// them is added to instead. Not now is remembered (saved_dismissals,
// migration 01030), each pair of the offer, so the same ones are not
// offered again.

// savedSuggestThing is one saved thing a suggestion names.
type savedSuggestThing struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Title string    `json:"title"`
	Kind  string    `json:"kind"`
	Hint  string    `json:"hint"`
}

// savedSuggestion is a grouping offered.
type savedSuggestion struct {
	// Key names it, to Group or let go: its things' ids.
	Key string `json:"key"`
	// Name is the Smarto's (a new one's, or Into's), Title a new one's.
	Name  string `json:"name"`
	Title string `json:"title"`
	// Into is the Smarto they are added to; none for a new one.
	Into   *savedSuggestThing  `json:"into,omitempty"`
	Things []savedSuggestThing `json:"things"`
	// Words say the offer: "Adeyemi GTB and Adeyemi look like the same
	// person. Group them under @adeyemi?"
	Words string `json:"words"`
}

// suggestRow is a saved thing as suggestions read it.
type suggestRow struct {
	thing saved.Thing
	hint  string
}

// suggestThingsTx are the owner's saved things, each Smarto with its
// parts' kinds and each part marked.
func suggestThingsTx(ctx context.Context, tx pgx.Tx, o savedOwner) ([]saved.Thing, map[string]suggestRow, error) {
	where, owner := ownerWhere(o)
	rows, err := tx.Query(ctx, `SELECT id, name, title, kind, hint FROM saved_objects WHERE `+where+` ORDER BY name`, owner)
	if err != nil {
		return nil, nil, err
	}
	byID := map[string]suggestRow{}
	var order []string
	for rows.Next() {
		var id uuid.UUID
		var r suggestRow
		if err := rows.Scan(&id, &r.thing.Name, &r.thing.Title, &r.thing.Kind, &r.hint); err != nil {
			rows.Close()
			return nil, nil, err
		}
		r.thing.ID = id.String()
		byID[r.thing.ID] = r
		order = append(order, r.thing.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	col := "tenant_id"
	if o.mine() {
		col = "person_id"
	}
	prows, err := tx.Query(ctx, `SELECT p.smart_id, p.part_id, o.kind FROM saved_parts p
		JOIN saved_objects o ON o.id = p.part_id AND o.archived_at IS NULL
		JOIN saved_objects s ON s.id = p.smart_id AND s.archived_at IS NULL
		WHERE s.`+col+` = $1`, owner)
	if err != nil {
		return nil, nil, err
	}
	for prows.Next() {
		var sm, pt uuid.UUID
		var kind string
		if err := prows.Scan(&sm, &pt, &kind); err != nil {
			prows.Close()
			return nil, nil, err
		}
		if r, ok := byID[sm.String()]; ok {
			r.thing.PartKinds = append(r.thing.PartKinds, kind)
			byID[sm.String()] = r
		}
		if r, ok := byID[pt.String()]; ok {
			r.thing.PartOf = true
			byID[pt.String()] = r
		}
	}
	prows.Close()
	if err := prows.Err(); err != nil {
		return nil, nil, err
	}
	things := make([]saved.Thing, 0, len(order))
	for _, id := range order {
		things = append(things, byID[id].thing)
	}
	return things, byID, nil
}

// dismissedPairsTx are the pairs the owner let go ("a,b").
func dismissedPairsTx(ctx context.Context, tx pgx.Tx, o savedOwner) (map[string]bool, error) {
	col := "tenant_id"
	_, owner := ownerWhere(o)
	if o.mine() {
		col = "person_id"
	}
	rows, err := tx.Query(ctx, `SELECT a, b FROM saved_dismissals WHERE `+col+` = $1 AND what = 'group'`, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var a, b uuid.UUID
		if err := rows.Scan(&a, &b); err != nil {
			return nil, err
		}
		out[a.String()+","+b.String()] = true
	}
	return out, rows.Err()
}

// suggestionsTx are the groupings offered to the owner now: each with a
// pair not let go.
func suggestionsTx(ctx context.Context, tx pgx.Tx, o savedOwner) ([]saved.Suggestion, map[string]suggestRow, error) {
	things, byID, err := suggestThingsTx(ctx, tx, o)
	if err != nil {
		return nil, nil, err
	}
	gone, err := dismissedPairsTx(ctx, tx, o)
	if err != nil {
		return nil, nil, err
	}
	var out []saved.Suggestion
	for _, sg := range saved.Suggest(things) {
		fresh := false
		for _, p := range sg.Pairs() {
			if !gone[p[0]+","+p[1]] {
				fresh = true
				break
			}
		}
		if fresh {
			out = append(out, sg)
		}
	}
	return out, byID, nil
}

// suggestView is a suggestion as the Saved page shows it.
func suggestView(sg saved.Suggestion, byID map[string]suggestRow) savedSuggestion {
	thing := func(id string) savedSuggestThing {
		r := byID[id]
		u, _ := uuid.Parse(id)
		return savedSuggestThing{ID: u, Name: r.thing.Name, Title: r.thing.Title, Kind: r.thing.Kind, Hint: r.hint}
	}
	v := savedSuggestion{Key: sg.Key, Name: sg.Name, Title: sg.Title, Things: []savedSuggestThing{}}
	for _, id := range sg.Things {
		v.Things = append(v.Things, thing(id))
	}
	if sg.Into != "" {
		in := thing(sg.Into)
		v.Into = &in
	}
	v.Words = suggestWords(v)
	return v
}

// suggestWords say an offer in plain words: each thing by its title, or
// its @name where two titles are one.
func suggestWords(v savedSuggestion) string {
	seen := map[string]int{}
	for _, t := range v.Things {
		seen[strings.ToLower(t.Title)]++
	}
	if v.Into != nil {
		seen[strings.ToLower(v.Into.Title)]++
	}
	var names []string
	for _, t := range v.Things {
		if t.Title == "" || seen[strings.ToLower(t.Title)] > 1 {
			names = append(names, "@"+t.Name)
		} else {
			names = append(names, t.Title)
		}
	}
	list := names[0]
	if len(names) > 1 {
		list = strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
	}
	if v.Into != nil {
		if len(names) == 1 {
			return list + " looks like one of " + v.Into.Title + "'s. Add it to @" + v.Name + "?"
		}
		return list + " look like more of " + v.Into.Title + "'s. Add them to @" + v.Name + "?"
	}
	return list + " look like the same person. Group them under @" + v.Name + "?"
}

// listSavedSuggestions is GET /v1/saved/suggestions and /v1/me/saved/suggestions:
// {suggestions: [...]}, the groupings offered now.
func (s *Server) listSavedSuggestions(w http.ResponseWriter, r *http.Request, o savedOwner) {
	out := []savedSuggestion{}
	err := s.savedTx(r.Context(), o, func(tx pgx.Tx) error {
		sgs, byID, err := suggestionsTx(r.Context(), tx, o)
		for _, sg := range sgs {
			out = append(out, suggestView(sg, byID))
		}
		return err
	})
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"suggestions": out})
}

// suggestKey reads a suggestion's key: its things' ids.
func suggestKey(r *http.Request) ([]uuid.UUID, string, error) {
	var in struct {
		Key string `json:"key"`
	}
	if err := decodeBody(r, &in); err != nil {
		return nil, "", err
	}
	var ids []uuid.UUID
	var keys []string
	for _, f := range strings.Split(in.Key, ",") {
		id, err := uuid.Parse(strings.TrimSpace(f))
		if err != nil {
			return nil, "", saved.Refuse("That offer is not one of these.")
		}
		ids = append(ids, id)
		keys = append(keys, id.String())
	}
	if len(ids) < 2 || len(ids) > saved.MaxParts+1 {
		return nil, "", saved.Refuse("That offer is not one of these.")
	}
	sort.Strings(keys)
	return ids, strings.Join(keys, ","), nil
}

// errSuggestionGone: the offer changed (something grouped, renamed or
// removed since it was shown).
var errSuggestionGone = errors.New("saved: the suggestion changed")

// groupSavedSuggestion is POST /v1/saved/suggestions/group and
// /v1/me/saved/suggestions/group {key}: the offer done. 201 {saved: the
// Smarto with its parts}; 409 when the offer is not offered any more.
func (s *Server) groupSavedSuggestion(w http.ResponseWriter, r *http.Request, o savedOwner) {
	_, key, err := suggestKey(r)
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	ctx := r.Context()
	var v savedView
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		if err := lockSavedTx(ctx, tx, o); err != nil {
			return err
		}
		sgs, _, err := suggestionsTx(ctx, tx, o)
		if err != nil {
			return err
		}
		for _, sg := range sgs {
			if sg.Key == key {
				smart, err := s.groupSuggestedTx(ctx, tx, savedWhoOf(r), o, sg)
				if err != nil {
					return err
				}
				x, err := savedRowTx(ctx, tx, o, smart, false)
				if err != nil {
					return err
				}
				vs := []savedView{x.view(o, true)}
				err = withParts(ctx, tx, vs)
				v = vs[0]
				return err
			}
		}
		return errSuggestionGone
	})
	if errors.Is(err, errSuggestionGone) {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "It changed while you were on it: look again.", "code": "changed"})
		return
	}
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"saved": v})
}

// namesUsedTx are the names the owner uses now.
func namesUsedTx(ctx context.Context, tx pgx.Tx, o savedOwner) (map[string]bool, error) {
	where, owner := ownerWhere(o)
	rows, err := tx.Query(ctx, `SELECT name FROM saved_objects WHERE `+where, owner)
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	used := map[string]bool{}
	for _, n := range names {
		used[n] = true
	}
	return used, err
}

// freeName is base, else base-2, base-3…, none of used; taken into used.
func freeName(used map[string]bool, base string) string {
	n := base
	for i := 2; used[n] && i < 100; i++ {
		suffix := "-" + strconv.Itoa(i)
		n = strings.TrimRight(base[:min(len(base), 32-len(suffix))], "-") + suffix
	}
	used[n] = true
	return n
}

// renameSavedTx gives one of the owner's things a new name, recorded.
func renameSavedTx(ctx context.Context, tx pgx.Tx, who savedWho, o savedOwner, id uuid.UUID, was, name string) error {
	where, owner := ownerWhere(o)
	if _, err := tx.Exec(ctx, `UPDATE saved_objects SET name = $3, updated_at = now(), updated_by = $4 WHERE `+where+` AND id = $2`, owner, id, name, o.by); err != nil {
		return err
	}
	return savedEventBy(ctx, tx, who, o, id, "changed", map[string]any{"name": name, "was": was, "renamed": true})
}

// groupSuggestedTx does a suggestion: its things added to its Smarto, or
// a new Smarto made under its name holding them (the one that had the
// name renamed by its label first, as §5.1). Each thing added is called
// by the Smarto's name and its label (@adeyemi-opay), unless its name
// starts so already. The Smarto's id.
func (s *Server) groupSuggestedTx(ctx context.Context, tx pgx.Tx, who savedWho, o savedOwner, sg saved.Suggestion) (uuid.UUID, error) {
	used, err := namesUsedTx(ctx, tx, o)
	if err != nil {
		return uuid.Nil, err
	}
	var add []uuid.UUID
	for _, id := range sg.Things {
		u, _ := uuid.Parse(id)
		add = append(add, u)
	}
	var smart uuid.UUID
	var in []savedPartIn
	if sg.Into != "" {
		smart, _ = uuid.Parse(sg.Into)
		ps, err := partsOfTx(ctx, tx, []uuid.UUID{smart})
		if err != nil {
			return uuid.Nil, err
		}
		for _, p := range ps[smart] {
			l, m := p.view.Label, p.view.Main
			in = append(in, savedPartIn{ID: p.view.ID, Label: &l, Main: &m})
		}
		for _, id := range add {
			in = append(in, savedPartIn{ID: id})
		}
		if err := setPartsTx(ctx, tx, o, smart, in); err != nil {
			return uuid.Nil, err
		}
	} else {
		// The holder first: it frees the name, and keeps its label
		// unnumbered.
		if sg.Holder != "" {
			h, _ := uuid.Parse(sg.Holder)
			row, err := savedRowTx(ctx, tx, o, h, true)
			if err != nil {
				return uuid.Nil, err
			}
			label := saved.Label(row.Kind, row.Title, row.Details)
			delete(used, row.Name)
			if err := renameSavedTx(ctx, tx, who, o, h, row.Name, freeName(used, partName(sg.Name, label))); err != nil {
				return uuid.Nil, err
			}
			in = append(in, savedPartIn{ID: h})
		}
		for _, id := range add {
			if id.String() != sg.Holder {
				in = append(in, savedPartIn{ID: id})
			}
		}
		x, err := s.addSmartTx(ctx, tx, who, o, sg.Name, sg.Title, in)
		if err != nil {
			return uuid.Nil, err
		}
		smart = x.ID
	}
	// Each added one called by its label in the Smarto.
	ps, err := partsOfTx(ctx, tx, []uuid.UUID{smart})
	if err != nil {
		return uuid.Nil, err
	}
	var added []string
	for _, p := range ps[smart] {
		if !containsUUID(add, p.view.ID) || p.view.ID.String() == sg.Holder {
			continue
		}
		if strings.HasPrefix(p.view.Name, sg.Name+"-") {
			added = append(added, p.view.Name)
			continue
		}
		delete(used, p.view.Name)
		name := freeName(used, partName(sg.Name, p.view.Label))
		if err := renameSavedTx(ctx, tx, who, o, p.view.ID, p.view.Name, name); err != nil {
			return uuid.Nil, err
		}
		added = append(added, name)
	}
	return smart, savedEventBy(ctx, tx, who, o, smart, "changed", map[string]any{"name": sg.Name, "grouped": len(add), "added": added, "from": "suggestion"})
}

func containsUUID(xs []uuid.UUID, x uuid.UUID) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// dismissSavedSuggestion is POST /v1/saved/suggestions/dismiss and
// /v1/me/saved/suggestions/dismiss {key}: Not now, remembered for each
// pair of its things. 204.
func (s *Server) dismissSavedSuggestion(w http.ResponseWriter, r *http.Request, o savedOwner) {
	ids, key, err := suggestKey(r)
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	ctx := r.Context()
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		for _, id := range ids {
			if _, err := savedRowTx(ctx, tx, o, id, false); err != nil {
				return err
			}
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
		for i := range ids {
			for j := i + 1; j < len(ids); j++ {
				if _, err := tx.Exec(ctx, `INSERT INTO saved_dismissals (what, a, b, created_by) VALUES ('group', $1, $2, $3) ON CONFLICT DO NOTHING`,
					ids[i], ids[j], nullable(o.by)); err != nil {
					return err
				}
			}
		}
		if o.mine() {
			return nil
		}
		// The business's audit says who let it go.
		return savedEventBy(ctx, tx, savedWhoOf(r), o, ids[0], "suggestion_dismissed", map[string]any{"key": key})
	})
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
