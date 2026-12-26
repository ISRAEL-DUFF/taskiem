package api

import "testing"

// What "/smarto …" and its plain words ask, and what is not about Smartos.
func TestReadSmarto(t *testing.T) {
	for text, want := range map[string]smartoAsk{
		"/smarto":                        {Do: "list"},
		" /Smartos ":                     {Do: "list"},
		"/smarto@taskiem_bot":            {Do: "list"},
		"/smarto list":                   {Do: "list"},
		"/smarto show":                   {Do: "list"},
		"/smarto ade":                    {Do: "one", Rest: "ade"},
		"/smarto @new":                   {Do: "one", Rest: "@new"},
		"/smarto open bola stores":       {Do: "one", Rest: "bola stores"},
		"/smarto new":                    {Do: "new"},
		"/smarto new tunde: 08031234567": {Do: "new", Rest: "tunde: 08031234567"},
		"/smarto add ade":                {Do: "add", Rest: "ade"},
		"/smarto Edit ade":               {Do: "edit", Rest: "ade"},
		"/smarto delete ade":             {Do: "delete", Rest: "ade"},
		"/smarto help":                   {Do: "help"},
		"my smartos":                     {Do: "list", Plain: true},
		"Show me all my Smartos":         {Do: "list", Plain: true},
		"smarto":                         {Do: "list", Plain: true},
		"new smarto":                     {Do: "new", Plain: true},
		"create a new smarto for Tunde":  {Do: "new", Rest: "Tunde", Plain: true},
		"edit smarto ade":                {Do: "edit", Rest: "ade", Plain: true},
		"smarto new tunde: 08031234567":  {Do: "new", Rest: "tunde: 08031234567", Plain: true},
		"delete my smarto ade":           {Do: "delete", Rest: "ade", Plain: true},
	} {
		if got, ok := readSmarto(text); !ok || got != want {
			t.Errorf("%q: %+v %v, want %+v", text, got, ok, want)
		}
	}
	for _, text := range []string{"/smart", "/smartopay", "send 5k to @ade", "what is a smarto?", "tell bola about smartos", "/expense 4500"} {
		if got, ok := readSmarto(text); ok {
			t.Errorf("%q read as %+v", text, got)
		}
	}
	for text, want := range map[string][2]string{
		"tunde":                          {"tunde", ""},
		"Tunde Bello":                    {"Tunde Bello", ""},
		"tunde: 08031234567":             {"tunde", "08031234567"},
		"Tunde Bello: GTBank 0123456789": {"Tunde Bello", "GTBank 0123456789"},
		"tunde gtbank 0123456789":        {"tunde", "gtbank 0123456789"},
		"tunde t@bello.example":          {"tunde", "t@bello.example"},
		"tunde 12 Allen Avenue, Ikeja":   {"tunde", "12 Allen Avenue, Ikeja"},
	} {
		if n, d := smartoNameAnd(text); n != want[0] || d != want[1] {
			t.Errorf("%q: %q %q", text, n, d)
		}
	}
}
