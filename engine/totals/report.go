package totals

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DayFlows is what happened on a day.
type DayFlows struct {
	Day     string  `json:"day"`
	Figures Figures `json:"figures"`
}

// Report is the platform's figures over some full days against as many
// before them, from the saved totals only.
type Report struct {
	Days int `json:"days"`
	// The days, first and last, and those they are set against. They end
	// yesterday, or the day before while yesterday is still to be counted to
	// its end.
	From       string `json:"from"`
	To         string `json:"to"`
	BeforeFrom string `json:"before_from"`
	BeforeTo   string `json:"before_to"`
	// Sums are of the days, Before of those before. A figure that was not
	// counted on every one of its days is left out: part of a sum is not one.
	Sums   Figures `json:"sums"`
	Before Figures `json:"before"`
	// Today is the day so far; null before its first count.
	Today Figures `json:"today"`
	// Levels are what there was at the last count, and LevelsThen as many
	// days before it; null when that day has none.
	Levels     Figures `json:"levels"`
	LevelsThen Figures `json:"levels_then"`
	// Series is each of the days, with no figures when it was not counted.
	Series []DayFlows `json:"series"`
	// CountedAt is when the newest day was last counted; null when none is.
	CountedAt *time.Time `json:"counted_at"`
	// Missed is how many businesses that count could not read.
	Missed int `json:"missed"`
}

// ReadReport is the report over the last days full days in Lagos.
func ReadReport(ctx context.Context, pool *pgxpool.Pool, days int, now time.Time) (*Report, error) {
	now = now.In(lagos)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, lagos)
	at := func(ago int) string { return today.AddDate(0, 0, -ago).Format(dayFormat) }
	list, err := Read(ctx, pool, at(2*days+1), at(0))
	if err != nil {
		return nil, err
	}
	r := &Report{Days: days, Series: []DayFlows{}}
	flows, levels := map[string]Figures{}, map[string]Figures{}
	for i, d := range list {
		day, err := time.ParseInLocation(dayFormat, d.Day, lagos)
		if err != nil {
			return nil, err
		}
		if d.Levels != nil {
			levels[d.Day] = d.Levels
			r.Levels, r.LevelsThen = d.Levels, levels[day.AddDate(0, 0, -days).Format(dayFormat)]
		}
		// A day last counted before it was over is part of a day, not one.
		// Runs are by UTC day, which ends an hour later.
		if !d.CountedAt.Before(day.AddDate(0, 0, 1).Add(time.Hour)) {
			flows[d.Day] = d.Flows
		}
		if d.Day == at(0) {
			r.Today = d.Flows
		}
		r.CountedAt, r.Missed = &list[i].CountedAt, d.Missed // oldest first: the last stays
	}
	last := 1
	if flows[at(1)] == nil {
		last = 2
	}
	r.From, r.To, r.BeforeFrom, r.BeforeTo = at(last+days-1), at(last), at(last+2*days-1), at(last+days)
	r.Sums = sum(flows, days, func(ago int) string { return at(last + ago) })
	r.Before = sum(flows, days, func(ago int) string { return at(last + days + ago) })
	for ago := last + days - 1; ago >= last; ago-- {
		f := flows[at(ago)]
		if f == nil {
			f = Figures{}
		}
		r.Series = append(r.Series, DayFlows{at(ago), f})
	}
	return r, nil
}

// sum adds the figures that each of the days has. Businesses active on a
// day are not added: one active on two days would be two.
func sum(flows map[string]Figures, days int, at func(ago int) string) Figures {
	out := Figures{}
	for k := range flows[at(0)] {
		if k == Active {
			continue
		}
		total, all := int64(0), true
		for ago := 0; ago < days && all; ago++ {
			var v int64
			v, all = flows[at(ago)][k]
			total += v
		}
		if all {
			out[k] = total
		}
	}
	return out
}
