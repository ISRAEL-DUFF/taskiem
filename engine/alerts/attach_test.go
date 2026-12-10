package alerts

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	netmail "net/mail"
	"strings"
	"testing"
)

func TestBuildEmailWithFiles(t *testing.T) {
	pdf := bytes.Repeat([]byte("%PDF-1.4 binary \x00\xff "), 40)
	msg := BuildEmailWith(Mail{
		From: "Taskiem <no-reply@taskiem.test>", To: []string{"bola@example.com"}, ReplyTo: "ada@kitchen.test",
		Subject: "Ada's Kitchen: money for 1 to 7 December\r\nBcc: evil@x.test", Body: "Hello Bola,\nThe files.", ID: "x1",
		Files: []Attachment{
			{Name: "statement-2026-12-01-to-2026-12-07.pdf", Type: "application/pdf", Data: pdf},
			{Name: "log\"\r\nX: y.csv", Type: "text/csv; charset=utf-8", Data: []byte("a,b\n1,2\n")},
		},
	})
	m, err := netmail.ReadMessage(bytes.NewReader(msg))
	if err != nil {
		t.Fatal(err)
	}
	if m.Header.Get("Bcc") != "" || m.Header.Get("X") != "" {
		t.Fatalf("a header was added: %v", m.Header)
	}
	if m.Header.Get("Reply-To") != "ada@kitchen.test" || m.Header.Get("To") != "bola@example.com" {
		t.Fatalf("headers: %v", m.Header)
	}
	typ, params, err := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if err != nil || typ != "multipart/mixed" {
		t.Fatalf("content type %q: %v", typ, err)
	}
	r := multipart.NewReader(m.Body, params["boundary"])
	var parts []*multipart.Part
	var bodies [][]byte
	for {
		p, err := r.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(p)
		if p.Header.Get("Content-Transfer-Encoding") == "base64" {
			if b, err = base64.StdEncoding.DecodeString(strings.ReplaceAll(string(b), "\r\n", "")); err != nil {
				t.Fatal(err)
			}
		}
		parts = append(parts, p)
		bodies = append(bodies, b)
	}
	if len(parts) != 3 {
		t.Fatalf("%d parts", len(parts))
	}
	if !strings.Contains(string(bodies[0]), "Hello Bola,\r\nThe files.") {
		t.Fatalf("text: %q", bodies[0])
	}
	if parts[1].FileName() != "statement-2026-12-01-to-2026-12-07.pdf" || !bytes.Equal(bodies[1], pdf) {
		t.Fatalf("the PDF: %q, %d bytes", parts[1].FileName(), len(bodies[1]))
	}
	if parts[2].FileName() != "logX: y.csv" || string(bodies[2]) != "a,b\n1,2\n" {
		t.Fatalf("the CSV: %q %q", parts[2].FileName(), bodies[2])
	}
	for _, line := range strings.Split(string(msg), "\r\n") {
		if len(line) > 998 {
			t.Fatalf("a line of %d characters", len(line))
		}
	}
}

func TestBuildEmailWithNoFiles(t *testing.T) {
	msg := string(BuildEmailWith(Mail{From: "a@b.test", To: []string{"c@d.test"}, Subject: "Hi", Body: "One\nTwo", ID: "y"}))
	if !strings.Contains(msg, "Content-Type: text/plain; charset=utf-8") || !strings.HasSuffix(msg, "One\r\nTwo\r\n") || strings.Contains(msg, "Reply-To") {
		t.Fatalf("message:\n%s", msg)
	}
}
