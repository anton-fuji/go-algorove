package sounds

import (
	"math"
	"math/rand"
	"time"

	"github.com/gopxl/beep/v2"
)

// HiHat はハイハットの音を生成
// 高周波ノイズ + 短いエンベロープで作る
type HiHat struct {
	pos      float64
	sample   beep.SampleRate
	duration int // 音の長さ
	totalLen int
	volume   float64
	rand     *rand.Rand
	isClosed bool // クローズドハイハット or オープンハイハット
}

// NewHiHat は新しいハイハットを作成
func NewHiHat(sampleRate beep.SampleRate, closed bool) *HiHat {
	var duration int
	if closed {
		duration = sampleRate.N(time.Millisecond * 50) // 50ms（短い）
	} else {
		duration = sampleRate.N(time.Millisecond * 200) // 200ms（長い）
	}

	return &HiHat{
		sample:   sampleRate,
		duration: duration,
		totalLen: duration,
		volume:   0.3,
		rand:     rand.New(rand.NewSource(123)),
		isClosed: closed,
	}
}

func (h *HiHat) Stream(samples [][2]float64) (n int, ok bool) {
	for i := range samples {
		if h.pos >= float64(h.totalLen) {
			samples[i][0] = 0
			samples[i][1] = 0
			continue
		}

		progress := h.pos / float64(h.duration)

		// エンベロープ
		var envelope float64
		if h.isClosed {
			// クローズド: 急速に減衰
			envelope = math.Exp(-progress * 15)
		} else {
			// オープン: ゆっくり減衰
			envelope = math.Exp(-progress * 5)
		}

		// 高周波数のノイズ（6つの周波数を混ぜる）
		var val float64
		freqs := []float64{8000, 10000, 12000, 14000, 16000, 18000}
		for _, freq := range freqs {
			phase := h.pos / float64(h.sample) * freq
			val += math.Sin(phase*2*math.Pi) * (h.rand.Float64()*0.5 + 0.5)
		}
		val /= float64(len(freqs))

		// ホワイトノイズを追加
		noise := h.rand.Float64()*2 - 1
		val = (val*0.6 + noise*0.4) * envelope * h.volume

		samples[i][0] = val
		samples[i][1] = val
		h.pos++
	}
	return len(samples), true
}

func (h *HiHat) Err() error {
	return nil
}

func (h *HiHat) Reset() {
	h.pos = 0
}
