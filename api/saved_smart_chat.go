package api

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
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

// smartNotFound says why names cannot be grouped or changed: they are the
// business's and the person may only use them, else otherwise.
func (s *Server) smartNotFound(ctx context.Context, c *chat, names []string, otherwise string) error {
	if c.tenant.ID == uuid.Nil || c.p.Can(PermSavedManage) {
		return c.say(ctx, s, otherwise)
	}
	o := savedOwner{tenant: c.tenant.ID, by: c.p.UserID}
	theirs := false
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		for _, n := range names {
			_, err := savedNamedTx(ctx, tx, o, n, "", "")
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
		}
		theirs = true
		return nil
	})
	if err != nil {
		return err
	}
	if theirs {
		return c.say(ctx, s, c.t("wa.smart.not_yours", "org", whatsapp.SafeText(c.tenant.Name)))
	}
	return c.say(ctx, s, otherwise)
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
		return s.smartNotFound(ctx, c, parts, c.t("wa.smart.not_all"))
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
			l := saved.LabelIn(name, x.Kind, x.Title, x.Details)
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
		return s.smartNotFound(ctx, c, []string{name}, c.t("wa.smart.not_smart", "name", name))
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
		return s.smartNotFound(ctx, c, names, c.t("wa.smart.not_all"))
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

// --- which part, in the chat ---

// chatSmartPick is a command waiting for which part of a Smarto: the
// command (as saved_pick.go keeps it, read again with the answer), whose
// the Smarto is, and the parts offered, in their order.
type chatSmartPick struct {
	Pick    chatSavedPick `json:"pick"`
	Mine    bool          `json:"mine"`
	Name    string        `json:"name"`
	Choices []smartChoice `json:"choices"`
	// All: "all of them" is offered after the parts (a share).
	All bool `json:"all,omitempty"`
}

// smartChoice is a part offered: its id, label and the digits it ends
// with, to be answered by number, label or digits.
type smartChoice struct {
	ID     uuid.UUID `json:"id"`
	Label  string    `json:"label"`
	Digits string    `json:"digits,omitempty"`
}

// smartFor is the part of a Smarto found in the chat that a command needs
// (f itself when it is no Smarto); ok false when the chat was asked which
// (a numbered list; the command is read again with the answer) or told it
// has none. A person's address, for a place, is taken as a place. A part
// chosen that is not the main one, twice, is offered as the main one.
func (s *Server) smartFor(ctx context.Context, c *chat, f savedFound, need, words string, pick chatSavedPick) (savedFound, bool, error) {
	if f.row.Kind != saved.KindSmart {
		if need == saved.NeedPlace {
			f.row = personAsPlace(f.row)
		}
		return f, true, nil
	}
	o := savedOwner{person: c.p.UserID, by: c.p.UserID}
	if !f.mine {
		o = savedOwner{tenant: c.tenant.ID, by: c.p.UserID}
	}
	var x savedRow
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		var err error
		if c.smartChoice != uuid.Nil {
			// The part answered: one of this Smarto's.
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM saved_parts WHERE smart_id = $1 AND part_id = $2`, f.row.ID, c.smartChoice).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				x, err = savedRowTx(ctx, tx, o, c.smartChoice, false)
				return err
			}
		}
		x, _, err = smartPickTx(ctx, tx, o, f.row, saved.Ask{Need: need, Words: words, Prefer: c.smartPrefer})
		return err
	})
	var which errSmartWhich
	var none errSmartNone
	switch {
	case errors.As(err, &which):
		return f, false, s.askSmartPart(ctx, c, f, which, pick)
	case errors.As(err, &none):
		return f, false, c.say(ctx, s, c.t("wa.smart.none_"+none.need, "name", none.name))
	}
	if err != nil {
		return f, false, err
	}
	if need == saved.NeedPlace {
		x = personAsPlace(x)
		// One detail from another part (§6.2): a place with no phone
		// takes the Smarto's phone, for the rider.
		if v, _ := x.Details["phone"].(string); v == "" {
			if err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
				ph, err := smartPartTx(ctx, tx, o, f.row, saved.NeedPhone, "")
				if errors.As(err, &which) {
					// Several: the main one, said with the address before
					// anything is sent (never in silence).
					main := which.rows[max(0, slices.IndexFunc(which.rows, func(p partRow) bool { return p.view.Main }))]
					c.riderPhone = main.view.Label + " " + main.chatHint()
					ph, err = savedRowTx(ctx, tx, o, main.view.ID, false)
				}
				if err == nil {
					d := map[string]any{}
					for k, v := range x.Details {
						d[k] = v
					}
					d["phone"], _ = ph.Details["phone"].(string)
					if d["phone"] == "" {
						d["phone"], _ = ph.Details["number"].(string)
					}
					x.Details = d
				}
				return nil
			}); err != nil {
				return f, false, err
			}
		}
	}
	return savedFound{x, f.mine}, true, nil
}

// personAsPlace is a person with an address as a place to deliver to: the
// address, and the person's phone for the rider.
func personAsPlace(x savedRow) savedRow {
	str := func(k string) string { v, _ := x.Details[k].(string); return v }
	if x.Kind == saved.KindPerson && str("address") != "" {
		x.Kind, x.Details = saved.KindPlace, map[string]any{"line": str("address"), "phone": str("phone")}
	}
	return x
}

// askSmartPart asks which part, as a numbered list: "1. GTB ••6789",
// answered "2", "opay" or "5485".
func (s *Server) askSmartPart(ctx context.Context, c *chat, f savedFound, which errSmartWhich, pick chatSavedPick) error {
	sp := &chatSmartPick{Pick: pick, Mine: f.mine, Name: which.name}
	lines := make([]string, 0, len(which.rows))
	emails := 0
	for i, p := range which.rows {
		// No "(main)": two that fit are always asked about, so none is
		// the one taken by default.
		str := func(k string) string { v, _ := p.details[k].(string); return v }
		hint := p.chatHint()
		if m := saved.MaskEmail(str("email")); pick.Kind == "invoice" && m != "" {
			// An invoice goes to the email first.
			hint, emails = m, emails+1
		}
		lines = append(lines, strconv.Itoa(i+1)+". "+partLine(p.view.Label, hint))
		d := str("last4")
		if d == "" {
			d = smartLast4(str("phone"))
		}
		sp.Choices = append(sp.Choices, smartChoice{ID: p.view.ID, Label: p.view.Label, Digits: d})
	}
	if pick.Kind == "share" {
		// Shared whole: each part, one card each (§6.5).
		lines = append(lines, strconv.Itoa(len(lines)+1)+". "+c.t("wa.smart.all"))
		sp.All = true
	}
	if err := s.saveSession(ctx, c, stateCollecting, chatData{SmartPick: sp}, waPendingTTL); err != nil {
		return err
	}
	what := map[string]string{saved.NeedAccount: "wa.smart.which_account", saved.NeedPhone: "wa.smart.which_phone",
		saved.NeedPlace: "wa.smart.which_place", saved.NeedPerson: "wa.smart.which_person"}[which.need]
	if emails == len(which.rows) {
		what = "wa.smart.which_email"
	}
	if what == "" {
		what = "wa.smart.which_part"
	}
	if len(lines) <= 10 {
		// Said by voice: a tap each, its number as typed.
		head, _, _ := strings.Cut(c.t(what, "name", which.name, "list", ""), "\n")
		q := voiceQuestion{ask: "chat", text: strings.TrimSpace(head)}
		for i, l := range lines {
			n := strconv.Itoa(i + 1)
			q.choices = append(q.choices, VoiceChoice{Label: strings.TrimPrefix(l, n+". "), Value: "t:" + n})
		}
		voiceAsk(c, q)
	}
	return c.say(ctx, s, c.t(what, "name", which.name, "list", strings.Join(lines, "\n")))
}

func smartLast4(s string) string {
	var d []byte
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			d = append(d, s[i])
		}
	}
	if len(d) < 4 {
		return ""
	}
	return string(d[len(d)-4:])
}

// waSmartPickReply reads which part ("2", "opay", "5485") and does the
// waiting command with it; false when the reply is none of them, which
// lets the command go and is read as a new message.
func (s *Server) waSmartPickReply(ctx context.Context, c *chat, cmd string) (bool, error) {
	sp := *c.data.SmartPick
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return true, err
	}
	c.state, c.data = stateIdle, chatData{}
	answer := strings.ToLower(strings.Trim(cmd, " .)"))
	if sp.All && (answer == "all" || answer == "all of them" || answer == "everything" || answer == strconv.Itoa(len(sp.Choices)+1)) {
		c.smartAll = true
		c.savedChoice = "business"
		if sp.Mine {
			c.savedChoice = "mine"
		}
		return s.waShareSaved(ctx, c, sp.Pick.Text)
	}
	var got []smartChoice
	if n, err := strconv.Atoi(answer); err == nil && n >= 1 && n <= len(sp.Choices) && len(answer) < 3 {
		got = []smartChoice{sp.Choices[n-1]}
	} else {
		var err error
		if got, err = s.smartChoicesSaid(ctx, c, sp, answer); err != nil {
			return true, err
		}
	}
	if len(got) != 1 {
		return false, nil
	}
	c.smartChoice = got[0].ID
	c.savedChoice = "business"
	if sp.Mine {
		c.savedChoice = "mine"
	}
	switch sp.Pick.Kind {
	case "pay":
		return s.waPayCommand(ctx, c, sp.Pick.Text)
	case "invoice":
		return true, s.waInvoiceStart(ctx, c, "@"+sp.Pick.Name, sp.Pick.Kobo, sp.Pick.What, true)
	case "deliver":
		return s.waDeliverToSaved(ctx, c, sp.Pick.Text)
	case "remind":
		return s.waSavedReminders(ctx, c, sp.Pick.Text)
	case "share":
		return s.waShareSaved(ctx, c, sp.Pick.Text)
	case "order":
		return s.waMentionOrder(ctx, c, sp.Pick.Text)
	case "bill":
		return s.waBuyBillCommand(ctx, c, sp.Pick.Text)
	case "airtime":
		return s.waAirtimeCommand(ctx, c, sp.Pick.Text)
	case "question":
		return s.waSavedQuestion(ctx, c, sp.Pick.Text)
	}
	return false, nil
}

// smartChoicesSaid are the parts offered that an answer names: by the
// digits they end with, or by what they are called (saved.Part.Called:
// "opay", "oshodi", "bookings"), said alone ("ade 2", not "ade") before
// among other words ("the opay one").
func (s *Server) smartChoicesSaid(ctx context.Context, c *chat, sp chatSmartPick, answer string) ([]smartChoice, error) {
	o := savedOwner{person: c.p.UserID, by: c.p.UserID}
	if !sp.Mine {
		o = savedOwner{tenant: c.tenant.ID, by: c.p.UserID}
	}
	var alone, among []smartChoice
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		for _, ch := range sp.Choices {
			names := []string{ch.Label}
			x, err := savedRowTx(ctx, tx, o, ch.ID, false)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if err == nil {
				names = saved.Part{Kind: x.Kind, Label: ch.Label, Details: x.Details}.Called()
			}
			is := func(ok func(name string) bool) bool {
				return slices.ContainsFunc(names, func(n string) bool { return ok(strings.ToLower(n)) })
			}
			switch {
			case is(func(n string) bool { return answer == n }),
				ch.Digits != "" && strings.HasSuffix(answer, ch.Digits) && len(answer) >= 4:
				alone = append(alone, ch)
			case is(func(n string) bool { return strings.Contains(" "+answer+" ", " "+n+" ") }):
				among = append(among, ch)
			}
		}
		return nil
	})
	if len(alone) > 0 {
		return alone, err
	}
	return among, err
}

// smartCalled are the parts, of the Smartos found, that give what is
// needed and are called name ("@ade oshodi": the place in Oshodi).
func (s *Server) smartCalled(ctx context.Context, c *chat, found []savedFound, need, name string) ([]uuid.UUID, error) {
	var out []uuid.UUID
	for _, f := range found {
		if f.row.Kind != saved.KindSmart {
			continue
		}
		o := savedOwner{person: c.p.UserID, by: c.p.UserID}
		if !f.mine {
			o = savedOwner{tenant: c.tenant.ID, by: c.p.UserID}
		}
		if err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
			rows, err := partsOfTx(ctx, tx, []uuid.UUID{f.row.ID})
			if err != nil {
				return err
			}
			var ps []saved.Part
			for _, p := range rows[f.row.ID] {
				ps = append(ps, p.enginePart())
			}
			for _, p := range saved.CalledBy(ps, need, name) {
				id, err := uuid.Parse(p.ID)
				if err != nil {
					return err
				}
				out = append(out, id)
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// smartMainOffer is making a part the main one of its kind, offered once
// after the command that chose it.
type smartMainOffer struct {
	Smart, Part uuid.UUID
	Name, Label string
	Kind        string
	Mine        bool
}

// smartMainPrefix starts the offer's buttons: smain:yes:<smart>:<part>:<m|b>.
const smartMainPrefix = "smain:"

// sayMainOffer says the offer, its answer carried by its buttons.
func (s *Server) sayMainOffer(ctx context.Context, c *chat, m *smartMainOffer) error {
	whose := "b"
	if m.Mine {
		whose = "m"
	}
	tail := m.Smart.String() + ":" + m.Part.String() + ":" + whose
	what := c.t("wa.smart.kind_" + map[string]string{saved.KindBankAccount: "account", saved.KindPerson: "phone", saved.KindPlace: "place"}[m.Kind])
	return c.say(ctx, s, c.t("wa.smart.main_offer", "label", m.Label, "name", m.Name, "what", what),
		whatsapp.Button{ID: smartMainPrefix + "yes:" + tail, Title: c.t("button.yes")},
		whatsapp.Button{ID: smartMainPrefix + "no:" + tail, Title: c.t("button.no")})
}

// waSmartMainReply answers the offer's buttons; false when reply is none.
func (s *Server) waSmartMainReply(ctx context.Context, c *chat, reply string) (bool, error) {
	rest, ok := strings.CutPrefix(reply, smartMainPrefix)
	if !ok {
		return false, nil
	}
	f := strings.Split(rest, ":")
	if len(f) != 4 {
		return true, nil
	}
	if f[0] != "yes" {
		return true, c.say(ctx, s, c.t("wa.smart.main_kept"))
	}
	smart, err1 := uuid.Parse(f[1])
	part, err2 := uuid.Parse(f[2])
	if err1 != nil || err2 != nil {
		return true, nil //nolint:nilerr // a button not ours to read: nothing to do
	}
	o := s.chatSavedOwner(c, f[3] == "b")
	if f[3] == "b" && !c.p.Can(PermSavedManage) {
		return true, c.say(ctx, s, c.t("wa.smart.main_not_yours"))
	}
	var name, label string
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		x, err := savedRowTx(ctx, tx, o, smart, true)
		if err != nil {
			return err
		}
		name = x.Name
		ps, err := partsOfTx(ctx, tx, []uuid.UUID{smart})
		if err != nil {
			return err
		}
		var kind string
		for _, p := range ps[smart] {
			if p.view.ID == part {
				kind, label = p.view.Kind, p.view.Label
			}
		}
		if kind == "" {
			return pgx.ErrNoRows
		}
		var in []savedPartIn
		for _, p := range ps[smart] {
			l, m := p.view.Label, p.view.Main
			if p.view.Kind == kind {
				m = p.view.ID == part
			}
			in = append(in, savedPartIn{ID: p.view.ID, Label: &l, Main: &m})
		}
		if err := setPartsTx(ctx, tx, o, smart, in); err != nil {
			return err
		}
		return savedEventBy(ctx, tx, savedWho{p: c.p, where: c.ch.Name()}, o, smart, "changed", map[string]any{"name": x.Name, "main": label})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return true, c.say(ctx, s, c.t("wa.smart.main_kept"))
	}
	if err != nil {
		return true, err
	}
	return true, c.say(ctx, s, c.t("wa.smart.main_made", "label", label, "name", name))
}

// smartPayee is the account part a payment in words takes from a Smarto.
type smartPayee struct {
	row   savedRow
	mine  bool
	smart *uuid.UUID
}

// payeeSmartPart settles a payee that is a Smarto: the business's first,
// as payments look (an owner's own after); ok when it was one and its
// account is taken, done when the chat was asked which or told it has
// none.
func (s *Server) payeeSmartPart(ctx context.Context, c *chat, payee, text string, owner bool) (smartPayee, bool, bool, error) {
	name, err := saved.Name(payee)
	if err != nil {
		return smartPayee{}, false, false, nil //nolint:nilerr // not a name: paid as it is
	}
	got, err := s.savedFind(ctx, c, name)
	if err != nil {
		return smartPayee{}, false, false, err
	}
	var f *savedFound
	for i := range got {
		if !got[i].mine {
			f = &got[i]
		}
	}
	if f == nil && owner {
		for i := range got {
			if got[i].mine {
				f = &got[i]
			}
		}
	}
	if f == nil || f.row.Kind != saved.KindSmart {
		return smartPayee{}, false, false, nil
	}
	one, ok, err := s.smartFor(ctx, c, *f, saved.NeedAccount, text, chatSavedPick{Kind: "pay", Text: text, Name: name})
	if !ok || err != nil {
		return smartPayee{}, false, true, err
	}
	id := f.row.ID
	return smartPayee{row: one.row, mine: one.mine, smart: &id}, true, false, nil
}

// smartAnswer answers a question about a field of a Smarto from its
// parts: the parts said ("@adeyemi's Opay number"), else every part; each
// that has the field named, masked as for any saved thing. ok false when
// the words name no field of any part.
func (s *Server) smartAnswer(ctx context.Context, c *chat, f savedFound, asked, text string, where bool) (string, bool, error) {
	o := savedOwner{person: c.p.UserID, by: c.p.UserID}
	if !f.mine {
		o = savedOwner{tenant: c.tenant.ID, by: c.p.UserID}
	}
	var rows []savedRow
	var eng []saved.Part
	if err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		ps, err := partsOfTx(ctx, tx, []uuid.UUID{f.row.ID})
		if err != nil {
			return err
		}
		for _, p := range ps[f.row.ID] {
			x, err := savedRowTx(ctx, tx, o, p.view.ID, false)
			if err != nil {
				return err
			}
			rows = append(rows, x)
			eng = append(eng, p.enginePart())
		}
		return nil
	}); err != nil {
		return "", false, err
	}
	if said := saved.Said(eng, f.row.Name, text); len(said) > 0 {
		keep := map[string]bool{}
		for _, p := range said {
			keep[p.ID] = true
		}
		var only []savedRow
		for _, x := range rows {
			if keep[x.ID.String()] {
				only = append(only, x)
			}
		}
		rows = only
	}
	var lines []string
	masked := false
	for _, x := range rows {
		label, value, ok := savedFieldAsked(x, asked)
		if !ok && where {
			label, value, ok = savedFieldAsked(x, "address")
		}
		if !ok || value == "" {
			continue
		}
		lines = append(lines, c.t("wa.saved.field", "name", x.Name, "label", label, "value", whatsapp.SafeText(value)))
		masked = masked || strings.Contains(value, "•")
	}
	if len(lines) == 0 {
		return "", false, nil
	}
	if masked {
		lines = append(lines, c.t("wa.saved.in_full"))
	}
	return strings.Join(lines, "\n"), true, nil
}

// smartPartsOf are a Smarto's parts as saved things, in their order.
func (s *Server) smartPartsOf(ctx context.Context, c *chat, f savedFound) ([]savedRow, error) {
	o := savedOwner{person: c.p.UserID, by: c.p.UserID}
	if !f.mine {
		o = savedOwner{tenant: c.tenant.ID, by: c.p.UserID}
	}
	var out []savedRow
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		ps, err := partsOfTx(ctx, tx, []uuid.UUID{f.row.ID})
		if err != nil {
			return err
		}
		for _, p := range ps[f.row.ID] {
			x, err := savedRowTx(ctx, tx, o, p.view.ID, false)
			if err != nil {
				return err
			}
			out = append(out, x)
		}
		return nil
	})
	return out, err
}
