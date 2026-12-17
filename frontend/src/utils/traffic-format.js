/**
 * 网络流量与速率格式化工具（纯函数，供状态栏、流量监听页与图表共用，便于单测）。
 */

const KB = 1024
const MB = 1024 ** 2
const GB = 1024 ** 3
const TB = 1024 ** 4

/**
 * 格式化实时网速（字节/秒），有效数字约 3 位，降低状态栏宽度抖动。
 * 示例：0 B/s、512 B/s、12.5 KB/s、512 KB/s、2.44 MB/s、38.5 MB/s、119 MB/s、1.12 GB/s
 */
export function formatSpeed(bytesPerSec) {
  const v = Number(bytesPerSec)
  if (!Number.isFinite(v) || v <= 0) return '0 B/s'
  if (v < KB) return `${Math.round(v)} B/s`
  if (v < MB) {
    const kb = v / KB
    return kb < 100 ? `${kb.toFixed(1)} KB/s` : `${kb.toFixed(0)} KB/s`
  }
  if (v < GB) {
    const mb = v / MB
    if (mb < 10) return `${mb.toFixed(2)} MB/s`
    if (mb < 100) return `${mb.toFixed(1)} MB/s`
    return `${mb.toFixed(0)} MB/s`
  }
  return `${(v / GB).toFixed(2)} GB/s`
}

/**
 * 格式化状态栏紧凑网速（省去空格与 /s，始终 2–5 字符，与 Go 侧任务栏口径对齐）。
 * 示例：0B、512B、20.8K、512K、1.2M、38.5M、119M、1.2G
 */
export function formatCompactSpeed(bytesPerSec) {
  const v = Number(bytesPerSec)
  if (!Number.isFinite(v) || v <= 0) return '0B'
  if (v < KB) return `${Math.round(v)}B`
  if (v < MB) {
    const kb = v / KB
    return kb < 100 ? `${kb.toFixed(1)}K` : `${kb.toFixed(0)}K`
  }
  if (v < GB) {
    const mb = v / MB
    return mb < 100 ? `${mb.toFixed(1)}M` : `${mb.toFixed(0)}M`
  }
  return `${(v / GB).toFixed(1)}G`
}

/**
 * 格式化累计流量字节数。
 */
export function formatTrafficBytes(bytes) {
  const v = Number(bytes)
  if (!Number.isFinite(v) || v <= 0) return '0 B'
  if (v < KB) return `${Math.round(v)} B`
  if (v < MB) return `${(v / KB).toFixed(1)} KB`
  if (v < GB) return `${(v / MB).toFixed(2)} MB`
  if (v < TB) return `${(v / GB).toFixed(2)} GB`
  return `${(v / TB).toFixed(2)} TB`
}

/**
 * 格式化网卡协商链路速率（bit/s），采用十进制网络通信标准单位（Mbps / Gbps）。
 */
export function formatLinkSpeed(bps) {
  const v = Number(bps)
  if (!Number.isFinite(v) || v <= 0) return '—'
  if (v >= 1_000_000_000) {
    const g = v / 1_000_000_000
    return Number.isInteger(g) ? `${g} Gbps` : `${g.toFixed(1)} Gbps`
  }
  if (v >= 1_000_000) {
    return `${Math.round(v / 1_000_000)} Mbps`
  }
  if (v >= 1_000) {
    return `${Math.round(v / 1_000)} Kbps`
  }
  return `${Math.round(v)} bps`
}

/**
 * 格式化累计监听时长（秒）为中文紧凑文案。
 */
export function formatSessionDuration(seconds) {
  const s = Math.max(0, Math.floor(Number(seconds) || 0))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const rem = s % 60
  if (h > 0) return `${h}h ${String(m).padStart(2, '0')}m`
  if (m > 0) return `${m}m ${String(rem).padStart(2, '0')}s`
  return `${rem}s`
}
