// Package collector 抓取 trendshift.io 的六个榜单并归一化为仓库快照记录。
//
// 本包取代原先的 trendshift-data/scripts/collector.py，用纯 net/http 实现，
// 不引入第三方依赖，也不碰数据库——入库由 internal/trendstore 负责。
//
// 三种数据入口，按页选用：
//
//  1. Flight initialData —— daily / weekly / monthly / yearly
//     最完整：rank / score / stars / forks / stars_gained / tags / language
//  2. Flight repositories —— github-trending
//     字段最丰富：best_ranking / featured_count / contributors / license
//  3. Flight data —— live-mentions（结构与 repositories 一致，无 rank 字段）
//
// 另有 JSON-LD ItemList 兜底（字段有缺失，但至少拿到名单）。
package collector

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// userAgent 抓取用的 User-Agent。站点对浏览器 UA 与常规浏览器请求头更友好，
// 缺 UA 时会返回精简版页面甚至拦截。
const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 " +
	"(KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

// ParserKind 决定某榜用哪种解析器提取数据数组。
type ParserKind int

const (
	// ParserInitialData 提取 Flight 的 "initialData" 数组。
	ParserInitialData ParserKind = iota
	// ParserRepositories 提取 Flight 的 "repositories" 数组。
	ParserRepositories
	// ParserData 提取 Flight 的 "data" 数组（live-mentions 页用）。
	ParserData
)

// SourcePage 一个榜单页面的定义。
type SourcePage struct {
	// Key 榜单标识，同时作为 snapshots.source 落库。
	Key string
	// Label 展示名。
	Label string
	// URL 页面地址。
	URL string
	// Parser 该页使用的解析器。
	Parser ParserKind
}

// SourcePages 六榜定义，移植自 collector.py 的 SOURCE_PAGES。
var SourcePages = map[string]SourcePage{
	"daily": {
		Key: "daily", Label: "今日榜",
		URL: "https://trendshift.io/", Parser: ParserInitialData,
	},
	"weekly": {
		Key: "weekly", Label: "周榜",
		URL: "https://trendshift.io/weekly", Parser: ParserInitialData,
	},
	"monthly": {
		Key: "monthly", Label: "月榜",
		URL: "https://trendshift.io/monthly", Parser: ParserInitialData,
	},
	"yearly": {
		Key: "yearly", Label: "年榜",
		URL: "https://trendshift.io/yearly", Parser: ParserInitialData,
	},
	"live-mentions": {
		Key: "live-mentions", Label: "实时提及",
		URL: "https://trendshift.io/live-mentions", Parser: ParserData,
	},
	"github-trending": {
		Key: "github-trending", Label: "GitHub 趋势",
		URL: "https://trendshift.io/github-trending-repositories", Parser: ParserRepositories,
	},
}

// SourceOrder 榜单抓取与展示顺序，移植自 collector.py 的 SOURCE_ORDER。
var SourceOrder = []string{
	"daily", "weekly", "monthly", "yearly", "live-mentions", "github-trending",
}

// Client 抓取客户端。零值不可用，请用 NewClient 构造。
type Client struct {
	client *http.Client
	// retries 单次抓取的重试次数（总尝试次数 = retries）。
	retries int
	// retryDelay 重试间隔基数，第 n 次重试等待 retryDelay*n。
	retryDelay time.Duration
	// ua User-Agent。
	ua string
}

// NewClient 构造抓取客户端。
//
// timeout 为单次请求超时；retries < 1 时按 1 次处理（不重试）。
func NewClient(timeout time.Duration, retries int) *Client {
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	if retries < 1 {
		retries = 1
	}
	return &Client{
		client:     &http.Client{Timeout: timeout},
		retries:    retries,
		retryDelay: 2 * time.Second,
		ua:         userAgent,
	}
}

// FetchHTML 抓取页面 HTML，带 UA、超时与重试。
//
// 重试间隔随尝试次数线性递增（2s、4s…），与 Python 版 fetch_html 行为一致。
func (c *Client) FetchHTML(ctx context.Context, url string) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= c.retries; attempt++ {
		if attempt > 1 {
			select {
			case <-ctx.Done():
				return "", fmt.Errorf("抓取 %s 被取消: %w", url, ctx.Err())
			case <-time.After(time.Duration(attempt-1) * c.retryDelay):
			}
		}
		html, err := c.fetchOnce(ctx, url)
		if err == nil {
			return html, nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("抓取失败 %s: %w", url, lastErr)
}

// fetchOnce 执行一次 HTTP GET 并读取响应体。
func (c *Client) fetchOnce(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("User-Agent", c.ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	// 限制读取上限，避免异常响应撑爆内存（榜单页正常在几百 KB）。
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return "", fmt.Errorf("读取响应体失败: %w", err)
	}
	return string(data), nil
}

// SourceResult 单个榜单的抓取结果。
type SourceResult struct {
	// Source 榜单标识。
	Source string
	// Records 归一化后的记录（可能为空——该榜当天无数据）。
	Records []RepoRecord
	// Err 该榜的失败原因；单榜失败不影响其他榜。
	Err error
}

// FetchAll 抓取全部六个榜单。
//
// 单榜失败不影响其他榜：失败时该榜的 Err 非空、Records 为空，
// 便于上层一次性报告「哪些榜成功、哪些失败」。
//
// delay 为相邻两榜之间的间隔（避免连续请求触发风控）；onProgress
// 每完成一榜回调一次（可为 nil）。
func (c *Client) FetchAll(
	ctx context.Context,
	snapshotDate string,
	capturedAt string,
	delay time.Duration,
	onProgress func(src string, count int, err error),
) []SourceResult {
	results := make([]SourceResult, 0, len(SourceOrder))
	for i, src := range SourceOrder {
		if i > 0 && delay > 0 {
			select {
			case <-ctx.Done():
				return results
			case <-time.After(delay):
			}
		}
		records, err := c.FetchSource(ctx, src, snapshotDate, capturedAt)
		results = append(results, SourceResult{Source: src, Records: records, Err: err})
		if onProgress != nil {
			onProgress(src, len(records), err)
		}
	}
	return results
}

// FetchSource 抓取并归一化单个榜单。
//
// 解析顺序：按该榜的 Parser 提取 Flight 数组 → 失败则退回 JSON-LD 兜底 →
// 都失败则返回明确错误（供 UI 告警）。
func (c *Client) FetchSource(ctx context.Context, source, snapshotDate, capturedAt string) ([]RepoRecord, error) {
	page, ok := SourcePages[source]
	if !ok {
		return nil, fmt.Errorf("未知榜单 %q", source)
	}
	html, err := c.FetchHTML(ctx, page.URL)
	if err != nil {
		return nil, err
	}

	// 按该页的解析器提取主数据。
	rows, ok, parseErr := extractByParser(html, page.Parser)
	if ok {
		return normalizeRows(page.Key, rows, snapshotDate, capturedAt), nil
	}

	// 兜底：JSON-LD（字段有缺失，但至少拿到名单）。
	if lds := ExtractJSONLD(html); len(lds) > 0 {
		return normalizeJSONLD(page.Key, lds, snapshotDate, capturedAt), nil
	}

	// 都失败：把 Flight 解析的具体原因带上，便于定位是站点改版还是网络问题。
	if parseErr != nil {
		return nil, fmt.Errorf("%s 未解析到任何数据（Flight 载荷解析失败：%w；%d 字符页面）",
			source, parseErr, len(html))
	}
	return nil, fmt.Errorf("%s 未解析到任何数据（%d 字符页面）", source, len(html))
}

// extractByParser 按解析器类型从 HTML 中提取数据数组。
//
// 返回值 (rows, ok)：ok=false 表示该 key 不存在或解析失败，
// 调用方据此走 JSON-LD 兜底。err 用于区分「key 不存在」与「解析出错」，
// 让上层能给出准确的错误信息而不是笼统的「未解析到任何数据」。
func extractByParser(html string, p ParserKind) ([]map[string]any, bool, error) {
	blob := DecodeFlight(html)
	var (
		rows []map[string]any
		err  error
	)
	switch p {
	case ParserRepositories:
		rows, err = ExtractJSONArray(blob, "repositories")
	case ParserData:
		rows, err = ExtractJSONArray(blob, "data")
	default:
		rows, err = ExtractJSONArray(blob, "initialData")
	}
	if err != nil {
		return nil, false, err
	}
	if len(rows) == 0 {
		return nil, false, nil
	}
	return rows, true, nil
}

// ---------------------------------------------------------------------------
// 小工具
// ---------------------------------------------------------------------------

// joinRepoURL 拼出仓库的 GitHub 地址。
func joinRepoURL(fullName string) string {
	return "https://github.com/" + fullName
}

// cleanText 折叠空白并去除首尾空格；空串归一为 ""。
//
// Python 版 _clean 把空串归一为 None（NULL），Go 侧统一用空串表示缺省，
// 落库时再转成 NULL。
func cleanText(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
