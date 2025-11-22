package main

import (
	"fmt"
	"go-algorove/sounds"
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

	fmt.Println("Go-Algorave - Simple 4/4 Beat")
	fmt.Println("120 BPM で4つ打ちビートを再生します...")
	fmt.Println("Ctrl+C で終了")

	bpm := 150.0
	beatDuration := time.Duration(60.0/bpm*1000) * time.Millisecond

	// 16ステップのパターン（1小節）
	kickPattern := []int{1, 0, 0, 1, 1, 0, 0, 1, 1, 0, 0, 1, 1, 0, 0, 0}
	snarePattern := []int{0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0}
	hihatPattern := []int{1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0}
	bassPattern := []int{0, 0, 0, 1, 1, 0, 0, 0, 1, 1, 0, 0, 0, 0, 1, 0}

	step := 0

	for {
		fmt.Printf("Step %02d: ", step+1)

		var patterns []beep.Streamer

		if kickPattern[step] == 1 {
			patterns = append(patterns, sounds.NewKick(sampleRate))
			fmt.Print("K ")
		} else {
			fmt.Print("- ")
		}

		if snarePattern[step] == 1 {
			patterns = append(patterns, sounds.NewSnare(sampleRate))
			fmt.Print("S ")
		} else {
			fmt.Print("- ")
		}

		if hihatPattern[step] == 1 {
			patterns = append(patterns, sounds.NewHiHat(sampleRate, true))
			fmt.Print("H")
		} else {
			fmt.Print("-")
		}

		if bassPattern[step] == 1 {
			noteIndex := step / 4
			if noteIndex < len(bassPattern) {
				bass := sounds.NewBassFromMIDI(sampleRate, 36, time.Millisecond*300)
				patterns = append(patterns, bass)
				fmt.Print("B ")
			}
		} else {
			fmt.Print("- ")
		}

		fmt.Println()

		if len(patterns) > 0 {
			speaker.Play(beep.Mix(patterns...))
		}

		time.Sleep(beatDuration / 4)
		step = (step + 1) % 16
	}
}
