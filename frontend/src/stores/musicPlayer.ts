import { defineStore } from 'pinia'
import { computed, ref, shallowRef, watch } from 'vue'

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
  PLAY_MODE_ORDER,
  type MusicTrack,
  type MusicLikeResult,
  type MusicDLNADevice,
  type MusicDLNAResult,
  type PlayMode,
} from '@/types/music'
import { t } from '@/i18n'
import { pickNextIndexForMode } from '@/utils/musicAdvance'
import { insertAfterCurrent } from '@/utils/musicQueue'

/**
 * 播放器状态由前端单一持有，挂载在全局外壳中，切换选项卡不销毁、不中断。
 *
 * ticket 02 提供「点击曲目即播放」与最小会话历史（支撑上一首 / 下一首）；
 * ticket 03 在此基础上扩展本地播放队列（填充 / 拖拽排序 / 当前曲目标识）。
 * 从曲库点击单曲会插入「当前曲目之后」（当前曲目不在队列则追加末尾）并立即播放，
 * 使新曲目与后续队列顺序衔接，唱完自然续播。
 *
 * 播放队列是本地状态（见 GLOSSARY.md）：填充与排序只改这里的内存数组，
 * 不调用任何曲库写接口，因此不会影响账号云端的歌单。队列与当前播放进度会
 * 在本地落盘，应用重启后恢复；音乐凭证与投屏会话不随快照持久化。
 */
export const useMusicPlayerStore = defineStore('musicPlayer', () => {
  // 本地记忆的偏好设置（播放模式与音量）：读写失败一律静默降级，不影响播放。
  const STORAGE_PLAY_MODE = 'bailiwork.music.play-mode'
  const STORAGE_VOLUME = 'bailiwork.music.volume'
  /** 播放条常驻锁定：锁定后无论有无曲目都展开，未锁定时按有无曲目自动收缩。 */
  const STORAGE_BAR_LOCKED = 'bailiwork.music.bar-locked'
  /** 播放器条显示开关：隐藏时只收起界面，音频元素保持挂载不中断播放。 */
  const STORAGE_BAR_VISIBLE = 'bailiwork.music.bar-visible'
  /** 播放快照：重启后恢复队列、当前曲目、进度与播放状态（纯本地，不随凭证同步）。 */
  const STORAGE_PLAYBACK = 'bailiwork.music.playback'

  interface PlaybackSnapshot {
    queue: MusicTrack[]
    sessionTracks: MusicTrack[]
    currentTrack: MusicTrack | null
    currentTime: number
    duration: number
    isPlaying: boolean
    shuffleHistory: string[]
  }

  /** 反序列化时对字段做归一，避免旧快照或手工篡改的本地数据污染 store。 */
  function normalizeTrack(value: unknown): MusicTrack | null {
    if (!value || typeof value !== 'object') return null
    const t = value as Partial<MusicTrack>
    if (typeof t.id !== 'string' || !t.id) return null
    return {
      id: t.id,
      title: typeof t.title === 'string' ? t.title : '',
      artist: typeof t.artist === 'string' ? t.artist : '',
      album: typeof t.album === 'string' ? t.album : '',
      cover_url: typeof t.cover_url === 'string' ? t.cover_url : '',
      duration_ms:
        typeof t.duration_ms === 'number' && Number.isFinite(t.duration_ms) ? t.duration_ms : 0,
    }
  }

  function loadPlayback(): PlaybackSnapshot | null {
    try {
      const raw = localStorage.getItem(STORAGE_PLAYBACK)
      if (!raw) return null
      const parsed = JSON.parse(raw) as Partial<PlaybackSnapshot>
      const tracks = (value: unknown): MusicTrack[] =>
        Array.isArray(value)
          ? value
              .map(normalizeTrack)
              .filter((t): t is MusicTrack => t !== null)
          : []
      const nonNegative = (value: unknown): number =>
        typeof value === 'number' && Number.isFinite(value) && value >= 0 ? value : 0
      return {
        queue: tracks(parsed.queue),
        // 旧快照可能没有 sessionTracks，用队列兜底保证上一首/下一首可用。
        sessionTracks: tracks(parsed.sessionTracks ?? parsed.queue),
        currentTrack: normalizeTrack(parsed.currentTrack),
        currentTime: nonNegative(parsed.currentTime),
        duration: nonNegative(parsed.duration),
        isPlaying: parsed.isPlaying === true,
        shuffleHistory: Array.isArray(parsed.shuffleHistory)
          ? parsed.shuffleHistory.filter((s): s is string => typeof s === 'string')
          : [],
      }
    } catch {
      return null
    }
  }

  const restored = loadPlayback()

  function loadPlayMode(): PlayMode {
    try {
      const raw = localStorage.getItem(STORAGE_PLAY_MODE)
      if (raw && (PLAY_MODE_ORDER as string[]).includes(raw)) return raw as PlayMode
    } catch {
      // 隐私模式 / 本地存储被禁用时退回默认值
    }
    return 'sequence'
  }

  function loadVolume(): number {
    try {
      const raw = localStorage.getItem(STORAGE_VOLUME)
      if (raw !== null) {
        const value = Number(raw)
        if (Number.isFinite(value) && value >= 0 && value <= 1) return value
      }
    } catch {
      // 同上
    }
    return 0.8
  }

  /** 读取播放条锁定偏好；本地存储不可用时退回自动收缩。 */
  function loadBarLocked(): boolean {
    try {
      return localStorage.getItem(STORAGE_BAR_LOCKED) === '1'
    } catch {
      // 隐私模式 / 本地存储被禁用时退回默认值
    }
    return false
  }

  /** 读取播放器条显示偏好；本地存储不可用时默认显示。 */
  function loadBarVisible(): boolean {
    try {
      return localStorage.getItem(STORAGE_BAR_VISIBLE) !== '0'
    } catch {
      // 隐私模式 / 本地存储被禁用时退回默认值
    }
    return true
  }

  const currentTrack = ref<MusicTrack | null>(restored?.currentTrack ?? null)
  /** 启动时是否自动续播；真正的 isPlaying 由 <audio> 的 play/pause 事件驱动。 */
  const shouldResumeOnStart = restored?.isPlaying === true
  const isPlaying = ref(false)
  /** 当前播放位置，单位秒 */
  const currentTime = ref(restored?.currentTime ?? 0)
  /** 曲目总时长，单位秒 */
  const duration = ref(restored?.duration ?? 0)
  /** 音量：从本地存储恢复上次设置 */
  const volume = ref(loadVolume())
  /** 播放模式（顺序 / 循环 / 随机 / 单曲循环），从本地存储恢复，决定播完后的推进方式 */
  const playMode = ref<PlayMode>(loadPlayMode())
  /** 播放条常驻锁定：未锁定时按有无曲目自动收缩，锁定后始终展开 */
  const barLocked = ref(loadBarLocked())
  /** 播放器条是否显示：隐藏仅作用于界面，audio 元素仍挂载不中断播放 */
  const barVisible = ref(loadBarVisible())
  /** 随机模式下已听曲目的历史栈，用于「上一首」回到真正听过的位置 */
  const shuffleHistory = ref<string[]>(restored?.shuffleHistory ?? [])
  const proxyBase = ref('')
  const loading = ref(false)
  /** 最近一次失败的原因码与可理解文案（由 Go 绑定边界给出） */
  const reason = ref('')
  const message = ref('')
  /** 已点播曲目，仅用于上一首 / 下一首定位，不等同于播放队列；随快照恢复 */
  const sessionTracks = ref<MusicTrack[]>(restored?.sessionTracks ?? restored?.queue ?? [])
  /** 播放队列（本地状态，重启后恢复），顺序由用户拖拽决定，不影响云端歌单 */
  const queue = ref<MusicTrack[]>(restored?.queue ?? [])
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
  const hasPrev = computed(() => {
    // 随机模式的「上一首」回到历史栈里真正听过的曲目，而不是队列里的前一首。
    if (playMode.value === 'shuffle') return shuffleHistory.value.length > 0
    return currentIndex.value > 0
  })
  const hasNext = computed(() => {
    const total = sessionTracks.value.length
    if (!total) return false
    if (playMode.value === 'shuffle') return total > 1
    // 循环播放到队尾仍有下一首（回到第一首）；顺序 / 单曲循环手动切歌按序前进。
    if (playMode.value === 'repeat-all') return true
    return currentIndex.value >= 0 && currentIndex.value < total - 1
  })

  /** 把 Go 侧的投屏结果同步到界面状态；失败时返回 false 由调用方决定降级动作。 */
  function applyDLNA(result: MusicDLNAResult): boolean {
    if (!result || !result.ok) {
      dlnaMessage.value = result?.message || t('music.player.dlnaOpFailed')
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
    // 手动拖动进度是明确的用户意图，立即落盘而不是等节流窗口。
    persistPlayback()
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

  /** play() 的可选参数：恢复播放时指定起始进度，或只就绪不自动播放。 */
  interface PlayOptions {
    startTime?: number
    autoPlay?: boolean
  }

  /** 元数据就绪后再定位，否则 <audio> 会忽略 currentTime 赋值；超时则放弃以免卡住。 */
  async function seekAfterMetadata(el: HTMLAudioElement, seconds: number): Promise<void> {
    if (el.readyState < 1) {
      await new Promise<void>((resolve) => {
        let settled = false
        const done = () => {
          if (settled) return
          settled = true
          el.removeEventListener('loadedmetadata', done)
          resolve()
        }
        el.addEventListener('loadedmetadata', done)
        setTimeout(done, 2500)
      })
    }
    const total = Number.isFinite(el.duration) && el.duration > 0 ? el.duration : duration.value
    // 留一点余量，避免恰好定位到结尾触发 ended。
    const target = total > 0 ? Math.min(seconds, Math.max(0, total - 0.25)) : seconds
    try {
      el.currentTime = target
    } catch {
      // 个别内核在元数据未就绪时会拒绝 seek，保留 store 里的进度即可。
    }
    currentTime.value = target
  }

  /**
   * 点击曲目即播放：先解析播放地址，再把 <audio> 指向本地转发端点。
   * @returns 是否成功开始播放（或已就绪等待用户点播放键）；失败时已写入 reason/message。
   *          自动推进流程据此跳过不可播放的曲目，避免弹一次错误就卡住。
   */
  async function play(track: MusicTrack, options: PlayOptions = {}): Promise<boolean> {
    loading.value = true
    reason.value = ''
    message.value = ''
    try {
      const result = await musicPlay(track.id)
      if (result.reason !== MUSIC_REASON.OK) {
        reason.value = result.reason
        message.value = result.message || t('music.player.playFailed')
        return false
      }
      let base = proxyBase.value
      if (!base) {
        base = await musicAudioProxyBase()
        proxyBase.value = base
      }
      if (!base) {
        reason.value = MUSIC_REASON.UNAVAILABLE
        message.value = t('music.player.proxyNotReady')
        return false
      }
      // 点击曲目入队：必须在切换 currentTrack 之前锁定当前曲目 id，
      // 否则「当前曲目在队列中的位置」会算成新曲目自身、插不进正确位置。
      // queue 与 sessionTracks 同步插入，避免队列显示顺序与上一首/下一首打架。
      // 已在队列中的曲目（playAll / advance / 队列点选 / 续播）不会被重复插入。
      const leavingID = currentTrack.value?.id
      queue.value = insertAfterCurrent(queue.value, track, leavingID)
      sessionTracks.value = insertAfterCurrent(sessionTracks.value, track, leavingID)
      currentTrack.value = track
      duration.value = (result.duration_ms || track.duration_ms || 0) / 1000
      const startAt = Math.max(0, options.startTime ?? 0)
      currentTime.value = startAt

      // 投屏中切歌/点队列：只把新曲目推给音箱，不恢复本地播放。
      if (dlnaCasting.value && dlnaDeviceID.value) {
        const cast = await musicDLNACast(dlnaDeviceID.value, track.id)
        if (applyDLNA(cast)) {
          audioEl.value?.pause()
          return true
        }
        // 推送失败则退出投屏状态，让本次操作回落到本地播放。
        dlnaCasting.value = false
        dlnaDeviceID.value = ''
        dlnaDeviceName.value = ''
      }

      const el = audioEl.value
      if (!el) {
        reason.value = MUSIC_REASON.UNAVAILABLE
        message.value = t('music.player.audioNotReady')
        return false
      }
      el.src = `${base}/stream/${encodeURIComponent(track.id)}`
      el.load()
      // 恢复上次进度：必须等元数据就绪后再 seek，否则赋值无效。
      if (startAt > 0) await seekAfterMetadata(el, startAt)
      if (options.autoPlay === false) {
        isPlaying.value = false
        return true
      }
      try {
        await el.play()
        isPlaying.value = true
      } catch {
        // 自动播放被拒时保留就绪状态，用户点一下播放按钮即可开始。
        isPlaying.value = false
        message.value = t('music.player.readyClickPlay')
      }
      return true
    } catch (err) {
      reason.value = MUSIC_REASON.UNAVAILABLE
      message.value = err instanceof Error ? err.message : t('music.player.playFailed')
      return false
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
        message.value = t('music.player.playRetry')
      }
    } else {
      el.pause()
    }
  }

  /**
   * 选出下一首要播的曲目索引。推进规则抽成纯函数便于单测：
   * - 随机：队列内随机挑一首，尽量避开当前曲目；
   * - 循环：按会话顺序前进，到队尾回到第一首；
   * - 顺序 / 单曲循环：按会话顺序前进，到队尾返回 -1 表示停止（单曲循环的重播另在 onEnded 处理）。
   */
  function pickNextIndex(): number {
    return pickNextIndexForMode(playMode.value, currentIndex.value, sessionTracks.value.length)
  }

  /** 记一次「离开的曲目」历史，供随机模式的上一首回退。 */
  function rememberForShuffle(trackID: string | undefined): void {
    if (playMode.value === 'shuffle' && trackID) {
      shuffleHistory.value.push(trackID)
    }
  }

  /** 随机模式下从尚未尝试过的曲目中挑一首；全部试过则返回 -1。 */
  function pickUntriedRandomIndex(tried: Set<number>): number {
    const total = sessionTracks.value.length
    const candidates: number[] = []
    for (let i = 0; i < total; i++) {
      if (!tried.has(i)) candidates.push(i)
    }
    if (!candidates.length) return -1
    return candidates[Math.floor(Math.random() * candidates.length)]
  }

  /**
   * 选出跳过不可播放曲目后的下一个候选位置。
   * 循环模式可回绕到队首；顺序 / 单曲循环到队尾即停止，不回绕。
   */
  function pickUntriedSequentialIndex(from: number, tried: Set<number>, wrap: boolean): number {
    const total = sessionTracks.value.length
    if (tried.size >= total) return -1
    const rule: PlayMode = wrap ? 'repeat-all' : 'sequence'
    let index = pickNextIndexForMode(rule, from, total)
    while (index >= 0 && tried.has(index)) {
      index = pickNextIndexForMode(rule, index, total)
    }
    return index
  }

  /**
   * 前进到下一首。自动推进（播完切歌 / 点下一首）遇到「暂时无法播放」的曲目时
   * 自动跳过并继续尝试后续曲目，避免弹一次错误就卡住。用户手动点选具体曲目
   * 不走这里，仍会给出单曲错误提示。
   *
   * 顺序模式播到队尾时 pickNextIndex 返回 -1：这是正常结束，保留队列与当前曲目、
   * 不弹「都无法播放」的误导提示（用户可在播放器条点播放重听）。
   */
  async function advance(): Promise<void> {
    const list = sessionTracks.value
    const total = list.length
    if (!total) return

    // 「离开的曲目」必须在 play() 改变 currentTrack 之前确定。
    const leavingID = currentTrack.value?.id
    const tried = new Set<number>()
    let index = pickNextIndex()

    if (index < 0) {
      reason.value = ''
      message.value = ''
      return
    }

    for (let attempt = 0; attempt < total; attempt++) {
      if (index < 0 || index >= total || tried.has(index)) break
      tried.add(index)
      const track = list[index]
      const ok = await play(track)
      if (ok) {
        // 随机模式记录真正听过的上一首，供「上一首」回退。
        rememberForShuffle(leavingID)
        return
      }
      // 该曲目不可播放：清掉单曲错误提示，按当前模式继续挑下一首。
      reason.value = ''
      message.value = ''
      index =
        playMode.value === 'shuffle'
          ? pickUntriedRandomIndex(tried)
          : pickUntriedSequentialIndex(index, tried, playMode.value === 'repeat-all')
    }
    if (tried.size) message.value = t('music.player.allQueueFailed')
  }

  function next(): void {
    void advance()
  }

  function prev(): void {
    // 随机模式：优先回到历史栈里真正听过的上一首。
    if (playMode.value === 'shuffle' && shuffleHistory.value.length) {
      const previousID = shuffleHistory.value.pop() as string
      const target = sessionTracks.value.find((t) => t.id === previousID)
      if (target) {
        void play(target)
        return
      }
    }
    const index = currentIndex.value - 1
    if (index >= 0) void play(sessionTracks.value[index])
  }

  function onTimeUpdate(seconds: number): void {
    currentTime.value = seconds
    schedulePersist()
  }

  function onLoadedMetadata(seconds: number): void {
    if (seconds > 0) duration.value = seconds
  }

  async function onEnded(): Promise<void> {
    isPlaying.value = false
    currentTime.value = 0
    // 单曲循环：先尝试从头重播当前曲目；若此刻已不可播，降级为正常推进跳过。
    if (playMode.value === 'repeat-one' && currentTrack.value) {
      const ok = await play(currentTrack.value)
      if (ok) return
    }
    // 顺序：下一首，队尾停止；循环：队尾回到第一首；随机：随机挑一首。
    // 均自动跳过不可播放曲目（单曲循环降级也走这里）。
    await advance()
  }

  function setPlaying(value: boolean): void {
    isPlaying.value = value
  }

  // ---------------------------------------------------------------------------
  // 播放模式与偏好记忆
  // ---------------------------------------------------------------------------

  /** 循环切换播放模式（状态栏与播放页的按钮共用）。 */
  function cyclePlayMode(): void {
    const index = PLAY_MODE_ORDER.indexOf(playMode.value)
    playMode.value = PLAY_MODE_ORDER[(index + 1) % PLAY_MODE_ORDER.length]
    shuffleHistory.value = []
    message.value = ''
  }

  /** 切换播放条常驻锁定；供展开态锁按钮与收缩态把手共用。 */
  function toggleBarLock(): void {
    barLocked.value = !barLocked.value
  }

  /** 切换播放器条显示 / 隐藏；状态栏开关与未来其它入口共用。 */
  function toggleBarVisibility(): void {
    barVisible.value = !barVisible.value
  }

  // 偏好写入本地存储：失败静默，避免隐私模式或配额耗尽时影响播放。
  watch(playMode, (mode) => {
    try {
      localStorage.setItem(STORAGE_PLAY_MODE, mode)
    } catch {
      // 忽略本地存储不可用的情况
    }
  })
  watch(volume, (value) => {
    try {
      localStorage.setItem(STORAGE_VOLUME, String(value))
    } catch {
      // 同上
    }
  })
  watch(barLocked, (locked) => {
    try {
      localStorage.setItem(STORAGE_BAR_LOCKED, locked ? '1' : '0')
    } catch {
      // 同上
    }
  })
  watch(barVisible, (visible) => {
    try {
      localStorage.setItem(STORAGE_BAR_VISIBLE, visible ? '1' : '0')
    } catch {
      // 同上
    }
  })

  // ---------------------------------------------------------------------------
  // 播放快照：队列 / 当前曲目 / 进度重启后恢复，纯本地不随凭证同步
  // ---------------------------------------------------------------------------

  let persistTimer: ReturnType<typeof setTimeout> | null = null

  function persistPlayback(): void {
    if (persistTimer) {
      clearTimeout(persistTimer)
      persistTimer = null
    }
    try {
      const snapshot: PlaybackSnapshot = {
        queue: queue.value,
        sessionTracks: sessionTracks.value,
        currentTrack: currentTrack.value,
        currentTime: currentTime.value,
        duration: duration.value,
        isPlaying: isPlaying.value,
        shuffleHistory: shuffleHistory.value,
      }
      localStorage.setItem(STORAGE_PLAYBACK, JSON.stringify(snapshot))
    } catch {
      // 隐私模式 / 配额耗尽时静默降级，播放本身不受影响。
    }
  }

  /** timeupdate 每几百毫秒触发一次，节流到 3 秒写一次，避免频繁写本地存储。 */
  function schedulePersist(): void {
    if (persistTimer) return
    persistTimer = setTimeout(() => {
      persistTimer = null
      persistPlayback()
    }, 3000)
  }

  /** 退出或页面隐藏时立即落盘，把重启后的进度回退压到最小。 */
  function flushPlayback(): void {
    persistPlayback()
  }

  watch([queue, sessionTracks, currentTrack, shuffleHistory], persistPlayback, { deep: true })
  watch(isPlaying, persistPlayback)

  /**
   * 应用启动后恢复上次播放：重建音频地址并跳到退出时的进度。
   * 由 PlayerBar 在 attachAudio 之后调用；重启后 Go 侧投屏会话已消失，统一回到本地播放。
   * 解析失败（未登录 / 凭证失效 / 音频服务未就绪）时保留已恢复的曲目与队列，
   * 让用户点播放键再试，而不是把队列清空或弹出刺耳的错误。
   */
  async function restorePlayback(): Promise<void> {
    const track = currentTrack.value
    if (!track || !audioEl.value) return
    dlnaCasting.value = false
    dlnaDeviceID.value = ''
    dlnaDeviceName.value = ''
    const resumeAt = currentTime.value
    const shouldResume = shouldResumeOnStart
    const ok = await play(track, { startTime: resumeAt, autoPlay: shouldResume })
    if (!ok) {
      reason.value = ''
      message.value = t('music.player.restoredQueueReconnect')
      return
    }
    if (!shouldResume && resumeAt > 0) message.value = t('music.player.restoredPositionResume')
  }

  // ---------------------------------------------------------------------------
  // 播放队列（本地状态，重启后恢复）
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
        dlnaMessage.value = res.message || t('music.player.dlnaScanFailed')
      } else if (!dlnaDevices.value.length) {
        dlnaMessage.value = res.message || t('music.player.dlnaNoDevices')
      }
      if (dlnaDevices.value.length && !dlnaDevices.value.some((d) => d.id === dlnaDeviceID.value)) {
        dlnaDeviceID.value = dlnaDevices.value[0].id
      }
    } catch (err) {
      dlnaMessage.value = err instanceof Error ? err.message : t('music.player.dlnaScanFailed')
    } finally {
      dlnaScanning.value = false
    }
  }

  /** 投屏当前曲目；成功后本地音频自动暂停，进度与歌词由音箱状态驱动。 */
  async function startCast(deviceID: string): Promise<void> {
    const track = currentTrack.value
    if (!track) {
      dlnaMessage.value = t('music.player.dlnaSelectTrackFirst')
      return
    }
    dlnaScanning.value = true
    dlnaMessage.value = ''
    try {
      // 与本地播放共用播放地址前置校验，凭证失效时给出统一提示。
      const prepared = await musicPlay(track.id)
      if (prepared.reason !== MUSIC_REASON.OK) {
        dlnaMessage.value = prepared.message || t('music.player.dlnaCastFailed')
        return
      }
      duration.value = (prepared.duration_ms || track.duration_ms || 0) / 1000
      const result = await musicDLNACast(deviceID, track.id)
      if (applyDLNA(result)) audioEl.value?.pause()
    } catch (err) {
      dlnaMessage.value = err instanceof Error ? err.message : t('music.player.dlnaCastFailed')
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
      dlnaMessage.value = result.ok ? '' : result.message || t('music.player.dlnaStopFailed')
    } catch (err) {
      dlnaMessage.value = err instanceof Error ? err.message : t('music.player.dlnaStopFailed')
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
      likeMessage.value = t('music.player.likeFailed')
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
    playMode,
    barLocked,
    barVisible,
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
    // 播放模式与偏好记忆
    cyclePlayMode,
    toggleBarLock,
    toggleBarVisibility,
    // 播放快照：启动恢复与退出落盘
    restorePlayback,
    flushPlayback,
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
