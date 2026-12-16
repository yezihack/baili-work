package app

import (
	"context"
	"fmt"
	"time"

	"github.com/yezihack/baili-work/internal/ainews"
)

// ---------------------------------------------------------------------------
// AI 新闻 API（数据源：AIHOT Public REST API v1）
// ---------------------------------------------------------------------------

const aiNewsRequestTimeout = 20 * time.Second

func (a *App) aiNewsService() (*ainews.Service, error) {
	if a.aiNews == nil {
		return nil, fmt.Errorf("AI 新闻模块尚未加载；若刚在基础设置中开启，请重启应用生效")
	}
	return a.aiNews, nil
}

// AINewsListItems 获取 AIHOT 最新资讯列表（支持编辑精选/全部动态、分类、时间窗、关键词与翻页）。
func (a *App) AINewsListItems(opts ainews.ListItemsOptions) (*ainews.ItemsResult, error) {
	svc, err := a.aiNewsService()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), aiNewsRequestTimeout)
	defer cancel()
	res, err := svc.ListItems(ctx, opts)
	if err != nil {
		a.log.Warn().Err(err).Str("mode", opts.Mode).Str("category", opts.Category).Msg("拉取 AIHOT 最新资讯失败")
		return nil, err
	}
	return res, nil
}

// AINewsHotTopics 获取 AIHOT 当前多信源热点 Top 10。
func (a *App) AINewsHotTopics(lang string, forceRefresh bool) (*ainews.HotTopicsResult, error) {
	svc, err := a.aiNewsService()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), aiNewsRequestTimeout)
	defer cancel()
	res, err := svc.HotTopics(ctx, lang, forceRefresh)
	if err != nil {
		a.log.Warn().Err(err).Str("lang", lang).Msg("拉取 AIHOT 热点事件失败")
		return nil, err
	}
	return res, nil
}

// AINewsGetStory 获取单个热点事件的来龙去脉、AI 综述与报道时间线。
func (a *App) AINewsGetStory(publicID string, lang string, forceRefresh bool) (*ainews.StoryResult, error) {
	svc, err := a.aiNewsService()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), aiNewsRequestTimeout)
	defer cancel()
	res, err := svc.GetStory(ctx, publicID, lang, forceRefresh)
	if err != nil {
		a.log.Warn().Err(err).Str("publicId", publicID).Msg("拉取 AIHOT 事件脉络失败")
		return nil, err
	}
	return res, nil
}

// AINewsListDailies 获取日报归档列表。
func (a *App) AINewsListDailies(limit int, lang string, forceRefresh bool) (*ainews.DailiesResult, error) {
	svc, err := a.aiNewsService()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), aiNewsRequestTimeout)
	defer cancel()
	res, err := svc.ListDailies(ctx, limit, lang, forceRefresh)
	if err != nil {
		a.log.Warn().Err(err).Msg("拉取 AIHOT 日报列表失败")
		return nil, err
	}
	return res, nil
}

// AINewsGetDaily 获取指定日期（YYYY-MM-DD）或最新一期（date 留空）的日报正文。
func (a *App) AINewsGetDaily(date string, lang string, forceRefresh bool) (*ainews.DailyResult, error) {
	svc, err := a.aiNewsService()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), aiNewsRequestTimeout)
	defer cancel()
	res, err := svc.GetDaily(ctx, date, lang, forceRefresh)
	if err != nil {
		a.log.Warn().Err(err).Str("date", date).Msg("拉取 AIHOT 日报正文失败")
		return nil, err
	}
	return res, nil
}

// AINewsListPeriods 获取周报（weekly）或月报（monthly）的归档列表。
func (a *App) AINewsListPeriods(kind string, limit int, lang string, forceRefresh bool) (*ainews.PeriodListResult, error) {
	svc, err := a.aiNewsService()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), aiNewsRequestTimeout)
	defer cancel()
	res, err := svc.ListPeriods(ctx, kind, limit, lang, forceRefresh)
	if err != nil {
		a.log.Warn().Err(err).Str("kind", kind).Msg("拉取 AIHOT 周期简报列表失败")
		return nil, err
	}
	return res, nil
}

// AINewsGetPeriod 获取指定期次或最新一期（id 留空）的周报/月报正文。
func (a *App) AINewsGetPeriod(kind string, id string, lang string, forceRefresh bool) (*ainews.PeriodReportResult, error) {
	svc, err := a.aiNewsService()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), aiNewsRequestTimeout)
	defer cancel()
	res, err := svc.GetPeriod(ctx, kind, id, lang, forceRefresh)
	if err != nil {
		a.log.Warn().Err(err).Str("kind", kind).Str("id", id).Msg("拉取 AIHOT 周期简报正文失败")
		return nil, err
	}
	return res, nil
}

// AINewsGetResets 获取 Codex / Antigravity / Claude / Grok Bot 的额度重置监控事件。
func (a *App) AINewsGetResets(provider string, recentOnly bool, forceRefresh bool) (*ainews.ResetsResult, error) {
	svc, err := a.aiNewsService()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), aiNewsRequestTimeout)
	defer cancel()
	res, err := svc.GetResets(ctx, provider, recentOnly, forceRefresh)
	if err != nil {
		a.log.Warn().Err(err).Str("provider", provider).Bool("recentOnly", recentOnly).Msg("拉取 AIHOT 额度重置监控失败")
		return nil, err
	}
	return res, nil
}
