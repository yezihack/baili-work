import { defineStore } from 'pinia'
import { computed, ref, shallowRef } from 'vue'

import {
  musicAudioProxyBase,
  musicPlay,
  musicLikeState,
  musicLikeSet,
  musicDLNADevices,
  musicDLNACast,
  musicDLNAControl,
  musicDLNASetVolume,
  musicDLNASeek,
  musicDLNAStatus,
  musicDLNADisconnect,
} from '@/api/backend'
import {
  MUSIC_REASON,
  type MusicTrack,
  type MusicLikeResult,
  type MusicDLNADevice,
  type MusicDLNAResult,
} from '@/types/music'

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

  // DLNA 投屏：音箱主动拉取本地转发端点，工作台只做遥控。
  const dlnaCasting = ref(false)
  const dlnaDevices = ref<MusicDLNADevice[]>([])
  const dlnaDeviceID = ref('')
  const dlnaDeviceName = ref('')
  const dlnaVolume = ref(50)
  const dlnaScanning = ref(false)
  const dlnaMessage = ref('')
  /** 音量拖动做防抖，避免每个 input 事件都发一次 SOAP */
  let dlnaVolumeTimer: ReturnType<typeof setTimeout> | null = null

  // 曲目红心：本地已红心的曲目标识集合，供所有红心按钮与「我喜欢的音乐」页共用。
  const likedIDs = ref<Set<string>>(new Set())
  /** 最近一次红心操作的提示文案（含云端同步失败时的降级说明） */
  const likeMessage = ref('')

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

  /** 把 Go 侧的投屏结果同步到界面状态；失败时返回 false 由调用方决定降级动作。 */
  function applyDLNA(result: MusicDLNAResult): boolean {
    if (!result || !result.ok) {
      dlnaMessage.value = result?.message || '投屏操作失败，请重试'
      return false
    }
    dlnaMessage.value = ''
    dlnaCasting.value = true
    if (result.device_id) dlnaDeviceID.value = result.device_id
    if (result.device_name) dlnaDeviceName.value = result.device_name
    if (typeof result.volume === 'number' && result.volume >= 0) {
      dlnaVolume.value = result.volume
      volume.value = Math.min(1, Math.max(0, result.volume / 100))
    }
    if (result.transport_state) {
      isPlaying.value = result.transport_state === 'PLAYING'
    }
    if (typeof result.position_sec === 'number') {
      currentTime.value = result.position_sec
    }
    return true
  }

  function attachAudio(el: HTMLAudioElement | null): void {
    audioEl.value = el
    if (el) el.volume = volume.value
  }

  function detachAudio(): void {
    audioEl.value = null
  }

  function setVolume(value: number): void {
    volume.value = Math.min(1, Math.max(0, value))
    if (dlnaCasting.value) {
      // 投屏时音量属于音箱，拖动只更新本地显示并防抖下发。
      dlnaVolume.value = Math.round(volume.value * 100)
      if (dlnaVolumeTimer) clearTimeout(dlnaVolumeTimer)
      dlnaVolumeTimer = setTimeout(() => {
        dlnaVolumeTimer = null
        void musicDLNASetVolume(dlnaVolume.value).then(applyDLNA)
      }, 250)
      return
    }
    if (audioEl.value) audioEl.value.volume = volume.value
  }

  function seek(seconds: number): void {
    const target = Math.min(Math.max(0, seconds), duration.value || 0)
    currentTime.value = target
    if (dlnaCasting.value) {
      void musicDLNASeek(Math.round(target)).then((res) => {
        if (applyDLNA(res)) currentTime.value = target
      })
      return
    }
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

      // 投屏中切歌/点队列：只把新曲目推给音箱，不恢复本地播放。
      if (dlnaCasting.value && dlnaDeviceID.value) {
        const cast = await musicDLNACast(dlnaDeviceID.value, track.id)
        if (applyDLNA(cast)) {
          audioEl.value?.pause()
          return
        }
        // 推送失败则退出投屏状态，让本次操作回落到本地播放。
        dlnaCasting.value = false
        dlnaDeviceID.value = ''
        dlnaDeviceName.value = ''
      }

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
    if (dlnaCasting.value) {
      const action = isPlaying.value ? 'pause' : 'play'
      void musicDLNAControl(action).then(applyDLNA)
      return
    }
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

  // ---------------------------------------------------------------------------
  // DLNA 投屏
  // ---------------------------------------------------------------------------

  /** 搜索局域网 DLNA 渲染设备（小爱音箱需在 App 内开启「DLNA 音乐播放」）。 */
  async function scanDLNADevices(): Promise<void> {
    dlnaScanning.value = true
    dlnaMessage.value = ''
    try {
      const res = await musicDLNADevices()
      dlnaDevices.value = res.devices || []
      if (res.reason !== MUSIC_REASON.OK) {
        dlnaMessage.value = res.message || '搜索设备失败'
      } else if (!dlnaDevices.value.length) {
        dlnaMessage.value = res.message || '没有搜到设备，请确认音箱已开启 DLNA 音乐播放'
      }
      if (dlnaDevices.value.length && !dlnaDevices.value.some((d) => d.id === dlnaDeviceID.value)) {
        dlnaDeviceID.value = dlnaDevices.value[0].id
      }
    } catch (err) {
      dlnaMessage.value = err instanceof Error ? err.message : '搜索设备失败'
    } finally {
      dlnaScanning.value = false
    }
  }

  /** 投屏当前曲目；成功后本地音频自动暂停，进度与歌词由音箱状态驱动。 */
  async function startCast(deviceID: string): Promise<void> {
    const track = currentTrack.value
    if (!track) {
      dlnaMessage.value = '请先选择一首曲目'
      return
    }
    dlnaScanning.value = true
    dlnaMessage.value = ''
    try {
      // 与本地播放共用播放地址前置校验，凭证失效时给出统一提示。
      const prepared = await musicPlay(track.id)
      if (prepared.reason !== MUSIC_REASON.OK) {
        dlnaMessage.value = prepared.message || '投屏失败，请重试'
        return
      }
      duration.value = (prepared.duration_ms || track.duration_ms || 0) / 1000
      const result = await musicDLNACast(deviceID, track.id)
      if (applyDLNA(result)) audioEl.value?.pause()
    } catch (err) {
      dlnaMessage.value = err instanceof Error ? err.message : '投屏失败，请重试'
    } finally {
      dlnaScanning.value = false
    }
  }

  /** 结束投屏并恢复本地播放。 */
  async function stopCast(): Promise<void> {
    if (dlnaVolumeTimer) {
      clearTimeout(dlnaVolumeTimer)
      dlnaVolumeTimer = null
    }
    try {
      const result = await musicDLNADisconnect()
      dlnaMessage.value = result.ok ? '' : result.message || '结束投屏失败'
    } catch (err) {
      dlnaMessage.value = err instanceof Error ? err.message : '结束投屏失败'
    }
    dlnaCasting.value = false
    dlnaDeviceID.value = ''
    dlnaDeviceName.value = ''
    const el = audioEl.value
    if (el && currentTrack.value) {
      try {
        await el.play()
      } catch {
        // 自动播放被浏览器拒绝时保持暂停，用户点播放键即可继续。
      }
    }
  }

  /** 播放器条定时调用：同步音箱上报的进度、播放状态与音量。 */
  async function syncDLNAStatus(): Promise<void> {
    if (!dlnaCasting.value) return
    try {
      const st = await musicDLNAStatus()
      if (!st.active) {
        dlnaCasting.value = false
        dlnaDeviceID.value = ''
        dlnaDeviceName.value = ''
        return
      }
      if (typeof st.position_sec === 'number') currentTime.value = st.position_sec
      if (st.transport_state) isPlaying.value = st.transport_state === 'PLAYING'
      if (typeof st.volume === 'number') {
        dlnaVolume.value = st.volume
        volume.value = Math.min(1, Math.max(0, st.volume / 100))
      }
    } catch {
      // 状态同步失败不影响正在进行的投屏。
    }
  }

  // ---------------------------------------------------------------------------
  // 曲目红心（本地为准，云端尽力同步）
  // ---------------------------------------------------------------------------

  /** 从本地库加载已红心曲目标识，供页面初始化所有红心按钮。 */
  async function loadLikedState(): Promise<void> {
    try {
      const res = await musicLikeState()
      if (res.reason === MUSIC_REASON.OK && Array.isArray(res.ids)) {
        likedIDs.value = new Set(res.ids)
      }
    } catch {
      // 红心状态读取失败不阻断播放；按钮退化为「未红心」，下次操作以服务端结果为准。
    }
  }

  function isLiked(trackID: string): boolean {
    return likedIDs.value.has(trackID)
  }

  /** 切换红心：先乐观更新本地集合，失败时回滚并由 message 给出提示。 */
  async function toggleLike(track: MusicTrack): Promise<void> {
    const id = track?.id
    if (!id) return
    const next = !likedIDs.value.has(id)
    const previous = likedIDs.value
    const optimistic = new Set(previous)
    if (next) optimistic.add(id)
    else optimistic.delete(id)
    likedIDs.value = optimistic
    likeMessage.value = ''
    try {
      const res: MusicLikeResult = await musicLikeSet(track, next)
      // 以服务端返回的最终状态为准修正本地集合
      const confirmed = new Set(likedIDs.value)
      if (res.liked) confirmed.add(id)
      else confirmed.delete(id)
      likedIDs.value = confirmed
      likeMessage.value = res.cloud_message || res.message || ''
    } catch {
      likedIDs.value = previous
      likeMessage.value = '红心操作失败，请稍后重试'
    }
  }

  /** 清空红心提示（供界面在展示后收起）。 */
  function clearLikeMessage(): void {
    likeMessage.value = ''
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
    // 曲目红心
    likedIDs,
    likeMessage,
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
    // 曲目红心
    loadLikedState,
    isLiked,
    toggleLike,
    clearLikeMessage,
    // DLNA 投屏
    dlnaCasting,
    dlnaDevices,
    dlnaDeviceID,
    dlnaDeviceName,
    dlnaVolume,
    dlnaScanning,
    dlnaMessage,
    scanDLNADevices,
    startCast,
    stopCast,
    syncDLNAStatus,
  }
})
