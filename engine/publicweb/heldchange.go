package publicweb

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// Changing a hire or a space booking from its status link (shopping plan
// P6d): /o/{reference}/cancel until it starts, and /o/{reference}/move to
// other days while the business has not yet answered it, keeping its
// length (and so its price); a space by the hour keeps its hours on
// another day. The database checks again what the page offered, and
// claims every line for the new times, all or none.

// ChangeHeld applies a customer's cancel or move of a hire or a space;
// start and until are the new times of a move. It answers as Change does.
type ChangeHeld func(ctx context.Context, reference string, statusHash []byte, action string, start, until *time.Time) (string, error)

// DBChangeHeld applies it with taskiem_public_change_held.
func DBChangeHeld(pool *pgxpool.Pool) ChangeHeld {
	return func(ctx context.Context, reference string, statusHash []byte, action string, start, until *time.Time) (string, error) {
		var got string
		err := pool.QueryRow(ctx, `SELECT taskiem_public_change_held($1, $2, $3, $4, $5)`, reference, statusHash, action, start, until).Scan(&got)
		return got, err
	}
}

// liveHeld reports whether a hire or a space booking still holds its
// times; movable whether the business has not yet answered it.
func liveHeld(status string) bool {
	switch status {
	case "received", "accepted", "awaiting_payment", "paid":
		return true
	}
	return false
}

func movableHeld(status string) bool { return status == "received" }

// heldLinks offers a hire's or a space's change links on its status page,
// before it starts.
func (s *Server) heldLinks(d *statusData, o OrderState, r OrderReceipt, prefix, ref, key string) {
	if s.ChangeHeld == nil || s.guard == nil || (o.Kind != "hire" && o.Kind != "space") || !liveHeld(o.Status) || r.Starts == nil || !s.now().Before(*r.Starts) {
		return
	}
	if movableHeld(o.Status) && r.Ends != nil {
		d.Links = append(d.Links, statusLinkView{Href: statusLink(prefix, ref, key, "move"), Label: "Move to other days"})
	}
	d.Links = append(d.Links, statusLinkView{Href: statusLink(prefix, ref, key, "cancel"), Label: "Cancel " + heldWord(o.Kind)})
}

func heldWord(kind string) string {
	if kind == "hire" {
		return "hire"
	}
	return "booking"
}

// serveHeldChange is a hire's or a space's change page.
func (s *Server) serveHeldChange(w http.ResponseWriter, r *http.Request, site Site, ref, key, page string, o OrderState, embed bool, back string) {
	if s.ChangeHeld == nil || s.Receipt == nil || (page != "cancel" && page != "move") {
		s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
		return
	}
	held, ok, err := s.Receipt(r.Context(), ref, storefront.StatusHash(key))
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.Logger.Error("public host: order receipt", "storefront", site.ID, "err", err)
		}
		s.page(w, r, http.StatusServiceUnavailable, "unavailable", pageData{Title: "Try again shortly"})
		return
	}
	d, _ := s.statusHead(r.Context(), site, ref, embed)
	switch {
	case !ok || held.Starts == nil || held.Ends == nil || !liveHeld(o.Status) || (page == "move" && !movableHeld(o.Status)):
		s.changeOutcome(w, r, d, ChangeNotAllowed, back)
		return
	case !s.now().Before(*held.Starts):
		s.changeOutcome(w, r, d, ChangeTooLate, back)
		return
	}
	word := heldWord(o.Kind)
	form := changeForm(site.ID, ref, page)
	action := statusLink(prefixOf(back), ref, key, page)
	length := held.Ends.Sub(*held.Starts)
	show := func(status int, msg, token, day string) {
		d.Error, d.Buttons, d.Links = msg, nil, nil
		d.Lines = heldWords(o.Kind, held)
		if page == "cancel" {
			d.Headline = "Cancel your " + word + "?"
			// Paid in full or in part: what was paid comes back.
			if o.Status == "paid" || o.PaidKobo > 0 {
				d.Lines = append(d.Lines, "Your payment will be refunded.")
			}
			d.Buttons = []changeButton{{Action: action, Label: "Cancel " + word, Primary: true}}
			d.Links = []statusLinkView{{Href: back, Label: "Keep my " + word}}
		} else {
			d.Headline = "Move your " + word
			d.Lines = append(d.Lines, moveNote(o.Kind, held))
			today := s.now().In(storefront.Lagos).Format(time.DateOnly)
			if day == "" {
				day = held.Starts.In(storefront.Lagos).Format(time.DateOnly)
			}
			d.Buttons = []changeButton{{Action: action, Label: "Move " + word, Primary: true,
				Date: &dateField{Label: "New first day", Value: day, Min: today, Max: s.now().In(storefront.Lagos).AddDate(0, 0, HireAheadDays).Format(time.DateOnly)}}}
			d.Links = []statusLinkView{{Href: back, Label: "Back"}}
		}
		d.Title = d.Headline
		if token == "" {
			t, err := s.guard.Issue(form, s.now(), 0)
			if err != nil {
				s.Logger.Error("public host: form token", "err", err)
				s.page(w, r, http.StatusInternalServerError, "unavailable", pageData{Title: "Try again shortly"})
				return
			}
			token = string(t)
		}
		d.Token = token
		s.renderPrivate(w, r, status, "status.html", d)
	}
	if r.Method != http.MethodPost {
		show(http.StatusOK, "", "", "")
		return
	}
	v, status, msg, keep := s.guardChange(w, r, form)
	if status != 0 {
		show(status, msg, keep, v.Get("day"))
		return
	}
	var start, until *time.Time
	if page == "move" {
		day, err := time.ParseInLocation(time.DateOnly, strings.TrimSpace(v.Get("day")), storefront.Lagos)
		if err != nil {
			show(http.StatusUnprocessableEntity, "Choose the new first day.", v.Get(tokenField), "")
			return
		}
		// The same time of day on the day chosen: a hire's and a day
		// space's midnight, an hourly space's opening hour.
		at := held.Starts.In(storefront.Lagos)
		from := time.Date(day.Year(), day.Month(), day.Day(), at.Hour(), at.Minute(), 0, 0, storefront.Lagos)
		now := s.now().In(storefront.Lagos)
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, storefront.Lagos)
		if day.Before(today) || (o.Kind == "space" && !from.After(now)) {
			show(http.StatusUnprocessableEntity, "That day has passed. Choose another.", v.Get(tokenField), v.Get("day"))
			return
		}
		// No further ahead than a new hire or booking may start.
		if day.After(today.AddDate(0, 0, HireAheadDays)) {
			show(http.StatusUnprocessableEntity, "That is too far ahead. Choose an earlier day.", v.Get(tokenField), v.Get("day"))
			return
		}
		to := from.Add(length)
		start, until = &from, &to
	}
	got, err := s.ChangeHeld(r.Context(), ref, storefront.StatusHash(key), page, start, until)
	switch {
	case err != nil:
		if !errors.Is(err, context.Canceled) {
			s.Logger.Error("public host: change", "storefront", site.ID, "action", page, "err", err)
		}
		show(http.StatusServiceUnavailable, "Something went wrong on our side. Please try again.", v.Get(tokenField), v.Get("day"))
	case got == ChangeOK:
		http.Redirect(w, r, back, http.StatusSeeOther) //nolint:gosec // G710: back is statusLink's path on this host
	case got == ChangeTaken:
		show(http.StatusConflict, "Not everything is free on those days, or they are the same. Choose other days.", "", v.Get("day"))
	default:
		s.changeOutcome(w, r, d, got, back)
	}
}

// moveNote says what a move keeps: the length, and so the price.
func moveNote(kind string, held OrderReceipt) string {
	days := int(held.Ends.Sub(*held.Starts).Hours()/24 + 0.5)
	switch {
	case kind == "space" && held.Ends.Sub(*held.Starts) < 24*time.Hour:
		return "It keeps its hours on the day you choose, at the same price."
	case days == 1:
		return "It stays 1 day, at the same price."
	}
	return "It stays " + strconv.Itoa(days) + " days, at the same price."
}

// dateField is a change's date, on its button's form.
type dateField struct {
	Label, Value, Min, Max string
}
