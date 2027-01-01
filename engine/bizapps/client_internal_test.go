package bizapps

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/effects"
)

// The call's own time and the connection's run out together, and either may
// be first: both are a system that was slow, not a connection that broke.
func TestTimeRunOutIsSlow(t *testing.T) {
	out := &url.Error{Op: "Post", URL: "https://gorro.example", Err: os.ErrDeadlineExceeded}
	if tr := notAnswered(out, context.Background(), 8*time.Second); tr.Kind != Slow || !tr.Maybe {
		t.Errorf("the connection's time ran out first: %+v", tr)
	}
	if tr := notAnswered(fmt.Errorf("%w: %w", effects.ErrNotSent, out), context.Background(), 8*time.Second); tr.Kind != Slow || tr.Maybe {
		t.Errorf("out of time before it was reached: %+v", tr)
	}
}
