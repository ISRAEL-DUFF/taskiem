package whatsapp_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/whatsapp"
)

func TestFault(t *testing.T) {
	for _, c := range []struct {
		err  error
		want bool
	}{
		{nil, false},
		{context.Canceled, false},
		{errors.New("no answer"), true},
		{&whatsapp.GraphError{Status: 500, Code: 131026}, true},
		{fmt.Errorf("sending: %w", &whatsapp.GraphError{Status: 401, Code: 190}), true},
		{&whatsapp.GraphError{Status: 400, Code: 131042}, true},
		{&whatsapp.GraphError{Status: 403, Code: 200}, true},
		{&whatsapp.GraphError{Status: 400, Code: 131026}, false}, // not on WhatsApp
		{&whatsapp.GraphError{Status: 400, Code: 131047}, false}, // outside the window
		{&whatsapp.GraphError{Status: 400, Code: 132001}, false}, // no such template
	} {
		if got := whatsapp.Fault(c.err); got != c.want {
			t.Errorf("Fault(%v) = %v", c.err, got)
		}
	}
}

func TestNumberHealthWords(t *testing.T) {
	for _, c := range []struct{ status, quality, broken, note string }{
		{"CONNECTED", "GREEN", "", ""},
		{"CONNECTED", "UNKNOWN", "", ""},
		{"", "", "", ""},
		{"RESTRICTED", "RED", "restricted", "quality is low"},
		{"BANNED", "", "banned", ""},
		{"FLAGGED", "YELLOW", "", "flagged"},
		{"RATE_LIMITED", "GREEN", "", "slows"},
		{"CONNECTED", "RED", "", "quality is low"},
	} {
		h := whatsapp.Health{Status: c.status, Quality: c.quality}
		if b, n := h.Broken(), h.Note(); !strings.Contains(b, c.broken) || (b == "") != (c.broken == "") || !strings.Contains(n, c.note) || (n == "") != (c.note == "") {
			t.Errorf("%+v: %q %q", h, b, n)
		}
	}
}

func TestTemplatesNote(t *testing.T) {
	now := time.Now()
	of := func(status ...string) (out []whatsapp.TemplateStatus) {
		for _, s := range status {
			out = append(out, whatsapp.TemplateStatus{Status: s, CheckedAt: &now})
		}
		return out
	}
	for _, c := range []struct {
		waba string
		list []whatsapp.TemplateStatus
		want string
	}{
		{"", of("rejected"), ""},
		{"1", of("approved", "pending"), ""},
		{"1", []whatsapp.TemplateStatus{{Status: "not_submitted"}}, ""}, // Meta was not asked yet
		{"1", of("approved", "not_submitted"), "1 message template is not submitted to Meta"},
		{"1", of("rejected", "paused"), "2 message templates were stopped or refused by Meta"},
		{"1", of("disabled", "not_submitted"), "1 message template was stopped or refused by Meta, and 1 not submitted"},
	} {
		if got := whatsapp.TemplatesNote(c.waba, c.list); got != c.want {
			t.Errorf("%v: %q, want %q", c.list, got, c.want)
		}
	}
}
