// Package ainews 对接 AIHOT 公共 REST API (https://aihot.news/openapi-v1.json)。
//
// 设计要点：
//   - 严格遵循 AIHOT 接口要求：每次请求携带 Accept-Encoding: gzip 与 aihot-api/2.0.0 User-Agent；
//   - 尊重响应的 Cache-Control (s-maxage / max-age) 与 ETag / If-None-Match 条件请求，
//     命中 304 Not Modified 直接刷新本地缓存时效，保护同 IP 每小时 150 次额度；
//   - 对相同缓存键合并并发请求（singleflight），避免前端同时打开多个标签时重复消费额度；
//   - 遇到 429 / 503 时按 Retry-After 进入进程级冷静期，遇到 566/567 给出明确限流提示；
//     断网或限流期间若本地已有缓存，自动降级返回陈旧副本并附带警告信息。
package ainews

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	// DefaultBaseURL 是 AIHOT 公共 API 的正式根地址。
	DefaultBaseURL = "https://aihot.news"
	// DefaultUserAgent 遵循 AIHOT OpenAPI 2.0.0 文档推荐的程序化客户端标识。
	DefaultUserAgent = "aihot-api/2.0.0"

	defaultTimeout      = 15 * time.Second
	maxResponseBytes    = 8 << 20 // 8 MiB 防护上限
	minDynamicTTL       = 60 * time.Second
	minArchiveListTTL   = 5 * time.Minute
	minFixedArchiveTTL  = 15 * time.Minute
	defaultRateCooldown = 60 * time.Second
	hourlyBlockCooldown = 5 * time.Minute
)

var (
	rePublicID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
	reDate     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reWeek     = regexp.MustCompile(`^\d{4}-W\d{2}$`)
	reMonth    = regexp.MustCompile(`^\d{4}-\d{2}$`)

	resetProviderPaths = map[string]string{
		"codex":       "/api/v1/codex-resets",
		"antigravity": "/api/v1/antigravity-resets",
		"claude":      "/api/v1/claude-resets",
		"grok-bot":    "/api/v1/grok-bot-resets",
	}
)

// Option 配置 Service 的可选参数（测试可注入本地 httptest 服务与时钟）。
type Option func(*Service)

// WithBaseURL 指定上游接口根地址。
func WithBaseURL(raw string) Option {
	return func(s *Service) {
		if trimmed := strings.TrimRight(strings.TrimSpace(raw), "/"); trimmed != "" {
			s.baseURL = trimmed
		}
	}
}

// WithHTTPClient 指定自定义 HTTP 客户端。
func WithHTTPClient(c *http.Client) Option {
	return func(s *Service) {
		if c != nil {
			s.httpClient = c
		}
	}
}

// WithUserAgent 指定自定义 User-Agent。
func WithUserAgent(ua string) Option {
	return func(s *Service) {
		if trimmed := strings.TrimSpace(ua); trimmed != "" {
			s.userAgent = trimmed
		}
	}
}

// WithClock 指定时钟来源（默认 time.Now），便于单元测试确定性验证缓存与退避。
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.now = fn
		}
	}
}

type inflightCall struct {
	done chan struct{}
	body []byte
	meta CacheMeta
	err  error
}

// Service 提供 AIHOT 新闻读取与缓存能力。
type Service struct {
	baseURL    string
	userAgent  string
	httpClient *http.Client
	cache      *responseCache
	now        func() time.Time

	inflightMu sync.Mutex
	inflight   map[string]*inflightCall

	cooldownMu     sync.RWMutex
	cooldownUntil  time.Time
	cooldownReason string
}

// New 创建 AI 新闻服务。db 为共享的工作台库连接，允许为 nil（退化为纯内存缓存）。
func New(db *sql.DB, opts ...Option) (*Service, error) {
	cache, err := newResponseCache(db)
	if err != nil {
		return nil, err
	}
	s := &Service{
		baseURL:   DefaultBaseURL,
		userAgent: DefaultUserAgent,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
		cache:    cache,
		now:      time.Now,
		inflight: make(map[string]*inflightCall),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

// Close 实现与其他模块一致的生命周期收尾接口。
// 底层 SQLite 连接归 store.Store 统一管理，此处不关闭共享连接。
func (s *Service) Close() error {
	return nil
}

// ---------------------------------------------------------------------------
// 领域查询方法
// ---------------------------------------------------------------------------

// ListItems 获取 AIHOT 最新公开资讯（支持精选/全部、分类、时间窗、搜索与游标分页）。
func (s *Service) ListItems(ctx context.Context, opts ListItemsOptions) (*ItemsResult, error) {
	mode := normalizeMode(opts.Mode)
	window := normalizeWindow(opts.Window)
	by := normalizeBy(opts.By)
	lang := normalizeLang(opts.Lang)
	limit := clampInt(opts.Limit, 1, 100, 30)

	q := strings.TrimSpace(opts.Query)
	if q != "" {
		n := utf8.RuneCountInString(q)
		if n < 2 {
			return nil, errors.New("搜索关键词至少需要 2 个字符")
		}
		if n > 200 {
			return nil, errors.New("搜索关键词不能超过 200 个字符")
		}
	}

	params := url.Values{}
	params.Set("mode", mode)
	params.Set("window", window)
	params.Set("by", by)
	params.Set("limit", strconv.Itoa(limit))
	params.Set("lang", lang)
	if cat := strings.TrimSpace(opts.Category); cat != "" {
		params.Set("category", cat)
	}
	if q != "" {
		params.Set("q", q)
	}
	if cursor := strings.TrimSpace(opts.Cursor); cursor != "" {
		params.Set("cursor", cursor)
	}

	body, meta, err := s.fetchJSON(ctx, "/api/v1/items", params, minDynamicTTL, opts.ForceRefresh)
	if err != nil {
		return nil, err
	}
	var res ItemsResult
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("解析最新资讯数据失败: %w", err)
	}
	if res.Items == nil {
		res.Items = []Item{}
	}
	res.Cache = meta
	return &res, nil
}

// HotTopics 获取当前多信源热点事件 Top 10。
func (s *Service) HotTopics(ctx context.Context, lang string, forceRefresh bool) (*HotTopicsResult, error) {
	params := url.Values{}
	params.Set("lang", normalizeLang(lang))

	body, meta, err := s.fetchJSON(ctx, "/api/v1/hot-topics", params, minDynamicTTL, forceRefresh)
	if err != nil {
		return nil, err
	}
	var res HotTopicsResult
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("解析热点事件数据失败: %w", err)
	}
	if res.Items == nil {
		res.Items = []HotTopic{}
	}
	for i := range res.Items {
		if res.Items[i].SourceNames == nil {
			res.Items[i].SourceNames = []string{}
		}
	}
	res.Cache = meta
	return &res, nil
}

// GetStory 获取单个热点事件的 AI 综述、报道时间线及前后关联事件。
func (s *Service) GetStory(ctx context.Context, publicID, lang string, forceRefresh bool) (*StoryResult, error) {
	id := strings.TrimSpace(publicID)
	if !rePublicID.MatchString(id) {
		return nil, fmt.Errorf("无效的事件标识: %q", publicID)
	}
	params := url.Values{}
	params.Set("lang", normalizeLang(lang))

	path := "/api/v1/stories/" + url.PathEscape(id)
	body, meta, err := s.fetchJSON(ctx, path, params, minDynamicTTL, forceRefresh)
	if err != nil {
		return nil, err
	}
	var res StoryResult
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("解析事件脉络数据失败: %w", err)
	}
	if res.Story.Reports == nil {
		res.Story.Reports = []StoryReport{}
	}
	if res.Story.Storyline == nil {
		res.Story.Storyline = []StoryNeighbor{}
	}
	if res.Story.Related == nil {
		res.Story.Related = []StoryNeighbor{}
	}
	res.Cache = meta
	return &res, nil
}

// ListDailies 获取日报归档期次列表。
func (s *Service) ListDailies(ctx context.Context, limit int, lang string, forceRefresh bool) (*DailiesResult, error) {
	params := url.Values{}
	params.Set("limit", strconv.Itoa(clampInt(limit, 1, 180, 30)))
	params.Set("lang", normalizeLang(lang))

	body, meta, err := s.fetchJSON(ctx, "/api/v1/dailies", params, minArchiveListTTL, forceRefresh)
	if err != nil {
		return nil, err
	}
	var res DailiesResult
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("解析日报归档列表失败: %w", err)
	}
	if res.Items == nil {
		res.Items = []DailyEntry{}
	}
	res.Cache = meta
	return &res, nil
}

// GetDaily 获取指定日期（YYYY-MM-DD）或最新一期（date 为空）的日报内容。
func (s *Service) GetDaily(ctx context.Context, date, lang string, forceRefresh bool) (*DailyResult, error) {
	d := strings.TrimSpace(date)
	path := "/api/v1/dailies/latest"
	minTTL := minArchiveListTTL
	if d != "" {
		if !reDate.MatchString(d) {
			return nil, fmt.Errorf("无效的日报日期格式（应为 YYYY-MM-DD）: %q", date)
		}
		path = "/api/v1/dailies/" + d
		minTTL = minFixedArchiveTTL
	}

	params := url.Values{}
	params.Set("lang", normalizeLang(lang))

	body, meta, err := s.fetchJSON(ctx, path, params, minTTL, forceRefresh)
	if err != nil {
		return nil, err
	}
	var res DailyResult
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("解析日报正文失败: %w", err)
	}
	if res.Report.Sections == nil {
		res.Report.Sections = []DailySection{}
	}
	for i := range res.Report.Sections {
		if res.Report.Sections[i].Items == nil {
			res.Report.Sections[i].Items = []DailySectionItem{}
		}
	}
	if res.Report.Flashes == nil {
		res.Report.Flashes = []DailyFlash{}
	}
	if res.Report.Highlights == nil {
		res.Report.Highlights = []DailySectionItem{}
	}
	res.Cache = meta
	return &res, nil
}

// ListPeriods 获取周报（weekly）或月报（monthly）的归档列表。
func (s *Service) ListPeriods(ctx context.Context, kind string, limit int, lang string, forceRefresh bool) (*PeriodListResult, error) {
	k, path, err := periodListEndpoint(kind)
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("limit", strconv.Itoa(clampInt(limit, 1, 60, 12)))
	params.Set("lang", normalizeLang(lang))

	body, meta, err := s.fetchJSON(ctx, path, params, minArchiveListTTL, forceRefresh)
	if err != nil {
		return nil, err
	}
	var res PeriodListResult
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("解析%s归档列表失败: %w", periodKindLabel(k), err)
	}
	res.Kind = k
	if res.Items == nil {
		res.Items = []PeriodEntry{}
	}
	for i := range res.Items {
		if res.Items[i].ID == "" {
			if k == "weekly" {
				res.Items[i].ID = res.Items[i].Week
			} else {
				res.Items[i].ID = res.Items[i].Month
			}
		}
	}
	res.Cache = meta
	return &res, nil
}

// GetPeriod 获取指定期次或最新一期（id 为空）的周报/月报正文。
func (s *Service) GetPeriod(ctx context.Context, kind, id, lang string, forceRefresh bool) (*PeriodReportResult, error) {
	k, basePath, err := periodListEndpoint(kind)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(id)
	path := basePath + "/latest"
	minTTL := minArchiveListTTL
	if trimmed != "" {
		if k == "weekly" && !reWeek.MatchString(trimmed) {
			return nil, fmt.Errorf("无效的周报期次格式（应为 YYYY-Www）: %q", id)
		}
		if k == "monthly" && !reMonth.MatchString(trimmed) {
			return nil, fmt.Errorf("无效的月报期次格式（应为 YYYY-MM）: %q", id)
		}
		path = basePath + "/" + trimmed
		minTTL = minFixedArchiveTTL
	}

	params := url.Values{}
	params.Set("lang", normalizeLang(lang))

	body, meta, err := s.fetchJSON(ctx, path, params, minTTL, forceRefresh)
	if err != nil {
		return nil, err
	}
	var res PeriodReportResult
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("解析%s正文失败: %w", periodKindLabel(k), err)
	}
	res.Kind = k
	if res.Report.ID == "" {
		if k == "weekly" {
			res.Report.ID = res.Report.Week
		} else {
			res.Report.ID = res.Report.Month
		}
	}
	if res.Report.Sections == nil {
		res.Report.Sections = []PeriodSection{}
	}
	for i := range res.Report.Sections {
		if res.Report.Sections[i].Items == nil {
			res.Report.Sections[i].Items = []PeriodReportItem{}
		}
	}
	res.Cache = meta
	return &res, nil
}

// GetResets 获取指定产品的额度重置监控事件。
// provider 取值：codex | antigravity | claude | grok-bot。
// recentOnly 为 true 时优先调用 /recent 轻量端点（OpenAPI 推荐默认用法）。
func (s *Service) GetResets(ctx context.Context, provider string, recentOnly bool, forceRefresh bool) (*ResetsResult, error) {
	p := strings.ToLower(strings.TrimSpace(provider))
	basePath, ok := resetProviderPaths[p]
	if !ok {
		return nil, fmt.Errorf("不支持的额度重置监控目标: %q", provider)
	}
	path := basePath
	if recentOnly {
		path += "/recent"
	}

	body, meta, err := s.fetchJSON(ctx, path, nil, minDynamicTTL, forceRefresh)
	if err != nil {
		return nil, err
	}
	var res ResetsResult
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("解析额度重置数据失败: %w", err)
	}
	res.Provider = p
	res.RecentOnly = recentOnly
	if res.Events == nil {
		res.Events = []ResetEvent{}
	}
	for i := range res.Events {
		if res.Events[i].Posts == nil {
			res.Events[i].Posts = []ResetPost{}
		}
		for j := range res.Events[i].Posts {
			if res.Events[i].Posts[j].Context == nil {
				res.Events[i].Posts[j].Context = []ResetContextPost{}
			}
		}
	}
	if res.Activities == nil {
		res.Activities = []ResetActivity{}
	}
	for i := range res.Activities {
		if res.Activities[i].EventIDs == nil {
			res.Activities[i].EventIDs = []string{}
		}
		if res.Activities[i].Context == nil {
			res.Activities[i].Context = []ResetContextPost{}
		}
	}
	res.Cache = meta
	return &res, nil
}

// ---------------------------------------------------------------------------
// 核心 HTTP 获取 + 条件缓存 + 单飞去重 + 限流退避
// ---------------------------------------------------------------------------

func (s *Service) fetchJSON(ctx context.Context, path string, params url.Values, minTTL time.Duration, forceRefresh bool) ([]byte, CacheMeta, error) {
	relURL := path
	if len(params) > 0 {
		// url.Values.Encode 按键字典序输出，天然适合作为稳定缓存键。
		relURL += "?" + params.Encode()
	}

	now := s.now().UTC()
	cached, hasCached := s.cache.get(relURL)
	if hasCached && !forceRefresh && now.Before(cached.ExpiresAt) {
		return cached.Body, CacheMeta{
			FromCache: true,
			Stale:     false,
			FetchedAt: cached.FetchedAt.Format(time.RFC3339),
			ExpiresAt: cached.ExpiresAt.Format(time.RFC3339),
		}, nil
	}

	// 同键并发合并：避免多组件同时拉取相同接口重复消耗 AIHOT 额度。
	flightKey := relURL
	if forceRefresh {
		flightKey += "#refresh"
	}

	s.inflightMu.Lock()
	if existing, ok := s.inflight[flightKey]; ok {
		s.inflightMu.Unlock()
		select {
		case <-existing.done:
			return existing.body, existing.meta, existing.err
		case <-ctx.Done():
			return nil, CacheMeta{}, ctx.Err()
		}
	}
	call := &inflightCall{done: make(chan struct{})}
	s.inflight[flightKey] = call
	s.inflightMu.Unlock()

	body, meta, err := s.doFetch(ctx, relURL, cached, hasCached, minTTL)

	call.body = body
	call.meta = meta
	call.err = err
	close(call.done)

	s.inflightMu.Lock()
	delete(s.inflight, flightKey)
	s.inflightMu.Unlock()

	return body, meta, err
}

func (s *Service) doFetch(ctx context.Context, relURL string, cached cacheEntry, hasCached bool, minTTL time.Duration) ([]byte, CacheMeta, error) {
	now := s.now().UTC()

	// 冷静期检查：遇到 429/503/566/567 后不再继续打上游，有缓存则降级返回陈旧副本。
	if wait, reason, active := s.activeCooldown(now); active {
		msg := fmt.Sprintf("%s（约 %d 秒后再试）", reason, int(wait.Seconds())+1)
		if hasCached {
			return cached.Body, staleMeta(cached, msg), nil
		}
		return nil, CacheMeta{}, errors.New(msg)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+relURL, nil)
	if err != nil {
		return nil, CacheMeta{}, fmt.Errorf("构造 AIHOT 请求失败: %w", err)
	}
	req.Header.Set("User-Agent", s.userAgent)
	req.Header.Set("Accept", "application/json")
	// AIHOT 强制要求压缩响应；未带 Accept-Encoding 会返回 406 compression_required。
	req.Header.Set("Accept-Encoding", "gzip")
	if hasCached && cached.ETag != "" {
		req.Header.Set("If-None-Match", cached.ETag)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		warn := fmt.Sprintf("连接 AIHOT 失败：%v", err)
		if hasCached {
			return cached.Body, staleMeta(cached, warn+"，当前展示本地缓存"), nil
		}
		return nil, CacheMeta{}, fmt.Errorf("请求 AIHOT 失败：%w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	fetchedAt := s.now().UTC()
	ttl := computeTTL(resp.Header.Get("Cache-Control"), minTTL)
	expiresAt := fetchedAt.Add(ttl)

	if resp.StatusCode == http.StatusNotModified && hasCached {
		etag := strings.TrimSpace(resp.Header.Get("ETag"))
		updated, ok := s.cache.touch(relURL, fetchedAt, expiresAt, etag)
		if !ok {
			updated = cached
			updated.FetchedAt = fetchedAt
			updated.ExpiresAt = expiresAt
		}
		return updated.Body, CacheMeta{
			FromCache: true,
			Stale:     false,
			FetchedAt: updated.FetchedAt.Format(time.RFC3339),
			ExpiresAt: updated.ExpiresAt.Format(time.RFC3339),
		}, nil
	}

	rawBody, readErr := readResponseBody(resp)
	if readErr != nil {
		if hasCached {
			return cached.Body, staleMeta(cached, fmt.Sprintf("读取 AIHOT 响应失败：%v，当前展示本地缓存", readErr)), nil
		}
		return nil, CacheMeta{}, fmt.Errorf("读取 AIHOT 响应失败：%w", readErr)
	}

	if resp.StatusCode != http.StatusOK {
		apiErr := s.handleErrorStatus(resp.StatusCode, resp.Header, rawBody, fetchedAt)
		if hasCached && resp.StatusCode >= 429 {
			return cached.Body, staleMeta(cached, apiErr.Error()+"，当前展示本地缓存"), nil
		}
		return nil, CacheMeta{}, apiErr
	}

	etag := strings.TrimSpace(resp.Header.Get("ETag"))
	entry := cacheEntry{
		Body:      rawBody,
		ETag:      etag,
		FetchedAt: fetchedAt,
		ExpiresAt: expiresAt,
	}
	if ttl > 0 || etag != "" {
		s.cache.put(relURL, entry)
	}

	return rawBody, CacheMeta{
		FromCache: false,
		Stale:     false,
		FetchedAt: fetchedAt.Format(time.RFC3339),
		ExpiresAt: expiresAt.Format(time.RFC3339),
	}, nil
}

func (s *Service) handleErrorStatus(status int, header http.Header, body []byte, now time.Time) error {
	var prob Problem
	_ = json.Unmarshal(body, &prob)

	switch status {
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		wait := parseRetryAfter(header.Get("Retry-After"), prob.RetryAfter, now)
		reason := "AIHOT 请求过于频繁，已触发限流保护"
		if status == http.StatusServiceUnavailable {
			reason = "AIHOT 服务暂时繁忙"
		}
		s.setCooldown(now.Add(wait), reason)
		return fmt.Errorf("%s，请 %d 秒后再试", reason, int(wait.Seconds()))
	case 566, 567:
		reason := "当前 IP 已触发 AIHOT 每小时访问上限（150 次/小时），源站暂时暂停访问"
		s.setCooldown(now.Add(hourlyBlockCooldown), reason)
		return errors.New(reason)
	case http.StatusNotAcceptable:
		return errors.New("AIHOT 拒绝了未压缩请求（406），请稍后重试")
	case http.StatusNotFound:
		if prob.Detail != "" {
			return fmt.Errorf("未找到对应资讯内容：%s", prob.Detail)
		}
		return errors.New("未找到对应的 AIHOT 资讯或期次")
	case http.StatusBadRequest:
		if prob.Detail != "" {
			return fmt.Errorf("查询参数无效：%s", prob.Detail)
		}
		return errors.New("查询参数无效，请检查筛选条件")
	default:
		if prob.Detail != "" {
			return fmt.Errorf("AIHOT 接口异常（HTTP %d）：%s", status, prob.Detail)
		}
		return fmt.Errorf("AIHOT 接口返回异常状态（HTTP %d）", status)
	}
}

func (s *Service) activeCooldown(now time.Time) (time.Duration, string, bool) {
	s.cooldownMu.RLock()
	defer s.cooldownMu.RUnlock()
	if now.Before(s.cooldownUntil) {
		return s.cooldownUntil.Sub(now), s.cooldownReason, true
	}
	return 0, "", false
}

func (s *Service) setCooldown(until time.Time, reason string) {
	s.cooldownMu.Lock()
	defer s.cooldownMu.Unlock()
	if until.After(s.cooldownUntil) {
		s.cooldownUntil = until
		s.cooldownReason = reason
	}
}

// ---------------------------------------------------------------------------
// 辅助函数
// ---------------------------------------------------------------------------

func readResponseBody(resp *http.Response) ([]byte, error) {
	var r io.Reader = resp.Body
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Encoding")), "gzip") {
		gr, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("解压 gzip 响应失败: %w", err)
		}
		defer func() { _ = gr.Close() }()
		r = gr
	}
	data, err := io.ReadAll(io.LimitReader(r, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxResponseBytes {
		return nil, errors.New("响应体超过大小上限")
	}
	return data, nil
}

func computeTTL(cacheControl string, minTTL time.Duration) time.Duration {
	cc := strings.ToLower(cacheControl)
	if strings.Contains(cc, "no-store") {
		return 0
	}
	var sMax, maxAge int
	hasSMax, hasMax := false, false
	for _, part := range strings.Split(cc, ",") {
		kv := strings.TrimSpace(part)
		if strings.HasPrefix(kv, "s-maxage=") {
			if n, err := strconv.Atoi(strings.TrimPrefix(kv, "s-maxage=")); err == nil && n >= 0 {
				sMax = n
				hasSMax = true
			}
		} else if strings.HasPrefix(kv, "max-age=") {
			if n, err := strconv.Atoi(strings.TrimPrefix(kv, "max-age=")); err == nil && n >= 0 {
				maxAge = n
				hasMax = true
			}
		}
	}
	var parsed time.Duration
	switch {
	case hasSMax:
		parsed = time.Duration(sMax) * time.Second
	case hasMax:
		parsed = time.Duration(maxAge) * time.Second
	}
	if parsed < minTTL {
		return minTTL
	}
	return parsed
}

func parseRetryAfter(headerVal string, problemSec int, now time.Time) time.Duration {
	if s := strings.TrimSpace(headerVal); s != "" {
		if sec, err := strconv.Atoi(s); err == nil && sec > 0 {
			return time.Duration(sec) * time.Second
		}
		if t, err := http.ParseTime(s); err == nil && t.After(now) {
			return t.Sub(now)
		}
	}
	if problemSec > 0 {
		return time.Duration(problemSec) * time.Second
	}
	return defaultRateCooldown
}

func staleMeta(e cacheEntry, warning string) CacheMeta {
	return CacheMeta{
		FromCache: true,
		Stale:     true,
		FetchedAt: e.FetchedAt.Format(time.RFC3339),
		ExpiresAt: e.ExpiresAt.Format(time.RFC3339),
		Warning:   warning,
	}
}

func normalizeMode(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), "all") {
		return "all"
	}
	return "selected"
}

func normalizeWindow(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), "24h") {
		return "24h"
	}
	return "7d"
}

func normalizeBy(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), "published") {
		return "published"
	}
	return "timeline"
}

func normalizeLang(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), "en") {
		return "en"
	}
	return "zh"
}

func clampInt(v, minV, maxV, def int) int {
	if v <= 0 {
		return def
	}
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func periodListEndpoint(kind string) (string, string, error) {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "weekly":
		return "weekly", "/api/v1/weeklies", nil
	case "monthly":
		return "monthly", "/api/v1/monthlies", nil
	default:
		return "", "", fmt.Errorf("不支持的周期简报类型: %q（仅支持 weekly / monthly）", kind)
	}
}

func periodKindLabel(kind string) string {
	if kind == "monthly" {
		return "月报"
	}
	return "周报"
}
