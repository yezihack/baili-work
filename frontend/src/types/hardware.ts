/**
 * 本机静态硬件规格类型（与 Go 侧 internal/hardware 的 json tag 对齐）。
 *
 * 字段可能为「未识别」的空值：虚拟机、权限受限或 SMBIOS 表不完整时，
 * 后端逐项降级，前端必须按空值渲染「—」而不是报错。
 */

export interface HardwareCPU {
  model: string
  vendor: string
  physicalCores: number
  logicalCores: number
  nominalMHz: number
  architecture: string
}

export interface HardwareMemoryModule {
  slot: string
  bank: string
  manufacturer: string
  partNumber: string
  capacityBytes: number
  type: string
  /** true 表示代数由运行频率推测，并非 SMBIOS 明写 */
  typeInferred: boolean
  speedMTs: number
  configuredMTs: number
}

export interface HardwareMemory {
  totalBytes: number
  installedBytes: number
  type: string
  speedMTs: number
  slotsUsed: number
  slotsTotal: number
  modules: HardwareMemoryModule[]
}

export interface HardwareGPU {
  name: string
  vendor: string
  dedicatedTotalBytes: number
  sharedTotalBytes: number
}

export interface HardwareSystem {
  os: string
  boardVendor: string
  boardModel: string
  biosVendor: string
  biosVersion: string
}

export interface HardwareSpec {
  available: boolean
  message: string
  cpu: HardwareCPU
  memory: HardwareMemory
  gpu: HardwareGPU
  system: HardwareSystem
}
