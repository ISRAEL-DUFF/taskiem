package api

import (
	"context"
	"net/url"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/wd"
)

// formSilent is something chosen on a form that will do nothing, or a
// question nobody can answer: said before it is published (kind form,
// problem does_nothing), never refused, for a form live already goes on as
// it is.
type formSilent struct {
	name, message string
	step          *wd.Step
}

// silentForms finds them in d, its templates written out.
func silentForms(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, d *wd.Definition, l lang.Tag) ([]formSilent, error) {
	var out []formSilent
	answers := false
	d.Walk(func(st *wd.Step) {
		answers = answers || st.Action == "respond" && strings.HasPrefix(st.Connector, "form@")
		if st.Form == nil || st.Form.To.Phone != "" || st.Form.To.Email != "" || st.Form.To.Link != "" {
			return
		}
		for _, f := range fileQuestions(st.Form.Schema) {
			out = append(out, formSilent{"file:" + f, tr(l, "ready.form_step_file", "field", f), st})
		}
	})
	if d.Trigger.Type != "form" {
		return out, nil
	}
	f, err := d.FormTriggerConfig()
	if err != nil {
		return out, nil //nolint:nilerr // reported by the publishing checks instead
	}
	if f.Access == "members" {
		raw, _ := d.InputsSchema()
		schema, _ := raw.(map[string]any)
		for _, q := range fileQuestions(schema) {
			out = append(out, formSilent{"file:" + q, tr(l, "ready.form_member_file", "field", q), nil})
		}
	}
	switch {
	case f.OncePer == "":
	case f.Access == "members" || f.OncePer == "member":
		out = append(out, formSilent{"once_per", tr(l, "ready.form_once_member"), nil})
	case f.Access == "link": // a link made for someone sends them a code
	case f.OncePer != f.Verify:
		out = append(out, formSilent{"once_per", tr(l, "ready.form_once_"+f.OncePer), nil})
	}
	if f.After.Mode == "result" && !answers {
		out = append(out, formSilent{"answer", tr(l, "ready.form_no_answer"), nil})
	}
	if f.After.Mode == "redirect" && f.Access != "members" {
		u, err := url.Parse(strings.TrimSpace(f.After.URL))
		if err != nil || u.Host == "" {
			return out, nil //nolint:nilerr // reported by the publishing checks instead
		}
		var proved bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM embed_sites WHERE tenant_id = $1 AND origin = $2 AND verified_at IS NOT NULL)`,
			tenant, "https://"+strings.ToLower(u.Host)).Scan(&proved); err != nil {
			return nil, err
		}
		if !proved {
			out = append(out, formSilent{"web_page", tr(l, "ready.form_site", "site", strings.ToLower(u.Host)), nil})
		}
	}
	return out, nil
}

// fileQuestions are a schema's questions for a file, by their own words. A
// photo and a signature are not among them: the app takes those.
func fileQuestions(schema map[string]any) []string {
	props, _ := schema["properties"].(map[string]any)
	var out []string
	for n, v := range props {
		p, _ := v.(map[string]any)
		if p["format"] != "file" || wd.DeviceKind(p) != "" {
			continue
		}
		label, _ := p["title"].(string)
		if x, ok := p["x-form"].(map[string]any); ok {
			if s, _ := x["label"].(string); s != "" {
				label = s
			}
		}
		if label == "" {
			label = humanName(n)
		}
		out = append(out, label)
	}
	sort.Strings(out)
	return out
}
