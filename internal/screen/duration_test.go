package screen

import (
	"testing"
	"time"
)

// A negative Duration (e.g. `orbitwatch screen -hours -1`) used to make the
// chunk count negative, and make([][]Event, chunks) panicked. Run must
// return an error for any Duration that is not positive.
func TestRunRejectsNonPositiveDuration(t *testing.T) {
	for _, d := range []time.Duration{-time.Hour, 0} {
		if _, _, err := Run(nil, Config{Start: time.Unix(0, 0), Duration: d}); err == nil {
			t.Errorf("Duration %v: expected an error, got nil", d)
		}
	}
}
