package sounds

import (
	"math"
	"math/rand"
	"time"

	"github.com/gopxl/beep/v2"
)

// Snare はスネアドラムの音を生成
// 三角波 + ホワイトノイズで作る
type Snare struct {
	pos      float64
	sample   beep.SampleRate
	freq     float64 // トーン成分の周波数
	duration int     // 音の長さ
	totalLen int
	volume   float64
	rand     *rand.Rand
}

// NewSnare は新しいスネアドラムを作成
func NewSnare(sampleRate beep.SampleRate) *Snare {
	duration := sampleRate.N(time.Microsecond * 100) // 100ms
	return &Snare{
		sample:   sampleRate,
		freq:     200, // 200Hzのトーン
		duration: duration,
		totalLen: duration,
		volume:   0.5,
		rand:     rand.New(rand.NewSource(42)),
	}
}

func (s *Snare) Stream(samples [][2]float64) (n int, ok bool) {
	for i := range samples {
		if s.pos >= float64(s.totalLen) {
			samples[i][0] = 0
			samples[i][1] = 0
			continue
		}

		progress := s.pos / float64(s.duration)

		// エンベロープ（急速に減衰）
		envelope := math.Exp(-progress * 8)

		// トーン成分（三角波）
		phase := math.Mod(s.pos/float64(s.sample)*s.freq, 1.0)
		var tone float64
		if phase < 0.5 {
			tone = phase*4 - 1
		} else {
			tone = 3 - phase*4
		}

		// ノイズ成分（ホワイトノイズ）
		noise := s.rand.Float64()*2 - 1

		// トーンとノイズをミックス（ノイズ多め）
		val := (tone*0.3 + noise*0.7) * envelope * s.volume

		samples[i][0] = val
		samples[i][1] = val
		s.pos++
	}
	return len(samples), true
}

func (s *Snare) Err() error {
	return nil
}

func (s *Snare) Reset() {
	s.pos = 0
}
