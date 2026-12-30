package api_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/voice"
)

// An order to a shop on Taskiem that is no supplier of ours yet gets the
// same answer said in a voice note as typed (docs/spec/business-links.md
// §16.13): never "which supplier?" of the one just named.
func TestVoiceOrderToAShop(t *testing.T) {
	w := newMeetWorld(t)
	g := &voiceRig{words: map[string]string{}, pad: 300}
	w.srv.Media = newProjectStorage(t).service()
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		g.mu.Lock()
		defer g.mu.Unlock()
		return voice.Transcript{Text: g.words[string(a.Data)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}}

	typed := func(text string) string {
		t.Helper()
		list := w.buyer.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any)
		return fmt.Sprint(list[len(list)-1].(map[string]any)["text"])
	}

	// How many is asked, of the shop named; the market is no shop.
	for _, name := range []string{"Dangote Stores", "Dangote"} {
		want := "How many *tissue*? Send the order again with how many, like *order 10 tissue from " + name + "*."
		if got := typed("order tissue from " + name); got != want {
			t.Errorf("typed with no number: %s", got)
		}
		if v := g.say(t, w.buyer, "order tissue from "+name); fmt.Sprint(v["line"]) != strings.ReplaceAll(want, "*", "") && !strings.HasPrefix(fmt.Sprint(v["question"]), "How many tissue?") {
			t.Errorf("said with no number: %v %v", v["line"], v["question"])
		}
	}
	if got := typed("get 2 bags of rice from the market"); strings.Contains(got, "from *the market*") || strings.Contains(got, "supplier") {
		t.Errorf("the market is no supplier: %s", got)
	}
	typed("cancel")

	// Said to the end: how it is treated asked once, then Yes sends it.
	v := g.say(t, w.buyer, "buy 5 packs of tissue from Dangote Stores")
	for range 6 {
		if v["state"] == "waiting" {
			break
		}
		list, _ := v["choices"].([]any)
		if v["state"] != "unsorted" || len(list) < 2 || strings.Contains(fmt.Sprint(v["question"]), "supplier") {
			t.Fatalf("said: %v %v %v %v", v["state"], v["line"], v["question"], v["choices"])
		}
		id := v["id"].(string)
		w.buyer.must(200, "POST", "/v1/voice/commands/"+id+"/answer", map[string]any{"value": list[0].(map[string]any)["value"]})
		v = w.buyer.voiceEnded(t, uuid.MustParse(id))
	}
	line := fmt.Sprint(v["line"])
	if v["state"] != "waiting" || !strings.Contains(line, "from Dangote Stores: 5 packs Tissue") || !strings.Contains(line, "paid once they accept") {
		t.Fatalf("ready to send: %v %s", v["state"], line)
	}
	id := v["id"].(string)
	w.buyer.must(200, "POST", "/v1/voice/commands/"+id+"/answer", map[string]any{"value": "yes"})
	v = w.buyer.voiceEnded(t, uuid.MustParse(id))
	drainLinked(t, w.world)
	if n := w.count(`SELECT count(*) FROM link_orders WHERE tenant_id = $1`, w.sellerID); n != 1 {
		t.Errorf("orders the shop has: %d; %v %v", n, v["state"], v["line"])
	}
}
