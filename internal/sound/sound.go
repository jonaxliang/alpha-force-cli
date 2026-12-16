// Package sound synthesizes short mono unsigned 8-bit PCM cues.
package sound

import "time"

type Cue int

const (
	Countdown Cue = iota
	Start
	Shot
	Hit
	Kill
	Hurt
	Reload
	Dash
	Recon
	Loot
	Blast
)
const rate = 24000

type tone struct{ start, end, ms, noise int }

var scores = [...][]tone{
	Countdown: {{880, 880, 65, 0}},
	Start:     {{880, 880, 55, 0}, {1320, 1320, 135, 0}},
	Shot:      {{220, 55, 85, 65}},
	Hit:       {{220, 55, 55, 65}, {1300, 780, 45, 0}},
	Kill:      {{220, 55, 45, 50}, {660, 660, 55, 0}, {990, 990, 80, 0}},
	Hurt:      {{160, 60, 145, 35}},
	Reload:    {{350, 450, 35, 45}, {680, 840, 55, 25}},
	Dash:      {{120, 720, 95, 28}},
	Recon:     {{780, 1400, 100, 0}, {1400, 1400, 60, 0}},
	Loot:      {{740, 740, 45, 0}, {1100, 1100, 65, 0}},
	Blast:     {{130, 35, 300, 75}},
}

func samples(c Cue) []byte {
	var pcm []byte
	seed := uint32(42)
	for _, t := range scores[c] {
		n := rate * t.ms / 1000
		phase := 0
		for i := 0; i < n; i++ {
			phase = (phase + t.start + (t.end-t.start)*i/n) % rate
			square := 32
			if phase >= rate/2 {
				square = -32
			}
			seed = 1664525*seed + 1013904223
			noise := int(seed>>26) - 32
			v := (square*(100-t.noise) + noise*t.noise) / 100
			pcm = append(pcm, byte(128+v*(n-i)/n))
		}
	}
	return pcm
}

// Bound concurrency and drop excess cues instead of delaying the game.
var voices = make(chan struct{}, 4)

func Play(c Cue) {
	select {
	case voices <- struct{}{}:
	default:
		return
	}
	go func() {
		defer func() { <-voices }()
		pcm := samples(c)
		output(pcm, time.Second*time.Duration(len(pcm))/rate)
	}()
}
