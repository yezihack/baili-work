import { defineStore } from 'pinia'
import { computed, ref, shallowRef } from 'vue'

import { musicAudioProxyBase, musicPlay } from '@/api/backend'
import { MUSIC_REASON, type MusicTrack } from '@/types/music'

/**
 * 播放器状态由前端单一持有，挂载在全局外壳中，切换选项卡不销毁、不中断。
 *
 * ticket 02 提供「点击曲目即播放」与最小会话历史（支撑上一首 / 下一首）；
 * ticket 03 在此基础上扩展本地播放队列（填充 / 拖拽排序 / 当前曲目标识）。
 *
 * 播放队列是本地会话状态（见 GLOSSARY.md）：填充与排序只改这里的内存数组，
 * 不调用任何曲库写接口，因此不会影响账号云端的歌单。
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
  /** ticket 03：播放队列（本地会话状态），顺序由用户拖拽决定，不影响云端歌单 */
  const queue = ref<MusicTrack[]>([])
  /** 由全局播放器条挂载的真实 <audio> 元素 */
  const audioEl = shallowRef<HTMLAudioElement | null>(null)

  const hasTrack = computed(() => currentTrack.value !== null)
  const coverURL = computed(() => currentTrack.value?.cover_url || '')
  const currentIndex = computed(() => {
    const id = currentTrack.value?.id
    return id ? sessionTracks.value.findIndex((t) => t.id === id) : -1
  })
  /** ticket 03：当前曲目在播放队列中的位置，-1 表示不在队列内 */
  const currentQueueIndex = computed(() => {
    const id = currentTrack.value?.id
    return id ? queue.value.findIndex((t) => t.id === id) : -1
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

  /** 跳到相邻曲目并播放（上一首 / 下一首的共用实现）。 */
  function skip(delta: number): void {
    const target = sessionTracks.value[currentIndex.value + delta]
    if (target) void play(target)
  }

  function next(): void {
    skip(1)
  }

  function prev(): void {
    skip(-1)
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

  // ---------------------------------------------------------------------------
  // ticket 03：播放队列（本地会话状态）
  // ---------------------------------------------------------------------------

  /** 用整张歌单的曲目填充队列并播放第一首；只改内存，不回写云端歌单。 */
  async function playAll(tracks: MusicTrack[]): Promise<void> {
    const list = (tracks || []).filter((t) => t && t.id)
    if (!list.length) return
    queue.value = [...list]
    // 与 ticket 02 的上一首 / 下一首定位保持一致，避免两套顺序打架。
    sessionTracks.value = [...list]
    await play(list[0])
  }

  /** 拖拽排序：只调整本地队列顺序，当前正在播放的曲目不变。 */
  function reorderQueue(from: number, to: number): void {
    const list = [...queue.value]
    if (from < 0 || from >= list.length || to < 0 || to >= list.length || from === to) return
    const [moved] = list.splice(from, 1)
    list.splice(to, 0, moved)
    queue.value = list
    sessionTracks.value = [...list]
  }

  /** 播放队列里指定位置的曲目。 */
  async function playQueueIndex(index: number): Promise<void> {
    const track = queue.value[index]
    if (track) await play(track)
  }

  /** 清空队列（不中断当前播放）。 */
  function clearQueue(): void {
    queue.value = []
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
    queue,
    hasTrack,
    hasPrev,
    hasNext,
    currentQueueIndex,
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
    playAll,
    reorderQueue,
    playQueueIndex,
    clearQueue,
  }
})
