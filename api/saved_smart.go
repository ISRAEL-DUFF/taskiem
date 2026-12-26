package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Smartos (docs/spec/saved-smart-objects.md, phase 1): a saved thing of
// kind smart holds no details, only its parts (saved_parts, migration
// 00930), other saved things of the same owner. Each request takes the
// part it needs (saved.Pick): "send 20k to @adeyemi" his account. When a
// name is taken, saving offers to group the two under it (group_offer);
// grouping renames the parts by their labels (@adeyemi-gtb) and the
// Smarto takes the name, so what was said with @adeyemi still works.

// savedPartView is one part of a Smarto as its owner's people see it.
type savedPartView struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Title string    `json:"title"`
	Kind  string    `json:"kind"`
	Hint  string    `json:"hint"`
	Label string    `json:"label"`
	Main  bool      `json:"main"`
}

// savedPartIn is a part as the owner sets it.
type savedPartIn struct {
	ID    uuid.UUID `json:"id"`
	Label *string   `json:"label"`
	Main  *bool     `json:"main"`
}

// partRow is a part read with its saved thing.
type partRow struct {
	smart   uuid.UUID
	view    savedPartView
	details map[string]any
}

// partsOfTx are the live parts of the Smartos given, in their order.
func partsOfTx(ctx context.Context, tx pgx.Tx, smarts []uuid.UUID) (map[uuid.UUID][]partRow, error) {
	out := map[uuid.UUID][]partRow{}
	if len(smarts) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT p.smart_id, o.id, o.name, o.title, o.kind, o.hint, o.details, p.label, p.main
		FROM saved_parts p JOIN saved_objects o ON o.id = p.part_id AND o.archived_at IS NULL
		WHERE p.smart_id = ANY ($1) ORDER BY p.position, p.created_at`, smarts)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r partRow
		if err := rows.Scan(&r.smart, &r.view.ID, &r.view.Name, &r.view.Title, &r.view.Kind, &r.view.Hint, &r.details, &r.view.Label, &r.view.Main); err != nil {
			return nil, err
		}
		out[r.smart] = append(out[r.smart], r)
	}
	return out, rows.Err()
}

// withParts puts each Smarto's parts on its view.
func withParts(ctx context.Context, tx pgx.Tx, views []savedView) error {
	var ids []uuid.UUID
	for _, v := range views {
		if v.Kind == saved.KindSmart {
			ids = append(ids, v.ID)
		}
	}
	parts, err := partsOfTx(ctx, tx, ids)
	if err != nil {
		return err
	}
	for i, v := range views {
		if v.Kind != saved.KindSmart {
			continue
		}
		ps := make([]savedPartView, 0, len(parts[v.ID]))
		for _, p := range parts[v.ID] {
			ps = append(ps, p.view)
		}
		views[i].Parts = ps //nolint:gosec // i ranges over views
	}
	return nil
}

// enginePart is a part as saved.Pick reads it.
func (p partRow) enginePart() saved.Part {
	return saved.Part{ID: p.view.ID.String(), Name: p.view.Name, Kind: p.view.Kind, Label: p.view.Label, Main: p.view.Main, Details: p.details}
}

// smartHint is what a list shows for a Smarto: its parts' labels.
func smartHint(labels []string) string {
	h := strings.Join(labels, " · ")
	if r := []rune(h); len(r) > 120 {
		h = string(r[:119]) + "…"
	}
	return h
}

// errSmartWhich is a Smarto with several parts of the kind needed, none
// said; errSmartNone one with none.
type errSmartWhich struct {
	name    string
	need    string
	choices []savedPartView
	rows    []partRow
}

func (e errSmartWhich) Error() string { return "@" + e.name + ": which part" }

type errSmartNone struct{ name, need string }

func (e errSmartNone) Error() string { return "@" + e.name + ": no " + e.need }

// savedNamedTx is the owner's saved thing called name, for a request that
// needs a kind of part: a Smarto gives its part (saved.Pick, by words);
// anything else is itself. need "" takes a Smarto as it is.
func savedNamedTx(ctx context.Context, tx pgx.Tx, o savedOwner, name, need, words string) (savedRow, error) {
	where, owner := ownerWhere(o)
	x, err := scanSaved(tx.QueryRow(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND name = $2`, owner, name))
	if err != nil || x.Kind != saved.KindSmart || need == "" {
		return x, err
	}
	return smartPartTx(ctx, tx, o, x, need, words)
}

// smartPartTx is the part of Smarto x a request needs.
func smartPartTx(ctx context.Context, tx pgx.Tx, o savedOwner, x savedRow, need, words string) (savedRow, error) {
	row, _, err := smartPickTx(ctx, tx, o, x, saved.Ask{Need: need, Words: words})
	return row, err
}

// smartPickTx is the part of Smarto x a request asks for, and how it was
// taken (saved.Picked.By).
func smartPickTx(ctx context.Context, tx pgx.Tx, o savedOwner, x savedRow, a saved.Ask) (savedRow, string, error) {
	parts, err := partsOfTx(ctx, tx, []uuid.UUID{x.ID})
	if err != nil {
		return savedRow{}, "", err
	}
	var ps []saved.Part
	for _, p := range parts[x.ID] {
		ps = append(ps, p.enginePart())
	}
	a.Name = x.Name
	got := saved.PickFor(ps, a)
	switch {
	case got.Part != nil:
		id, _ := uuid.Parse(got.Part.ID)
		row, err := savedRowTx(ctx, tx, o, id, false)
		return row, got.By, err
	case len(got.Choices) > 0:
		e := errSmartWhich{name: x.Name, need: a.Need}
		for _, c := range got.Choices {
			for _, p := range parts[x.ID] {
				if p.view.ID.String() == c.ID {
					e.choices = append(e.choices, p.view)
					e.rows = append(e.rows, p)
				}
			}
		}
		return savedRow{}, "", e
	}
	return savedRow{}, "", errSmartNone{name: x.Name, need: a.Need}
}

// smartWords are a Smarto lookup's refusals in words, for the chat.
func smartWords(err error) (string, bool) {
	var which errSmartWhich
	var none errSmartNone
	switch {
	case errors.As(err, &which):
		var names []string
		for _, c := range which.choices {
			names = append(names, "@"+c.Name+" ("+c.Label+", "+c.Hint+")")
		}
		return "@" + which.name + " holds more than one of those. Say which: " + strings.Join(names, ", ") + ".", true
	case errors.As(err, &none):
		what := map[string]string{saved.NeedAccount: "account", saved.NeedPhone: "phone", saved.NeedPlace: "address", saved.NeedPerson: "person",
			saved.NeedElectricity: "electricity account", saved.NeedTV: "TV account"}[none.need]
		return "@" + none.name + " has no " + what + " saved.", true
	}
	return "", false
}

// --- making and changing a Smarto ---

// setPartsTx replaces a Smarto's parts by those given, each the owner's,
// never a Smarto; a label from the part when none is given; the first of
// a kind the main one unless another is said. Its hint follows.
func setPartsTx(ctx context.Context, tx pgx.Tx, o savedOwner, smart uuid.UUID, in []savedPartIn) error {
	if len(in) > saved.MaxParts {
		return saved.Refuse("A Smarto holds up to 20 things. Make a second one for the rest.")
	}
	type part struct {
		row   savedRow
		label string
		main  bool
	}
	var name string
	if err := tx.QueryRow(ctx, `SELECT name FROM saved_objects WHERE id = $1`, smart).Scan(&name); err != nil {
		return err
	}
	var ps []part
	perKind, mainOf, seen := map[string]int{}, map[string]bool{}, map[uuid.UUID]bool{}
	for _, p := range in {
		if seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		x, err := savedRowTx(ctx, tx, o, p.ID, false)
		if errors.Is(err, pgx.ErrNoRows) {
			return saved.Refuse("One of those is not one of these saved things.")
		}
		if err != nil {
			return err
		}
		if x.Kind == saved.KindSmart {
			return saved.Refuse("A Smarto cannot hold another Smarto.")
		}
		perKind[x.Kind]++
		if perKind[x.Kind] > saved.MaxPartsOfKind {
			return saved.Refuse("A Smarto holds up to 5 of one kind. Make a second one for the rest.")
		}
		label := saved.LabelIn(name, x.Kind, x.Title, x.Details)
		if p.Label != nil {
			l := strings.Join(strings.Fields(*p.Label), " ")
			if l == "" || len([]rune(l)) > saved.MaxPartLabel {
				return saved.Refuse("A part's label is 1 to 20 letters.")
			}
			label = l
		}
		main := p.Main != nil && *p.Main
		if main {
			if mainOf[x.Kind] {
				return saved.Refuse("Only one of a kind is the main one.")
			}
			mainOf[x.Kind] = true
		}
		ps = append(ps, part{x, label, main})
	}
	// The first of a kind is the main one when none is said.
	for i := range ps {
		if !mainOf[ps[i].row.Kind] {
			ps[i].main, mainOf[ps[i].row.Kind] = true, true
		}
	}
	// Two of one label are numbered ("GTB 2").
	count := map[string]int{}
	for i := range ps {
		k := strings.ToLower(ps[i].label)
		count[k]++
		if n := count[k]; n > 1 {
			suffix := " " + strconv.Itoa(n)
			r := []rune(ps[i].label)
			if len(r)+len(suffix) > saved.MaxPartLabel {
				r = r[:saved.MaxPartLabel-len(suffix)]
			}
			ps[i].label = strings.TrimSpace(string(r)) + suffix
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM saved_parts WHERE smart_id = $1`, smart); err != nil {
		return err
	}
	labels := make([]string, 0, len(ps))
	for i, p := range ps {
		if _, err := tx.Exec(ctx, `INSERT INTO saved_parts (smart_id, part_id, part_kind, label, main, position, created_by) VALUES ($1, $2, '', $3, $4, $5, $6)`,
			smart, p.row.ID, p.label, p.main, i, nullable(o.by)); err != nil {
			return err
		}
		labels = append(labels, p.label)
	}
	_, err := tx.Exec(ctx, `UPDATE saved_objects SET hint = $2, updated_at = now(), updated_by = $3 WHERE id = $1`, smart, smartHint(labels), o.by)
	return err
}

// addSmartTx makes a Smarto called name holding the parts given.
func (s *Server) addSmartTx(ctx context.Context, tx pgx.Tx, who savedWho, o savedOwner, name, title string, parts []savedPartIn) (savedRow, error) {
	if err := lockSavedTx(ctx, tx, o); err != nil {
		return savedRow{}, err
	}
	if err := s.savedRoomTx(ctx, tx, o, name); err != nil {
		return savedRow{}, err
	}
	id := uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO saved_objects (id, person_id, tenant_id, name, title, kind, details, sealed, hint, check_state, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, 'smart', '{}', '{}', '', $6, $7, $7)`,
		id, nullable(o.person), nullable(o.tenant), name, title, saved.NoCheck, o.by); err != nil {
		return savedRow{}, err
	}
	if err := setPartsTx(ctx, tx, o, id, parts); err != nil {
		return savedRow{}, err
	}
	if err := savedEventBy(ctx, tx, who, o, id, "added", map[string]any{"name": name, "kind": saved.KindSmart, "parts": len(parts)}); err != nil {
		return savedRow{}, err
	}
	return savedRowTx(ctx, tx, o, id, false)
}

// addSmart is POST /v1/saved and /v1/me/saved with kind smart: {name,
// title, parts: [{id, label?, main?}]}.
func (s *Server) addSmart(w http.ResponseWriter, r *http.Request, o savedOwner, in savedIn) {
	ctx := r.Context()
	name, err := saved.Name(*in.Name)
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	title, err := saved.Title(*in.Title)
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	if len(in.Parts) == 0 {
		writeErr(w, http.StatusBadRequest, "Choose the saved things it holds.")
		return
	}
	var v savedView
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		x, err := s.addSmartTx(ctx, tx, savedWhoOf(r), o, name, title, in.Parts)
		if err != nil {
			return err
		}
		v = x.view(o, true)
		vs := []savedView{v}
		err = withParts(ctx, tx, vs)
		v = vs[0]
		return err
	})
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"saved": v})
}

// setParts is PUT /v1/saved/{id}/parts and /v1/me/saved/{id}/parts
// {parts: [{id, label?, main?}]}: the Smarto holds those now. None left:
// it is removed (its parts stay). One left: name_back offers the part
// the Smarto's name.
func (s *Server) setParts(w http.ResponseWriter, r *http.Request, o savedOwner) {
	ctx := r.Context()
	id, ok := savedID(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		Parts []savedPartIn `json:"parts"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var out map[string]any
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		x, err := savedRowTx(ctx, tx, o, id, true)
		if err != nil {
			return err
		}
		if x.Kind != saved.KindSmart {
			return saved.Refuse("@" + x.Name + " is not a Smarto.")
		}
		if len(in.Parts) == 0 {
			if err := s.ungroupTx(ctx, tx, savedWhoOf(r), o, x, nil); err != nil {
				return err
			}
			out = map[string]any{"removed": true}
			return nil
		}
		if err := setPartsTx(ctx, tx, o, id, in.Parts); err != nil {
			return err
		}
		if err := s.savedEvent(r, tx, o, id, "changed", map[string]any{"name": x.Name, "parts": len(in.Parts)}); err != nil {
			return err
		}
		x, err = savedRowTx(ctx, tx, o, id, false)
		if err != nil {
			return err
		}
		vs := []savedView{x.view(o, true)}
		if err := withParts(ctx, tx, vs); err != nil {
			return err
		}
		out = map[string]any{"saved": vs[0]}
		if len(vs[0].Parts) == 1 {
			out["name_back"] = map[string]any{"part": vs[0].Parts[0].ID, "name": x.Name}
		}
		return nil
	})
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// ungroupTx removes a Smarto: its parts stay, under their own names; the
// part given (one of them) takes the Smarto's name back.
func (s *Server) ungroupTx(ctx context.Context, tx pgx.Tx, who savedWho, o savedOwner, x savedRow, nameTo *uuid.UUID) error {
	where, owner := ownerWhere(o)
	if _, err := tx.Exec(ctx, `DELETE FROM saved_parts WHERE smart_id = $1`, x.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE saved_objects SET `+savedScrub+`, updated_by = $3 WHERE `+where+` AND id = $2`, owner, x.ID, o.by); err != nil {
		return err
	}
	if err := savedEventBy(ctx, tx, who, o, x.ID, "removed", map[string]any{"name": x.Name, "kind": saved.KindSmart}); err != nil {
		return err
	}
	if nameTo == nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE saved_objects SET name = $3, updated_at = now(), updated_by = $4 WHERE `+where+` AND id = $2 AND kind <> 'smart'`,
		owner, *nameTo, x.Name, o.by); err != nil {
		return err
	}
	return savedEventBy(ctx, tx, who, o, *nameTo, "changed", map[string]any{"name": x.Name, "renamed": true})
}

// ungroup is POST /v1/saved/{id}/ungroup and /v1/me/saved/{id}/ungroup
// {name_to?}: the Smarto goes, its parts stay; name_to, one of them,
// takes its name.
func (s *Server) ungroup(w http.ResponseWriter, r *http.Request, o savedOwner) {
	ctx := r.Context()
	id, ok := savedID(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		NameTo *uuid.UUID `json:"name_to"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		x, err := savedRowTx(ctx, tx, o, id, true)
		if err != nil {
			return err
		}
		if x.Kind != saved.KindSmart {
			return saved.Refuse("@" + x.Name + " is not a Smarto.")
		}
		if in.NameTo != nil {
			parts, err := partsOfTx(ctx, tx, []uuid.UUID{x.ID})
			if err != nil {
				return err
			}
			found := false
			for _, p := range parts[x.ID] {
				found = found || p.view.ID == *in.NameTo
			}
			if !found {
				return saved.Refuse("Only one of its parts can take its name.")
			}
		}
		return s.ungroupTx(ctx, tx, savedWhoOf(r), o, x, in.NameTo)
	})
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// partGoneTx lets a part go from every Smarto it was in (it was removed,
// or moved to another owner): a Smarto left with none is removed too.
// Each left with one part gives a name_back offer: {smart, part, name}.
func (s *Server) partGoneTx(ctx context.Context, tx pgx.Tx, who savedWho, o savedOwner, part uuid.UUID) ([]map[string]any, error) {
	rows, err := tx.Query(ctx, `DELETE FROM saved_parts WHERE part_id = $1 RETURNING smart_id`, part)
	if err != nil {
		return nil, err
	}
	smarts, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	var back []map[string]any
	for _, sm := range smarts {
		var left int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM saved_parts p JOIN saved_objects o ON o.id = p.part_id AND o.archived_at IS NULL WHERE p.smart_id = $1`, sm).Scan(&left); err != nil {
			return nil, err
		}
		x, err := savedRowTx(ctx, tx, o, sm, true)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if left == 0 {
			if err := s.ungroupTx(ctx, tx, who, o, x, nil); err != nil {
				return nil, err
			}
			continue
		}
		parts, err := partsOfTx(ctx, tx, []uuid.UUID{sm})
		if err != nil {
			return nil, err
		}
		var in []savedPartIn
		for _, p := range parts[sm] {
			l, m := p.view.Label, p.view.Main
			in = append(in, savedPartIn{ID: p.view.ID, Label: &l, Main: &m})
		}
		// The main one of a kind gone: the first left of it is main now.
		if err := setPartsTx(ctx, tx, o, sm, mainKept(in, parts[sm])); err != nil {
			return nil, err
		}
		if len(in) == 1 {
			back = append(back, map[string]any{"smart": sm, "part": in[0].ID, "name": x.Name})
		}
	}
	return back, nil
}

// mainKept keeps each kind's main part, making the first of a kind main
// when its main one is gone.
func mainKept(in []savedPartIn, rows []partRow) []savedPartIn {
	has := map[string]bool{}
	for i, r := range rows {
		if in[i].Main != nil && *in[i].Main {
			has[r.view.Kind] = true
		}
	}
	for i, r := range rows {
		// A part added has no row read yet: setPartsTx settles its kind.
		if r.view.Kind != "" && !has[r.view.Kind] {
			t := true
			in[i].Main, has[r.view.Kind] = &t, true
		}
	}
	return in
}

// --- the group offer ---

// groupOffer is what saving under a taken name offers: the thing that has
// the name, and the names each would take when grouped under it.
func (s *Server) groupOffer(ctx context.Context, o savedOwner, name string, in savedIn) (map[string]any, error) {
	var offer map[string]any
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		var err error
		offer, err = groupOfferTx(ctx, tx, o, name, in)
		return err
	})
	return offer, err
}

// groupOfferTx is groupOffer in tx; nil when nothing has the name.
func groupOfferTx(ctx context.Context, tx pgx.Tx, o savedOwner, name string, in savedIn) (map[string]any, error) {
	var offer map[string]any
	err := func() error {
		where, owner := ownerWhere(o)
		holder, err := scanSaved(tx.QueryRow(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND name = $2`, owner, name))
		if err != nil {
			return err
		}
		free, err := freeNamesTx(ctx, tx, o, name)
		if err != nil {
			return err
		}
		offer = map[string]any{"name": name, "holder": holder.view(o, true)}
		if holder.Kind == saved.KindSmart {
			ps, err := partsOfTx(ctx, tx, []uuid.UUID{holder.ID})
			if err != nil {
				return err
			}
			parts := []savedPartView{}
			for _, p := range ps[holder.ID] {
				parts = append(parts, p.view)
			}
			offer["parts"] = parts
		} else {
			l := saved.LabelIn(name, holder.Kind, holder.Title, holder.Details)
			offer["holder_label"], offer["holder_name"] = l, free(l)
		}
		newLabel := saved.LabelIn(name, in.Kind, deref(in.Title), newDetails(in))
		offer["new_label"], offer["new_name"] = newLabel, free(newLabel)
		return nil
	}()
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return offer, err
}

// freeNamesTx gives the names a Smarto's parts take, none the owner uses
// (two GTB accounts: @adeyemi-gtb and @adeyemi-gtb-2).
func freeNamesTx(ctx context.Context, tx pgx.Tx, o savedOwner, name string) (func(label string) string, error) {
	where, owner := ownerWhere(o)
	rows, err := tx.Query(ctx, `SELECT name FROM saved_objects WHERE `+where+` AND name LIKE $2`, owner, name+"-%")
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	for _, n := range names {
		used[n] = true
	}
	return func(label string) string {
		base := partName(name, label)
		n := base
		for i := 2; used[n] && i < 100; i++ {
			suffix := "-" + strconv.Itoa(i)
			n = strings.TrimRight(base[:min(len(base), 32-len(suffix))], "-") + suffix
		}
		used[n] = true
		return n
	}, nil
}

// newDetails are a thing's details as given, for its label.
func newDetails(in savedIn) map[string]any {
	d := map[string]any{}
	for k, v := range in.Details {
		d[k] = v
	}
	if in.BankName != nil {
		d["bank_name"] = *in.BankName
	}
	return d
}

// partName is a part's own name in a Smarto: the Smarto's, then its label
// ("adeyemi-gtb"), cut to a name's length.
func partName(name, label string) string {
	ln := saved.LabelName(label)
	// "Adeyemi's shop" under @adeyemi: @adeyemi-shop, not
	// @adeyemi-adeyemi-s-shop.
	for _, p := range []string{name + "-s-", name + "-"} {
		if strings.HasPrefix(ln, p) && len(ln) > len(p) {
			ln = ln[len(p):]
			break
		}
	}
	n := name + "-" + ln
	if ln == "" {
		n = name + "-part"
	}
	if len(n) > 32 {
		n = strings.TrimRight(n[:32], "-")
	}
	return n
}

// groupSaved is POST /v1/saved/group and /v1/me/saved/group {name,
// saved: the new thing as POST /v1/saved takes it}: the new thing is
// saved under its own name (name-label) and grouped with what has the
// name: a Smarto gains it; anything else is renamed by its label and a
// Smarto takes the name, holding both.
func (s *Server) groupSaved(w http.ResponseWriter, r *http.Request, o savedOwner) {
	var in struct {
		Name  string  `json:"name"`
		Saved savedIn `json:"saved"`
		// New: nothing has the name, and a Smarto called Title is made,
		// holding this one thing.
		New   bool   `json:"new"`
		Title string `json:"title"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Saved.Title == nil || in.Saved.Kind == saved.KindSmart {
		writeErr(w, http.StatusBadRequest, "Give the new thing a title.")
		return
	}
	var v savedView
	var x savedRow
	var problem savedProblem
	var err error
	if in.New {
		v, x, problem, err = s.smartoOf(r.Context(), savedWhoOf(r), o, in.Name, in.Title, in.Saved)
	} else {
		v, x, problem, err = s.groupUnder(r.Context(), savedWhoOf(r), o, in.Name, in.Saved)
	}
	if errors.Is(err, errSmartoTaken) {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "You already have something called " + in.Name + ". Open it to add to it, or choose another name.", "name_taken": true})
		return
	}
	if errors.Is(err, errNothingNamed) {
		writeErr(w, http.StatusNotFound, "Nothing has that name any more: save it under that name.")
		return
	}
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	out := map[string]any{"saved": v, "added": x.view(o, true)}
	if problem.Words != "" {
		out["check_problem"] = problem.Words
	}
	writeJSON(w, http.StatusCreated, out)
}

// unsave takes back a thing saved just now for a Smarto that then could
// not take it (five of its kind held, the limit reached): the person is
// told it was not added, so it is not left behind under another name.
func (s *Server) unsave(ctx context.Context, who savedWho, o savedOwner, x savedRow) error {
	return s.savedTx(ctx, o, func(tx pgx.Tx) error {
		if o.mine() {
			if err := lockAddressesTx(ctx, tx, o.person); err != nil {
				return err
			}
		}
		where, owner := ownerWhere(o)
		var wasDefault bool
		if err := tx.QueryRow(ctx, `SELECT default_place FROM saved_objects WHERE `+where+` AND id = $2 FOR UPDATE`, owner, x.ID).Scan(&wasDefault); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE saved_objects SET `+savedScrub+`, updated_by = $3 WHERE `+where+` AND id = $2`, owner, x.ID, o.by); err != nil {
			return err
		}
		if wasDefault {
			if err := newestPlaceDefaultTx(ctx, tx, o.person); err != nil {
				return err
			}
		}
		return savedEventBy(ctx, tx, who, o, x.ID, "removed", map[string]any{"name": x.Name})
	})
}

// errNothingNamed: grouping under a name nothing has any more.
var errNothingNamed = errors.New("saved: nothing has the name")

// groupUnder saves the new thing in under its own name (name-label) and
// groups it with what has the name: a Smarto gains it; anything else is
// renamed by its label and a Smarto takes the name, holding both. The
// Smarto, with its parts, and the new thing.
func (s *Server) groupUnder(ctx context.Context, who savedWho, o savedOwner, typed string, in savedIn) (savedView, savedRow, savedProblem, error) {
	name, err := saved.Name(typed)
	if err != nil {
		return savedView{}, savedRow{}, savedProblem{}, err
	}
	if in.Kind == "" {
		in.Kind = saved.KindBankAccount
	}
	offer, err := s.groupOffer(ctx, o, name, in)
	if err != nil {
		return savedView{}, savedRow{}, savedProblem{}, err
	}
	if offer == nil {
		return savedView{}, savedRow{}, savedProblem{}, errNothingNamed
	}
	// The new thing first, under its own name.
	newName := offer["new_name"].(string)
	in.Name = &newName
	x, problem, err := s.addSavedNew(ctx, who, o, in)
	if err != nil {
		return savedView{}, savedRow{}, problem, err
	}
	var v savedView
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		var err error
		v, err = s.groupWithTx(ctx, tx, who, o, name, offer, x)
		return err
	})
	if err != nil {
		return savedView{}, savedRow{}, problem, errors.Join(err, s.unsave(ctx, who, o, x))
	}
	return v, x, problem, nil
}

// errSmartoTaken: a new Smarto's name is another of the owner's things'.
var errSmartoTaken = errors.New("saved: the name is taken")

// smartoOf makes a Smarto of one thing known: the thing saved under its
// own name (name-label), and a Smarto called name holding it, so the next
// thing said of them goes in it.
func (s *Server) smartoOf(ctx context.Context, who savedWho, o savedOwner, typed, title string, in savedIn) (savedView, savedRow, savedProblem, error) {
	none := func(err error) (savedView, savedRow, savedProblem, error) {
		return savedView{}, savedRow{}, savedProblem{}, err
	}
	name, err := saved.Name(typed)
	if err != nil {
		return none(err)
	}
	if title, err = saved.Title(title); err != nil {
		return none(err)
	}
	if in.Kind == "" {
		in.Kind = saved.KindBankAccount
	}
	if !groupable(in.Kind) || in.Kind == saved.KindSmart {
		return none(saved.Refuse("A Smarto cannot hold that."))
	}
	label := saved.LabelIn(name, in.Kind, deref(in.Title), newDetails(in))
	var own string
	if err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		if _, err := savedNamedTx(ctx, tx, o, name, "", ""); err == nil {
			return errSmartoTaken
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		free, err := freeNamesTx(ctx, tx, o, name)
		if err == nil {
			own = free(label)
		}
		return err
	}); err != nil {
		return none(err)
	}
	in.Name = &own
	x, problem, err := s.addSavedNew(ctx, who, o, in)
	if err != nil {
		return savedView{}, savedRow{}, problem, err
	}
	var v savedView
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		sm, err := s.addSmartTx(ctx, tx, who, o, name, title, []savedPartIn{{ID: x.ID, Label: &label}})
		if err != nil {
			return err
		}
		vs := []savedView{sm.view(o, true)}
		err = withParts(ctx, tx, vs)
		v = vs[0]
		return err
	})
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		err = errSmartoTaken
	}
	if err != nil {
		return savedView{}, savedRow{}, problem, errors.Join(err, s.unsave(ctx, who, o, x))
	}
	return v, x, problem, nil
}

// groupWithTx groups x, saved just now as offer's new_name, with what has
// the name: a Smarto gains it; anything else is renamed by its label and
// a Smarto takes the name, holding both. The Smarto, with its parts.
func (s *Server) groupWithTx(ctx context.Context, tx pgx.Tx, who savedWho, o savedOwner, name string, offer map[string]any, x savedRow) (savedView, error) {
	var v savedView
	err := func() error {
		holder, err := savedNamedTx(ctx, tx, o, name, "", "")
		if err != nil {
			return err
		}
		var smart savedRow
		if holder.Kind == saved.KindSmart {
			ps, err := partsOfTx(ctx, tx, []uuid.UUID{holder.ID})
			if err != nil {
				return err
			}
			var parts []savedPartIn
			for _, p := range ps[holder.ID] {
				l, m := p.view.Label, p.view.Main
				parts = append(parts, savedPartIn{ID: p.view.ID, Label: &l, Main: &m})
			}
			parts = append(parts, savedPartIn{ID: x.ID})
			if err := setPartsTx(ctx, tx, o, holder.ID, parts); err != nil {
				return err
			}
			if err := savedEventBy(ctx, tx, who, o, holder.ID, "changed", map[string]any{"name": name, "added": x.Name}); err != nil {
				return err
			}
			smart = holder
		} else {
			hl, hn := offer["holder_label"].(string), offer["holder_name"].(string)
			where, owner := ownerWhere(o)
			if _, err := tx.Exec(ctx, `UPDATE saved_objects SET name = $3, updated_at = now(), updated_by = $4 WHERE `+where+` AND id = $2`, owner, holder.ID, hn, o.by); err != nil {
				return err
			}
			if err := savedEventBy(ctx, tx, who, o, holder.ID, "changed", map[string]any{"name": hn, "renamed": true}); err != nil {
				return err
			}
			nl := offer["new_label"].(string)
			if smart, err = s.addSmartTx(ctx, tx, who, o, name, holder.Title, []savedPartIn{{ID: holder.ID, Label: &hl}, {ID: x.ID, Label: &nl}}); err != nil {
				return err
			}
		}
		if smart, err = savedRowTx(ctx, tx, o, smart.ID, false); err != nil {
			return err
		}
		vs := []savedView{smart.view(o, true)}
		err = withParts(ctx, tx, vs)
		v = vs[0]
		return err
	}()
	return v, err
}

// savedTakenFail answers a refused save: when its name is taken by
// another of the owner's things, a 409 that offers to group the two
// under it (group_offer; POST …/saved/group does it).
func (s *Server) savedTakenFail(w http.ResponseWriter, r *http.Request, o savedOwner, in savedIn, err error) {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) || pe.Code != "23505" || in.Name == nil || !groupable(in.Kind) {
		s.savedFail(w, r, err)
		return
	}
	name, nerr := saved.Name(*in.Name)
	if nerr != nil {
		s.savedFail(w, r, err)
		return
	}
	offer, oerr := s.groupOffer(r.Context(), o, name, in)
	if oerr != nil || offer == nil || !groupable(offer["holder"].(savedView).Kind) {
		s.savedFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusConflict, map[string]any{
		"error":       "@" + name + " is taken. Group them under @" + name + "?",
		"name_taken":  true,
		"group_offer": offer,
	})
}

// groupable kinds go in a Smarto: what a request takes a part of.
func groupable(kind string) bool {
	switch kind {
	case saved.KindBankAccount, saved.KindPerson, saved.KindPlace, saved.KindProviderAccount, saved.KindText, saved.KindFile, saved.KindSmart:
		return true
	}
	return false
}

// changeSmart is PUT /v1/saved/{id} for a Smarto: its name and title
// (its parts by PUT …/parts).
func (s *Server) changeSmart(w http.ResponseWriter, r *http.Request, o savedOwner, was savedRow, in savedIn) {
	ctx := r.Context()
	if in.Details != nil || in.AccountNumber != nil || in.BankName != nil || in.Values != nil {
		writeErr(w, http.StatusBadRequest, "A Smarto keeps no details of its own: change its parts.")
		return
	}
	name, title := was.Name, was.Title
	var err error
	if in.Name != nil {
		if name, err = saved.Name(*in.Name); err != nil {
			s.savedFail(w, r, err)
			return
		}
	}
	if in.Title != nil {
		if title, err = saved.Title(*in.Title); err != nil {
			s.savedFail(w, r, err)
			return
		}
	}
	var v []savedView
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		where, owner := ownerWhere(o)
		x, err := scanSaved(tx.QueryRow(ctx, `UPDATE saved_objects SET name = $3, title = $4, updated_by = $5, updated_at = now()
			WHERE `+where+` AND id = $2 RETURNING `+savedCols, owner, was.ID, name, title, o.by))
		if err != nil {
			return err
		}
		if len(in.Parts) > 0 {
			if err := setPartsTx(ctx, tx, o, was.ID, in.Parts); err != nil {
				return err
			}
			if x, err = savedRowTx(ctx, tx, o, was.ID, false); err != nil {
				return err
			}
		}
		v = []savedView{x.view(o, true)}
		if err := withParts(ctx, tx, v); err != nil {
			return err
		}
		return s.savedEvent(r, tx, o, was.ID, "changed", map[string]any{"name": name})
	})
	if err != nil {
		s.savedFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": v[0]})
}

// smartRunFields are what a workflow reads of a Smarto: the main part of
// each kind's fields, read at each run (settled 6), the first kind to
// give a field keeping it; its own name, title and kind. A field none of
// its main parts gives is missing, and the step that needs it stops. A
// part by what it gives or its label (§6.7): saved.adeyemi.account,
// .phone, .place (the main one of each), saved.adeyemi.opay.
func (s *Server) smartRunFields(ctx context.Context, tx pgx.Tx, o savedOwner, x savedRow) (map[string]any, map[string]string, error) {
	f := map[string]any{"name": x.Name, "title": x.Title, "kind": x.Kind}
	sealed := map[string]string{}
	parts, err := partsOfTx(ctx, tx, []uuid.UUID{x.ID})
	if err != nil {
		return nil, nil, err
	}
	fieldsOf := map[uuid.UUID]map[string]any{}
	sealedOf := map[uuid.UUID]map[string]string{}
	var eng []saved.Part
	for _, p := range parts[x.ID] {
		row, err := savedRowTx(ctx, tx, o, p.view.ID, false)
		if err != nil {
			return nil, nil, err
		}
		pf, ps, err := s.savedRunFields(ctx, tx, o, row)
		if err != nil {
			return nil, nil, err
		}
		fieldsOf[p.view.ID], sealedOf[p.view.ID] = pf, ps
		eng = append(eng, p.enginePart())
	}
	nest := func(key string, id uuid.UUID) {
		if _, had := f[key]; had || fieldsOf[id] == nil {
			return
		}
		f[key] = fieldsOf[id]
		for k, c := range sealedOf[id] {
			sealed[key+"."+k] = c
		}
	}
	for _, p := range parts[x.ID] {
		if !p.view.Main {
			continue
		}
		for k, v := range fieldsOf[p.view.ID] {
			if _, had := f[k]; had || k == "name" || k == "title" || k == "kind" {
				continue
			}
			if str, _ := v.(string); str == "" {
				continue
			}
			f[k] = v
			if c, ok := sealedOf[p.view.ID][k]; ok {
				sealed[k] = c
			}
		}
	}
	// By what it gives: the main one of it, never a guess between two.
	for _, need := range []string{saved.NeedAccount, saved.NeedPhone, saved.NeedPlace} {
		if got := saved.PickFor(eng, saved.Ask{Need: need}); got.Part != nil {
			id, _ := uuid.Parse(got.Part.ID)
			nest(need, id)
		}
	}
	// By its label ("opay", "lekki-office").
	for _, p := range parts[x.ID] {
		if l := saved.LabelName(p.view.Label); l != "" {
			nest(strings.ReplaceAll(l, "-", "_"), p.view.ID)
		}
	}
	return f, sealed, nil
}

// chatHint is a part's hint as a message shows it: masked, even a
// person's own (a phone never in full in a message).
func (p partRow) chatHint() string {
	if p.view.Kind == saved.KindBankAccount {
		return p.view.Hint // only ever masked (••6789)
	}
	c, err := saved.Clean(p.view.Kind, p.details)
	if err != nil {
		return p.view.Label
	}
	return c.MaskedHint(p.view.Kind)
}

// chatLine is a part as a message lists it: "GTB: GTBank ••5432"; its
// label alone when the hint only says it again ("Ikeja").
func (p partRow) chatLine() string { return partLine(p.view.Label, p.chatHint()) }

func partLine(label, hint string) string {
	if !strings.HasPrefix(hint, "•") && !strings.Contains(hint, "•••@") {
		hint = whatsapp.SafeText(hint) // masked already, else made safe
	}
	if strings.EqualFold(label, hint) {
		return whatsapp.SafeText(label)
	}
	return whatsapp.SafeText(label) + ": " + hint
}

// smartLabelTx is the Smarto a payment's account was taken from, with
// that part's label.
func smartLabelTx(ctx context.Context, tx pgx.Tx, smart uuid.UUID, name string, part uuid.UUID) (*paymentSmart, error) {
	ps := &paymentSmart{ID: smart, Name: name}
	err := tx.QueryRow(ctx, `SELECT label FROM saved_parts WHERE smart_id = $1 AND part_id = $2`, smart, part).Scan(&ps.Label)
	if errors.Is(err, pgx.ErrNoRows) {
		return ps, nil
	}
	return ps, err
}

func (p payeeAccount) smartID() *uuid.UUID {
	if p.smart == nil {
		return nil
	}
	return &p.smart.ID
}

func (p payeeAccount) smartName() string {
	if p.smart == nil {
		return ""
	}
	return p.smart.Name
}

func (p payeeAccount) smartLabel() string {
	if p.smart == nil {
		return ""
	}
	return p.smart.Label
}
