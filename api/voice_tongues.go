package api

// What is said in Yoruba, Hausa or Igbo (docs/spec/voice.md §51, VT12),
// where the business or the operator has the language on. It is read by
// rules and word lists (engine/understanding/tongues) as one of Taskiem's
// own commands, in English, and goes on as that: with the person's rights,
// and every check a command has.
//
// The lists are drafts no native speaker has checked. So nothing read from
// them is recorded, sent or paid at once: what it was read as is shown, and
// it waits for the person's Yes, whatever the settings say. What the lists
// do not wholly know is asked again, never guessed.

import (
	"context"
	"regexp"
	"slices"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/understanding/tongues"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// voiceTongues are the languages on for a business that voice reads by
// words of their own.
func (s *Server) voiceTongues(tc tenantChannel) []lang.Tag {
	return slices.DeleteFunc(slices.Clone(s.langsOn(tc)), func(t lang.Tag) bool { return !slices.Contains(tongues.Languages, t) })
}

func voiceTongueName(t lang.Tag) string {
	if i, ok := lang.Lookup(t); ok {
		return i.English
	}
	return string(t)
}

// voiceTongue reads a command said in one of the languages on. The job
// comes back read as Taskiem's own command (voiceJob.ai, as the model's
// reading is: shown first, a Yes does it); or, several things said
// together, the words of each. done: what it came to is kept, and there is
// no more to read.
func (s *Server) voiceTongue(ctx context.Context, j voiceJob) (out voiceJob, several []string, done bool) {
	if j.ai != "" || j.aiTried || j.answered || j.yes || j.found != "" || j.follow != nil || voiceNoteLead.MatchString(j.words) {
		return j, nil, false
	}
	tc, err := s.tenantChannel(ctx, j.tenant)
	if err != nil {
		return j, nil, false
	}
	on := s.voiceTongues(tc)
	said := tongues.Read(j.words, on)
	if len(said) == 0 {
		return j, nil, false
	}
	t := said[0].Language
	end := voiceEnd{words: j.words, lang: t}
	again := func(why string) {
		end.state, end.reason = "unsorted", why
		end.q = voiceQuestion{ask: "words", text: why + ". Say it another way, or in English"}
		s.voiceFinish(ctx, j, end)
	}
	if len(said) > 1 {
		if j.parts > 0 || !tongues.Apart(said, on) {
			again("I did not get all of that in " + voiceTongueName(t))
			return j, nil, true
		}
		for _, x := range said {
			several = append(several, x.Text)
		}
		return j, several, false
	}
	switch x := said[0]; x.Kind {
	case tongues.Record, tongues.Ask:
		out = j
		out.ai, out.tongue, out.picked, out.unknown = x.Say, t, true, x.Unknown
		if !j.asSaid {
			// Names heard as they sound, in the command as in English (VT10).
			nj := out
			nj.words = out.ai
			if as, took, which := s.voiceNamesIn(ctx, nj); len(which) == 0 && len(took) > 0 {
				out.ai, out.took = as, took
			}
		}
		return out, nil, false
	case tongues.Undo:
		uj := j
		uj.words = x.Say
		fj, uend, ok := s.voiceFollowing(ctx, uj)
		if !ok {
			again("Nothing said lately to undo")
			return j, nil, true
		}
		fj.words, uend.words, uend.lang = j.words, j.words, t
		s.voiceFinish(ctx, fj, uend)
		return j, nil, true
	case tongues.Talk:
		end.state, end.line = "nothing", voiceKeptLine
		s.voiceFinish(ctx, j, end)
		return j, nil, true
	case tongues.NotDone, tongues.Mine:
		end = s.voiceKeep(ctx, j, end, true)
		if x.Kind == tongues.Mine {
			end.line += voiceNotOwed
		} else {
			end.line += voiceNotRecorded
		}
		s.voiceFinish(ctx, j, end)
		return j, nil, true
	}
	// Not every word of it is known: the model may read it, whose picks
	// are held to the words said and shown first too (VT9).
	ch := &voiceChannel{webChannel: webChannel{s: s, tenant: j.tenant}}
	if cmd, _ := s.voiceAIRead(ctx, j, ch, voiceAddr(j.id), j.words); cmd != "" {
		out = j
		out.ai, out.tongue, out.picked = cmd, t, true
		return out, nil, false
	}
	again("I did not get all of that in " + voiceTongueName(t))
	return j, nil, true
}

// voiceTongueSay is what a command was read as from another language, said
// with what it waits for.
func voiceTongueSay(e *voiceEnd, j voiceJob) {
	if j.tongue == "" || e.ai == "" {
		return
	}
	e.lang = j.tongue
	if e.state == "waiting" || e.state == "held" || e.state == "ready_to_pay" {
		e.reason = "Read from " + voiceTongueName(j.tongue) + ", which I am still learning: check it is right"
	}
	if e.q.ask != "" && e.q.ask != "again" {
		if j.unknown != "" {
			e.q.text = "I don't know the word “" + j.unknown + "”. " + e.q.text
		}
		e.q.text = "I took that as “" + voiceTongueShown(e.ai) + "”. " + e.q.text
	}
}

// voiceTongueSum is a sum of money in a command read from another
// language, shown with its sign.
var voiceTongueSum = regexp.MustCompile(`\b(for|at|paid|owes|spent) (\d[\d,]*)\b`)

func voiceTongueShown(command string) string {
	return voiceTongueSum.ReplaceAllString(command, "$1 ₦$2")
}

// chatTongue is a voice note said in one of the languages on, as the chat
// is to read it: Taskiem's own command, with what to say of it, "" for a
// note that is not one. stop: it is of what has not happened, or of what
// the business itself owes, and say is all the answer it gets. Not wholly
// known, it is left to the chat, which asks.
func (s *Server) chatTongue(ctx context.Context, c *chat, words string) (as, say string, stop bool) {
	tc, err := s.tenantChannel(ctx, c.tenant.ID)
	if err != nil {
		return words, "", false
	}
	said := tongues.Read(words, s.voiceTongues(tc))
	if len(said) != 1 {
		return words, "", false
	}
	switch x := said[0]; x.Kind {
	case tongues.Record, tongues.Ask:
		say = c.t("voice.read_as", "command", whatsapp.SafeText(pii.Redact(voiceTongueShown(x.Say))), "language", langName(x.Language))
		if x.Unknown != "" {
			say += "\n" + c.t("voice.unsure", "word", whatsapp.SafeText(pii.Redact(x.Unknown)))
		}
		return x.Say, say, false
	case tongues.NotDone:
		return "", c.t("voice.not_done"), true
	case tongues.Mine:
		return "", c.t("wa.debt.i_owe"), true
	}
	return words, "", false
}
