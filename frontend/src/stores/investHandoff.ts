import { defineStore } from 'pinia'
import { ref } from 'vue'

import type { StockHoldingPrefill } from '@/types/stockMarket'

/**
 * 股票市场 → 持仓表单的一次性交接。
 * 只保存待预填字段；用户确认后才由持仓页写入工作台库。
 */
export const useInvestHandoffStore = defineStore('investHandoff', () => {
  const prefill = ref<StockHoldingPrefill | null>(null)

  function setPrefill(value: StockHoldingPrefill): void {
    prefill.value = value
  }

  /** 取出并清空，避免下次打开表单残留上一次的股票。 */
  function takePrefill(): StockHoldingPrefill | null {
    const value = prefill.value
    prefill.value = null
    return value
  }

  return { prefill, setPrefill, takePrefill }
})
