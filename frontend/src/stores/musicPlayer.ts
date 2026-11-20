import { defineStore } from 'pinia'
import { computed, ref, shallowRef } from 'vue'

import { musicAudioProxyBase, musicPlay } from '@/api/backend'
import { MUSIC_REASON, type MusicTrack } from '@/types/music'

/**
 * 播放器状态由前端单一持有，挂载在全局外壳中，切换选项卡不销毁、不中断。
 *
 * 本 ticket 只提供「点击曲目即播放」与最小会话历史（支撑上一首 / 下一首）。
 * 播放队列的填充与拖拽排序属于后续 ticket，不在本 store 内提前实现。
 */
export const useMusicPlayerStore = defineStore('musicPlayer', () => {
  const currentTrack = ref<MusicTrack | null>(null)
  const isPlaying = ref(false)
  /** 当前播放位置，单位秒 */
  const currentTime = ref(0)
  /** 曲目总时长，单位秒 */
  const duration = ref(0)
  const volume = ref(0.8)
  const proxyBase = ref('')
  const loading = ref(false)
  /** 最近一次失败的原因码与可理解文案（由 Go 绑定边界给出） */
  const reason = ref('')
  const message = ref('')
  /** 本会话已点播曲目，仅用于上一首 / 下一首定位，不等同于播放队列 */
  const sessionTracks = ref<MusicTrack[]>([])
  /** 由全局播放器条挂载的真实 <audio> 元素 */
  const audioEl = shallowRef<HTMLAudioElement | null>(null)

  const hasTrack = computed(() => currentTrack.value !== null)
  const coverURL = computed(() => currentTrack.value?.cover_url || '')
  const currentIndex = computed(() => {
    const id = currentTrack.value?.id
    return id ? sessionTracks.value.findIndex((t) => t.id === id) : -1
  })
  const hasPrev = computed(() => currentIndex.value > 0)
  const hasNext = computed(
    () => currentIndex.value >= 0 && currentIndex.value < sessionTracks.value.length - 1,
  )

  function attachAudio(el: HTMLAudioElement | null): void {
    audioEl.value = el
    if (el) el.volume = volume.value
  }

  function detachAudio(): void {
    audioEl.value = null
  }

  function setVolume(value: number): void {
    volume.value = Math.min(1, Math.max(0, value))
    if (audioEl.value) audioEl.value.volume = volume.value
  }

  function seek(seconds: number): void {
    const target = Math.min(Math.max(0, seconds), duration.value || 0)
    currentTime.value = target
    if (audioEl.value && Number.isFinite(audioEl.value.duration)) {
      audioEl.value.currentTime = target
    }
  }

  /** 点击曲目即播放：先解析播放地址，再把 <audio> 指向本地转发端点。 */
  async function play(track: MusicTrack): Promise<void> {
    loading.value = true
    reason.value = ''
    message.value = ''
    try {
      const result = await musicPlay(track.id)
      if (result.reason !== MUSIC_REASON.OK) {
        reason.value = result.reason
        message.value = result.message || '播放失败，请稍后重试'
        return
      }
      let base = proxyBase.value
      if (!base) {
        base = await musicAudioProxyBase()
        proxyBase.value = base
      }
      if (!base) {
        reason.value = MUSIC_REASON.UNAVAILABLE
        message.value = '音频转发服务未就绪，请重启工作台后重试'
        return
      }
      if (!sessionTracks.value.some((t) => t.id === track.id)) {
        sessionTracks.value.push(track)
      }
      currentTrack.value = track
      duration.value = (result.duration_ms || track.duration_ms || 0) / 1000
      currentTime.value = 0

      const el = audioEl.value
      if (!el) {
        reason.value = MUSIC_REASON.UNAVAILABLE
        message.value = '播放器尚未就绪，请稍后重试'
        return
      }
      el.src = `${base}/stream/${encodeURIComponent(track.id)}`
      el.load()
      try {
        await el.play()
        isPlaying.value = true
      } catch {
        // 自动播放被拒时保留就绪状态，用户点一下播放按钮即可开始。
        isPlaying.value = false
        message.value = '播放已就绪，请点击播放按钮开始'
      }
    } catch (err) {
      reason.value = MUSIC_REASON.UNAVAILABLE
      message.value = err instanceof Error ? err.message : '播放失败，请稍后重试'
    } finally {
      loading.value = false
    }
  }

  async function togglePlay(): Promise<void> {
    const el = audioEl.value
    if (!el || !currentTrack.value) return
    if (el.paused) {
      try {
        await el.play()
        message.value = ''
      } catch {
        message.value = '播放失败，请重试'
      }
    } else {
      el.pause()
    }
  }

  function step(delta: number): void {
    const target = sessionTracks.value[currentIndex.value + delta]
    if (target) void play(target)
  }

  function next(): void {
    step(1)
  }

  function prev(): void {
    step(-1)
  }

  function onTimeUpdate(seconds: number): void {
    currentTime.value = seconds
  }

  function onLoadedMetadata(seconds: number): void {
    if (seconds > 0) duration.value = seconds
  }

  function onEnded(): void {
    isPlaying.value = false
    currentTime.value = 0
  }

  function setPlaying(value: boolean): void {
    isPlaying.value = value
  }

  return {
    currentTrack,
    isPlaying,
    currentTime,
    duration,
    volume,
    proxyBase,
    loading,
    reason,
    message,
    sessionTracks,
    hasTrack,
    hasPrev,
    hasNext,
    coverURL,
    attachAudio,
    detachAudio,
    setVolume,
    seek,
    play,
    togglePlay,
    next,
    prev,
    onTimeUpdate,
    onLoadedMetadata,
    onEnded,
    setPlaying,
  }
})
