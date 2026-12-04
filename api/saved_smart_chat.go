package api

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Smartos in words (docs/spec/saved-smart-objects.md §5.2): "group
// @adeyemi-gtb and @adeyemi-mtn as @adeyemi", "add @adeyemi-opay to
// @adeyemi", "remove @adeyemi-opay from @adeyemi", "make @adeyemi-opay
// main", "label @adeyemi-office as office", "ungroup @adeyemi". Each acts
// on the person's own saved things, or their business's when they manage
// them: all the names one owner's. Nothing here goes to the AI.

const smartName = `@([a-z0-9][a-z0-9_-]{0,31})`

var (
	smartGroupWords   = regexp.MustCompile(`(?i)^\s*group\s+((?:@[a-z0-9][a-z0-9_-]{0,31}[\s,]*(?:and\s+)?)+?)\s*(?:as|under|into)\s+` + smartName + `\s*[.!]?\s*$`)
	smartUngroupWords = regexp.MustCompile(`(?i)^\s*ungroup\s+` + smartName + `\s*[.!]?\s*$`)
	smartAddWords     = regexp.MustCompile(`(?i)^\s*(?:add|put)\s+` + smartName + `\s+(?:to|in|into)\s+` + smartName + `\s*[.!]?\s*$`)
	smartRemoveWords  = regexp.MustCompile(`(?i)^\s*(?:remove|take)\s+` + smartName + `\s+(?:from|out\s+of)\s+` + smartName + `\s*[.!]?\s*$`)
	smartMainWords    = regexp.MustCompile(`(?i)^\s*(?:make|set)\s+` + smartName + `\s+(?:the\s+)?main(?:\s+one)?(?:\s+(?:in|of|for)\s+` + smartName + `)?\s*[.!]?\s*$`)
	smartLabelWords   = regexp.MustCompile(`(?i)^\s*label\s+` + smartName + `\s+(?:as\s+)?["“]?([^"”@]{1,20}?)["”]?(?:\s+in\s+` + smartName + `)?\s*[.!]?\s*$`)
	smartNameIn       = regexp.MustCompile(`(?i)@([a-z0-9][a-z0-9_-]{0,31})`)
)

// chatNameBack is a Smarto left with one part, waiting for whether that
// part takes its name back (settled 8).
type chatNameBack struct {
	Smart    uuid.UUID `json:"smart"`
	Part     uuid.UUID `json:"part"`
	Name     string    `json:"name"`
	PartName string    `json:"part_name"`
	Business bool      `json:"business"`
}

// smartOwners are whose saved things the words may change, the person's
// own first.
func (s *Server) smartOwners(c *chat) []savedOwner {
	var out []savedOwner
	if !ownAppChat(c) {
		out = append(out, savedOwner{person: c.p.UserID, by: c.p.UserID})
	}
	if c.tenant.ID != uuid.Nil && c.p.Can(PermSavedManage) {
		out = append(out, savedOwner{tenant: c.tenant.ID, by: c.p.UserID})
	}
	return out
}

// smartOwnerOf is the first owner that has every name, and their things
// by name; ok false when none has them all.
func (s *Server) smartOwnerOf(ctx context.Context, c *chat, names []string) (savedOwner, map[string]savedRow, bool, error) {
	for _, o := range s.smartOwners(c) {
		got := map[string]savedRow{}
		err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
			for _, n := range names {
				x, err := savedNamedTx(ctx, tx, o, n, "", "")
				if errors.Is(err, pgx.ErrNoRows) {
					return nil
				}
				if err != nil {
					return err
				}
				got[n] = x
			}
			return nil
		})
		if err != nil {
			return savedOwner{}, nil, false, err
		}
		if len(got) == len(names) {
			return o, got, true, nil
		}
	}
	return savedOwner{}, nil, false, nil
}

// waSmartWords answers the words that make and change a Smarto; false
// when the words are none of them.
func (s *Server) waSmartWords(ctx context.Context, c *chat, text string) (bool, error) {
	if c.p == nil || c.p.UserID == uuid.Nil {
		return false, nil
	}
	if m := smartGroupWords.FindStringSubmatch(text); m != nil {
		var parts []string
		for _, n := range smartNameIn.FindAllStringSubmatch(m[1], -1) {
			if name := savedNameOr(n[1]); name != "" && !containsStr(parts, name) {
				parts = append(parts, name)
			}
		}
		return true, s.smartGroup(ctx, c, parts, savedNameOr(m[2]))
	}
	if m := smartUngroupWords.FindStringSubmatch(text); m != nil {
		return true, s.smartUngroup(ctx, c, savedNameOr(m[1]))
	}
	if m := smartAddWords.FindStringSubmatch(text); m != nil {
		return true, s.smartChange(ctx, c, savedNameOr(m[2]), savedNameOr(m[1]), "add", "")
	}
	if m := smartRemoveWords.FindStringSubmatch(text); m != nil {
		return true, s.smartChange(ctx, c, savedNameOr(m[2]), savedNameOr(m[1]), "remove", "")
	}
	if m := smartMainWords.FindStringSubmatch(text); m != nil {
		return true, s.smartChange(ctx, c, savedNameOr(m[2]), savedNameOr(m[1]), "main", "")
	}
	if m := smartLabelWords.FindStringSubmatch(text); m != nil {
		return true, s.smartChange(ctx, c, savedNameOr(m[3]), savedNameOr(m[1]), "label", strings.TrimSpace(m[2]))
	}
	return false, nil
}

func containsStr(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// smartGroup makes @name of the things named. When one of them has the
// name, it is renamed by its label first (@adeyemi-gtb).
func (s *Server) smartGroup(ctx context.Context, c *chat, parts []string, name string) error {
	if name == "" || len(parts) < 2 {
		return c.say(ctx, s, c.t("wa.smart.group_how"))
	}
	o, got, ok, err := s.smartOwnerOf(ctx, c, parts)
	if err != nil {
		return err
	}
	if !ok {
		return c.say(ctx, s, c.t("wa.smart.not_all"))
	}
	for _, n := range parts {
		if got[n].Kind == saved.KindSmart {
			return c.say(ctx, s, c.t("wa.smart.no_nesting", "name", n))
		}
	}
	who := savedWho{p: c.p, where: c.ch.Name()}
	var labels []string
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		var in []savedPartIn
		for _, n := range parts {
			x := got[n]
			l := saved.Label(x.Kind, x.Title, x.Details)
			if x.Name == name {
				// The part with the name gives it to the Smarto.
				where, owner := ownerWhere(o)
				pn := partName(name, l)
				if _, err := tx.Exec(ctx, `UPDATE saved_objects SET name = $3, updated_at = now(), updated_by = $4 WHERE `+where+` AND id = $2`, owner, x.ID, pn, o.by); err != nil {
					return err
				}
				if err := savedEventBy(ctx, tx, who, o, x.ID, "changed", map[string]any{"name": pn, "renamed": true}); err != nil {
					return err
				}
			}
			in = append(in, savedPartIn{ID: x.ID})
		}
		title := got[parts[0]].Title
		sm, err := s.addSmartTx(ctx, tx, who, o, name, title, in)
		if err != nil {
			return err
		}
		ps, err := partsOfTx(ctx, tx, []uuid.UUID{sm.ID})
		for _, p := range ps[sm.ID] {
			labels = append(labels, "@"+p.view.Name+" ("+p.view.Label+")")
		}
		return err
	})
	var pe *pgconn.PgError
	switch {
	case errors.As(err, &pe) && pe.Code == "23505":
		return c.say(ctx, s, c.t("wa.saved.taken", "name", name))
	case refusedWords(err) != "":
		return c.say(ctx, s, c.t("wa.saved.not_saved", "reason", refusedWords(err)))
	case err != nil:
		return err
	}
	return c.say(ctx, s, c.t("wa.smart.grouped", "name", name, "parts", strings.Join(labels, ", ")))
}

// smartUngroup removes @name, a Smarto; its parts stay as they are.
func (s *Server) smartUngroup(ctx context.Context, c *chat, name string) error {
	o, got, ok, err := s.smartOwnerOf(ctx, c, []string{name})
	if err != nil {
		return err
	}
	if !ok || got[name].Kind != saved.KindSmart {
		return c.say(ctx, s, c.t("wa.smart.not_smart", "name", name))
	}
	var names []string
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		x, err := savedRowTx(ctx, tx, o, got[name].ID, true)
		if err != nil {
			return err
		}
		ps, err := partsOfTx(ctx, tx, []uuid.UUID{x.ID})
		if err != nil {
			return err
		}
		for _, p := range ps[x.ID] {
			names = append(names, "@"+p.view.Name)
		}
		return s.ungroupTx(ctx, tx, savedWho{p: c.p, where: c.ch.Name()}, o, x, nil)
	})
	if err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.smart.ungrouped", "name", name, "parts", strings.Join(names, ", ")))
}

// smartChange adds, removes, makes main or labels the part @part of the
// Smarto @name. Without @name (make @x main), every Smarto @part is in.
func (s *Server) smartChange(ctx context.Context, c *chat, name, part, what, label string) error {
	if part == "" {
		return nil
	}
	names := []string{part}
	if name != "" {
		names = append(names, name)
	}
	o, got, ok, err := s.smartOwnerOf(ctx, c, names)
	if err != nil {
		return err
	}
	if !ok {
		return c.say(ctx, s, c.t("wa.smart.not_all"))
	}
	if name != "" && got[name].Kind != saved.KindSmart {
		return c.say(ctx, s, c.t("wa.smart.not_smart", "name", name))
	}
	if got[part].Kind == saved.KindSmart {
		return c.say(ctx, s, c.t("wa.smart.no_nesting", "name", part))
	}
	who := savedWho{p: c.p, where: c.ch.Name()}
	var back *chatNameBack
	var removed bool
	err = s.savedTx(ctx, o, func(tx pgx.Tx) error {
		smarts := []uuid.UUID{}
		if name != "" {
			smarts = append(smarts, got[name].ID)
		} else {
			rows, err := tx.Query(ctx, `SELECT smart_id FROM saved_parts WHERE part_id = $1`, got[part].ID)
			if err != nil {
				return err
			}
			if smarts, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
				return err
			}
			if len(smarts) == 0 {
				return saved.Refuse("@" + part + " is in no group.")
			}
		}
		all, err := partsOfTx(ctx, tx, smarts)
		if err != nil {
			return err
		}
		for _, sm := range smarts {
			var in []savedPartIn
			found := false
			for _, p := range all[sm] {
				l, m := p.view.Label, p.view.Main
				if p.view.ID == got[part].ID {
					found = true
					switch what {
					case "remove":
						continue
					case "main":
						m = true
					case "label":
						l = label
					}
				} else if what == "main" && p.view.Kind == got[part].Kind {
					m = false
				}
				in = append(in, savedPartIn{ID: p.view.ID, Label: &l, Main: &m})
			}
			switch {
			case what == "add" && found:
				return saved.Refuse("@" + part + " is in @" + name + " already.")
			case what == "add":
				in = append(in, savedPartIn{ID: got[part].ID})
			case !found:
				return saved.Refuse("@" + part + " is not in @" + name + ".")
			}
			x, err := savedRowTx(ctx, tx, o, sm, true)
			if err != nil {
				return err
			}
			if len(in) == 0 {
				removed = true
				if err := s.ungroupTx(ctx, tx, who, o, x, nil); err != nil {
					return err
				}
				continue
			}
			if err := setPartsTx(ctx, tx, o, sm, mainKept(in, partsFor(all[sm], in))); err != nil {
				return err
			}
			if err := savedEventBy(ctx, tx, who, o, sm, "changed", map[string]any{"name": x.Name, what: part}); err != nil {
				return err
			}
			if what == "remove" && len(in) == 1 {
				left := ""
				for _, p := range all[sm] {
					if p.view.ID == in[0].ID {
						left = p.view.Name
					}
				}
				back = &chatNameBack{Smart: sm, Part: in[0].ID, Name: x.Name, PartName: left, Business: !o.mine()}
			}
		}
		return nil
	})
	if w := refusedWords(err); w != "" {
		return c.say(ctx, s, w)
	}
	if err != nil {
		return err
	}
	switch {
	case removed:
		return c.say(ctx, s, c.t("wa.smart.emptied", "name", name))
	case back != nil:
		if err := s.saveSession(ctx, c, stateConfirming, chatData{NameBack: back}, waPendingTTL); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.smart.name_back", "name", back.Name, "part", back.PartName),
			whatsapp.Button{ID: "yes", Title: c.t("button.yes")}, whatsapp.Button{ID: "no", Title: c.t("button.no")})
	}
	target := name
	if target == "" {
		target = part
	}
	return c.say(ctx, s, c.t("wa.smart.changed", "name", target))
}

// partsFor are the rows of the parts in, in their order (a part added
// has none: mainKept reads its kind from its own row).
func partsFor(rows []partRow, in []savedPartIn) []partRow {
	out := make([]partRow, 0, len(in))
	for _, p := range in {
		r := partRow{view: savedPartView{ID: p.ID}}
		for _, x := range rows {
			if x.view.ID == p.ID {
				r = x
			}
		}
		out = append(out, r)
	}
	return out
}

// waNameBackReply answers whether the part left in a Smarto takes its
// name: yes ungroups it, the part renamed; no keeps the Smarto.
func (s *Server) waNameBackReply(ctx context.Context, c *chat, cmd string) error {
	nb := c.data.NameBack
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	switch cmd {
	case "yes", "y", "ok":
	default:
		return c.say(ctx, s, c.t("wa.smart.kept", "name", nb.Name))
	}
	o := s.chatSavedOwner(c, nb.Business)
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		x, err := savedRowTx(ctx, tx, o, nb.Smart, true)
		if err != nil {
			return err
		}
		return s.ungroupTx(ctx, tx, savedWho{p: c.p, where: c.ch.Name()}, o, x, &nb.Part)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return c.say(ctx, s, c.t("wa.smart.not_smart", "name", nb.Name))
	}
	if err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.smart.named_back", "name", nb.Name, "part", nb.PartName))
}
