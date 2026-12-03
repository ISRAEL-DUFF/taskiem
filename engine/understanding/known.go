package understanding

import (
	"slices"
	"strings"
)

// The business's own things (Options.Known): a customer, a member of
// staff, a supplier, a rider, a saved payee or a product, found by its name
// or a nickname ("mama put", "@mum"), as written or one letter off for a
// longer word. Two things the words fit as well are both said (Others),
// never one picked. One thing listed under several kinds (a member of
// staff who is also a rider, a product also counted in stock) is one
// thing found, with every kind it is listed as (Entity.Code: "staff,rider").

// KindsOf are the kinds of a known thing found (its Code).
func KindsOf(e Entity) []string {
	if e.Code == "" {
		return nil
	}
	return strings.Split(e.Code, ",")
}

// OfKind reports whether a known thing found is of one of the kinds.
func OfKind(e Entity, kinds []string) bool {
	return slices.ContainsFunc(KindsOf(e), func(k string) bool { return slices.Contains(kinds, k) })
}

// readKnown finds the business's own things in the words.
func (a *Analysis) readKnown() {
	if len(a.opt.Known) == 0 {
		return
	}
	type key struct {
		words []string
		known int
	}
	var keys []key
	for i, k := range a.opt.Known {
		for _, n := range append([]string{k.Name}, k.Nicknames...) {
			w := strings.Fields(fold(strings.TrimPrefix(strings.TrimSpace(n), "@")))
			if len(w) > 0 && len(w) <= 6 {
				keys = append(keys, key{w, i})
			}
		}
	}
	toks := a.doc.toks
	for i := 0; i < len(toks); i++ {
		if toks[i].typ != tWord || a.used[i] {
			continue
		}
		at := i > 0 && toks[i-1].text == "@" && toks[i].glued
		bestLen, bestDist := 0, 99
		var hits []int
		for _, k := range keys {
			if i+len(k.words) > len(toks) {
				continue
			}
			dist, ok := 0, true
			for n, w := range k.words {
				t := toks[i+n]
				if t.typ != tWord || t.line != toks[i].line || a.used[i+n] {
					ok = false
					break
				}
				if tf := strings.TrimSuffix(strings.TrimSuffix(t.fold, "'s"), "’s"); t.fold != w && !(n == len(k.words)-1 && tf == w) {
					// One letter off: in a word of five letters or more, or
					// in one word of a longer name ("Ada Obbi").
					if len(w) < 5 && !(len(k.words) > 1 && len(w) >= 3 && dist == 0) || editDistance(t.fold, w, 1) > 1 {
						ok = false
						break
					}
					dist++
				}
			}
			if !ok {
				continue
			}
			// The longest match, then the closest; ties are all kept.
			switch {
			case len(k.words) > bestLen || len(k.words) == bestLen && dist < bestDist:
				bestLen, bestDist, hits = len(k.words), dist, []int{k.known}
			case len(k.words) == bestLen && dist == bestDist:
				// The same thing listed twice (a product that is also counted
				// in stock, one of the team who also rides): one, with both
				// kinds.
				dup := false
				for _, h := range hits {
					if h == k.known || a.opt.Known[h].ID == a.opt.Known[k.known].ID {
						dup = true
					}
				}
				if !dup {
					hits = append(hits, k.known)
				}
			}
		}
		if bestLen == 1 && !at {
			hits = a.notOtherName(i, hits)
		}
		if len(hits) == 0 {
			continue
		}
		// A one-word everyday name ("rice") counts when it is a product or
		// written as @name; a person's needs a capital or the @.
		first := toks[i]
		if bestLen == 1 && !at && filler[first.canon] {
			continue
		}
		start := i
		if at {
			start = i - 1
		}
		end := i + bestLen - 1
		conf := 0.9 - 0.15*float64(bestDist)
		e := Entity{Kind: KindKnown, Span: Span{toks[start].start, toks[end].end}, Line: first.line, How: "known"}
		if bestDist > 0 {
			e.How = "known-fuzzy"
		}
		if len(hits) == 1 {
			k := a.opt.Known[hits[0]]
			e.Value, e.Code, e.Confidence = k.ID, strings.Join(a.knownKinds(k.ID), ","), conf
		} else {
			for _, h := range hits {
				e.Others = append(e.Others, a.opt.Known[h].ID)
			}
			e.Confidence = 0.4
		}
		for t := start; t <= end; t++ {
			a.used[t] = true
		}
		a.add(e)
		i = end
	}
}

// knownKinds are every kind a known thing's id is listed under, in the
// order listed.
func (a *Analysis) knownKinds(id string) []string {
	var out []string
	for _, k := range a.opt.Known {
		if k.ID == id && k.Kind != "" && !slices.Contains(out, k.Kind) {
			out = append(out, k.Kind)
		}
	}
	return out
}

// notOtherName are the things found by one word at token i (a first name,
// a nickname) that are not the start of someone else's name written
// there: "Musa Ibrahim" is not Musa Bello, though Musa is what he is
// called. A word with a capital after it that is not of the thing's name
// says another; a thing whose whole name is the one word stays.
func (a *Analysis) notOtherName(i int, hits []int) []int {
	toks := a.doc.toks
	if i+1 >= len(toks) {
		return hits
	}
	next := toks[i+1]
	if next.typ != tWord || next.line != toks[i].line || !capitalised(next.text) || allCaps(next.text) {
		return hits
	}
	var out []int
	for _, h := range hits {
		name := strings.Fields(fold(a.opt.Known[h].Name))
		if len(name) <= 1 || slices.Contains(name, next.fold) {
			out = append(out, h)
		}
	}
	return out
}
