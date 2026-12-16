//go:build darwin || windows

package sound

import (
	"bytes"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
)

var device = sync.OnceValue(func() *oto.Context {
	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{SampleRate: rate, ChannelCount: 1, Format: oto.FormatUnsignedInt8, BufferSize: 30 * time.Millisecond})
	if err != nil {
		return nil
	}
	<-ready
	return ctx
})

func output(pcm []byte, duration time.Duration) {
	ctx := device()
	if ctx == nil {
		return
	}
	p := ctx.NewPlayer(bytes.NewReader(pcm))
	defer p.Close()
	p.Play()
	time.Sleep(duration + 100*time.Millisecond)
}
