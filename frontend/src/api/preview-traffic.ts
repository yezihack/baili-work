/**
 * 浏览器预览模式的流量监听模拟数据（仅在 DEV 且非 Wails 运行时动态加载）。
 */
import type { TrafficPoint, TrafficSnapshot } from '@/types/traffic'

const startedAt = new Date().toISOString()
const history: TrafficPoint[] = []
let sessionRx = 186 * 1024 ** 2
let sessionTx = 28 * 1024 ** 2
let peakRx = 18.4 * 1024 ** 2
let peakTx = 3.2 * 1024 ** 2

export function resetPreviewTraffic(): void {
  history.length = 0
  sessionRx = 0
  sessionTx = 0
  peakRx = 0
  peakTx = 0
}

export function previewTrafficSnapshot(scope = 'physical', windowSec = 60): TrafficSnapshot {
  const now = Date.now()
  const t = now / 1000
  const rx = (1.6 + Math.abs(Math.sin(t / 4)) * 9.2 + Math.abs(Math.cos(t / 1.7)) * 3.1) * 1024 ** 2
  const tx = (0.25 + Math.abs(Math.sin(t / 5.5)) * 1.6) * 1024 ** 2

  if (history.length === 0) {
    for (let i = Math.min(windowSec, 45); i >= 1; i--) {
      const pt = (now - i * 1000) / 1000
      history.push({
        time: now - i * 1000,
        rxBytesPerSec: (1.4 + Math.abs(Math.sin(pt / 4)) * 8.6) * 1024 ** 2,
        txBytesPerSec: (0.22 + Math.abs(Math.sin(pt / 5.5)) * 1.4) * 1024 ** 2,
      })
    }
  }
  history.push({ time: now, rxBytesPerSec: rx, txBytesPerSec: tx })
  if (history.length > 900) history.splice(0, history.length - 900)

  sessionRx += Math.round(rx)
  sessionTx += Math.round(tx)
  if (rx > peakRx) peakRx = rx
  if (tx > peakTx) peakTx = tx

  const cutoff = now - windowSec * 1000 - 3000
  const visible = history.filter((p) => p.time >= cutoff)
  const avgRx = visible.reduce((s, p) => s + p.rxBytesPerSec, 0) / Math.max(1, visible.length)
  const avgTx = visible.reduce((s, p) => s + p.txBytesPerSec, 0) / Math.max(1, visible.length)
  const linkSpeedBps = 1_000_000_000

  return {
    available: true,
    warming: false,
    message: '',
    scope,
    scopeLabel: scope === 'physical' ? '活跃物理网卡汇总' : scope === 'all' ? '全部活跃网卡汇总' : '以太网',
    sampledAt: new Date(now).toISOString(),
    startedAt,
    elapsedMs: 1,
    rxBytesPerSec: rx,
    txBytesPerSec: tx,
    peakRxBytesPerSec: peakRx,
    peakTxBytesPerSec: peakTx,
    avgRxBytesPerSec: avgRx,
    avgTxBytesPerSec: avgTx,
    sessionRxBytes: sessionRx,
    sessionTxBytes: sessionTx,
    linkSpeedBps,
    utilizationPercent: Math.min(100, (((rx + tx) * 8) / linkSpeedBps) * 100),
    totalErrors: 0,
    activeAdapters: 1,
    history: visible,
    adapters: [
      {
        id: '10001',
        index: 12,
        alias: '以太网',
        description: 'Intel(R) Ethernet Controller (3) I225-V',
        kind: 'physical',
        kindLabel: '物理网卡',
        up: true,
        included: true,
        mac: '04:7C:16:AA:21:9B',
        ipv4: ['192.168.31.106'],
        ipv6: ['fe80::1a2b:3c4d:5e6f'],
        linkSpeedBps: 1_000_000_000,
        mtu: 1500,
        rxBytesPerSec: rx,
        txBytesPerSec: tx,
        sessionRxBytes: sessionRx,
        sessionTxBytes: sessionTx,
        totalRxBytes: 42.8 * 1024 ** 3,
        totalTxBytes: 6.4 * 1024 ** 3,
        inErrors: 0,
        outErrors: 0,
        inDiscards: 0,
        outDiscards: 0,
      },
      {
        id: '20002',
        index: 28,
        alias: 'Mihomo',
        description: 'Meta Tunnel',
        kind: 'virtual',
        kindLabel: '虚拟/VPN',
        up: true,
        included: false,
        mac: '',
        ipv4: ['198.18.0.1'],
        ipv6: [],
        linkSpeedBps: 100_000_000_000,
        mtu: 9000,
        rxBytesPerSec: rx * 0.72,
        txBytesPerSec: tx * 0.65,
        sessionRxBytes: Math.round(sessionRx * 0.72),
        sessionTxBytes: Math.round(sessionTx * 0.65),
        totalRxBytes: 18.2 * 1024 ** 3,
        totalTxBytes: 2.9 * 1024 ** 3,
        inErrors: 0,
        outErrors: 0,
        inDiscards: 0,
        outDiscards: 0,
      },
      {
        id: '30003',
        index: 1,
        alias: 'Loopback Pseudo-Interface 1',
        description: 'Software Loopback Interface 1',
        kind: 'loopback',
        kindLabel: '回环',
        up: true,
        included: false,
        mac: '',
        ipv4: ['127.0.0.1'],
        ipv6: ['::1'],
        linkSpeedBps: 1_073_741_824,
        mtu: 4294967295,
        rxBytesPerSec: 12 * 1024,
        txBytesPerSec: 12 * 1024,
        sessionRxBytes: 4 * 1024 ** 2,
        sessionTxBytes: 4 * 1024 ** 2,
        totalRxBytes: 256 * 1024 ** 2,
        totalTxBytes: 256 * 1024 ** 2,
        inErrors: 0,
        outErrors: 0,
        inDiscards: 0,
        outDiscards: 0,
      },
    ],
    connections: [
      {
        protocol: 'TCP',
        family: 'IPv4',
        localAddr: '192.168.31.106',
        localPort: 54321,
        remoteAddr: '140.82.121.4',
        remotePort: 443,
        state: 'ESTABLISHED',
        pid: 18420,
        process: 'chrome.exe',
      },
      {
        protocol: 'TCP',
        family: 'IPv4',
        localAddr: '192.168.31.106',
        localPort: 54399,
        remoteAddr: '104.18.32.47',
        remotePort: 443,
        state: 'ESTABLISHED',
        pid: 9412,
        process: 'bailiwork.exe',
      },
      {
        protocol: 'TCP',
        family: 'IPv4',
        localAddr: '192.168.31.106',
        localPort: 54210,
        remoteAddr: '13.107.42.14',
        remotePort: 443,
        state: 'TIME_WAIT',
        pid: 18420,
        process: 'chrome.exe',
      },
    ],
    processConnections: [
      {
        key: 'chrome.exe',
        process: 'chrome.exe',
        pids: [18420],
        total: 2,
        established: 1,
        timeWait: 1,
        closeWait: 0,
        sampleRemotes: ['140.82.121.4:443', '13.107.42.14:443'],
      },
      {
        key: 'bailiwork.exe',
        process: 'bailiwork.exe',
        pids: [9412],
        total: 1,
        established: 1,
        timeWait: 0,
        closeWait: 0,
        sampleRemotes: ['104.18.32.47:443'],
      },
    ],
    establishedCount: 2,
    totalConnCount: 3,
  }
}
