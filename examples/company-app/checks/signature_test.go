package checks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// Each check agrees with what Taskiem sends, in each language there is
// something to run it with: the one signed with either key, and none that
// is old, for other words, or signed with another key.
func TestSignatureChecks(t *testing.T) {
	const key, body = "tak_example", `{"v":1,"name":"Tọ́lá"}`
	at := time.Unix(1799229720, 0)
	good := bizapps.Sign(at, []byte(body), "tak_other", key)
	type c struct {
		name, header, now string
		want              bool
	}
	cases := []c{
		{"right", good, "1799229760", true}, {"old", good, "1799230100", false}, {"early", good, "1799229300", false},
		{"another key", bizapps.Sign(at, []byte(body), "tak_other"), "1799229720", false},
		{"other words", bizapps.Sign(at, []byte(body+" "), key), "1799229720", false},
		{"nothing", "", "1799229720", false}, {"no time", strings.SplitN(good, ",", 2)[1], "1799229720", false},
		{"short", "t=1799229720,v1=00", "1799229720", false}, {"not hex", "t=1799229720,v1=zz,v1", "1799229720", false},
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	java := t.TempDir()
	if err := os.WriteFile(filepath.Join(java, "Try.java"), []byte(`public class Try { public static void main(String[] a) throws Exception {
		System.out.print(Signature.fromTaskiem(a[0], a[1].getBytes("UTF-8"), a[2], Long.parseLong(a[3]))); } }`), 0o600); err != nil {
		t.Fatal(err)
	}
	langs := map[string]struct {
		first []string // once, before
		cmd   []string
	}{
		"node":    {nil, []string{"node", "--input-type=module", "-e", `import {fromTaskiem as f} from "` + filepath.Join(here, "..", "taskiem.mjs") + `"; const [h,b,k,n]=process.argv.slice(1); process.stdout.write(String(f(h,Buffer.from(b),[k,undefined],Number(n))))`, "--"}},
		"python3": {nil, []string{"python3", "-c", "import sys; sys.path.insert(0, '.'); sys.dont_write_bytecode = True\nfrom signature import from_taskiem as f\nh,b,k,n = sys.argv[1:]; print(f(h, b.encode(), k, float(n)), end='')"}},
		"php":     {nil, []string{"php", "-r", `require 'signature.php'; [, $h, $b, $k, $n] = $argv; echo from_taskiem($h, $b, $k, (int) $n) ? 'true' : 'false';`, "--"}},
		"ruby":    {nil, []string{"ruby", "-I.", "-rsignature", "-e", `h, b, k, n = ARGV; print from_taskiem?(h, b, k, n.to_i)`, "--"}},
		"java":    {[]string{"javac", "-encoding", "UTF-8", "-d", java, "Signature.java", filepath.Join(java, "Try.java")}, []string{"java", "-Dfile.encoding=UTF-8", "-Dsun.jnu.encoding=UTF-8", "-cp", java, "Try"}},
	}
	for _, x := range cases {
		n, _ := time.ParseDuration(x.now + "s")
		if got := FromTaskiem(x.header, []byte(body), key, time.Unix(int64(n.Seconds()), 0)); got != x.want {
			t.Errorf("go, %s: %v", x.name, got)
		}
	}
	for lang, l := range langs {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()
			run := l.cmd[0]
			if l.first != nil {
				run = l.first[0]
			}
			if _, err := exec.LookPath(run); err != nil {
				t.Skip(run + " is not here")
			}
			env := append(os.Environ(), "LC_ALL=C.UTF-8", "JAVA_TOOL_OPTIONS=")
			if l.first != nil {
				cmd := exec.Command(l.first[0], l.first[1:]...) //nolint:gosec // this test's own words
				cmd.Env = env
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v: %s", err, out)
				}
			}
			for _, x := range cases {
				cmd := exec.Command(l.cmd[0], append(append([]string(nil), l.cmd[1:]...), x.header, body, key, x.now)...) //nolint:gosec // this test's own words
				cmd.Env = env
				var said strings.Builder
				cmd.Stderr = &said
				out, err := cmd.Output()
				if err != nil {
					t.Fatalf("%s: %v: %s", x.name, err, said.String())
				}
				if got := strings.EqualFold(string(out), "true"); got != x.want {
					t.Errorf("%s: %s", x.name, out)
				}
			}
		})
	}
}
