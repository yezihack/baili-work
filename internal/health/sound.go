package health

import (
	"encoding/binary"
	"math"
	"path/filepath"
	"strings"
)

const (
	wavSampleRate = 44100
	wavChannels   = 1
	wavBitsPerSmp = 16
)

// SynthesizePresetWAV 按给定预设（chime / zen / pulse）和音量（0–100）合成一段
// 标准 44.1kHz 16-bit 单声道 PCM WAV 字节流。
//
// 纯数学确定性合成，零外部音频依赖，可在 Windows 托盘后台直接交给 winmm!PlaySoundW
// 播放，也可在测试中断言 RIFF 头与非静音能量。
func SynthesizePresetWAV(preset string, volume int) []byte {
	if !IsValidSoundPreset(preset) {
		preset = SoundPresetChime
	}
	if volume < 0 {
		volume = 0
	}
	if volume > 100 {
		volume = 100
	}
	gain := float64(volume) / 100.0

	var samples []float64
	switch preset {
	case SoundPresetZen:
		samples = synthZenBowl()
	case SoundPresetPulse:
		samples = synthCrispPulse()
	default:
		samples = synthSpringChime()
	}

	return encodePCM16WAV(samples, gain)
}

// synthSpringChime 清泉风铃：C5 -> E5 -> G5 -> C6 轻盈分解和弦，带柔和泛音与自然余韵（~1.15s）。
func synthSpringChime() []float64 {
	type note struct {
		start float64
		freq  float64
		amp   float64
		decay float64
	}
	notes := []note{
		{start: 0.00, freq: 523.25, amp: 0.34, decay: 3.6},  // C5
		{start: 0.13, freq: 659.25, amp: 0.32, decay: 3.8},  // E5
		{start: 0.26, freq: 783.99, amp: 0.30, decay: 4.0},  // G5
		{start: 0.40, freq: 1046.50, amp: 0.28, decay: 3.0}, // C6
	}
	totalSamples := int(1.20 * wavSampleRate)
	buf := make([]float64, totalSamples)
	for _, n := range notes {
		startIdx := int(n.start * wavSampleRate)
		for i := startIdx; i < totalSamples; i++ {
			t := float64(i-startIdx) / wavSampleRate
			env := attackDecayEnv(t, 0.006, n.decay)
			// 基频 + 2 次/3 次轻柔泛音，模拟清脆风铃质感
			val := math.Sin(2*math.Pi*n.freq*t) +
				0.28*math.Sin(2*math.Pi*n.freq*2.0*t)*math.Exp(-t*5.5) +
				0.10*math.Sin(2*math.Pi*n.freq*3.0*t)*math.Exp(-t*8.0)
			buf[i] += val * n.amp * env
		}
	}
	return softLimit(buf)
}

// synthZenBowl 空灵颂钵：温暖低频基音 + 微妙拍频泛音，长余韵舒缓放松（~1.50s）。
func synthZenBowl() []float64 {
	totalSamples := int(1.55 * wavSampleRate)
	buf := make([]float64, totalSamples)
	baseFreq := 396.0 // Solfeggio 放松基频
	for i := 0; i < totalSamples; i++ {
		t := float64(i) / wavSampleRate
		env := attackDecayEnv(t, 0.025, 1.9)
		shimmer := 0.85 + 0.15*math.Sin(2*math.Pi*3.2*t) // 轻柔拍频波动
		val := 0.55*math.Sin(2*math.Pi*baseFreq*t) +
			0.25*math.Sin(2*math.Pi*(baseFreq*2.003)*t)*math.Exp(-t*2.4) +
			0.14*math.Sin(2*math.Pi*(baseFreq*2.996)*t)*math.Exp(-t*3.8) +
			0.08*math.Sin(2*math.Pi*(baseFreq*1.5)*t)*math.Exp(-t*2.0)
		buf[i] = val * 0.65 * env * shimmer
	}
	return softLimit(buf)
}

// synthCrispPulse 轻快双音：A5 -> E6 干脆现代马林巴双敲，辨识度清晰（~0.75s）。
func synthCrispPulse() []float64 {
	type hit struct {
		start float64
		freq  float64
		amp   float64
		decay float64
	}
	hits := []hit{
		{start: 0.00, freq: 880.0, amp: 0.42, decay: 8.5},  // A5
		{start: 0.16, freq: 1318.5, amp: 0.45, decay: 6.2}, // E6
	}
	totalSamples := int(0.80 * wavSampleRate)
	buf := make([]float64, totalSamples)
	for _, h := range hits {
		startIdx := int(h.start * wavSampleRate)
		for i := startIdx; i < totalSamples; i++ {
			t := float64(i-startIdx) / wavSampleRate
			env := attackDecayEnv(t, 0.003, h.decay)
			val := math.Sin(2*math.Pi*h.freq*t) +
				0.22*math.Sin(2*math.Pi*h.freq*4.0*t)*math.Exp(-t*18.0)
			buf[i] += val * h.amp * env
		}
	}
	return softLimit(buf)
}

func attackDecayEnv(t, attackSec, decayRate float64) float64 {
	if t < 0 {
		return 0
	}
	att := 1.0
	if attackSec > 0 && t < attackSec {
		att = t / attackSec
	}
	return att * math.Exp(-t*decayRate)
}

func softLimit(buf []float64) []float64 {
	out := make([]float64, len(buf))
	for i, v := range buf {
		out[i] = math.Tanh(v)
	}
	return out
}

func encodePCM16WAV(samples []float64, gain float64) []byte {
	dataSize := len(samples) * wavChannels * (wavBitsPerSmp / 8)
	buf := make([]byte, 44+dataSize)

	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataSize))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16) // PCM fmt chunk size
	binary.LittleEndian.PutUint16(buf[20:22], 1)  // PCM format = 1
	binary.LittleEndian.PutUint16(buf[22:24], wavChannels)
	binary.LittleEndian.PutUint32(buf[24:28], wavSampleRate)
	byteRate := wavSampleRate * wavChannels * (wavBitsPerSmp / 8)
	binary.LittleEndian.PutUint32(buf[28:32], uint32(byteRate))
	blockAlign := wavChannels * (wavBitsPerSmp / 8)
	binary.LittleEndian.PutUint16(buf[32:34], uint16(blockAlign))
	binary.LittleEndian.PutUint16(buf[34:36], wavBitsPerSmp)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataSize))

	offset := 44
	for _, s := range samples {
		v := s * gain
		if v > 1.0 {
			v = 1.0
		} else if v < -1.0 {
			v = -1.0
		}
		pcm := int16(math.Round(v * 32767.0))
		binary.LittleEndian.PutUint16(buf[offset:offset+2], uint16(pcm))
		offset += 2
	}
	return buf
}

// AllowedAudioContentType 返回允许的本地自定义提示音 MIME 类型。
func AllowedAudioContentType(path string) (string, bool) {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(path))) {
	case ".wav":
		return "audio/wav", true
	case ".mp3":
		return "audio/mpeg", true
	case ".ogg":
		return "audio/ogg", true
	case ".m4a":
		return "audio/mp4", true
	default:
		return "", false
	}
}

// AllowedImageContentType 返回允许的本地锁屏背景图 MIME 类型。
func AllowedImageContentType(path string) (string, bool) {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(path))) {
	case ".png":
		return "image/png", true
	case ".jpg", ".jpeg":
		return "image/jpeg", true
	case ".webp":
		return "image/webp", true
	case ".bmp":
		return "image/bmp", true
	default:
		return "", false
	}
}
