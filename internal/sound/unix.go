//go:build !darwin && !windows

package sound

import (
	"bytes"
	"context"
	"os/exec"
	"strconv"
	"time"
)

// Keep CGO-disabled Linux release builds independent of ALSA headers.
func output(pcm []byte, duration time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), duration+time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "aplay", "-q", "-t", "raw", "-f", "U8", "-c", "1", "-r", strconv.Itoa(rate))
	cmd.Stdin = bytes.NewReader(pcm)
	_ = cmd.Run()
}
