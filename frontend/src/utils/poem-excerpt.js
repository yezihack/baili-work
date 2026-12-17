/**
 * 仪表盘「每日诗」经典句摘录口径。
 *
 * 上游随机诗词接口只返回整首正文数组，没有单独的「名句」字段。
 * 本模块用纯规则在全诗中挑选 1–2 句最具代表性、语义完整的诗句作为默认折叠展示：
 *   - 优先完整句（不截断在逗号后，不从残句开头起摘）；
 *   - 优先对仗工整的联句（律诗重颔颈联、绝句重后半结句、长诗词重结拍与意象句）；
 *   - 自动避开宝塔诗/词牌开头的极短字句与夹注/校勘行；
 *   - 若单行本身已是完整一联（如「举头望明月，低头思故乡。」），默认只取 1 行，
 *     让用户点击展开阅读全诗；若为短单句则自然成对取 2 行。
 */

const CJK_RE = /[\u4e00-\u9fff]/g
const TERMINAL_END_RE = /[。！？!?…」』》]$/
const CONTINUATION_END_RE = /[，,、；;：:]$/
const CLAUSE_SPLIT_RE = /[，,；;？?！!。.\s]+/
const NOISE_RE = /[（(【\[0-9]|一作|见《|注：|按：/

const IMAGERY_PHRASES = [
  '明月', '清风', '春风', '秋风', '东风', '西风', '桃花', '梅花', '落花', '飞花',
  '流水', '青山', '沧海', '天涯', '故乡', '相思', '孤舟', '客舟', '扁舟', '烟雨',
  '夕阳', '斜阳', '长空', '星河', '江月', '白发', '人间', '浮生', '清欢', '云烟',
  '寒山', '孤灯', '寒灯', '江南', '潇湘', '风月', '山水', '红叶', '绿杨', '晴云',
]

const IMAGERY_CHARS = new Set([
  '月', '风', '花', '雪', '山', '水', '云', '江', '春', '秋',
  '夜', '梦', '酒', '霜', '雨', '柳', '松', '梅', '鹤', '舟', '愁',
])

function cjkCount(text) {
  const m = text.match(CJK_RE)
  return m ? m.length : 0
}

function splitClauses(text) {
  return text
    .split(CLAUSE_SPLIT_RE)
    .map((part) => part.trim())
    .filter((part) => cjkCount(part) >= 2)
}

function hasClauseBreak(text) {
  return splitClauses(text).length >= 2
}

function endsWithContinuation(text) {
  return CONTINUATION_END_RE.test(text)
}

function endsWithTerminal(text) {
  return TERMINAL_END_RE.test(text)
}

function imageryScore(text) {
  let score = 0
  for (const phrase of IMAGERY_PHRASES) {
    if (text.includes(phrase)) score += 5
  }
  const seen = new Set()
  for (const ch of text) {
    if (IMAGERY_CHARS.has(ch) && !seen.has(ch)) {
      seen.add(ch)
      score += 1.5
    }
  }
  return Math.min(16, score)
}

function positionScore(positions, entries) {
  const n = entries.length
  const first = positions[0]
  const last = positions[positions.length - 1]
  const allCouplets = entries.every((e) => hasClauseBreak(e.text))

  // 两联绝句：后联（结句）通常是全诗诗眼
  if (n === 2 && positions.length === 1) {
    return first === 1 ? 14 : 2
  }

  // 四联律诗 / 四联词：颔联、颈联名句密度最高，尾联次之
  if (n === 4 && allCouplets && positions.length === 1) {
    if (first === 1 || first === 2) return 14
    if (first === 3) return 10
    return 2
  }

  // 四行单句绝句：后两句最经典
  if (n === 4 && !allCouplets && positions.length === 2) {
    if (first === 2 && last === 3) return 14
    if (first === 0 && last === 1) return 4
    return 0
  }

  // 长诗 / 词曲：优先结拍与中后段，避免干涩起兴
  if (last === n - 1) return 10
  const ratio = (first + last) / (2 * Math.max(1, n - 1))
  if (ratio >= 0.35 && ratio <= 0.85) return 6
  if (first === 0) return 0
  return 3
}

function scoreCandidate(positions, entries) {
  const lines = positions.map((p) => entries[p].text)
  const firstPos = positions[0]
  const lastPos = positions[positions.length - 1]
  const firstLine = lines[0]
  const lastLine = lines[lines.length - 1]
  const combined = lines.join('')
  const totalCjk = cjkCount(combined)

  let score = 0

  // 1. 句子完整性：拒绝半截逗号收尾，避免紧接上一行逗号的半句起头
  if (endsWithTerminal(lastLine)) score += 18
  else if (endsWithContinuation(lastLine)) score -= 28

  if (firstPos > 0 && endsWithContinuation(entries[firstPos - 1].text)) {
    score -= 16
  }

  // 2. 字数区间：10–18 字最接近五七言一联或词中名拍
  if (totalCjk >= 10 && totalCjk <= 18) score += 20
  else if ((totalCjk >= 8 && totalCjk <= 9) || (totalCjk >= 19 && totalCjk <= 24)) score += 12
  else if (totalCjk >= 6 && totalCjk <= 7) score += 2
  else if (totalCjk < 6) score -= 30
  else if (totalCjk > 28) score -= 10

  // 3. 结构与对仗
  if (lines.length === 1) {
    const clauses = splitClauses(firstLine)
    if (clauses.length === 2) {
      const a = cjkCount(clauses[0])
      const b = cjkCount(clauses[1])
      if (a >= 4 && b >= 4 && Math.abs(a - b) <= 1) score += 18
      else score += 12
    } else if (clauses.length >= 3) {
      score += 6
    }
  } else {
    const [a, b] = lines
    const aMulti = hasClauseBreak(a)
    const bMulti = hasClauseBreak(b)
    const aLen = cjkCount(a)
    const bLen = cjkCount(b)

    if (endsWithContinuation(a) && endsWithTerminal(b) && !aMulti && !bMulti) {
      // 两行正好组成一个完整句（如「夕阳西下，」「断肠人在天涯。」）
      score += 22
    } else if (!aMulti && !bMulti) {
      if (aLen >= 4 && bLen >= 4 && Math.abs(aLen - bLen) <= 2) score += 16
      else if (aLen >= 4 && bLen >= 4) score += 10
      else score -= 8
    } else if (aMulti && bMulti) {
      // 两行都各自是完整一联，合并会显得冗长，优先单联展示
      score -= 16
    } else {
      // 一短句配一长句（常见于词牌结拍），字数不超标时允许成对
      score += totalCjk <= 20 ? 4 : -8
    }
  }

  // 4. 位置先验
  score += positionScore(positions, entries)

  // 5. 古典意象微调（用于同档结构破平）
  score += imageryScore(combined)

  // 6. 噪声与校勘标注惩罚
  if (lines.some((line) => NOISE_RE.test(line))) {
    score -= 30
  }

  // 7. 保留展开体验：当全诗有多行且单行本身已够完整时，略微偏向不把整首诗直接铺满
  if (positions.length === entries.length && entries.length >= 2) {
    score -= 14
  }

  return score
}

/**
 * 从全诗正文数组中挑选 1–2 句最具代表性的经典句用于默认展示。
 *
 * @param {string[] | null | undefined} content
 */
export function selectPoemExcerpt(content) {
  const raw = Array.isArray(content) ? content : []
  const entries = []
  for (let i = 0; i < raw.length; i++) {
    const text = String(raw[i] ?? '').trim()
    if (text) entries.push({ index: i, text })
  }

  const totalLines = entries.length
  if (totalLines === 0) {
    return { indices: [], lines: [], totalLines: 0, hasMore: false }
  }
  if (totalLines === 1) {
    return {
      indices: [entries[0].index],
      lines: [entries[0].text],
      totalLines: 1,
      hasMore: false,
    }
  }

  // 恰好 2 行：若不是两行各自完整的多分句联，直接成对展示完整两句（无须无意义的展开）
  if (totalLines === 2) {
    const bothCouplets = hasClauseBreak(entries[0].text) && hasClauseBreak(entries[1].text)
    if (!bothCouplets) {
      return {
        indices: [entries[0].index, entries[1].index],
        lines: [entries[0].text, entries[1].text],
        totalLines: 2,
        hasMore: false,
      }
    }
  }

  const candidates = []
  for (let i = 0; i < totalLines; i++) {
    candidates.push([i])
    if (i + 1 < totalLines) {
      candidates.push([i, i + 1])
    }
  }

  let best = candidates[0]
  let bestScore = -Infinity
  for (const cand of candidates) {
    const s = scoreCandidate(cand, entries)
    if (s > bestScore) {
      bestScore = s
      best = cand
    }
  }

  const indices = best.map((p) => entries[p].index)
  const lines = best.map((p) => entries[p].text)
  return {
    indices,
    lines,
    totalLines,
    hasMore: lines.length < totalLines,
  }
}
