package main

import (
	"fmt"
	"math"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
)

type SineWave struct {
	freq   float64
	pos    float64
	sample beep.SampleRate
}

func NewSineWave(SampleRate beep.SampleRate, freq float64) *SineWave {
	return &SineWave{
		freq:   freq,
		sample: SampleRate,
	}
}

func (s *SineWave) Stream(sample [][2]float64) (n int, ok bool) {
	for i := range sample {
		val := math.Sin(s.pos * math.Pi * s.freq / float64(s.sample))
		sample[i][0] = val
		sample[i][1] = val
		s.pos++
	}
	return len(sample), true
}

func (s *SineWave) Err() error {
	return nil
}

func main() {
	sampleRate := beep.SampleRate(44100)
	speaker.Init(sampleRate, sampleRate.N(time.Second/10))
	fmt.Println("=== Listening to 441Hz SineWave ===")

	sine := NewSineWave(sampleRate, 440)
	speaker.Play(beep.Take(sampleRate.N(3*time.Second), sine))

	time.Sleep(5 * time.Second)
	fmt.Println("Done...")
}
