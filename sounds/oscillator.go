package sounds

import (
	"math"

	"github.com/gopxl/beep/v2"
)

// Oscillator は様々な波形を生成できる基本的なオシレーター
type Oscillator struct {
	freq     float64
	pos      float64
	sample   beep.SampleRate
	waveType string // "sine", "saw", "square", "triangle"
	volume   float64
}

// NewOscillator は新しいオシレーターを作成
func NewOscillator(sampleRate beep.SampleRate, freq float64, waveType string) *Oscillator {
	return &Oscillator{
		freq:     freq,
		sample:   sampleRate,
		waveType: waveType,
		volume:   0.3, // デフォルト音量
	}
}

// SetVolume は音量を設定 (0.0 ~ 1.0)
func (o *Oscillator) SetVolume(vol float64) {
	o.volume = vol
}

// SetFrequency は周波数を変更
func (o *Oscillator) SetFrequency(freq float64) {
	o.freq = freq
}

// Stream はオーディオストリームを生成
func (o *Oscillator) Stream(samples [][2]float64) (n int, ok bool) {
	for i := range samples {
		var val float64

		// 位相 (0.0 ~ 1.0)
		phase := math.Mod(o.pos/float64(o.sample)*o.freq, 1.0)

		switch o.waveType {
		case "sine":
			// サイン波: 滑らかで柔らかい音
			val = math.Sin(phase * 2 * math.Pi)

		case "saw":
			// ノコギリ波: 明るくて豊かな倍音
			val = phase*2 - 1

		case "square":
			// 矩形波: 硬くてレトロな音
			if phase < 0.5 {
				val = 1.0
			} else {
				val = -1.0
			}

		case "triangle":
			// 三角波: サイン波と矩形波の中間
			if phase < 0.5 {
				val = phase*4 - 1
			} else {
				val = 3 - phase*4
			}
		}

		samples[i][0] = val * o.volume
		samples[i][1] = val * o.volume
		o.pos++
	}
	return len(samples), true
}

func (o *Oscillator) Err() error {
	return nil
}

// MIDIToFreq はMIDIノート番号を周波数に変換
// 例: 60 = C4 (ド), 69 = A4 (ラ = 440Hz)
func MIDIToFreq(note int) float64 {
	return 440.0 * math.Pow(2.0, float64(note-69)/12.0)
}
