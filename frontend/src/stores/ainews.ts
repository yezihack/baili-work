import { defineStore } from 'pinia'
import { ref } from 'vue'

import type { AINewsLang } from '@/types/ainews'

const LANG_KEY = 'bailiwork.ainews.lang'

function readSavedLang(): AINewsLang {
  try {
    return localStorage.getItem(LANG_KEY) === 'en' ? 'en' : 'zh'
  } catch {
    return 'zh'
  }
}

/**
 * AI 新闻模块跨页共享偏好（如阅读语言 zh/en）。
 */
export const useAINewsStore = defineStore('ainews', () => {
  const lang = ref<AINewsLang>(readSavedLang())

  function setLang(next: AINewsLang): void {
    lang.value = next === 'en' ? 'en' : 'zh'
    try {
      localStorage.setItem(LANG_KEY, lang.value)
    } catch {
      /* 隐私模式等场景忽略 */
    }
  }

  return { lang, setLang }
})
