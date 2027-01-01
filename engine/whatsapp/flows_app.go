package whatsapp

import (
	"encoding/json"
	"strconv"
	"strings"
)

// A business app's form (docs/spec/business-apps.md §6.7): what a
// company's command needs filling in, and the PIN of whoever asks for one,
// entered in a form because a PIN is never written in a chat. Two Flows,
// each filled in by Taskiem as it is sent:
//
//   - taskiem_app: DETAILS, the command's fields; MORE, those whose choices
//     depend on the first ones; then CHECK, what is about to happen with one
//     passcode box, or DONE, which says to look in the chat;
//   - taskiem_app_pin: CHECK alone, for a PIN asked for by itself.
//
// CHECK is the same page for a company's own PIN and for Taskiem's: whose
// it is stands over the box, and where it goes under it.
const (
	FlowApp          = "taskiem_app"
	FlowAppPin       = "taskiem_app_pin"
	ScreenAppDetails = "DETAILS"
	ScreenAppMore    = "MORE"
	ScreenAppCheck   = "CHECK"
	ScreenAppDone    = "DONE"
)

// AppSlots is how many fields a page of the form holds: each has a box of
// every kind, and WhatsApp takes 50 parts on a page.
const AppSlots = 8

// AppRadios is the most choices shown open, one under the other; more go
// in a list that opens.
const AppRadios = 6

// The kinds of AppField.
const (
	AppText   = "t"
	AppNumber = "n"
	AppList   = "c"
	AppRadio  = "r"
	AppDate   = "d"
)

var appKinds = []string{AppText, AppNumber, AppList, AppRadio, AppDate}

// AppOption is a choice of the form, with a line about it.
type AppOption struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// AppField is a field of the form as it is shown.
type AppField struct {
	Kind     string
	Label    string
	Help     string
	Required bool
	// Value is what it holds as the page opens; of choices, it does nothing.
	Value   string
	Options []AppOption
}

// shown is a line of text of a page. WhatsApp takes no blank one, hidden or
// not: a hidden one holds a dash.
func shown(s string, n int) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return clip(s, n)
}

// AppForm is the data of DETAILS or MORE. ok is false when the fields do
// not fit a page.
func AppForm(title, intro, button, problem string, fields []AppField) (map[string]any, bool) {
	if len(fields) > AppSlots {
		return nil, false
	}
	d := map[string]any{"title": clip(title, 80), "intro": shown(intro, 1000), "has_intro": intro != "", "button": clip(button, 35), "error": shown(problem, 1000), "has_error": problem != ""}
	for i := range AppSlots {
		for _, k := range appKinds {
			key := slotKey(k, i)
			d[key+"_on"], d[key+"_req"], d[key+"_label"] = false, false, "-"
			switch k {
			case AppList, AppRadio:
				d[key+"_opts"] = []AppOption{{ID: "-", Title: "-"}}
			default:
				d[key+"_help"], d[key+"_v"] = "", ""
			}
		}
	}
	for i, f := range fields {
		key := slotKey(f.Kind, i)
		d[key+"_on"], d[key+"_req"] = true, f.Required
		long := 20
		switch f.Kind {
		case AppRadio:
			long = 30
		case AppDate:
			long = 40
		}
		d[key+"_label"] = clip(f.Label, long)
		switch f.Kind {
		case AppList, AppRadio:
			if len(f.Options) == 0 || len(f.Options) > maxFlowOptions || f.Kind == AppRadio && len(f.Options) > 20 {
				return nil, false
			}
			opts := make([]AppOption, len(f.Options))
			for j, o := range f.Options {
				opts[j] = AppOption{ID: o.ID, Title: clip(o.Title, 30), Description: clip(o.Description, 300)}
			}
			d[key+"_opts"] = opts
		default:
			help := f.Help
			if len([]rune(f.Label)) > long && help == "" {
				help = f.Label
			}
			d[key+"_help"], d[key+"_v"] = clip(help, 80), f.Value
		}
	}
	return d, true
}

// AppValues are what a sent page held for fields, in their order; "" where
// nothing was filled in.
func AppValues(fields []AppField, form map[string]any) []string {
	out := make([]string, len(fields))
	for i, f := range fields {
		out[i] = formText(form, slotKey(f.Kind, i))
		if f.Kind == AppDate {
			out[i] = flowDate(out[i])
		}
	}
	return out
}

// AppCheck is the CHECK page: what is about to happen, line by line, and
// the box for a PIN of so many digits.
type AppCheck struct {
	Title  string
	Lines  string
	Label  string // whose PIN: 20 letters
	Help   string // where it goes: 80
	Button string // 35
	Digits int
}

// Data is the page's data, with a problem over the box when there is one.
func (c AppCheck) Data(problem string) map[string]any {
	return map[string]any{"title": clip(c.Title, 80), "lines": shown(c.Lines, 1500), "has_lines": c.Lines != "", "label": clip(c.Label, 20), "help": clip(c.Help, 80), "button": clip(c.Button, 35),
		"digits": strconv.Itoa(c.Digits), "error": shown(problem, 300), "has_error": problem != ""}
}

// AppDone is the DONE page's data.
func AppDone(title, text, button string) map[string]any {
	return map[string]any{"title": clip(title, 80), "text": clip(text, 1000), "button": clip(button, 35)}
}

func appData(sample map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range sample {
		if o, ok := v.([]AppOption); ok {
			word := map[string]any{"type": "string"}
			out[k] = map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{"id": word, "title": word, "description": word}}, "__example__": o}
			continue
		}
		out[k] = example(v)
	}
	return out
}

func appScreen(id, title string, terminal bool, sample map[string]any, children ...any) map[string]any {
	return map[string]any{"id": id, "title": title, "terminal": terminal, "data": appData(sample), "layout": map[string]any{"type": "SingleColumnLayout", "children": children}}
}

func appFooter(payload map[string]any) any {
	return map[string]any{"type": "Footer", "label": dyn("button"), "on-click-action": map[string]any{"name": "data_exchange", "payload": payload}}
}

func appFields(id string) map[string]any {
	parts := []any{
		map[string]any{"type": "TextHeading", "text": dyn("title")},
		map[string]any{"type": "TextBody", "text": dyn("intro"), "visible": dyn("has_intro")},
		map[string]any{"type": "TextBody", "text": dyn("error"), "visible": dyn("has_error"), "font-weight": "bold"},
	}
	payload := map[string]any{}
	for i := range AppSlots {
		for _, k := range appKinds {
			key := slotKey(k, i)
			payload[key] = "${form." + key + "}"
			c := map[string]any{"name": key, "label": dyn(key + "_label"), "required": dyn(key + "_req"), "visible": dyn(key + "_on")}
			switch k {
			case AppText, AppNumber:
				c["type"], c["input-type"], c["helper-text"], c["init-value"] = "TextInput", "text", dyn(key+"_help"), dyn(key+"_v")
				if k == AppNumber {
					c["input-type"] = "number"
				} else {
					c["max-chars"] = "500"
				}
			case AppDate:
				c["type"], c["helper-text"], c["init-value"] = "DatePicker", dyn(key+"_help"), dyn(key+"_v")
			case AppList:
				c["type"], c["data-source"] = "Dropdown", dyn(key+"_opts")
			case AppRadio:
				c["type"], c["data-source"] = "RadioButtonsGroup", dyn(key+"_opts")
			}
			parts = append(parts, c)
		}
	}
	sample, _ := AppForm("Save with Gorro", "Gorro asks for this.", "Go on", "", nil)
	return appScreen(id, "Details", false, sample, append(parts, appFooter(payload))...)
}

func appCheck() map[string]any {
	return appScreen(ScreenAppCheck, "Check", true,
		AppCheck{Title: "₦5,000", Lines: "To: Gorro Savings Limited", Label: "Your Taskiem PIN", Help: "It goes to Taskiem only. It is not in the chat.", Button: "Pay ₦5,000", Digits: 4}.Data(""),
		map[string]any{"type": "TextHeading", "text": dyn("title")},
		map[string]any{"type": "TextBody", "text": dyn("lines"), "visible": dyn("has_lines")},
		map[string]any{"type": "TextInput", "name": "pin", "label": dyn("label"), "input-type": "passcode", "required": true, "min-chars": dyn("digits"), "max-chars": dyn("digits"), "helper-text": dyn("help")},
		map[string]any{"type": "TextBody", "text": dyn("error"), "visible": dyn("has_error"), "font-weight": "bold"},
		appFooter(map[string]any{"pin": "${form.pin}"}))
}

func appFlow(routes map[string]any, screens ...any) []byte {
	out, _ := json.MarshalIndent(map[string]any{"version": FlowJSONVersion, "data_api_version": FlowDataAPIVersion, "routing_model": routes, "screens": screens}, "", "  ")
	return append(out, '\n')
}

// AppFlowJSON is the taskiem_app Flow as submitted to Meta.
func AppFlowJSON() []byte {
	return appFlow(map[string]any{ScreenAppDetails: []any{ScreenAppMore, ScreenAppCheck, ScreenAppDone}, ScreenAppMore: []any{ScreenAppCheck, ScreenAppDone}, ScreenAppCheck: []any{}, ScreenAppDone: []any{}},
		appFields(ScreenAppDetails), appFields(ScreenAppMore), appCheck(),
		appScreen(ScreenAppDone, "Sent", true, AppDone("Sent to Gorro", "Look in the chat.", "Back to the chat"),
			map[string]any{"type": "TextHeading", "text": dyn("title")},
			map[string]any{"type": "TextBody", "text": dyn("text")},
			appFooter(map[string]any{"done": "yes"})))
}

// AppPinFlowJSON is the taskiem_app_pin Flow as submitted to Meta.
func AppPinFlowJSON() []byte {
	return appFlow(map[string]any{ScreenAppCheck: []any{}}, appCheck())
}
