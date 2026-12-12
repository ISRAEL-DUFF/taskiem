package api

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestOwnerChecksGoThroughIsOwner reads the package's source: no handler
// asks a principal's roles for "owner" itself. The one check is
// Principal.IsOwner, which is false for an owner the second-way switch
// holds back; a check written beside it would let a held owner through.
func TestOwnerChecksGoThroughIsOwner(t *testing.T) {
	direct := regexp.MustCompile(`(\bp|\bc\.p|principalFrom\([^)]*\)\)?)\.Roles, "owner"\)`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f) //nolint:gosec // this package's own source
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			if !direct.MatchString(line) {
				continue
			}
			// IsOwner itself, and the 403 that tells a held owner why.
			if f == "auth.go" && (strings.Contains(line, "!p.SecondWay.Held") || strings.Contains(line, "p.SecondWay.Held &&")) {
				continue
			}
			t.Errorf("%s:%d asks the principal's roles for owner itself: use p.IsOwner()\n\t%s", f, i+1, strings.TrimSpace(line))
		}
	}

	held := &Principal{Roles: []string{"owner"}, SecondWay: secondWay{Held: true}}
	if held.IsOwner() || held.HasRole("owner") || held.HasRole("approver") || isOwnerOf(held) {
		t.Error("an owner held by the second-way switch passes an owner check")
	}
	owner := &Principal{Roles: []string{"owner"}}
	if !owner.IsOwner() || !owner.HasRole("owner") || !owner.HasRole("approver") {
		t.Error("an owner does not pass the owner check")
	}
}
