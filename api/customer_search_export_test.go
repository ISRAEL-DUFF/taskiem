package api

import (
	"sync"

	"github.com/google/uuid"
)

// CustomerHeavyReads counts, for one business, the reads a search of
// customers must not make per thread (a last message opened, the book read
// for one customer), by kind, until stop.
func CustomerHeavyReads(tenant uuid.UUID) (counts func() map[string]int, stop func()) {
	var mu sync.Mutex
	seen := map[string]int{}
	f := func(t uuid.UUID, what string) {
		if t == tenant {
			mu.Lock()
			seen[what]++
			mu.Unlock()
		}
	}
	customerHeavyHook.Store(&f)
	return func() map[string]int {
			mu.Lock()
			defer mu.Unlock()
			out := map[string]int{}
			for k, v := range seen {
				out[k] = v
			}
			return out
		}, func() {
			customerHeavyHook.CompareAndSwap(&f, nil)
		}
}
