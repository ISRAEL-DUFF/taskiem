package schools

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"rsc.io/qr"

	"github.com/israel-duff/taskiem/engine/pdf"
)

// The report card's PDF (docs/spec/school-results.md 9): A4, in the
// school's own colour and logo, drawn from what the card kept. A class's
// cards print as one PDF, one a page, or come as a zip of one file a
// student. A preview is drawn from the class as it stands, says PREVIEW
// across it and has no code.

// cardLook is how a school's cards look: its name, colour and logo, the
// address and the head teacher's signature.
type cardLook struct {
	name, color, address string
	logo, signature      image.Image
	// The pictures' bytes, kept with the cards made in this look.
	logoRaw, signatureRaw []byte
}

// maxPixels is the most pixels a logo or signature may have to be drawn:
// a small file can claim a huge picture, and decoding it would take the
// memory of one.
const maxPixels = 4000 * 4000

// decodeImage is a picture from its bytes, or nil where it can't be read
// or is too big to draw.
func decodeImage(raw []byte) image.Image {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxPixels {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	return img
}

// keptLook is the look a card was made in, as kept with it: the
// pictures by their hash (school_card_images).
type keptLook struct {
	Name      string `json:"name"`
	Color     string `json:"color"`
	Address   string `json:"address,omitempty"`
	Logo      string `json:"logo,omitempty"`
	Signature string `json:"signature,omitempty"`
}

// keepLook keeps a look's pictures, once a school, and is the look to
// keep with the cards made in it.
func keepLook(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, l cardLook) ([]byte, error) {
	k := keptLook{Name: l.name, Color: l.color, Address: l.address}
	for _, p := range []struct {
		raw []byte
		to  *string
	}{{l.logoRaw, &k.Logo}, {l.signatureRaw, &k.Signature}} {
		if len(p.raw) == 0 || len(p.raw) > 1<<20 {
			continue
		}
		h := sha256.Sum256(p.raw)
		if _, err := tx.Exec(ctx, `INSERT INTO school_card_images (tenant_id, hash, data) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, tenant, h[:], p.raw); err != nil {
			return nil, err
		}
		*p.to = hex.EncodeToString(h[:])
	}
	return json.Marshal(k)
}

// keptLooks are the looks cards were made in, read once each, with
// their pictures; a card with none kept is drawn in today's look.
type keptLooks struct {
	ctx    context.Context
	tx     pgx.Tx
	tenant uuid.UUID
	looks  map[string]*cardLook
	images map[string]image.Image
}

func newKeptLooks(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) *keptLooks {
	return &keptLooks{ctx: ctx, tx: tx, tenant: tenant, looks: map[string]*cardLook{}, images: map[string]image.Image{}}
}

func (k *keptLooks) of(raw []byte) (*cardLook, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if l, ok := k.looks[string(raw)]; ok {
		return l, nil
	}
	var kept keptLook
	if err := json.Unmarshal(raw, &kept); err != nil {
		return nil, err
	}
	l := &cardLook{name: kept.Name, color: kept.Color, address: kept.Address}
	for _, p := range []struct {
		hash string
		to   *image.Image
	}{{kept.Logo, &l.logo}, {kept.Signature, &l.signature}} {
		if p.hash == "" {
			continue
		}
		img, ok := k.images[p.hash]
		if !ok {
			h, err := hex.DecodeString(p.hash)
			if err != nil {
				return nil, err
			}
			var data []byte
			err = k.tx.QueryRow(k.ctx, `SELECT data FROM school_card_images WHERE tenant_id = $1 AND hash = $2`, k.tenant, h).Scan(&data)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
			img = decodeImage(data)
			k.images[p.hash] = img
		}
		*p.to = img
	}
	k.looks[string(raw)] = l
	return l, nil
}

func (s *Schools) cardLookOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (cardLook, error) {
	l, err := lookOf(ctx, tx, tenant)
	if err != nil {
		return cardLook{}, err
	}
	out := cardLook{name: l.Name, color: l.Color}
	var sig []byte
	err = tx.QueryRow(ctx, `SELECT address, signature FROM school_results_card WHERE tenant_id = $1`, tenant).Scan(&out.address, &sig)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	if len(sig) > 0 {
		out.signature, out.signatureRaw = decodeImage(sig), sig
	}
	if l.Logo && s.Logo != nil {
		var urls map[string]string
		if err := tx.QueryRow(ctx, `SELECT urls FROM storefront_media WHERE tenant_id = $1 AND id = $2 AND moderation <> 'rejected'`, tenant, l.logo).Scan(&urls); err == nil {
			u := urls["320"]
			if u == "" {
				for _, v := range urls {
					u = v
					break
				}
			}
			if u != "" {
				// A logo that can't be fetched leaves the initials in its place.
				if raw, err := s.Logo(ctx, tenant, u); err == nil {
					if out.logo = decodeImage(raw); out.logo != nil {
						out.logoRaw = raw
					}
				}
			}
		}
	}
	return out, nil
}

// drawnCard is one card to draw: what it shows, the student's name, and
// its code and day (none on a preview).
type drawnCard struct {
	data    CardData
	name    string
	code    string
	made    time.Time
	preview bool
	// look is the look the card was made in, where it kept one.
	look *cardLook
}

// initials are a school's initials for its logo's place: "BS" for Bright
// Stars Academy.
func initials(name string) string {
	var out []rune
	for _, w := range strings.Fields(name) {
		r := []rune(w)[0]
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out = append(out, unicode.ToUpper(r))
		}
		if len(out) == 2 {
			break
		}
	}
	if len(out) == 0 {
		return "S"
	}
	return string(out)
}

func score(v *float64) string {
	if v == nil {
		return "–"
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

func one(v *float64) string {
	if v == nil {
		return "–"
	}
	return strconv.FormatFloat(*v, 'f', 1, 64)
}

// fit cuts s to width with an ellipsis.
func fit(d *pdf.Doc, s string, size float64, bold bool, width float64) string {
	if d.Width(s, size, bold) <= width {
		return s
	}
	r := []rune(s)
	for len(r) > 1 && d.Width(string(r)+"…", size, bold) > width {
		r = r[:len(r)-1]
	}
	return strings.TrimSpace(string(r)) + "…"
}

// placeOf is a position as a card says it: "1st of 32", "3rd (tied) of 32".
func placeOf(pos int, tied bool, of int) string {
	if pos <= 0 {
		return "–"
	}
	p := Ordinal(pos)
	if tied {
		p += " (tied)"
	}
	if of > 0 {
		p += " of " + strconv.Itoa(of)
	}
	return p
}

const (
	cardLeft  = 34.0
	cardRight = pdf.A4Width - 34.0
	cardGray  = 0.38
)

// drawCard draws one card on the document's current page.
// minSubject is the narrowest the subject's column gets, in points.
const minSubject = 90.0

func drawCard(d *pdf.Doc, l cardLook, c drawnCard, base string) {
	x := c.data
	width := cardRight - cardLeft
	lagos, _ := time.LoadLocation("Africa/Lagos")
	if lagos == nil {
		lagos = time.UTC
	}

	// A preview's mark, under everything else.
	if c.preview {
		d.Gray(0.9)
		d.TextAngle(120, pdf.A4Height-210, 110, "PREVIEW", true, 52)
		d.Gray(0)
	}

	// The school: its logo (or initials in its colour), name, address,
	// and what this is.
	const top = 28.0
	if l.logo != nil {
		d.Image(l.logo, cardLeft, top, 50, 50)
	} else {
		d.Color(l.color)
		d.Rect(cardLeft, top, 50, 50, true)
		d.Gray(1)
		d.TextCenter(cardLeft+25, top+31, 17, initials(l.name), true)
	}
	tx := cardLeft + 64
	d.Color(l.color)
	d.Text(tx, top+16, 16.5, fit(d, strings.ToUpper(l.name), 16.5, true, cardRight-tx), true)
	d.Gray(cardGray)
	if l.address != "" {
		d.Text(tx, top+31, 8.6, fit(d, l.address, 8.6, false, cardRight-tx), false)
	}
	d.Gray(0)
	d.Text(tx, top+46, 9.8, fmt.Sprintf("Report card · %s · %s session", x.Term, x.Session), true)
	y := top + 60
	d.Color(l.color)
	d.Line(cardLeft, y, cardRight, y, 2.2)
	d.Gray(0)

	// The student, and their term in three figures.
	col := width / 3
	fact := func(i int, yy float64, label, value string, size float64) {
		fx := cardLeft + float64(i)*col
		d.Gray(cardGray)
		d.Text(fx, yy, 8.4, label, false)
		d.Gray(0)
		d.Text(fx, yy+14, size, fit(d, value, size, true, col-10), true)
	}
	y += 18
	fact(0, y, "Name", c.name, 10)
	fact(1, y, "Admission number", x.Admission, 10)
	fact(2, y, "Class", x.Class, 10)
	y += 32
	avgLabel := "Average"
	if x.Year != nil {
		avgLabel = x.Term + " average"
	}
	figures := [][2]string{{avgLabel, one(x.Average)}}
	if x.Positions {
		figures = append(figures, [2]string{"Position in class", placeOf(x.Position, x.Tied, x.Of)})
	}
	figures = append(figures, [2]string{"Subjects passed", fmt.Sprintf("%d of %d counted", x.Passed, x.Counted)})
	for i, f := range figures {
		fact(i, y, f[0], f[1], 12)
	}
	y += 30
	// The session, on its last term's card (R8): a tinted band.
	if yr := x.Year; yr != nil {
		d.Tint(l.color, 0.09)
		d.Rect(cardLeft, y-6, width, 36, true)
		band := [][2]string{{"Session average", one(yr.Average)}}
		if x.Positions {
			band = append(band, [2]string{"Session position", placeOf(yr.Position, yr.Tied, yr.Of)})
		}
		var each []string
		for _, a := range yr.Averages {
			each = append(each, one(a))
		}
		band = append(band, [2]string{"Each term", strings.Join(each, " · ")})
		for i, f := range band {
			fx := cardLeft + 8 + float64(i)*col
			d.Gray(cardGray)
			d.Text(fx, y+6, 8.4, f[0], false)
			d.Color(l.color)
			if i == len(band)-1 {
				d.Gray(0)
			}
			d.Text(fx, y+20, 12, fit(d, f[1], 12, true, col-18), true)
		}
		d.Gray(0)
		y += 44
	}

	// The subjects: each assessment, the total, grade and remark, and the
	// class's figures.
	type column struct {
		head, sub string
		w         float64
		left      bool
	}
	// On a third term's card the remark goes (the grades' words are in the
	// key at the foot) to make room for the session's columns.
	yr := x.Year
	aw, tw := 32.0, 32.0
	if yr != nil {
		aw, tw = 27, 29
	}
	cols := []column{{head: "Subject", left: true}}
	maxTotal := 0
	for _, a := range x.Assessments {
		cols = append(cols, column{head: a.Name, sub: strconv.Itoa(a.Max), w: aw})
		maxTotal += a.Max
	}
	cols = append(cols, column{head: "Total", sub: strconv.Itoa(maxTotal), w: tw}, column{head: "Grade", w: 30})
	// The remark, where there is room for it beside the subject's name
	// (with five or six assessments there may not be).
	fixed := float64(len(x.Assessments))*aw + tw + 30 + 40 + 50
	if x.Positions {
		fixed += 40
	}
	remark := yr == nil && width-fixed-54 >= minSubject
	if remark {
		cols = append(cols, column{head: "Remark", w: 54})
	}
	cols = append(cols, column{head: "Class", sub: "average", w: 40}, column{head: "Highest /", sub: "lowest", w: 50})
	if x.Positions {
		cols = append(cols, column{head: "Position", w: 40})
	}
	termCols := len(cols)
	if yr != nil {
		for _, t := range yr.Terms {
			head, sub, _ := strings.Cut(t, " ")
			cols = append(cols, column{head: head, sub: sub, w: 31})
		}
		cols = append(cols, column{head: "Session", sub: "average", w: 40})
	}
	rest := width
	for _, c := range cols[1:] {
		rest -= c.w
	}
	if rest < minSubject {
		// Too many columns for the page: all but the subject's narrow
		// alike, so the table keeps to the page.
		k := (width - minSubject) / (width - rest)
		for i := range cols[1:] {
			cols[i+1].w *= k
		}
		rest = minSubject
	}
	cols[0].w = rest
	sepX := cardLeft
	for _, c := range cols[:termCols] {
		sepX += c.w
	}
	if yr != nil {
		// The two groups' names over the columns.
		d.Color(l.color)
		d.TextCenter((cardLeft+cols[0].w+sepX)/2, y+8, 8.2, x.Term, true)
		d.TextCenter((sepX+cardRight)/2, y+8, 8.2, "The session", true)
		d.Gray(0)
		y += 13
	}
	d.Tint(l.color, 0.09)
	d.Rect(cardLeft, y, width, 24, true)
	d.Gray(0)
	tableTop := y
	cx := cardLeft
	for _, c := range cols {
		if c.left {
			d.Text(cx+4, y+15, 7.9, c.head, true)
		} else {
			d.TextCenter(cx+c.w/2, y+10.5, 7.9, fit(d, c.head, 7.9, true, c.w-2), true)
			d.TextCenter(cx+c.w/2, y+20, 7.9, fit(d, c.sub, 7.9, true, c.w-2), true)
		}
		cx += c.w
	}
	y += 24
	d.Line(cardLeft, y, cardRight, y, 1.1)
	rowH := 15.0
	if n := len(x.Subjects); n > 0 && float64(n)*rowH > 360 {
		rowH = max(360/float64(n), 10)
	}
	size := min(8.6, rowH*0.6)
	for _, sb := range x.Subjects {
		cells := []string{sb.Name}
		for i := range x.Assessments {
			v := "–"
			if i < len(sb.Scores) {
				v = score(sb.Scores[i])
			}
			if sb.Missed && i == len(x.Assessments)-1 {
				v = "ABS"
			}
			cells = append(cells, v)
		}
		cells = append(cells, strconv.FormatFloat(sb.Total, 'f', -1, 64), sb.Grade)
		if remark {
			cells = append(cells, sb.Word)
		}
		cells = append(cells, one(sb.Average), score(sb.Highest)+" / "+score(sb.Lowest))
		if x.Positions {
			p := "–"
			if sb.Position > 0 && sb.Counted {
				p = Ordinal(sb.Position)
			}
			cells = append(cells, p)
		}
		if yr != nil {
			for i := range yr.Terms {
				v := "–"
				if i < len(sb.Terms) && sb.Terms[i] != nil {
					v = score(sb.Terms[i])
					if i < len(sb.Left) && sb.Left[i] {
						v += "*"
					}
				}
				cells = append(cells, v)
			}
			cells = append(cells, one(sb.SessionAverage))
		}
		base := y + rowH*0.68
		cx := cardLeft
		for i, c := range cols {
			bold := i == len(x.Assessments)+1 || i == len(x.Assessments)+2 || (yr != nil && i == len(cols)-1)
			if c.left {
				d.Text(cx+4, base, size, fit(d, cells[i], size, false, c.w-8), false)
			} else {
				d.TextCenter(cx+c.w/2, base, size, fit(d, cells[i], size, bold, c.w-2), bold)
			}
			cx += c.w
		}
		y += rowH
		d.Gray(0.88)
		d.Line(cardLeft, y, cardRight, y, 0.6)
		d.Gray(0)
	}
	if yr != nil {
		// The averages under each column, and the line between the groups.
		base := y + rowH*0.68
		d.Text(cardLeft+4, base, size, "Average", true)
		cx := cardLeft
		for i, c := range cols {
			v := ""
			switch {
			case i == len(x.Assessments)+1:
				v = one(x.Average)
			case i >= termCols && i < termCols+len(yr.Terms):
				v = one(yr.Averages[i-termCols])
			case i == len(cols)-1:
				v = one(yr.Average)
			}
			if v != "" {
				d.TextCenter(cx+c.w/2, base, size, v, true)
			}
			cx += c.w
		}
		y += rowH
		d.Line(sepX, tableTop, sepX, y, 1.1)
	}
	y += 14

	// What the grades mean, and next term's first day, at the foot: what
	// is above keeps clear of them.
	var notes []string
	if x.NextTerm != "" {
		if x.Year != nil {
			notes = append(notes, "Next session begins "+x.NextTerm+".")
		} else {
			notes = append(notes, "Next term begins "+x.NextTerm+".")
		}
	}
	var bands []string
	for _, b := range x.Scale {
		bands = append(bands, fmt.Sprintf("%s %d–%d %s", b.Grade, b.From, b.To, b.Word))
	}
	if len(bands) > 0 {
		notes = append(notes, "Grades: "+strings.Join(bands, " · "))
	}
	if x.MissedExam == MissedExamAbsent {
		notes = append(notes, "ABS: missed the exam, left out of the average.")
	} else {
		notes = append(notes, "ABS: missed the exam, counted as zero.")
	}
	if x.Year != nil {
		notes = append(notes, "A session average is of the terms the student sat; * a term left out of it.")
	}
	notes = append(notes, fmt.Sprintf("Pass mark %d.", x.PassMark))
	foot := pdf.A4Height - 78
	noteLines := d.Wrap(strings.Join(notes, " · "), 8, false, width)
	limit := foot - 16 - 10.5*float64(len(noteLines))

	// Ratings and attendance on the left; the comments and the head
	// teacher's signature on the right.
	half := (width - 18) / 2
	ly, ry := y, y
	heading := func(xx, yy float64, s string) {
		d.Color(l.color)
		d.Text(xx, yy, 9, s, true)
		d.Gray(0)
	}
	if len(x.Ratings) > 0 {
		heading(cardLeft, ly, "Ratings")
		ly += 5
		// Many ratings close up to keep above the foot.
		after := 20.0
		if x.DaysPresent != nil {
			after += 31
		}
		step := min(13, max(9, (limit-ly-after)/float64(len(x.Ratings))))
		rs := min(8.6, step*0.68)
		for _, r := range x.Ratings {
			ly += step
			d.Text(cardLeft, ly, rs, fit(d, r.Name, rs, false, half-80), false)
			w := ""
			if r.Value >= 1 && r.Value < len(RatingWords) {
				w = " · " + RatingWords[r.Value]
			}
			d.TextRight(cardLeft+half, ly, rs, strconv.Itoa(r.Value)+w, false)
			d.Gray(0.9)
			d.Line(cardLeft, ly+step*0.3, cardLeft+half, ly+step*0.3, 0.5)
			d.Gray(0)
		}
		ly += 20
	}
	if x.DaysPresent != nil {
		heading(cardLeft, ly, "Attendance")
		ly += 15
		att := fmt.Sprintf("Present %d days", *x.DaysPresent)
		if x.DaysOpen != nil {
			att = fmt.Sprintf("Present %d of %d days", *x.DaysPresent, *x.DaysOpen)
		}
		d.Text(cardLeft, ly, 9, att, false)
		ly += 16
	}
	rx := cardLeft + half + 18
	// The comments, in what room there is above the signature and the
	// foot: smaller if they need it, and cut short at the last.
	var said [][2]string
	if x.Teacher != "" {
		said = append(said, [2]string{"Class teacher's comment", x.Teacher})
	}
	if x.Head != "" {
		said = append(said, [2]string{"Head teacher's comment", x.Head})
	}
	room := limit - ry
	if l.signature != nil {
		room -= 36
	}
	if x.HeadName != "" {
		room -= 14
	}
	cs, lead := 9.0, 12.0
	wrapped := func() ([][]string, int) {
		var out [][]string
		n := 0
		for _, c := range said {
			w := d.Wrap(c[1], cs, false, half)
			out = append(out, w)
			n += len(w)
		}
		return out, n
	}
	lines, n := wrapped()
	if float64(n)*lead+21*float64(len(said)) > room {
		cs, lead = 7.8, 10
		lines, n = wrapped()
	}
	if over := float64(n)*lead + 21*float64(len(said)) - room; over > 0 && n > 0 {
		keep := max(len(said), n-int(over/lead+0.999))
		for i := range lines {
			share := max(1, keep*len(lines[i])/n)
			if share < len(lines[i]) {
				lines[i] = lines[i][:share]
				lines[i][share-1] = fit(d, lines[i][share-1]+" …", cs, false, half)
			}
		}
	}
	for i, c := range said {
		heading(rx, ry, c[0])
		ry += 13
		for _, line := range lines[i] {
			d.Text(rx, ry, cs, line, false)
			ry += lead
		}
		ry += 8
	}
	if l.signature != nil {
		d.Image(l.signature, rx, ry-4, 110, 34)
		ry += 36
	}
	if x.HeadName != "" {
		who := x.HeadName
		if x.HeadTitle != "" {
			who += ", " + x.HeadTitle
		}
		d.Gray(cardGray)
		d.Text(rx, ry, 8.6, fit(d, who, 8.6, false, half), false)
		d.Gray(0)
		ry += 14
	}
	y = min(max(ly, ry)+4, limit)
	d.Gray(0.85)
	d.Line(cardLeft, y, cardRight, y, 0.6)
	d.Gray(0.2)
	y += 12
	for _, line := range noteLines {
		d.Text(cardLeft, y, 8, line, false)
		y += 10.5
	}
	d.Gray(0)

	// The foot: the code and how to check it, or that this is a preview.
	fy := pdf.A4Height - 74
	if c.preview {
		d.Gray(cardGray)
		d.Text(cardLeft, fy+40, 8.6, "A preview of how the card will look. It is not a report card and has no code to check it by.", false)
		d.Text(cardLeft, fy+52, 8.6, "The cards are made when the class's results are published.", false)
	} else {
		ask := "Is this card genuine? Ask the school to check its code:"
		if base != "" {
			if code, err := qr.Encode(base+"/rc/"+c.code, qr.M); err == nil {
				d.QR(cardLeft-6, fy, 56, code.Size, code.Black)
			}
			host := strings.TrimPrefix(strings.TrimPrefix(base, "https://"), "http://")
			ask = "Is this card genuine? Scan the code, or open " + host + "/rc and type"
		}
		d.Gray(cardGray)
		d.Text(cardLeft+56, fy+24, 8.2, ask, false)
		d.Gray(0)
		d.Text(cardLeft+56, fy+37, 10.5, ShowCode(c.code), true)
		d.Gray(cardGray)
		d.Text(cardLeft+56, fy+49, 8.2, fmt.Sprintf("Made %s by %s.", c.made.In(lagos).Format("2 January 2006"), l.name), false)
	}
	d.Gray(cardGray)
	d.TextRight(cardRight, fy+49, 8, "Made with Taskiem", false)
	d.Gray(0)
}

// renderCards draws cards, one a page.
func renderCards(title string, l cardLook, cards []drawnCard, base string) ([]byte, error) {
	d, err := pdf.NewSized(title, pdf.A4Width, pdf.A4Height)
	if err != nil {
		return nil, err
	}
	for i, c := range cards {
		if i > 0 {
			d.NewPage()
		}
		look := l
		if c.look != nil {
			look = *c.look
		}
		drawCard(d, look, c, base)
	}
	return d.Bytes()
}

// --- what is downloaded ---

// CardFile is a card's PDF and its file's name.
type CardFile struct {
	Name string
	Data []byte
}

// fileName is a card's file's name: "Chidinma Okafor - JSS 1A - First term 2026-2027.pdf".
func fileName(parts ...string) string {
	s := strings.Join(parts, " - ")
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '/' || r == '\\':
			return '-'
		case unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(" -_.,()'", r):
			return r
		}
		return -1
	}, s)
	return strings.Join(strings.Fields(s), " ") + ".pdf"
}

// StudentCardPDF is a student's card for the term: the current one, or
// the one with id card. Only those who see the student's whole result
// download it.
func (s *Schools) StudentCardPDF(ctx context.Context, tx pgx.Tx, tenant, term, class, student uuid.UUID, card *uuid.UUID, v Viewer) (CardFile, error) {
	c, err := s.workClass(ctx, tx, tenant, term, class, v)
	if err != nil {
		return CardFile{}, err
	}
	if !c.whole(v) {
		return CardFile{}, ErrNotYours
	}
	list, err := s.storedCards(ctx, tx, tenant, term, &class, &student, card == nil)
	if err != nil {
		return CardFile{}, err
	}
	var k *storedCard
	for i := range list {
		if card == nil || list[i].ID == *card {
			k = &list[i]
			break
		}
	}
	if k == nil {
		if card != nil {
			return CardFile{}, ErrNotFound
		}
		return CardFile{}, refused("this student has no report card yet: cards are made when the class's results are published")
	}
	l, err := s.cardLookOf(ctx, tx, tenant)
	if err != nil {
		return CardFile{}, err
	}
	name := namesOf(c.students)[student]
	if name == "" {
		name = s.studentName(ctx, tx, tenant, student)
	}
	look, err := newKeptLooks(ctx, tx, tenant).of(k.look)
	if err != nil {
		return CardFile{}, err
	}
	out, err := renderCards("Report card", l, []drawnCard{{data: k.data, name: name, code: k.code, made: k.MadeAt, look: look}}, s.FamilyPageBase())
	return CardFile{Name: fileName(name, k.data.Class, k.data.Term+" "+strings.ReplaceAll(k.data.Session, "/", "-")), Data: out}, err
}

// studentName is a student's name when they are no longer in the class.
func (s *Schools) studentName(ctx context.Context, tx pgx.Tx, tenant, student uuid.UUID) string {
	var details map[string]any
	if err := tx.QueryRow(ctx, `SELECT details FROM school_students WHERE tenant_id = $1 AND id = $2`, tenant, student).Scan(&details); err != nil {
		return ""
	}
	var d studentSealed
	if erased, err := s.open(ctx, tx, tenant, details, &d); err != nil || erased {
		return "(name erased)"
	}
	return d.Name
}

// ClassCardsPDF is a published class's current cards: one PDF, one a page
// in the class's order, or (zip) a zip of one PDF a student.
func (s *Schools) ClassCardsPDF(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, zipped bool, v Viewer) (CardFile, error) {
	c, err := s.workClass(ctx, tx, tenant, term, class, v)
	if err != nil {
		return CardFile{}, err
	}
	if !c.whole(v) {
		return CardFile{}, ErrNotYours
	}
	list, err := s.storedCards(ctx, tx, tenant, term, &class, nil, true)
	if err != nil {
		return CardFile{}, err
	}
	if len(list) == 0 {
		return CardFile{}, refused("%s has no report cards yet: they are made when its results are published", c.cs.Class)
	}
	byStudent := map[uuid.UUID]storedCard{}
	for _, k := range list {
		byStudent[k.student] = k
	}
	l, err := s.cardLookOf(ctx, tx, tenant)
	if err != nil {
		return CardFile{}, err
	}
	looks := newKeptLooks(ctx, tx, tenant)
	var cards []drawnCard
	add := func(k storedCard, name string) error {
		look, err := looks.of(k.look)
		cards = append(cards, drawnCard{data: k.data, name: name, code: k.code, made: k.MadeAt, look: look})
		return err
	}
	for _, st := range c.work.students {
		if k, ok := byStudent[st.StudentID]; ok {
			if err := add(k, st.Name); err != nil {
				return CardFile{}, err
			}
			delete(byStudent, st.StudentID)
		}
	}
	// Cards of students who have since left the class come last.
	for _, k := range list {
		if _, ok := byStudent[k.student]; ok {
			if err := add(k, s.studentName(ctx, tx, tenant, k.student)); err != nil {
				return CardFile{}, err
			}
		}
	}
	term_ := c.term.Name + " " + strings.ReplaceAll(c.term.Session, "/", "-")
	if !zipped {
		out, err := renderCards("Report cards "+c.cs.Class, l, cards, s.FamilyPageBase())
		return CardFile{Name: fileName("Report cards", c.cs.Class, term_), Data: out}, err
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	seen := map[string]bool{}
	for _, card := range cards {
		out, err := renderCards("Report card", l, []drawnCard{card}, s.FamilyPageBase())
		if err != nil {
			return CardFile{}, err
		}
		name := uniqueName(seen, fileName(card.name, c.cs.Class, term_))
		f, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: s.now()})
		if err != nil {
			return CardFile{}, err
		}
		if _, err := f.Write(out); err != nil {
			return CardFile{}, err
		}
	}
	if err := z.Close(); err != nil {
		return CardFile{}, err
	}
	return CardFile{Name: strings.TrimSuffix(fileName("Report cards", c.cs.Class, term_), ".pdf") + ".zip", Data: buf.Bytes()}, nil
}

// uniqueName is name, or "name (2).pdf", "name (3).pdf" and on where
// two students share a name, marking it taken.
func uniqueName(seen map[string]bool, name string) string {
	out := name
	for n := 2; seen[out]; n++ {
		out = strings.TrimSuffix(name, ".pdf") + fmt.Sprintf(" (%d).pdf", n)
	}
	seen[out] = true
	return out
}

// PreviewCard is how a class's first student's card would look now,
// marked PREVIEW, with no code: for a class approved but not published,
// for those who see the whole class.
func (s *Schools) PreviewCard(ctx context.Context, tx pgx.Tx, tenant, term, class uuid.UUID, v Viewer) (CardFile, error) {
	c, err := s.workClass(ctx, tx, tenant, term, class, v)
	if err != nil {
		return CardFile{}, err
	}
	if !c.whole(v) {
		return CardFile{}, ErrNotYours
	}
	// Only an approved class's: before, its results may still change; once
	// published, its cards are there to download.
	a, err := approvalOf(ctx, tx, tenant, term, class, false)
	if err != nil {
		return CardFile{}, err
	}
	if a == nil || a.State != ResultApproved {
		return CardFile{}, refused("a card can be previewed once %s's results are approved, before they are published", c.cs.Class)
	}
	cards, err := s.cardsOf(ctx, tx, tenant, c)
	if err != nil {
		return CardFile{}, err
	}
	if len(cards) == 0 {
		return CardFile{}, refused("%s has no scores yet to preview a card with", c.cs.Class)
	}
	l, err := s.cardLookOf(ctx, tx, tenant)
	if err != nil {
		return CardFile{}, err
	}
	name := namesOf(c.students)[cards[0].StudentID]
	out, err := renderCards("Report card preview", l, []drawnCard{{data: cards[0], name: name, preview: true}}, s.FamilyPageBase())
	return CardFile{Name: fileName("Report card preview", c.cs.Class), Data: out}, err
}

// SampleCard is a made-up student's card in the school's look, marked
// PREVIEW: what the set-up's Preview a card shows.
func (s *Schools) SampleCard(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (CardFile, error) {
	set, err := s.CardSetupOf(ctx, tx, tenant)
	if err != nil {
		return CardFile{}, err
	}
	setup, err := s.ResultsSetupOf(ctx, tx, tenant)
	if err != nil {
		return CardFile{}, err
	}
	l, err := s.cardLookOf(ctx, tx, tenant)
	if err != nil {
		return CardFile{}, err
	}
	term, session := "First term", "2026/2027"
	var year []string
	if t, err := resultTerm(ctx, tx, tenant, nil); err == nil {
		term, session = t.Name, t.Session
		terms, last, err := isLastTerm(ctx, tx, tenant, t)
		if err != nil {
			return CardFile{}, err
		}
		if last {
			for _, x := range terms {
				year = append(year, x.Name)
			}
		}
	}
	d := sampleCard(setup, term, session)
	sampleYear(&d, year)
	d.HeadName, d.HeadTitle, d.NextTerm = set.HeadName, set.HeadTitle, set.NextTerm
	out, err := renderCards("Report card preview", l, []drawnCard{{data: d, name: "Ada Example", preview: true}}, s.FamilyPageBase())
	return CardFile{Name: "Report card preview.pdf", Data: out}, err
}

// sampleCard is a made-up student's term under the school's set-up.
func sampleCard(setup ResultsSetup, term, session string) CardData {
	d := CardData{Admission: "SAMPLE/001", Class: "JSS 1A", Term: term, Session: session, Assessments: setup.Assessments, Positions: setup.ShowPositions,
		Position: 2, Of: 30, Scale: setup.Scale, PassMark: setup.PassMark, MissedExam: setup.MissedExam,
		Teacher: "A careful, hardworking student. Keep it up.", Head: "A good result. Keep it up."}
	share := []float64{0.82, 0.74, 0.9, 0.66, 0.78, 0.7}
	names := []string{"English Language", "Mathematics", "Basic Science", "Social Studies", "Civic Education", "Computer Studies"}
	var sum float64
	for i, n := range names {
		sb := CardSubject{Name: n, Counted: true, Position: i + 1}
		var total float64
		for _, a := range setup.Assessments {
			v := float64(int(float64(a.Max)*share[i] + 0.5))
			sb.Scores = append(sb.Scores, &v)
			total += v
		}
		sb.Total = total
		b := setup.Grade(int(total + 0.5))
		sb.Grade, sb.Word = b.Grade, b.Word
		avg, hi, lo := float64(int(total*8.5+0.5))/10, min(total+12, 100), float64(int(total*0.45+0.5))
		sb.Average, sb.Highest, sb.Lowest = &avg, &hi, &lo
		d.Subjects = append(d.Subjects, sb)
		sum += total
		d.Counted++
		if int(total+0.5) >= setup.PassMark {
			d.Passed++
		}
	}
	avg := float64(int(sum/float64(len(names))*10+0.5)) / 10
	d.Average = &avg
	present, open := 58, 60
	d.DaysPresent, d.DaysOpen = &present, &open
	for i, t := range setup.Ratings {
		d.Ratings = append(d.Ratings, Rating{t, 5 - i%3})
	}
	return d
}

// sampleYear adds a made-up session to a sample card, at the session's
// last term (terms are its terms' names); nothing for none.
func sampleYear(d *CardData, terms []string) {
	if len(terms) < 2 {
		return
	}
	y := &CardYear{Terms: terms, Position: 3, Of: 30}
	var all float64
	for i := range d.Subjects {
		sb := &d.Subjects[i]
		var sum float64
		for k := range terms {
			v := sb.Total
			if k < len(terms)-1 {
				v = max(0, min(100, sb.Total+float64((i+k)%5)*2-4))
			}
			sb.Terms = append(sb.Terms, &v)
			sb.Left = append(sb.Left, false)
			sum += v
		}
		a := float64(int(sum/float64(len(terms))*10+0.5)) / 10
		sb.SessionAverage = &a
		all += a
	}
	for k := range terms {
		var sum float64
		for _, sb := range d.Subjects {
			sum += *sb.Terms[k]
		}
		a := float64(int(sum/float64(len(d.Subjects))*10+0.5)) / 10
		y.Averages = append(y.Averages, &a)
	}
	a := float64(int(all/float64(len(d.Subjects))*10+0.5)) / 10
	y.Average = &a
	d.Year = y
}
