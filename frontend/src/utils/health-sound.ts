/**
 * 浏览器端 Web Audio API 提示音合成器（用于浏览器预览模式或桌面音频回退）。
 * 与 Go 侧 internal/health/sound.go 保持相同的 3 款音色配方：
 *   - chime: 清泉风铃（C5 -> E5 -> G5 -> C6 大三和弦分解）
 *   - zen:   空灵颂钵（396Hz 泛音颂钵）
 *   - pulse: 轻快双音（A5 -> E6 马林巴双音）
 */
import type { HealthSoundPresetId } from '@/types/health'

let sharedAudioCtx: AudioContext | null = null

function getAudioContext(): AudioContext | null {
  if (typeof window === 'undefined') return null
  const Ctor = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (!Ctor) return null
  if (!sharedAudioCtx || sharedAudioCtx.state === 'closed') {
    sharedAudioCtx = new Ctor()
  }
  if (sharedAudioCtx.state === 'suspended') {
    void sharedAudioCtx.resume().catch(() => {})
  }
  return sharedAudioCtx
}

export function playWebAudioPreset(preset: HealthSoundPresetId, volume = 80): void {
  const gainScale = Math.max(0, Math.min(100, Number(volume) || 0)) / 100
  if (gainScale <= 0) return
  const ctx = getAudioContext()
  if (!ctx) return

  const now = ctx.currentTime + 0.01

  if (preset === 'zen') {
    const freqs = [396, 793.2, 1186.4]
    const amps = [0.28, 0.12, 0.06]
    freqs.forEach((f, idx) => {
      const osc = ctx.createOscillator()
      const gain = ctx.createGain()
      osc.type = 'sine'
      osc.frequency.setValueAtTime(f, now)
      gain.gain.setValueAtTime(0.0001, now)
      gain.gain.linearRampToValueAtTime(amps[idx] * gainScale, now + 0.03)
      gain.gain.exponentialRampToValueAtTime(0.0001, now + 1.45)
      osc.connect(gain)
      gain.connect(ctx.destination)
      osc.start(now)
      osc.stop(now + 1.5)
    })
    return
  }

  if (preset === 'pulse') {
    const hits = [
      { offset: 0, freq: 880, dur: 0.24 },
      { offset: 0.16, freq: 1318.5, dur: 0.42 },
    ]
    for (const h of hits) {
      const osc = ctx.createOscillator()
      const gain = ctx.createGain()
      osc.type = 'triangle'
      osc.frequency.setValueAtTime(h.freq, now + h.offset)
      gain.gain.setValueAtTime(0.0001, now + h.offset)
      gain.gain.linearRampToValueAtTime(0.28 * gainScale, now + h.offset + 0.005)
      gain.gain.exponentialRampToValueAtTime(0.0001, now + h.offset + h.dur)
      osc.connect(gain)
      gain.connect(ctx.destination)
      osc.start(now + h.offset)
      osc.stop(now + h.offset + h.dur + 0.05)
    }
    return
  }

  // 默认：chime 清泉风铃
  const notes = [
    { offset: 0.0, freq: 523.25 },
    { offset: 0.13, freq: 659.25 },
    { offset: 0.26, freq: 783.99 },
    { offset: 0.4, freq: 1046.5 },
  ]
  for (const n of notes) {
    const osc = ctx.createOscillator()
    const gain = ctx.createGain()
    osc.type = 'sine'
    osc.frequency.setValueAtTime(n.freq, now + n.offset)
    gain.gain.setValueAtTime(0.0001, now + n.offset)
    gain.gain.linearRampToValueAtTime(0.22 * gainScale, now + n.offset + 0.008)
    gain.gain.exponentialRampToValueAtTime(0.0001, now + n.offset + 0.72)
    osc.connect(gain)
    gain.connect(ctx.destination)
    osc.start(now + n.offset)
    osc.stop(now + n.offset + 0.78)
  }
}
