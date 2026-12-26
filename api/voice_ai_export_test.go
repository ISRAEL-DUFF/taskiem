package api

// VoiceAct is one thing voice can do, for the tests: its id, the action of
// the menus it is, and its command with its example's values.
type VoiceAct struct{ ID, Does, Eg string }

// VoiceActs are all of them.
func VoiceActs() []VoiceAct {
	var out []VoiceAct
	for _, a := range voiceActs {
		eg := map[string]string{}
		for _, v := range a.vals {
			eg[v.key] = v.eg
		}
		out = append(out, VoiceAct{a.id, a.does, a.fill(eg)})
	}
	return out
}

// VoiceAtOnce reports whether an action is a record voice makes at once.
func VoiceAtOnce(action string) bool { return voiceAtOnce[action] }
