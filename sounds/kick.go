package sounds

import (
	"math"
	"time"

	"github.com/gopxl/beep/v2"
)

// Kick はキックドラム（バスドラム）の音を生成
// 低周波数のサイン波 + ピッチエンベロープで作る
type Kick struct {
	pos       float64
	sample    beep.SampleRate
	startFreq float64 // 開始周波数（高め）
	endFreq   float64 // 終了周波数（低め）
	duration  int     // 音の長さ（サンプル数）
	totalLen  int     // 全体の長さ
	volume    float64
}

// NewKick は新しいキックドラムを作成
func NewKick(sampleRate beep.SampleRate) *Kick {
	duration := sampleRate.N(time.Second * 15 / 100) // 150ms の音
	return &Kick{
		sample:    sampleRate,
		startFreq: 150, // 開始は150Hz
		endFreq:   40,  // 終了は40Hz（低い）
		duration:  duration,
		totalLen:  duration,
		volume:    0.8,
	}
}

func (k *Kick) Stream(samples [][2]float64) (n int, ok bool) {
	for i := range samples {
		if k.pos >= float64(k.totalLen) {
			// 音が終わった
			samples[i][0] = 0
			samples[i][1] = 0
			continue
		}

		// 進行度 (0.0 ~ 1.0)
		progress := k.pos / float64(k.duration)

		// ピッチエンベロープ（高→低に下がる）
		freq := k.startFreq + (k.endFreq-k.startFreq)*progress

		// 音量エンベロープ（急速に減衰）
		envelope := math.Exp(-progress * 5)

		// サイン波を生成
		phase := k.pos / float64(k.sample) * freq
		val := math.Sin(phase*2*math.Pi) * envelope * k.volume

		samples[i][0] = val
		samples[i][1] = val
		k.pos++
	}
	return len(samples), true
}

func (k *Kick) Err() error {
	return nil
}

// Reset はキックを最初から再生できるようにリセット
func (k *Kick) Reset() {
	k.pos = 0
}
