package api

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Who a share belongs to (docs/spec/pay-together.md §4, §10). A group that
// says it is a building has flats (units with a label), each with one share
// however many live in it; any other has none, and each member pays for
// themselves, in a unit nobody sees, made when they are first asked
// (memberUnitTx).
//
// An admin names the flats, adds and removes them, and may say who lives in
// each; a member says which are theirs. Who moved in after a bill was asked
// does not speak for the flat on it (togetherVoters).

// groupUnitsMax is how many flats a group has at most.
const groupUnitsMax = 256

type togetherPerson struct {
	PersonID uuid.UUID `json:"person_id"`
	Name     string    `json:"name"`
}

type groupUnitV struct {
	ID    uuid.UUID `json:"id"`
	Label string    `json:"label"`
	// People: who lives there, of those in the group now.
	People []togetherPerson `json:"people"`
	Mine   bool             `json:"mine"`
}

// groupUnitsView is what a group said it is, and its flats.
type groupUnitsView struct {
	// Building: nil until someone says.
	Building *bool        `json:"building"`
	Units    []groupUnitV `json:"units"`
	// OnlyAdminsAsk: no one but an admin asks for a bill.
	OnlyAdminsAsk bool `json:"only_admins_ask"`
	// CanEdit: the person may name the flats: an admin, or anyone while
	// nobody has said what the group is.
	CanEdit bool `json:"can_edit"`
}

// groupUnitRow is a flat as kept, with who of the group lives in it now.
type groupUnitRow struct {
	ID     uuid.UUID
	Label  string
	People []uuid.UUID
}

func groupUnitsTx(ctx context.Context, tx pgx.Tx, space uuid.UUID) ([]groupUnitRow, error) {
	rows, err := tx.Query(ctx, `SELECT u.id, u.label, ARRAY(SELECT p.person_id FROM group_unit_people p JOIN taskiem_group_people($1) m ON m.person_id = p.person_id WHERE p.unit_id = u.id ORDER BY p.since, p.person_id)
		FROM group_units u WHERE u.tenant_id = $1 AND u.label IS NOT NULL AND u.removed_at IS NULL ORDER BY u.position, u.created_at, u.id`, space)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[groupUnitRow])
}

// groupSaidTx is what the group said it is, and whether only its admins ask.
func groupSaidTx(ctx context.Context, tx pgx.Tx, space uuid.UUID) (building *bool, onlyAdmins bool, err error) {
	err = tx.QueryRow(ctx, `SELECT building, only_admins_ask FROM group_money_spaces WHERE tenant_id = $1`, space).Scan(&building, &onlyAdmins)
	return building, onlyAdmins, err
}

// getGroupUnits is GET /v1/me/groups/{id}/units. 409 not_open before the
// group has a wallet.
func (s *Server) getGroupUnits(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerUnits(w, r, person, nil)
}

// answerUnits does change, if any, with the group's row held, then answers
// the units as they are.
func (s *Server) answerUnits(w http.ResponseWriter, r *http.Request, person uuid.UUID, change func(ctx context.Context, tx pgx.Tx, space uuid.UUID, g groupRow) error) {
	ctx := r.Context()
	group := chi.URLParam(r, "id")
	var out groupUnitsView
	space, err := s.groupSpaceOf(ctx, person, group)
	if err == nil {
		err = s.groupMoneyTx(ctx, person, space, func(tx pgx.Tx) error {
			g, err := groupTx(ctx, tx, person, group, change != nil)
			if err != nil {
				return err
			}
			if !g.current() {
				return errGroupLeft
			}
			if change != nil {
				if err := g.changeable(); err != nil {
					return err
				}
				if err := change(ctx, tx, space, g); err != nil {
					return err
				}
			}
			out, err = s.groupUnitsViewTx(ctx, tx, person, space, g)
			return err
		})
	}
	if err != nil {
		s.togetherFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) groupUnitsViewTx(ctx context.Context, tx pgx.Tx, person, space uuid.UUID, g groupRow) (groupUnitsView, error) {
	out := groupUnitsView{Units: []groupUnitV{}}
	var err error
	if out.Building, out.OnlyAdminsAsk, err = groupSaidTx(ctx, tx, space); err != nil {
		return out, err
	}
	out.CanEdit = g.admin() || out.Building == nil
	units, err := groupUnitsTx(ctx, tx, space)
	if err != nil {
		return out, err
	}
	var ids []uuid.UUID
	for _, u := range units {
		ids = append(ids, u.People...)
	}
	names, _, err := s.groupNamesTx(ctx, tx, person, ids)
	if err != nil {
		return out, err
	}
	for _, u := range units {
		v := groupUnitV{ID: u.ID, Label: u.Label, People: []togetherPerson{}, Mine: slices.Contains(u.People, person)}
		for _, p := range u.People {
			v.People = append(v.People, togetherPerson{p, names[p]})
		}
		out.Units = append(out.Units, v)
	}
	return out, nil
}

// putGroupUnits is PUT /v1/me/groups/{id}/units {building, units, mine,
// only_admins_ask}: what the group is, and its flats in order, whole: one
// with an id is renamed and moved, one without is new, one left out is
// removed (a bill asked of it stays as it was). By an admin; by anyone while
// nobody has said. mine are the flats, by place in the list, that the person
// lives in. The first time a building says so, a card in the group asks the
// others which flat is theirs.
func (s *Server) putGroupUnits(w http.ResponseWriter, r *http.Request) {
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
		return
	}
	type unitIn struct {
		ID     *uuid.UUID   `json:"id,omitempty"`
		Label  string       `json:"label"`
		People *[]uuid.UUID `json:"people,omitempty"`
	}
	var in struct {
		Building      bool     `json:"building"`
		Units         []unitIn `json:"units,omitempty"`
		Mine          []int    `json:"mine,omitempty"`
		OnlyAdminsAsk *bool    `json:"only_admins_ask,omitempty"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.togetherOn() {
		s.payFail(w, r, errTogetherOff)
		return
	}
	bad := func(words string) { s.payFail(w, r, refusePay(http.StatusBadRequest, "units", words)) }
	if in.Building && (len(in.Units) < 2 || len(in.Units) > groupUnitsMax) {
		bad("Give from 2 to 256 flats, shops or houses.")
		return
	}
	if !in.Building && len(in.Units) > 0 {
		bad("Names are given only where each flat, shop or house pays a share.")
		return
	}
	seen := map[string]bool{}
	for i := range in.Units {
		l := strings.Join(strings.Fields(in.Units[i].Label), " ")
		if l == "" || len([]rune(l)) > 40 || strings.ContainsRune(l, 0) {
			bad("Give each one a name, in up to 40 letters.")
			return
		}
		if seen[strings.ToLower(l)] {
			bad("Two of them are called " + l + ".")
			return
		}
		seen[strings.ToLower(l)], in.Units[i].Label = true, l
	}
	for _, m := range in.Mine {
		if m < 0 || m >= len(in.Units) {
			bad("Pick yours from the list.")
			return
		}
	}
	first := false
	s.answerUnits(w, r, p.UserID, func(ctx context.Context, tx pgx.Tx, space uuid.UUID, g groupRow) error {
		first = false
		said, _, err := groupSaidTx(ctx, tx, space)
		if err != nil {
			return err
		}
		if said != nil && !g.admin() {
			return refusePay(http.StatusForbidden, "admins_only", "Only an admin of the group changes this list.")
		}
		if in.OnlyAdminsAsk != nil && !g.admin() {
			return refusePay(http.StatusForbidden, "admins_only", "Only an admin of the group decides who may ask.")
		}
		first = in.Building && (said == nil || !*said)
		if _, err := tx.Exec(ctx, `UPDATE group_money_spaces SET building = $2, only_admins_ask = COALESCE($3, only_admins_ask) WHERE tenant_id = $1`, space, in.Building, in.OnlyAdminsAsk); err != nil {
			return err
		}
		have, err := groupUnitsTx(ctx, tx, space)
		if err != nil {
			return err
		}
		people, err := groupPeopleTx(ctx, tx, space)
		if err != nil {
			return err
		}
		if in.Building {
			keep := []uuid.UUID{}
			for i, u := range in.Units {
				id := uuid.Must(uuid.NewV7())
				if u.ID == nil {
					if _, err := tx.Exec(ctx, `INSERT INTO group_units (id, tenant_id, label, position) VALUES ($1, $2, $3, $4)`, id, space, u.Label, i); err != nil {
						return err
					}
				} else {
					if id = *u.ID; slices.Contains(keep, id) || !slices.ContainsFunc(have, func(x groupUnitRow) bool { return x.ID == id }) {
						return refusePay(http.StatusConflict, "units", "The list changed meanwhile. Look again, then save.")
					}
					if _, err := tx.Exec(ctx, `UPDATE group_units SET label = $3, position = $4 WHERE id = $1 AND tenant_id = $2`, id, space, u.Label, i); err != nil {
						return err
					}
				}
				keep = append(keep, id)
				if u.People != nil {
					if !g.admin() {
						return refusePay(http.StatusForbidden, "admins_only", "Only an admin of the group says who else is in one.")
					}
					for _, who := range *u.People {
						if !slices.ContainsFunc(people, func(x groupPerson) bool { return x.ID == who }) {
							return refusePay(http.StatusBadRequest, "units", "Someone you picked is not in this group.")
						}
					}
					if err := setUnitPeopleTx(ctx, tx, space, id, *u.People); err != nil {
						return err
					}
				}
				if slices.Contains(in.Mine, i) {
					if err := addUnitPersonTx(ctx, tx, space, id, p.UserID); err != nil {
						return err
					}
				}
			}
			if _, err := tx.Exec(ctx, `UPDATE group_units SET removed_at = now() WHERE tenant_id = $1 AND label IS NOT NULL AND removed_at IS NULL AND NOT (id = ANY ($2))`, space, keep); err != nil {
				return err
			}
		}
		return groupMoneyAuditTx(ctx, tx, space, p.UserID, "together.units", g.ID.String(), map[string]any{"building": in.Building, "units": len(in.Units)})
	})
	if first {
		labels := make([]string, len(in.Units))
		for i, u := range in.Units {
			labels[i] = u.Label
		}
		s.postUnitsCard(r.Context(), p.UserID, chi.URLParam(r, "id"), labels)
	}
}

func addUnitPersonTx(ctx context.Context, tx pgx.Tx, space, unit, person uuid.UUID) error {
	_, err := tx.Exec(ctx, `INSERT INTO group_unit_people (tenant_id, unit_id, person_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, space, unit, person)
	return err
}

func setUnitPeopleTx(ctx context.Context, tx pgx.Tx, space, unit uuid.UUID, people []uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM group_unit_people WHERE tenant_id = $1 AND unit_id = $2 AND NOT (person_id = ANY ($3))`, space, unit, people); err != nil {
		return err
	}
	for _, p := range people {
		if err := addUnitPersonTx(ctx, tx, space, unit, p); err != nil {
			return err
		}
	}
	return nil
}

// unitsCalled is what a group calls those that pay a share, from their names:
// "flat" of Flat 1 and Flat 2, "shop" of Shop 1; "place" where most have no
// such name. The phone and the web say the same (togetherPlace).
func unitsCalled(labels []string) string {
	n := map[string]int{}
	for _, l := range labels {
		if f := strings.Fields(strings.ToLower(l)); len(f) > 0 {
			n[f[0]]++
		}
	}
	for _, w := range []string{"flat", "shop", "room", "house", "unit"} {
		if n[w]*2 > len(labels) {
			return w
		}
	}
	return "place"
}

// postUnitsCard asks the group, in a card, which flat is whose. Not posted
// (only admins post there), each still picks theirs from the group's page.
func (s *Server) postUnitsCard(ctx context.Context, person uuid.UUID, group string, labels []string) {
	d := peopleDraft{kind: "card", clientID: "units:" + uuid.Must(uuid.NewV7()).String(), card: &peopleCard{Type: "units", Title: "Which " + unitsCalled(labels) + " is yours?"}}
	if _, _, err := s.groupSend(ctx, person, group, d, nil); err != nil {
		s.warn("together: asking which flat is whose", "err", err)
	}
}

// putMyUnits is PUT /v1/me/groups/{id}/units/mine {unit_ids}: the flats the
// person lives in, whole; none is not in a flat. The group sees a line of a
// flat they took.
func (s *Server) putMyUnits(w http.ResponseWriter, r *http.Request) {
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
		return
	}
	var in struct {
		UnitIDs []uuid.UUID `json:"unit_ids"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.limiter("together-units:"+p.UserID.String(), time.Hour/30, 30).Allow() {
		s.payFail(w, r, refusePay(http.StatusTooManyRequests, "slow_down", "You changed yours many times just now. Wait a little, then try again."))
		return
	}
	s.answerUnits(w, r, p.UserID, func(ctx context.Context, tx pgx.Tx, space uuid.UUID, g groupRow) error {
		units, err := groupUnitsTx(ctx, tx, space)
		if err != nil {
			return err
		}
		var took []string
		for _, id := range in.UnitIDs {
			i := slices.IndexFunc(units, func(u groupUnitRow) bool { return u.ID == id })
			if i < 0 {
				return refusePay(http.StatusConflict, "units", "The list changed meanwhile. Look again, then pick yours.")
			}
			if !slices.Contains(units[i].People, p.UserID) && !slices.Contains(took, units[i].Label) {
				took = append(took, units[i].Label)
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM group_unit_people p USING group_units u WHERE p.tenant_id = $1 AND p.person_id = $2 AND u.id = p.unit_id AND u.label IS NOT NULL AND NOT (p.unit_id = ANY ($3))`,
			space, p.UserID, nonNil(in.UnitIDs)); err != nil {
			return err
		}
		for _, id := range in.UnitIDs {
			if err := addUnitPersonTx(ctx, tx, space, id, p.UserID); err != nil {
				return err
			}
		}
		if len(took) == 0 {
			return nil
		}
		return groupEventOfTx(ctx, tx, g.ID, groupEvent{Type: "unit", Actor: p.UserID, Unit: joinAnd(took)})
	})
}

// joinAnd is "Flat 1", "Flat 1 and Flat 2", "Flat 1, Flat 2 and Flat 3".
func joinAnd(l []string) string {
	if len(l) < 2 {
		return strings.Join(l, "")
	}
	return strings.Join(l[:len(l)-1], ", ") + " and " + l[len(l)-1]
}

// groupPerson is a member of the group of a money space in scope.
type groupPerson struct {
	Group, ID uuid.UUID
	Role      string
	Joined    time.Time
}

// sees: as togetherRow.seenBy.
func (p groupPerson) sees(b togetherRow) bool {
	return p.Role == "admin" || !b.CreatedAt.Before(p.Joined)
}

// groupPeopleTx is who is in the group now, first in first (tx: in its money
// space).
func groupPeopleTx(ctx context.Context, tx pgx.Tx, space uuid.UUID) ([]groupPerson, error) {
	rows, err := tx.Query(ctx, `SELECT group_id, person_id, role, joined_at FROM taskiem_group_people($1)`, space)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[groupPerson])
}
