import { defineStore } from 'pinia'
import { ref } from 'vue'

import type { StockHoldingPrefill, StockTabKey } from '@/types/stockMarket'

export interface OpenStockRequest {
  code: string
  tab?: StockTabKey
  analysisId?: number
  rightTab?: 'ai' | 'news'
}

/**
 * 股票市场 ↔ 持仓管理 ↔ 仪表盘 双向一次性交接。
 * - prefill：股票市场 → 持仓表单（只预填，用户确认才入库）。
 * - openStockRequest / targetTab：持仓页或仪表盘 → 股票市场直达研究台或指定子视图。
 */
export const useInvestHandoffStore = defineStore('investHandoff', () => {
  const prefill = ref<StockHoldingPrefill | null>(null)
  const openStockRequest = ref<OpenStockRequest | null>(null)
  const targetTab = ref<StockTabKey | null>(null)

  function setPrefill(value: StockHoldingPrefill): void {
    prefill.value = value
  }

  /** 取出并清空，避免下次打开表单残留上一次的股票。 */
  function takePrefill(): StockHoldingPrefill | null {
    const value = prefill.value
    prefill.value = null
    return value
  }

  /** 请求切换到股票市场并直接打开指定股票研究台（可选指定历史研报 ID / 右栏标签）。 */
  function requestOpenStock(
    code: string,
    options?: { tab?: StockTabKey; analysisId?: number; rightTab?: 'ai' | 'news' },
  ): void {
    const clean = code.trim().replace(/^(sh|sz|bj)(\d{6})$/i, '$2')
    if (!clean) return
    targetTab.value = options?.tab ?? null
    openStockRequest.value = {
      code: clean,
      tab: options?.tab,
      analysisId: options?.analysisId,
      rightTab: options?.rightTab,
    }
  }

  /** 取出并清空直达个股研究台的请求。 */
  function takeOpenStock(): OpenStockRequest | null {
    const req = openStockRequest.value
    openStockRequest.value = null
    return req
  }

  /** 请求切换到股票市场并定位到指定子视图（如晴雨表/板块轮动/快讯/AI投研）。 */
  function requestOpenTab(tab: StockTabKey): void {
    openStockRequest.value = null
    targetTab.value = tab
  }

  /** 取出并清空子视图跳转请求。 */
  function takeOpenTab(): StockTabKey | null {
    const tab = targetTab.value
    targetTab.value = null
    return tab
  }

  return {
    prefill,
    openStockRequest,
    targetTab,
    setPrefill,
    takePrefill,
    requestOpenStock,
    takeOpenStock,
    requestOpenTab,
    takeOpenTab,
  }
})
