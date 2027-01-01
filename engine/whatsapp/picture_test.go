package whatsapp_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// A picture with no address is given to Meta first, then sent over its
// buttons or its link, or alone.
func TestPictureOverButtons(t *testing.T) {
	g := whatsapptest.New(t, "PN", "tok")
	c := &whatsapp.Client{BaseURL: g.URL, PhoneNumberID: "PN", Token: "tok", HTTP: g.Client()}
	ctx, to, png := context.Background(), "+2348010000001", []byte("\x89PNG\r\n\x1a\nimage")
	id, err := c.Upload(ctx, png)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.SendButtons(ctx, to, "Gorro", []whatsapp.Button{{ID: "a", Title: "Save"}}, id); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SendLink(ctx, to, "Gorro", whatsapp.LinkButton{Title: "Open Taskiem", URL: "https://t.test/x"}, id); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SendPicture(ctx, to, id, "Gorro"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SendButtons(ctx, to, "Gorro", []whatsapp.Button{{ID: "a", Title: "Save"}}, ""); err != nil {
		t.Fatal(err)
	}
	for i, s := range g.Sent(to) {
		if s.Text != "Gorro" || bytes.Equal(s.Picture, png) != (i < 3) {
			t.Errorf("message %d: %+v", i, s)
		}
	}
	if _, err := c.Upload(ctx, []byte("not a picture")); err == nil {
		t.Error("only a PNG is taken")
	}
}
