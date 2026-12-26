package alerts

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"mime"
	"strings"
	"time"
)

// Attachment is a file sent with an email: its name as the reader sees it,
// its media type and its bytes.
type Attachment struct {
	Name string
	Type string
	Data []byte
}

// Mail is an email with files (BuildEmailWith): ReplyTo, when set, takes
// answers to a person rather than the no-reply sender.
type Mail struct {
	From    string
	To      []string
	ReplyTo string
	Subject string
	Body    string
	ID      string
	Files   []Attachment
}

// BuildEmailWith formats m as BuildEmail does, its files as attachments
// (multipart/mixed, each in base64). With no files it is BuildEmail's
// plain-text message, with Reply-To when given. Header values are stripped
// of line breaks, and a file's name of quotes, so neither adds headers.
func BuildEmailWith(m Mail) []byte {
	clean := func(s string) string { return strings.NewReplacer("\r", " ", "\n", " ").Replace(s) }
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", clean(m.From))
	fmt.Fprintf(&b, "To: %s\r\n", clean(strings.Join(m.To, ", ")))
	if m.ReplyTo != "" {
		fmt.Fprintf(&b, "Reply-To: %s\r\n", clean(m.ReplyTo))
	}
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", clean(m.Subject)))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s@taskiem>\r\n", clean(m.ID))
	b.WriteString("MIME-Version: 1.0\r\nAuto-Submitted: auto-generated\r\n")
	text := strings.ReplaceAll(strings.ReplaceAll(m.Body, "\r\n", "\n"), "\n", "\r\n") + "\r\n"
	if len(m.Files) == 0 {
		b.WriteString("Content-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
		b.WriteString(text)
		return []byte(b.String())
	}
	var r [12]byte
	_, _ = rand.Read(r[:])
	boundary := "taskiem-" + hex.EncodeToString(r[:])
	fmt.Fprintf(&b, "Content-Type: multipart/mixed; boundary=\"%s\"\r\n\r\n", boundary)
	fmt.Fprintf(&b, "--%s\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n", boundary)
	b.WriteString(text)
	for _, f := range m.Files {
		name := strings.NewReplacer(`"`, "", `\`, "", "\r", "", "\n", "").Replace(f.Name)
		typ := clean(f.Type)
		if typ == "" {
			typ = "application/octet-stream"
		}
		fmt.Fprintf(&b, "--%s\r\nContent-Type: %s; name=\"%s\"\r\nContent-Disposition: attachment; filename=\"%s\"\r\nContent-Transfer-Encoding: base64\r\n\r\n", boundary, typ, name, name)
		enc := base64.StdEncoding.EncodeToString(f.Data)
		for len(enc) > 76 {
			b.WriteString(enc[:76] + "\r\n")
			enc = enc[76:]
		}
		b.WriteString(enc + "\r\n")
	}
	fmt.Fprintf(&b, "--%s--\r\n", boundary)
	return []byte(b.String())
}
