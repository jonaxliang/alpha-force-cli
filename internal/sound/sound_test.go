package sound

import (
	"bytes"
	"testing"
)

func TestCues(t *testing.T) {
	seen := map[string]bool{}
	for c := range scores {
		pcm := samples(Cue(c))
		if len(pcm) == 0 || len(pcm) > rate/2 || pcm[len(pcm)-1] != 128 || bytes.Equal(pcm, bytes.Repeat([]byte{128}, len(pcm))) || seen[string(pcm)] {
			t.Fatalf("invalid or duplicate cue %d", c)
		}
		seen[string(pcm)] = true
	}
}
