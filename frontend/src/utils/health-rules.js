/**
 * 健康管理模块纯规则与格式化函数。
 *
 * 与 internal/health/model.go 保持严格一致（内建 3 款提示音与媒体模式由
 * scripts/check-conventions.mjs 机械校验 parity），使用 .js + .d.ts 便于 node:test 直接断言。
 */

/** 默认提供的 3 个内置提示音（与 Go 侧 SoundPresetChime / Zen / Pulse 一一对应） */
export const HEALTH_SOUND_PRESETS = [
  {
    id: 'chime',
    name: '清泉风铃',
    nameKey: 'health.preset.chime.name',
    description: '清澈温暖的大三和弦风铃音，舒缓不刺耳',
    descriptionKey: 'health.preset.chime.desc',
  },
  {
    id: 'zen',
    name: '空灵颂钵',
    nameKey: 'health.preset.zen.name',
    description: '柔和悠长的泛音颂钵声，适合闭目放松',
    descriptionKey: 'health.preset.zen.desc',
  },
  {
    id: 'pulse',
    name: '轻快双音',
    nameKey: 'health.preset.pulse.name',
    description: '清晰利落的现代双音敲击，提示辨识度高',
    descriptionKey: 'health.preset.pulse.desc',
  },
]

/** 默认锁屏媒体处理策略（与 Go 侧 DefaultSettings().LockMediaMode 对齐） */
export const HEALTH_DEFAULT_MEDIA_MODE = 'all'

/** 默认动态错峰排程策略（与 Go 侧 DefaultSettings().DynamicSpacingStrategy 对齐） */
export const HEALTH_DEFAULT_DYNAMIC_STRATEGY = 'balanced'

/** 动态错峰排程 3 档策略（与 Go 侧 DynamicStrategyCompact / Balanced / Relaxed 一一对应） */
export const HEALTH_DYNAMIC_STRATEGIES = [
  {
    value: 'compact',
    label: '紧凑保频',
    labelKey: 'health.strategy.compact.label',
    description: '温和避让连环打断，单次顺延幅度较小，优先贴近原始提醒频率。',
    descriptionKey: 'health.strategy.compact.desc',
  },
  {
    value: 'balanced',
    label: '智能均衡',
    labelKey: 'health.strategy.balanced.label',
    description: '根据活跃周期、休息时长与时间轴空隙动态居中错峰，兼顾专注与健康节奏。',
    descriptionKey: 'health.strategy.balanced.desc',
  },
  {
    value: 'relaxed',
    label: '深度专注',
    labelKey: 'health.strategy.relaxed.label',
    description: '每次休息后预留更充裕的无打扰专注窗口，最大程度减少短时连续中断。',
    descriptionKey: 'health.strategy.relaxed.desc',
  },
]

/** 锁屏时长快捷预设（秒），包含 120s 与 180s 久坐常用档位 */
export const HEALTH_LOCK_DURATION_PRESETS = [10, 20, 30, 60, 120, 180]

/** 内置 3 项严格健康导向初始推荐配置（方案 C，与 Go 侧 DefaultTasks() 一一对应） */
export const HEALTH_DEFAULT_BUILTIN_TASKS = [
  {
    id: 'sit',
    title: '久坐提醒',
    titleKey: 'health.task.sit.title',
    desc: '该起来活动筋骨了，起身走动两三分钟、舒展一下肩颈吧',
    descKey: 'health.task.sit.desc',
    icon: 'sit',
    builtin: true,
    enabled: true,
    scheduleType: 'interval',
    intervalMinutes: 40,
    dailyTimes: [],
    lockDurationSec: 180,
    preNotifySec: 20,
    snoozeMinutes: 5,
    autoResetOnIdle: true,
  },
  {
    id: 'water',
    title: '喝水提醒',
    titleKey: 'health.task.water.title',
    desc: '补水时间到，喝几口温水保持专注与代谢',
    descKey: 'health.task.water.desc',
    icon: 'water',
    builtin: true,
    enabled: true,
    scheduleType: 'interval',
    intervalMinutes: 60,
    dailyTimes: [],
    lockDurationSec: 30,
    preNotifySec: 10,
    snoozeMinutes: 5,
    autoResetOnIdle: true,
  },
  {
    id: 'eye',
    title: '护眼提醒',
    titleKey: 'health.task.eye.title',
    desc: '遵循 20-20-20 法则，向 6 米外远眺放松睫状肌',
    descKey: 'health.task.eye.desc',
    icon: 'eye',
    builtin: true,
    enabled: true,
    scheduleType: 'interval',
    intervalMinutes: 20,
    dailyTimes: [],
    lockDurationSec: 30,
    preNotifySec: 10,
    snoozeMinutes: 3,
    autoResetOnIdle: true,
  },
]

/**
 * 分类型权威循证健康科普库（用于锁屏休息期间按提醒类型展示，帮助理解每次休息的医学意义）。
 * 每条均基于公开临床试验、权威医学会或公共卫生指南，避免夸大或虚构数据。
 */
export const HEALTH_MEDICAL_FACTS = {
  sit: [
    {
      id: 'sit-columbia-2023',
      category: 'sit',
      categoryLabel: '久坐医学',
      badge: '循证医学 · 久坐与代谢',
      headline: '定时起身轻走，餐后血糖峰值最高可降 58%，收缩压降 4–5 mmHg',
      detail:
        '连续久坐会令下肢大肌群代谢休眠，显著推高心血管与 2 型糖尿病风险。随机交叉试验表明，工作间隙定时起身轻度步行即可立即改善血压与疲劳感。',
      action: '趁这 3 分钟离开座椅慢走一圈、踮脚活动小腿，顺便扩胸舒展肩颈。',
      source: '哥伦比亚大学医学中心 Diaz 等 · MSSE 随机交叉试验 (2023)',
    },
    {
      id: 'sit-who-2020',
      category: 'sit',
      categoryLabel: '久坐医学',
      badge: '公共卫生指南 · 久坐风险',
      headline: '久坐是独立健康风险，即使下班运动也难以完全抵消',
      detail:
        '世界卫生组织指南指出，长时间静坐（≤ 1.5 METs）与全因死亡率、心血管疾病及高血压呈明确剂量正相关，建议在全天工作中主动打断久坐。',
      action: '用任何强度的轻度活动替代静坐——起身倒水、原地踏步或远眺拉伸都算数。',
      source: '世界卫生组织 WHO《身体活动和久坐行为指南》(2020)',
    },
    {
      id: 'sit-cornell-2082',
      category: 'sit',
      categoryLabel: '久坐医学',
      badge: '人因工程 · 脊柱与循环',
      headline: '人体适应动态切换，长期静态坐姿或久站均会压迫腰椎',
      detail:
        '保持单一静止姿势会导致椎间盘压力累积、下肢静脉回流变慢。定时离开桌面活动 2–3 分钟，可在不损耗专注力的前提下显著减轻腰背劳损。',
      action: '站立缓慢后伸腰背、双手上举深呼吸 3 次，唤醒久坐僵硬的核心肌群。',
      source: '康奈尔大学人因工程 Alan Hedge · 20-8-2 办公姿势法则',
    },
  ],
  water: [
    {
      id: 'water-cns-2022',
      category: 'water',
      categoryLabel: '补水医学',
      badge: '膳食营养指南 · 科学补水',
      headline: '别等口渴再喝水：成年人每日宜足量饮水 1500–1700 mL',
      detail:
        '感到口渴时身体往往已进入轻度缺水状态。主动、少量多次补水（每次约 200 mL，每 1–2 小时一杯），既平稳补液又不加重胃肠道与肾脏负担。',
      action: '现在慢饮 3–5 口温白水（约 150–200 mL，10℃–40℃ 为宜），少喝含糖饮料。',
      source: '中国营养学会《中国居民膳食指南（2022）》',
    },
    {
      id: 'water-uconn-2012',
      category: 'water',
      categoryLabel: '补水医学',
      badge: '认知生理学 · 缺水与大脑',
      headline: '仅轻度脱水 1%–2%，就会削弱警觉与工作记忆并加重疲劳',
      detail:
        '康涅狄格大学水合对照研究证实，日常静坐办公即可发生的轻度体液流失（约 1.4%–1.6% 体重），会显著增加疲劳感、情绪烦躁、头痛与专注失误。',
      action: '喝完这几口温水，顺便检查水杯余量，为下一小时高效工作蓄水。',
      source: '康涅狄格大学 Ganio & Armstrong 等 · Br J Nutr / J Nutr (2011–2012)',
    },
    {
      id: 'water-steady-2022',
      category: 'water',
      categoryLabel: '补水医学',
      badge: '代谢稳态 · 少量多次',
      headline: '整点均匀小口补水，比一次性猛灌更能维持体液与代谢平衡',
      detail:
        '短时间一次性大量饮水会加速排泄反而留不住水分；按小时分次饮用温白水或清茶，有助于维持血浆渗透压稳定、湿润黏膜并保持大脑清醒。',
      action: '小口慢饮几口温水，让喉咙与双眼一起轻松一下。',
      source: '《中国居民膳食指南（2022）》· 规律进餐与足量饮水准则',
    },
  ],
  eye: [
    {
      id: 'eye-aao-202020',
      category: 'eye',
      categoryLabel: '护眼医学',
      badge: '眼科临床 · 20-20-20 法则',
      headline: '每 20 分钟远眺 6 米外 ≥ 20 秒，让紧绷的睫状肌彻底放松',
      detail:
        '近距离盯屏时睫状肌持续收缩调节；注视 6 米（20 英尺）以上远景接近光学无穷远，可有效解除调节痉挛。本提醒设为 30 秒，留足移开视线缓冲。',
      action: '立刻移开视线望向窗外 6 米以外的远处，或轻闭双眼直至倒计时归零。',
      source: '美国眼科学会 (AAO) & 美国验光协会 (AOA) · 20-20-20 护眼指南',
    },
    {
      id: 'eye-cvs-blink',
      category: 'eye',
      categoryLabel: '护眼医学',
      badge: '眼表与干眼 · 瞬目频率',
      headline: '专注盯屏时眨眼次数骤降 60%–70%，泪膜数秒内即破裂',
      detail:
        '放松状态每分钟眨眼约 15–22 次，盯屏时骤降至 4–7 次且不完全瞬目增多，睑板腺油脂分泌受阻，易引发眼干、异物感、灼痛与间歇性视物模糊。',
      action: '现在有意识地缓慢「完全闭眼 → 轻睁」重复 5–8 次，为角膜重新铺满泪膜。',
      source: '临床眼科计算机视觉综合征 (CVS) 与泪膜动力学研究综述',
    },
    {
      id: 'eye-clae-2023',
      category: 'eye',
      categoryLabel: '护眼医学',
      badge: '临床干预试验 · 贵在坚持',
      headline: '坚持定时远眺 2 周显著缓解视疲劳，但停用 1 周症状即回弹',
      detail:
        '2023 年临床干预研究发现，借助软件定时执行 20-20-20 休息可显著缓解视疲劳与干眼并改善调节灵敏度；一旦中断习惯，不适感很快复发。',
      action: '别急着看回屏幕，顺便把目光放柔、缓慢远眺，坚持每一次 30 秒微护眼。',
      source: 'Talens-Estarelles & Wolffsohn 等 · Contact Lens & Anterior Eye (2023)',
    },
  ],
  stretch: [
    {
      id: 'stretch-plos-2022',
      category: 'stretch',
      categoryLabel: '拉伸医学',
      badge: '系统综述 · 微休息恢复',
      headline: '短时微休息能显著提升活力（d=0.36）并降低主观疲劳（d=0.35）',
      detail:
        '覆盖 2,335 名受试者的元分析证实，在工作间隙安排短时微休息（≤ 10 分钟）能可靠改善精力与肌肉酸胀，且合理延长休息可进一步放大恢复收益。',
      action: '沉肩收下巴，缓慢左右侧倾颈部各 10 秒，再做 5 次向后画圈绕肩。',
      source: 'Albulescu 等 · PLOS ONE 系统综述与元分析 (2022, N=2,335)',
    },
    {
      id: 'stretch-ergo-neck',
      category: 'stretch',
      categoryLabel: '拉伸医学',
      badge: '人因工程 · 颈肩减压',
      headline: '定时打断静态低头前倾，释放颈椎与斜方肌持续负荷',
      detail:
        '长时间伏案易致胸肌紧绷、上背代偿与颈椎曲度变直。间隔进行轻度动态拉伸，有助于改善局部微循环并预防慢性颈肩与腕部劳损。',
      action: '双手背后轻拉扩胸保持自然呼吸 15 秒，再轻轻放松抖动双腕。',
      source: '康奈尔大学人因工程办公肌肉骨骼防护实践指南',
    },
  ],
  custom: [
    {
      id: 'custom-plos-2022',
      category: 'custom',
      categoryLabel: '健康科普',
      badge: '认知与恢复科学 · 科学休息',
      headline: '有节律的微休息不是打断效率，而是高专注工作的续航引擎',
      detail:
        '元分析与注意力断点研究表明，在提前预告缓冲后停下休息数分钟，既能显著恢复活力与减轻疲劳，又能将重新回到任务时的认知损耗降至最低。',
      action: '暂时离开键盘与屏幕，喝口水、远眺片刻，做 3 次缓慢深呼吸。',
      source: 'Albulescu 等 PLOS ONE (2022) & Iqbal/Bailey 注意力断点研究',
    },
    {
      id: 'custom-who-habit',
      category: 'custom',
      categoryLabel: '健康科普',
      badge: '预防医学 · 长期主义',
      headline: '分散在全天的规律微休息，比事后集中补救更具保护价值',
      detail:
        '世界卫生组织与眼科临床干预试验均表明，起身走动、定时远眺与少量多次补水依赖长期日常节律，每一次按时停下都在为心血管、视力与脊柱储蓄健康。',
      action: '把时间交给倒计时，放心放松双眼与肩颈，恢复后再高效回归。',
      source: 'WHO (2020) & AAO 办公数字健康循证建议',
    },
  ],
}

// 为每条科普卡片补上词典键，渲染层据此按当前语言取文案（中文原文保留作单测与回退）。
for (const facts of Object.values(HEALTH_MEDICAL_FACTS)) {
  for (const fact of facts) {
    for (const field of ['categoryLabel', 'badge', 'headline', 'detail', 'action', 'source']) {
      fact[`${field}Key`] = `health.fact.${fact.id}.${field}`
    }
  }
}

const MEDICAL_CATEGORY_PRIORITY = ['sit', 'water', 'eye', 'stretch', 'custom']

/** 将任务 ID 或图标标识归一化到健康科普类别 */
export function normalizeMedicalCategory(key) {
  const k = String(key ?? '').trim().toLowerCase()
  if (k === 'sit' || k === 'water' || k === 'eye' || k === 'stretch') return k
  return 'custom'
}

/**
 * 解析当前锁屏会话对应的全部科普类别（去重并按医学优先级排序：sit > water > eye > stretch > custom）。
 * 支持合并休息场景（例如 40m 时久坐+护眼合并，自动返回 ['sit', 'eye']）。
 */
export function resolveLockMedicalCategories(lock) {
  if (!lock) return ['custom']
  const found = new Set()
  if (Array.isArray(lock.mergedTaskIds)) {
    for (const id of lock.mergedTaskIds) {
      const cat = normalizeMedicalCategory(id)
      if (cat !== 'custom') found.add(cat)
    }
  }
  const iconCat = normalizeMedicalCategory(lock.icon || lock.primaryTaskId)
  if (iconCat !== 'custom' || found.size === 0) {
    found.add(iconCat)
  }
  return MEDICAL_CATEGORY_PRIORITY.filter((c) => found.has(c))
}

/** 为锁屏会话确定性挑选对应类别的权威医疗科普卡片（支持通过 offset 手动切换下一条） */
export function pickLockMedicalFact(lock, categoryOverride = '', offset = 0) {
  const categories = resolveLockMedicalCategories(lock)
  const cat = categoryOverride ? normalizeMedicalCategory(categoryOverride) : categories[0]
  const list = HEALTH_MEDICAL_FACTS[cat] ?? HEALTH_MEDICAL_FACTS.custom
  const seedStr = String(lock?.sessionId || lock?.startedAt || lock?.primaryTaskId || '0')
  let hash = 0
  for (let i = 0; i < seedStr.length; i++) {
    hash = (hash * 31 + seedStr.charCodeAt(i)) >>> 0
  }
  const idx = (hash + Math.max(0, Math.floor(Number(offset) || 0))) % list.length
  return {
    fact: list[idx],
    index: idx,
    total: list.length,
    category: cat,
    categories,
  }
}

/** 锁屏媒体处理 3 档策略（与 Go 侧 MediaModeNone / Video / All 一一对应） */
export const HEALTH_MEDIA_MODES = [
  {
    value: 'none',
    label: '不暂停媒体',
    labelKey: 'health.media.none.label',
    description: '锁屏休息时不干预任何外部播放器和内置音乐，保持当前音频继续播放。',
    descriptionKey: 'health.media.none.desc',
  },
  {
    value: 'video',
    label: '仅暂停识别到的视频',
    labelKey: 'health.media.video.label',
    description: '仅暂停 Windows 系统明确报告为视频的媒体会话（如网页/本地视频），不打断音乐。',
    descriptionKey: 'health.media.video.desc',
  },
  {
    value: 'all',
    label: '暂停全部媒体',
    labelKey: 'health.media.all.label',
    description: '暂停系统全部播放中的媒体会话、正在出声的本地播放器及工作台内置音乐。',
    descriptionKey: 'health.media.all.desc',
  },
]

export const HEALTH_TASK_ICONS = [
  { value: 'sit', label: '久坐', labelKey: 'health.icon.sit' },
  { value: 'water', label: '补水', labelKey: 'health.icon.water' },
  { value: 'eye', label: '护眼', labelKey: 'health.icon.eye' },
  { value: 'stretch', label: '拉伸', labelKey: 'health.icon.stretch' },
  { value: 'custom', label: '自定义', labelKey: 'health.icon.custom' },
]

/** 后端下发的 3 项内建任务标题/提示语按当前语言展示；自定义任务保留用户原文。 */
const BUILTIN_TASK_IDS = new Set(['sit', 'water', 'eye'])

function builtinTaskTextKey(id, field) {
  return BUILTIN_TASK_IDS.has(String(id ?? '').trim().toLowerCase())
    ? `health.task.${String(id).trim().toLowerCase()}.${field}`
    : ''
}

export function localizedTaskTitle(task, t) {
  const key = builtinTaskTextKey(task?.id, 'title')
  return key && typeof t === 'function' ? t(key) : task?.title ?? ''
}

export function localizedTaskDesc(task, t) {
  const key = builtinTaskTextKey(task?.id, 'desc')
  return key && typeof t === 'function' ? t(key) : task?.desc ?? ''
}

/** 把秒数格式化为等宽倒计时 MM:SS 或 HH:MM:SS */
export function formatHealthCountdown(seconds) {
  const safe = Math.max(0, Math.floor(Number(seconds) || 0))
  const hours = Math.floor(safe / 3600)
  const mins = Math.floor((safe % 3600) / 60)
  const secs = safe % 60
  const mm = String(mins).padStart(2, '0')
  const ss = String(secs).padStart(2, '0')
  if (hours > 0) {
    return `${String(hours).padStart(2, '0')}:${mm}:${ss}`
  }
  return `${mm}:${ss}`
}

/** 格式化锁屏倒计时短读数（>=60s 用 M:SS，否则用 NN 秒） */
export function formatLockClock(seconds) {
  const safe = Math.max(0, Math.floor(Number(seconds) || 0))
  const mins = Math.floor(safe / 60)
  const secs = safe % 60
  return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
}

/** 校验并规范化 HH:mm 定点时间列表，返回去重排序后的合法时间与无效项 */
export function parseDailyTimesList(items) {
  const valid = []
  const invalid = []
  const seen = new Set()
  for (const raw of items ?? []) {
    const s = String(raw ?? '').trim()
    if (!s) continue
    const m = /^(\d{1,2}):(\d{2})$/.exec(s)
    if (!m) {
      invalid.push(s)
      continue
    }
    const hh = Number(m[1])
    const mm = Number(m[2])
    if (hh < 0 || hh > 23 || mm < 0 || mm > 59) {
      invalid.push(s)
      continue
    }
    const canon = `${String(hh).padStart(2, '0')}:${String(mm).padStart(2, '0')}`
    if (!seen.has(canon)) {
      seen.add(canon)
      valid.push(canon)
    }
  }
  valid.sort()
  return { valid, invalid }
}

/** 计算锁屏是否允许推迟及提示文案（与 Go 侧 Engine.checkCanSnooze 语义对齐） */
export function evaluateLockSnooze(lock, t) {
  if (!lock) return { allowed: false, hint: '' }
  const translate = typeof t === 'function' ? t : null
  if (lock.canSnooze) {
    const count = Math.max(0, lock.maxSnoozeCount - lock.currentSnooze)
    return {
      allowed: true,
      hint: translate ? translate('health.snooze.remaining', { count }) : `剩余可推迟 ${count} 次`,
    }
  }
  if (translate) {
    return {
      allowed: false,
      hint: lock.maxSnoozeCount <= 0 ? translate('health.snooze.disabled') : translate('health.snooze.limit'),
    }
  }
  return {
    allowed: false,
    hint: lock.snoozeBlockedHint || (lock.maxSnoozeCount <= 0 ? '已禁止推迟' : '已达推迟上限'),
  }
}

/** 计算当前最近即将触发的活跃任务，供状态栏与仪表盘快速展示 */
export function pickNextDueTask(tasks, runtimes) {
  const byId = new Map((tasks ?? []).map((t) => [t.id, t]))
  let best = null
  for (const rt of runtimes ?? []) {
    if (!rt.enabled || rt.taskPaused) continue
    const task = byId.get(rt.id)
    if (!task) continue
    if (!best || rt.remainingSec < best.runtime.remainingSec) {
      best = { task, runtime: rt }
    }
  }
  return best
}

/** 计算剩余比例（0–100，用于进度条） */
export function countdownProgressPercent(remainingSec, totalSec) {
  const total = Math.max(1, Number(totalSec) || 1)
  const rem = Math.max(0, Math.min(total, Number(remainingSec) || 0))
  return Math.round(((total - rem) / total) * 100)
}

/** 计算每日定点任务（HH:mm 列表）距离下一次触发的剩余秒数与触发时刻 */
export function computeDailyNext(dailyTimes, nowDate = new Date()) {
  const { valid } = parseDailyTimesList(dailyTimes)
  if (valid.length === 0) return { remainingSec: 0, nextTriggerAt: '' }
  const nowSec = nowDate.getHours() * 3600 + nowDate.getMinutes() * 60 + nowDate.getSeconds()
  let bestRem = -1
  let bestLabel = ''
  for (const hm of valid) {
    const [hh, mm] = hm.split(':').map(Number)
    const targetSec = hh * 3600 + mm * 60
    let rem = targetSec - nowSec
    if (rem <= 0) rem += 24 * 3600
    if (bestRem < 0 || rem < bestRem) {
      bestRem = rem
      bestLabel = hm
    }
  }
  return { remainingSec: bestRem, nextTriggerAt: bestLabel }
}

/** 将动态追加秒数格式化为紧凑角标（如 +5m、+45s、+1m30s） */
export function formatDynamicDeltaShort(seconds) {
  const safe = Math.max(0, Math.round(Number(seconds) || 0))
  if (safe === 0) return '+0s'
  if (safe % 60 === 0) return `+${safe / 60}m`
  if (safe < 60) return `+${safe}s`
  return `+${Math.floor(safe / 60)}m${safe % 60}s`
}

/** 将动态时长格式化为自然表达（传入 t 时按当前语言输出） */
export function formatDynamicDuration(seconds, t) {
  const safe = Math.max(0, Math.round(Number(seconds) || 0))
  const translate = typeof t === 'function' ? t : null
  if (safe === 0) return translate ? translate('health.duration.zero') : '0 秒'
  if (safe % 60 === 0) {
    return translate ? translate('health.duration.minutes', { n: safe / 60 }) : `${safe / 60} 分钟`
  }
  if (safe < 60) return translate ? translate('health.duration.seconds', { n: safe }) : `${safe} 秒`
  const m = Math.floor(safe / 60)
  const s = safe % 60
  return translate ? translate('health.duration.mixed', { m, s }) : `${m} 分 ${s} 秒`
}

/** 汇总单次动态错峰事件为可读说明（传入 t 时按当前语言输出） */
export function summarizeDynamicAdjustEvent(ev, t) {
  if (!ev || !Array.isArray(ev.adjustments) || ev.adjustments.length === 0) return ''
  const translate = typeof t === 'function' ? t : null
  const parts = ev.adjustments.map((item) => {
    const name = localizedTaskTitle({ id: item.taskId, title: item.taskTitle }, translate)
    const delta = formatDynamicDuration(item.addedSec, translate)
    return translate
      ? translate('health.dynamic.adjustItem', { name, delta })
      : `「${name}」+${delta}`
  })
  const trigger = localizedTaskTitle({ id: ev.triggerTaskIds?.[0], title: ev.triggerTitle }, translate)
  const joined = parts.join(translate ? translate('health.lock.listJoin') : '、')
  return translate
    ? translate('health.dynamic.adjustSummary', { trigger, parts: joined })
    : `${trigger} 休息完成后，动态闹钟已自动为临近的 ${joined} 错峰顺延`
}

/** 按策略档位与活跃闹钟最短周期估算预览态动态安全间距（秒，与 Go 侧算法对齐） */
export function estimateDynamicSafeGapSec(minIntervalSec, restDurationSec = 30, strategy = 'balanced') {
  const minInt = Math.max(0, Math.floor(Number(minIntervalSec) || 0))
  if (minInt <= 0) return 0
  const profiles = {
    compact: { baseRatio: 0.28, maxSafeRatio: 0.42, maxSafeGapSec: 480, restWeight: 0.75, maxRestRatio: 0.12, maxRestBonusSec: 120 },
    balanced: { baseRatio: 0.35, maxSafeRatio: 0.5, maxSafeGapSec: 720, restWeight: 1.0, maxRestRatio: 0.15, maxRestBonusSec: 180 },
    relaxed: { baseRatio: 0.45, maxSafeRatio: 0.55, maxSafeGapSec: 900, restWeight: 1.25, maxRestRatio: 0.2, maxRestBonusSec: 240 },
  }
  const prof = profiles[strategy] ?? profiles.balanced
  const periodGap = Math.round(minInt * prof.baseRatio)
  const restCap = Math.min(prof.maxRestBonusSec, Math.floor(minInt * prof.maxRestRatio))
  const restBonus = Math.min(Math.round(Math.max(0, Number(restDurationSec) || 0) * prof.restWeight), Math.max(0, restCap))
  const minFloor = Math.min(60, Math.max(15, Math.floor(minInt / 4)))
  const maxCap = Math.max(minFloor, Math.min(prof.maxSafeGapSec, Math.floor(minInt * prof.maxSafeRatio)))
  return Math.max(minFloor, Math.min(maxCap, periodGap + restBonus))
}
