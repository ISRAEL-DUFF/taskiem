package api

import (
	"fmt"
	"strconv"

	"github.com/israel-duff/taskiem/engine/understanding"
)

// The chat catalogue as frames of the understanding engine
// (docs/spec/understanding.md, "Plugging a feature in"): each action's
// fields name a kind of value, so the engine can fill an action from a
// message with the same readers that read a payment. A field the engine
// has no reader for yet (an order's number, a zone, free words) stays for
// the action's questions or the model, as now.

// fieldKinds are the catalogue's field kinds the engine reads, by the kind
// of entity that fills them. Saved things, people, riders and products are
// read from the business's own (Options.Known) by name.
var fieldKinds = map[string]understanding.Kind{
	"account": understanding.KindAccount,
	"bank":    understanding.KindBank,
	"money":   understanding.KindAmount,
	"phone":   understanding.KindPhone,
	"choice":  understanding.KindChoice,
	"payee":   understanding.KindKnown,
	"rider":   understanding.KindKnown,
	"product": understanding.KindKnown,
	"item":    understanding.KindKnown,
	"saved":   understanding.KindKnown,
	"person":  understanding.KindName,
}

// actionFrame is a catalogue action as a frame: its fields the engine can
// read, needed unless optional; an account number, when there is one, is
// its anchor (no reading without it).
func actionFrame(a chatAction) understanding.Frame {
	f := understanding.Frame{Type: a.ID}
	for _, fl := range a.Fields {
		k, ok := fieldKinds[fl.Kind]
		if !ok {
			continue
		}
		f.Fields = append(f.Fields, understanding.Field{Name: fl.Key, Kind: k, Required: !fl.Optional, Anchor: k == understanding.KindAccount, Choices: fl.Choices})
	}
	return f
}

// actionValues are the values of an action's fields a message gives, as
// the engine reads them, in the forms its questions take ("45000" naira
// for money, the bank's full name, the account's ten digits).
func actionValues(a chatAction, text string, opt understanding.Options) map[string]string {
	r := understanding.Read(text, opt).Fill(actionFrame(a))
	out := map[string]string{}
	for name, v := range r.Values {
		switch {
		case v.Value == "":
		case v.Kobo > 0:
			out[name] = nairaWords(v.Kobo)
		default:
			out[name] = v.Value
		}
	}
	return out
}

// nairaWords is kobo as a money field takes it: "45000", "1250.50".
func nairaWords(kobo int64) string {
	if kobo%100 == 0 {
		return strconv.FormatInt(kobo/100, 10)
	}
	return fmt.Sprintf("%d.%02d", kobo/100, kobo%100)
}
