package api

import (
	"context"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/media"
)

// A PIN, password or code said aloud (docs/spec/voice.md): the words are
// kept without it, its recording is not kept, and the person is told
// never to say it.

// voicePinHidden stands where the code was; voicePinSay is what is told.
const (
	voicePinHidden = "••••"
	voicePinSay    = "I left the secret number out and deleted the recording. Never say a PIN, password or code aloud: Taskiem asks for it only on its own payment screen."
)

const (
	voicePinWord  = `(?:p\.i\.n\.?|pin|otp|pass\s?word|pass\s?code|cvv2?|bvn|nin|(?:secret|security|verification|one[-\s]time)\s+(?:code|number|word))`
	voicePinDigit = `(?:zero|oh|one|two|three|four|five|six|seven|eight|nine)`
	// voicePinCode is the code itself: 3 to 12 figures, close or apart,
	// or said one by one. Never a sum: those have a comma or a sign.
	voicePinCode = `(?:\d(?:[\s.,-]{0,2}\d){2,11}|(?:(?:double|triple)\s+)?` + voicePinDigit + `(?:[\s,-]+(?:(?:double|triple)\s+)?` + voicePinDigit + `){2,11})`
)

var (
	// "my PIN is 4829", "change my pin to 4829", "PIN na 48 29".
	voicePinAfter = regexp.MustCompile(`(?i)\b(` + voicePinWord + `)((?:[\s,:=;-]+(?:number|code|card|atm|now|new|it'?s|its|em|um|uh|is|na|be|to|don|change|changed|and))*[\s,:=;-]*)(` + voicePinCode + `)\b`)
	// "4829 is my PIN".
	voicePinBefore = regexp.MustCompile(`(?i)\b(` + voicePinCode + `)(\s+(?:is|na)\s+(?:my|our|the|his|her|your)\s+(?:\w+\s+)?` + voicePinWord + `)\b`)
	// voicePinSays is, between the word and the figures, that they are it.
	voicePinSays = regexp.MustCompile(`(?i)[:=]|\b(?:is|na|be|to|it'?s|its|number|code)\b`)
	voicePinMine = regexp.MustCompile(`(?i)\b(?:my|our|his|her|your|atm|card)\s+(?:\w+\s+)?$`)
	// voicePinDoor is a code that is no secret of the person's money.
	voicePinDoor = regexp.MustCompile(`(?i)\b(?:gate|estate|door|wi-?fi|delivery|order|recharge|airtime)\s+$`)
	voicePinSum  = regexp.MustCompile(`(?i)^\s*(?:naira|k\b|₦)|^\d{1,3}(?:,\d{3})+$`)
)

// voiceNoPin is words with any PIN, password or code said in them left
// out, and whether one was (now or before).
func voiceNoPin(words string) (string, bool) {
	if !voiceAISecret.MatchString(words) {
		return words, false
	}
	var out strings.Builder
	from := 0
	for _, m := range voicePinAfter.FindAllStringSubmatchIndex(words, -1) {
		before, link, code := words[:m[0]], words[m[4]:m[5]], words[m[6]:m[7]]
		if voicePinDoor.MatchString(before) || voicePinSum.MatchString(code) || voicePinSum.MatchString(words[m[7]:]) ||
			!voicePinSays.MatchString(link) && !voicePinMine.MatchString(before) {
			continue
		}
		out.WriteString(words[from:m[6]])
		out.WriteString(voicePinHidden)
		from = m[7]
	}
	out.WriteString(words[from:])
	words = voicePinBefore.ReplaceAllString(out.String(), voicePinHidden+"$2")
	return words, strings.Contains(words, voicePinHidden)
}

// voicePinTold is what a command with a code left out came to: said, and
// never kept as a note.
func voicePinTold(e *voiceEnd) {
	switch e.state {
	case "note", "nothing", "unsorted":
		*e = voiceEnd{words: e.words, lang: e.lang, state: "answered", line: voicePinSay}
	case "recorded", "answered":
		e.line = strings.TrimPrefix(e.line+" · "+voicePinSay, " · ")
	default:
		if e.reason == "" {
			e.reason = voicePinSay
		} else {
			e.reason += " · " + voicePinSay
		}
	}
}

// voiceDropRecording deletes a command's recording: a code is heard in it.
func (s *Server) voiceDropRecording(ctx context.Context, tenant, id uuid.UUID) {
	ctx = context.WithoutCancel(ctx)
	s.voiceAudio.Delete(voiceAudioKey{tenant, id})
	var path *string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT audio_path FROM voice_commands WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id).Scan(&path); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE voice_commands SET audio_path = NULL, audio_until = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, id)
		return err
	})
	if err == nil && path != nil && s.Media != nil {
		err = s.Media.Delete(ctx, tenant, media.PrivateBucket, []string{*path})
	}
	if err != nil {
		s.Logger.Warn("voice: deleting a recording with a code said in it", "command", id, "err", err)
	}
}
