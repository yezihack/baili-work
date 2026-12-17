/**
 * AI 新闻数据访问层：Wails 运行时全部经由自动生成的 Go 绑定调用 internal/ainews，
 * 禁止前端直接 fetch 外部或本地服务；仅浏览器独立调试时回退最小样例数据。
 */
import {
  AINewsGetDaily,
  AINewsGetPeriod,
  AINewsGetResets,
  AINewsGetStory,
  AINewsHotTopics,
  AINewsListDailies,
  AINewsListItems,
  AINewsListPeriods,
} from '../../wailsjs/go/app/App'
import { ainews as GoAINewsModels } from '../../wailsjs/go/models'
import { copyText, isWailsRuntime, openExternal } from '@/api/backend'
import { t } from '@/i18n'
import type {
  AINewsDailiesResult,
  AINewsDailyResult,
  AINewsHotTopicsResult,
  AINewsItemsResult,
  AINewsLang,
  AINewsListItemsOptions,
  AINewsPeriodListResult,
  AINewsPeriodReportResult,
  AINewsResetProvider,
  AINewsResetsResult,
  AINewsStoryResult,
} from '@/types/ainews'
import { safeNewsUrl } from '@/utils/ainews'

function previewCacheMeta() {
  const now = new Date().toISOString()
  return {
    fromCache: true,
    stale: false,
    fetchedAt: now,
    expiresAt: now,
    warning: t('ainews.preview.warning'),
  }
}

export async function listAINewsItems(opts: AINewsListItemsOptions = {}): Promise<AINewsItemsResult> {
  if (!isWailsRuntime()) {
    return {
      schemaVersion: 1,
      query: {
        mode: opts.mode ?? 'selected',
        category: opts.category ?? '',
        window: opts.window ?? '7d',
        q: opts.query ?? '',
        by: opts.by ?? 'timeline',
        ordering: opts.by === 'published' ? 'publishedAtDesc' : 'timelineDesc',
      },
      items: [
        {
          id: 'preview-1',
          title: t('ainews.preview.itemTitle'),
          originalTitle: 'AIHOT Public REST API 2.0 Preview Sample',
          summary: t('ainews.preview.itemSummary'),
          source: { name: 'AIHOT' },
          links: { aihot: 'https://aihot.news', original: 'https://aihot.news/agent?tab=api' },
          publishedAt: new Date().toISOString(),
          discoveredAt: new Date().toISOString(),
          category: 'ai-products',
          score: 88,
          selected: true,
          reason: t('ainews.preview.itemReason'),
          attribution: { name: 'AIHOT', url: 'https://aihot.news' },
        },
      ],
      page: { count: 1, hasMore: false, nextCursor: '' },
      cache: previewCacheMeta(),
    }
  }
  const payload = GoAINewsModels.ListItemsOptions.createFrom({
    mode: opts.mode ?? 'selected',
    category: opts.category ?? '',
    window: opts.window ?? '7d',
    by: opts.by ?? 'timeline',
    query: opts.query ?? '',
    limit: opts.limit ?? 30,
    cursor: opts.cursor ?? '',
    lang: opts.lang ?? 'zh',
    forceRefresh: opts.forceRefresh ?? false,
  })
  const raw = await AINewsListItems(payload)
  return raw as unknown as AINewsItemsResult
}

export async function fetchAINewsHotTopics(
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsHotTopicsResult> {
  if (!isWailsRuntime()) {
    const now = Date.now()
    return {
      schemaVersion: 1,
      count: 5,
      items: [
        {
          rank: 1,
          id: 'preview-hot-1',
          storyPublicId: 'preview-story-1',
          title: t('ainews.preview.hotTitle'),
          source: { name: 'AIHOT' },
          links: {
            aihot: 'https://aihot.news/hot',
            original: 'https://aihot.news/hot',
            story: 'https://aihot.news/hot',
          },
          sourceCount: 8,
          signalCount: 32,
          participantCount: 40,
          sourceNames: ['TechCrunch', 'The Verge', 'IT之家'],
          latestAt: new Date(now - 12 * 60_000).toISOString(),
        },
        {
          rank: 2,
          id: 'preview-hot-2',
          storyPublicId: 'preview-story-2',
          title: '开源本地 Agent 编排框架发布 2.0，支持多工具并发沙箱',
          source: { name: 'AIHOT' },
          links: {
            aihot: 'https://aihot.news/hot',
            original: 'https://aihot.news/hot',
            story: 'https://aihot.news/hot',
          },
          sourceCount: 6,
          signalCount: 24,
          participantCount: 28,
          sourceNames: ['Hacker News', 'GitHub', '量子位'],
          latestAt: new Date(now - 45 * 60_000).toISOString(),
        },
        {
          rank: 3,
          id: 'preview-hot-3',
          storyPublicId: 'preview-story-3',
          title: '端侧多模态小模型在消费级显卡实现实时语音与视觉理解',
          source: { name: 'AIHOT' },
          links: {
            aihot: 'https://aihot.news/hot',
            original: 'https://aihot.news/hot',
            story: 'https://aihot.news/hot',
          },
          sourceCount: 5,
          signalCount: 19,
          participantCount: 22,
          sourceNames: ['Ars Technica', '机器之心'],
          latestAt: new Date(now - 2 * 3600_000).toISOString(),
        },
        {
          rank: 4,
          id: 'preview-hot-4',
          storyPublicId: 'preview-story-4',
          title: '主流代码编辑器统一接入 MCP 协议，扩展生态进入标准阶段',
          source: { name: 'AIHOT' },
          links: {
            aihot: 'https://aihot.news/hot',
            original: 'https://aihot.news/hot',
            story: 'https://aihot.news/hot',
          },
          sourceCount: 4,
          signalCount: 15,
          participantCount: 19,
          sourceNames: ['InfoQ', 'V2EX'],
          latestAt: new Date(now - 4 * 3600_000).toISOString(),
        },
        {
          rank: 5,
          id: 'preview-hot-5',
          storyPublicId: 'preview-story-5',
          title: 'AI 编程基准评测新增真实仓库长上下文修复赛道',
          source: { name: 'AIHOT' },
          links: {
            aihot: 'https://aihot.news/hot',
            original: 'https://aihot.news/hot',
            story: 'https://aihot.news/hot',
          },
          sourceCount: 4,
          signalCount: 12,
          participantCount: 14,
          sourceNames: ['Papers with Code', '新智元'],
          latestAt: new Date(now - 6 * 3600_000).toISOString(),
        },
      ],
      cache: previewCacheMeta(),
    }
  }
  const raw = await AINewsHotTopics(lang, forceRefresh)
  return raw as unknown as AINewsHotTopicsResult
}

export async function fetchAINewsStory(
  publicId: string,
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsStoryResult> {
  if (!isWailsRuntime()) {
    return {
      schemaVersion: 1,
      story: {
        publicId,
        title: t('ainews.preview.storyTitle'),
        status: 'active',
        sourceCount: 3,
        reportCount: 4,
        firstReportAt: new Date(Date.now() - 86400_000).toISOString(),
        latestAt: new Date().toISOString(),
        latest: t('ainews.preview.storyLatest'),
        digest: t('ainews.preview.storyDigest'),
        digestUpdatedAt: new Date().toISOString(),
        links: { aihot: 'https://aihot.news/hot' },
        reports: [],
        storyline: [],
        related: [],
      },
      cache: previewCacheMeta(),
    }
  }
  const raw = await AINewsGetStory(publicId, lang, forceRefresh)
  return raw as unknown as AINewsStoryResult
}

export async function listAINewsDailies(
  limit = 30,
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsDailiesResult> {
  if (!isWailsRuntime()) {
    const today = new Date().toISOString().slice(0, 10)
    return {
      schemaVersion: 1,
      count: 1,
      items: [
        {
          date: today,
          generatedAt: new Date().toISOString(),
          leadTitle: t('ainews.preview.dailyTitle'),
          leadParagraph: t('ainews.preview.dailyListLead'),
          links: { aihot: 'https://aihot.news/daily' },
        },
      ],
      cache: previewCacheMeta(),
    }
  }
  const raw = await AINewsListDailies(limit, lang, forceRefresh)
  return raw as unknown as AINewsDailiesResult
}

export async function fetchAINewsDaily(
  date = '',
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsDailyResult> {
  if (!isWailsRuntime()) {
    const today = date || new Date().toISOString().slice(0, 10)
    return {
      schemaVersion: 1,
      report: {
        date: today,
        generatedAt: new Date().toISOString(),
        windowStart: new Date(Date.now() - 86400_000).toISOString(),
        windowEnd: new Date().toISOString(),
        links: { aihot: 'https://aihot.news/daily' },
        lead: {
          title: t('ainews.preview.dailyTitle'),
          leadParagraph: t('ainews.preview.dailyLead'),
        },
        sections: [],
        flashes: [],
        highlights: [],
      },
      cache: previewCacheMeta(),
    }
  }
  const raw = await AINewsGetDaily(date, lang, forceRefresh)
  return raw as unknown as AINewsDailyResult
}

export async function listAINewsPeriods(
  kind: 'weekly' | 'monthly',
  limit = 12,
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsPeriodListResult> {
  if (!isWailsRuntime()) {
    return {
      kind,
      schemaVersion: 1,
      count: 0,
      items: [],
      cache: previewCacheMeta(),
    }
  }
  const raw = await AINewsListPeriods(kind, limit, lang, forceRefresh)
  return raw as unknown as AINewsPeriodListResult
}

export async function fetchAINewsPeriod(
  kind: 'weekly' | 'monthly',
  id = '',
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsPeriodReportResult> {
  if (!isWailsRuntime()) {
    return {
      kind,
      schemaVersion: 1,
      report: {
        id: id || 'preview',
        periodStart: '',
        periodEnd: '',
        generatedAt: new Date().toISOString(),
        windowStart: '',
        windowEnd: '',
        links: { aihot: 'https://aihot.news' },
        headline: t('ainews.preview.periodHeadline'),
        overview: t('ainews.preview.periodOverview'),
        sections: [],
      },
      cache: previewCacheMeta(),
    }
  }
  const raw = await AINewsGetPeriod(kind, id, lang, forceRefresh)
  return raw as unknown as AINewsPeriodReportResult
}

export async function fetchAINewsResets(
  provider: AINewsResetProvider,
  recentOnly = true,
  forceRefresh = false,
): Promise<AINewsResetsResult> {
  if (!isWailsRuntime()) {
    return {
      provider,
      recentOnly,
      schemaVersion: 1,
      timezone: 'Asia/Shanghai',
      today: new Date().toISOString().slice(0, 10),
      checkedAt: new Date().toISOString(),
      historyFrom: new Date(Date.now() - 7 * 86400_000).toISOString(),
      count: 0,
      events: [],
      activities: [],
      monitor: {
        status: 'healthy',
        lastAttemptAt: new Date().toISOString(),
        lastCollectedAt: new Date().toISOString(),
        lastVerifiedAt: new Date().toISOString(),
        heldWindowCount: 0,
        pendingCount: 0,
        reviewCount: 0,
      },
      cache: previewCacheMeta(),
    }
  }
  const raw = await AINewsGetResets(provider, recentOnly, forceRefresh)
  return raw as unknown as AINewsResetsResult
}

/** 安全打开外部资讯链接（仅放行 http/https）。 */
export async function openNewsLink(rawUrl: string | null | undefined): Promise<boolean> {
  const safe = safeNewsUrl(rawUrl)
  if (!safe) return false
  if (isWailsRuntime()) {
    await openExternal(safe)
  } else {
    window.open(safe, '_blank', 'noopener,noreferrer')
  }
  return true
}

/** 复制安全链接到剪贴板。 */
export async function copyNewsLink(rawUrl: string | null | undefined): Promise<boolean> {
  const safe = safeNewsUrl(rawUrl)
  if (!safe) return false
  await copyText(safe)
  return true
}
