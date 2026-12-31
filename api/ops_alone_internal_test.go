package api

// OpsKindForGood makes kind one that cannot be undone, and answers how to
// put it back.
func OpsKindForGood(kind string) func() {
	was := opsRequestKinds[kind]
	k := was
	k.forGood = true
	opsRequestKinds[kind] = k
	return func() { opsRequestKinds[kind] = was }
}
