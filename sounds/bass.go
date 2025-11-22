package sounds

import (
	"math"
	"time"

	"github.com/gopxl/beep/v2"
)

type Bass struct {
	pos      float64
	sample   beep.SampleRate
	freq     float64
	duration int
	totalLen int
	volume   float64
}

func NewBass(sampleRate beep.SampleRate, freq float64, durationSec time.Duration) *Bass {
	duration := sampleRate.N(durationSec)
	return &Bass{
		sample:   sampleRate,
		freq:     freq,
		duration: duration,
		totalLen: duration,
		volume:   0.4,
	}
}

func NewBassFromMIDI(sampleRate beep.SampleRate, midiNote int, durationSec time.Duration) *Bass {
	return NewBass(sampleRate, MIDIToFreq(midiNote), durationSec)
}

func (b *Bass) Stream(samples [][2]float64) (n int, ok bool) {
	for i := range samples {
		if b.pos >= float64(b.totalLen) {
			samples[i][0] = 0
			samples[i][1] = 0
			continue
		}

		progress := b.pos / float64(b.duration)

		// エンベロープ（音量の時間変化）
		var envelope float64
		attack := 0.01 // アタック: 音の立ち上がり
		decay := 0.1   // ディケイ: 減衰
		sustain := 0.7 // サステイン: 持続音量
		release := 0.2 // リリース: 音の終わり

		if progress < attack {
			envelope = progress / attack
		} else if progress < attack+decay {
			envelope = 1.0 - (progress-attack)/decay*(1.0-sustain)
		} else if progress < 1.0-release {
			envelope = sustain
		} else {
			envelope = sustain * (1.0 - (progress-(1.0-release))/release)
		}

		phase := b.pos / float64(b.sample) * b.freq

		// サイン波（柔らかい低音）
		sine := math.Sin(phase * 2 * math.Pi)

		// ノコギリ波（倍音を追加して太く）
		saw := math.Mod(phase, 1.0)*4 - 1

		// ミックス
		val := (sine*0.7 + saw*0.3) * envelope * b.volume

		samples[i][0] = val
		samples[i][1] = val
		b.pos++
	}
	return len(samples), true
}

func (b *Bass) Err() error {
	return nil
}

func (b *Bass) Reset() {
	b.pos = 0
}
