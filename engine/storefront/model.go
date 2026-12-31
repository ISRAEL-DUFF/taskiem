// Package storefront is a business's one-page public storefront (Phase 5,
// S2; docs/spec/storefronts.md, docs/storefronts.md): the card the owner
// edits, the catalogue mapped from a data table, publishing a snapshot the
// public host serves, and the copy of the catalogue's public columns that
// keeps page views off Xenibase.
package storefront

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/israel-duff/taskiem/engine/publicnames"
	"github.com/israel-duff/taskiem/engine/sender"
)

// ErrInvalid wraps every refusal of a draft.
var ErrInvalid = errors.New("storefront: invalid")

// Templates are the page's two layouts before themes: classic, a list;
// bold, a photo grid. How every public page looks is now the business's
// brand (engine/brand, decision 0042), which took a storefront's layout,
// colour and logo when it came; Template and Accent are still checked so
// older drafts publish.
var Templates = []string{"classic", "bold"}

// Accents are the colours an owner may pick, each readable as text on
// white and as a button with white text.
var Accents = map[string]string{
	"green": "#0b6e4f", "blue": "#1d4ed8", "red": "#b91c1c", "orange": "#c2410c",
	"purple": "#6d28d9", "pink": "#be185d", "teal": "#0f766e", "black": "#111827",
}

// Lagos is the time zone opening hours are in.
var Lagos = func() *time.Location {
	l, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		return time.FixedZone("WAT", 3600)
	}
	return l
}()

// Card is what the owner edits about the business.
type Card struct {
	Name     string `json:"name"`
	Tagline  string `json:"tagline,omitempty"`
	About    string `json:"about,omitempty"`
	Logo     string `json:"logo,omitempty"` // a storefront_media id
	Area     string `json:"area,omitempty"`
	Address  string `json:"address,omitempty"`
	MapQuery string `json:"map_query,omitempty"` // what a map link searches for
	Phone    string `json:"phone,omitempty"`
	WhatsApp string `json:"whatsapp,omitempty"`
	Hours    Hours  `json:"hours"`
	Template string `json:"template"`
	Accent   string `json:"accent"`
	Language string `json:"language,omitempty"`
}

// Hours are opening hours, Monday first (Days[0]) to Sunday; a day with
// no spans is closed. Note is shown beside them ("Closed on public
// holidays").
type Hours struct {
	Days [7][]Span `json:"days"`
	Note string    `json:"note,omitempty"`
}

// Check reports what is wrong with opening hours: at most three openings
// a day, each like 08:00 to 18:30, and a note of at most 120 letters.
func (h Hours) Check() error {
	if len([]rune(h.Note)) > 120 {
		return fmt.Errorf("%w: hours note is at most 120 characters", ErrInvalid)
	}
	for d, spans := range h.Days {
		if len(spans) > 3 {
			return fmt.Errorf("%w: at most three openings a day", ErrInvalid)
		}
		for _, sp := range spans {
			if !hhmm.MatchString(sp.Open) || !hhmm.MatchString(sp.Close) || sp.Open == sp.Close {
				return fmt.Errorf("%w: opening hours on %s must be like 08:00 to 18:30", ErrInvalid, dayNames[d])
			}
		}
	}
	return nil
}

// Span is one opening, "08:00" to "18:30". Close before Open runs past
// midnight.
type Span struct {
	Open  string `json:"open"`
	Close string `json:"close"`
}

// Columns map a data table's columns to the catalogue: Name is required;
// Price is a number in PriceUnit (naira, or kobo); Photo holds a
// storefront_media id; Available is a boolean (absent: available);
// Sort orders items (absent: the table's order). A services table also
// maps Duration (minutes, required), Capacity (customers at once, default
// 1) and Buffer (minutes kept free after, default 0).
//
// The catalogue holds no stock: a product is counted by a stock item
// (docs/spec/what-a-business-buys.md §4, engine/productstock), never by a
// column of the table.
type Columns struct {
	Name        string `json:"name"`
	Price       string `json:"price,omitempty"`
	PriceUnit   string `json:"price_unit,omitempty"`
	Description string `json:"description,omitempty"`
	Photo       string `json:"photo,omitempty"`
	Available   string `json:"available,omitempty"`
	Category    string `json:"category,omitempty"`
	Sort        string `json:"sort,omitempty"`
	Duration    string `json:"duration,omitempty"`
	Capacity    string `json:"capacity,omitempty"`
	Buffer      string `json:"buffer,omitempty"`
	// Sizes and colours (docs/spec/chat-categories-and-variants.md, Part
	// B), all text: on a variant, VariantOf holds its product's row id and
	// Variant its choices as JSON ({"Size":"42","Colour":"Black"}); on a
	// product, Choices holds its choices and their order as JSON.
	VariantOf string `json:"variant_of,omitempty"`
	Variant   string `json:"variant,omitempty"`
	Choices   string `json:"choices,omitempty"`
	// A Food menu's (fronts F3): a dish's options (sizes, extras, each
	// with its price) and the minutes it takes.
	Options string `json:"options,omitempty"`
	ReadyIn string `json:"ready_in,omitempty"`
	// An event's or a class's (fronts F6): when it starts, and where.
	Starts string `json:"starts,omitempty"`
	Venue  string `json:"venue,omitempty"`
	// A service's (the market, taskiem-for-everyone §10.1): whether the
	// business comes to the customer (boolean), and the areas it travels
	// to (text: areas separated by commas or new lines).
	ComesToYou string `json:"comes_to_you,omitempty"`
	TravelsTo  string `json:"travels_to,omitempty"`
}

var hhmm = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// CheckSlug normalises a slug and refuses reserved and protected ones.
func CheckSlug(s string) (string, error) {
	slug, err := publicnames.NormalizeSlug(s)
	if err == nil {
		err = publicnames.CheckSlug(slug)
	}
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return slug, nil
}

// Check normalises a card in place and refuses what may not be published.
func (c *Card) Check() error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return fmt.Errorf("%w: the page has no business name: type one", ErrInvalid)
	}
	if err := publicnames.CheckDisplayName(c.Name); err != nil {
		return fmt.Errorf("%w: the name: %w", ErrInvalid, err)
	}
	for _, f := range []struct {
		v    *string
		name string
		max  int
	}{{&c.Tagline, "tagline", 120}, {&c.About, "about", 1000}, {&c.Area, "area", 80}, {&c.Address, "address", 200},
		{&c.MapQuery, "map query", 200}, {&c.Hours.Note, "hours note", 120}} {
		*f.v = strings.TrimSpace(*f.v)
		if utf8.RuneCountInString(*f.v) > f.max {
			return fmt.Errorf("%w: the %s is longer than %d characters", ErrInvalid, f.name, f.max)
		}
		if hasLink(*f.v) {
			return fmt.Errorf("%w: the %s may not hold links or email addresses", ErrInvalid, f.name)
		}
	}
	for _, f := range []struct {
		v    *string
		name string
	}{{&c.Phone, "phone"}, {&c.WhatsApp, "WhatsApp number"}} {
		if *f.v == "" {
			continue
		}
		n, err := sender.NormalisePhone(*f.v, []string{"234"})
		if err != nil {
			return fmt.Errorf("%w: the %s must be a Nigerian mobile number, such as 0803 123 4567", ErrInvalid, f.name)
		}
		*f.v = n
	}
	if err := c.Hours.Check(); err != nil {
		return err
	}
	if c.Template == "" {
		c.Template = Templates[0]
	}
	if !contains(Templates, c.Template) {
		return fmt.Errorf("%w: template must be one of %s", ErrInvalid, strings.Join(Templates, ", "))
	}
	if c.Accent == "" {
		c.Accent = "green"
	}
	if _, ok := Accents[c.Accent]; !ok {
		return fmt.Errorf("%w: accent %q is not one of the colours offered", ErrInvalid, c.Accent)
	}
	if c.Language == "" {
		c.Language = "en"
	}
	return nil
}

// Check refuses a mapping that names no name column.
func (m *Columns) Check(known func(string) (typ string, ok bool)) error {
	if m.Name == "" {
		return fmt.Errorf("%w: the catalogue needs a name column", ErrInvalid)
	}
	if m.PriceUnit == "" {
		m.PriceUnit = "naira"
	}
	if m.PriceUnit != "naira" && m.PriceUnit != "kobo" {
		return fmt.Errorf("%w: price_unit is naira or kobo", ErrInvalid)
	}
	want := map[string][]string{
		m.Name: {"text"}, m.Description: {"text"}, m.Category: {"text"}, m.Photo: {"text"},
		m.Price: {"integer", "number"}, m.Sort: {"integer", "number"}, m.Available: {"boolean"},
		m.Duration: {"integer", "number"}, m.Capacity: {"integer", "number"}, m.Buffer: {"integer", "number"},
		m.Starts: {"datetime", "date"}, m.Venue: {"text"},
		m.VariantOf: {"text"}, m.Variant: {"text"}, m.Choices: {"text"},
		m.ComesToYou: {"boolean"}, m.TravelsTo: {"text"},
	}
	for col, types := range want {
		if col == "" {
			continue
		}
		typ, ok := known(col)
		if !ok {
			return fmt.Errorf("%w: the table has no column %q", ErrInvalid, col)
		}
		if !contains(types, typ) {
			return fmt.Errorf("%w: column %q is %s; it must be %s", ErrInvalid, col, typ, strings.Join(types, " or "))
		}
	}
	return nil
}

var linkRe = regexp.MustCompile(`(?i)(https?://|www\.|[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,})`)

func hasLink(s string) bool { return linkRe.MatchString(s) }

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

var dayNames = [7]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

// OpenNow reports whether the hours have the business open at t, and the
// day's spans for showing. Unset hours (every day empty) are not "closed":
// known is false and nothing is shown.
func (h Hours) OpenNow(t time.Time) (open, known bool) {
	t = t.In(Lagos)
	for _, d := range h.Days {
		if len(d) > 0 {
			known = true
		}
	}
	if !known {
		return false, false
	}
	day := (int(t.Weekday()) + 6) % 7 // Monday is 0
	mins := t.Hour()*60 + t.Minute()
	within := func(sp Span, m int) bool {
		o, c := minutes(sp.Open), minutes(sp.Close)
		if c == lastMinute && o < c {
			// "Until 23:59" is until the day ends: the last minute open
			// too (a shop open 00:00–23:59 is open all day).
			c = 24 * 60
		}
		if c > o {
			return m >= o && m < c
		}
		return m >= o // runs past midnight: the rest is yesterday's
	}
	for _, sp := range h.Days[day] {
		if within(sp, mins) {
			return true, true
		}
	}
	// Yesterday's openings that ran past midnight.
	for _, sp := range h.Days[(day+6)%7] {
		if o, c := minutes(sp.Open), minutes(sp.Close); c < o && mins < c {
			return true, true
		}
	}
	return false, true
}

// NextOpen is when the hours next open after t, within a week; ok is false
// when they never do (none set, or every day closed).
func (h Hours) NextOpen(t time.Time) (time.Time, bool) {
	t = t.In(Lagos)
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, Lagos)
	for n := 0; n <= 7; n++ {
		day := start.AddDate(0, 0, n)
		var best time.Time
		for _, sp := range h.Days[(int(day.Weekday())+6)%7] {
			m := minutes(sp.Open)
			at := day.Add(time.Duration(m) * time.Minute)
			if at.After(t) && (best.IsZero() || at.Before(best)) {
				best = at
			}
		}
		if !best.IsZero() {
			return best, true
		}
	}
	return time.Time{}, false
}

// OpensWords says when that is: "today at 11:00", "tomorrow at 11:00",
// "on Monday at 11:00".
func OpensWords(at, now time.Time) string {
	at, now = at.In(Lagos), now.In(Lagos)
	clock := at.Format("15:04")
	switch {
	case at.Year() == now.Year() && at.YearDay() == now.YearDay():
		return "today at " + clock
	case at.Year() == now.AddDate(0, 0, 1).Year() && at.YearDay() == now.AddDate(0, 0, 1).YearDay():
		return "tomorrow at " + clock
	}
	return "on " + at.Weekday().String() + " at " + clock
}

// lastMinute is 23:59, a day's last minute, in minutes.
const lastMinute = 23*60 + 59

func minutes(s string) int {
	if len(s) != 5 {
		return 0
	}
	return int(s[0]-'0')*600 + int(s[1]-'0')*60 + int(s[3]-'0')*10 + int(s[4]-'0')
}

// MapLink is a link to a map search for the card, or "": a link, never an
// embedded map (storefronts 6.1).
func (c Card) MapLink() string {
	q := c.MapQuery
	if q == "" && c.Address != "" {
		q = c.Name + ", " + c.Address
	}
	if q == "" {
		return ""
	}
	return "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(q)
}

// WhatsAppLink is the business's wa.me chat link, or "".
func (c Card) WhatsAppLink() string {
	if c.WhatsApp == "" {
		return ""
	}
	return "https://wa.me/" + strings.TrimPrefix(c.WhatsApp, "+")
}
