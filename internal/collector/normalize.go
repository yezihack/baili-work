package collector

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// RepoRecord 归一化后的仓库快照记录，字段与 DuckDB snapshots 表一一对应。
//
// 数值字段用指针表示「无值」：站点的同一字段在不同榜单上可能缺失
// （如 live-mentions 没有 score），需要区分「0」与「缺失」。
type RepoRecord struct {
	// Source 榜单标识。
	Source string
	// SnapshotDate 快照归属日期 YYYY-MM-DD。
	SnapshotDate string
	// Rank 名次。
	Rank int
	// Repo 仓库全名 owner/name。
	Repo string
	// RepoURL 仓库地址。
	RepoURL string

	// Score 热度分。
	Score *int64
	// Stars 星标数。
	Stars *int64
	// Forks 复刻数。
	Forks *int64
	// Watchers 关注数（github-trending / live-mentions 页上该值实际是 star 数）。
	Watchers *int64
	// StarsGained 本期新增星标。
	StarsGained *int64
	// ForksGained 本期新增复刻。
	ForksGained *int64

	// Language 主要语言。
	Language string
	// Description 英文原文描述。
	Description string
	// RepoCreatedAt 仓库创建时间。
	RepoCreatedAt string
	// Tags 标签列表。
	Tags []string

	// PeriodLabel 周期标签，如 2026-W45 / 2026-11 / 2026。
	PeriodLabel string
	// BestRanking 历史最佳名次（github-trending 专有）。
	BestRanking *int64
	// FeaturedCount 精选次数（github-trending / live-mentions 专有）。
	FeaturedCount *int64
	// Contributors 贡献者人数（github-trending / live-mentions 专有）。
	Contributors *int64
	// LicenseName 许可证名称（github-trending / live-mentions 专有）。
	LicenseName string
	// MentionPlatforms 提及平台列表。
	MentionPlatforms []string
	// LikeCount 点赞数。
	LikeCount *int64
	// BookmarkCount 收藏数。
	BookmarkCount *int64

	// CapturedAt 抓取时刻。
	CapturedAt string
	// TrendshiftRepoID 站点侧的仓库 ID。
	TrendshiftRepoID *int64
}

// normalizeRows 按榜单类型把原始行归一化为记录。
//
// 三种载荷的字段名不同，故按 source 分派：
//   - daily/weekly/monthly/yearly → initialData（repository_* 前缀的字段名）
//   - github-trending             → repositories（best_ranking / watchers / license）
//   - live-mentions               → data（无 rank 字段，名次取数组下标+1）
func normalizeRows(source string, rows []map[string]any, snapshotDate, capturedAt string) []RepoRecord {
	out := make([]RepoRecord, 0, len(rows))
	for i, r := range rows {
		fullName, _ := r["full_name"].(string)
		if !strings.Contains(fullName, "/") {
			continue
		}
		rec := RepoRecord{
			Source:       source,
			SnapshotDate: snapshotDate,
			Repo:         fullName,
			RepoURL:      joinRepoURL(fullName),
			Tags:         extractTags(r["tags"]),
			CapturedAt:   capturedAt,
		}

		switch source {
		case "github-trending", "live-mentions":
			// 两页的载荷结构一致（repositories / data），字段名相同，只是名次来源不同：
			//   - github-trending 有 best_ranking 字段，用它当名次；
			//   - live-mentions 完全没有名次字段，按数组下标 + 1（页面顺序即热度顺序）。
			if source == "github-trending" {
				rec.Rank = int(toInt(r["best_ranking"]))
				rec.BestRanking = toIntPtr(r["best_ranking"])
			} else {
				rec.Rank = i + 1
			}
			// 该页的 watchers 字段实际是 star 数（与 Python 版一致）。
			rec.Stars = toIntPtr(r["watchers"])
			rec.Watchers = toIntPtr(r["watchers"])
			rec.Forks = toIntPtr(r["forks"])
			rec.Language = cleanText(toString(r["language"]))
			rec.Description = cleanText(toString(r["description"]))
			rec.RepoCreatedAt = cleanText(toString(r["created_at"]))
			rec.FeaturedCount = toIntPtr(r["featured_count"])
			rec.Contributors = toIntPtr(r["number_of_contributors"])
			rec.LicenseName = extractLicense(r["license"])
			rec.MentionPlatforms = toStringSlice(r["social_mention_platforms"])
			rec.LikeCount = toIntPtr(r["like_count"])
			rec.BookmarkCount = toIntPtr(r["bookmark_count"])
			rec.TrendshiftRepoID = toIntPtr(r["repository_id"])

		default:
			// initialData：字段带 repository_ 前缀。
			rec.Rank = int(toInt(r["rank"]))
			rec.Score = toIntPtr(r["score"])
			rec.Stars = toIntPtr(r["repository_stars"])
			rec.Forks = toIntPtr(r["repository_forks"])
			rec.StarsGained = toIntPtr(r["repository_stars_gained"])
			rec.ForksGained = toIntPtr(r["repository_forks_gained"])
			rec.Language = cleanText(pickString(r, "repository_language", "language"))
			rec.Description = cleanText(toString(r["repository_description"]))
			rec.RepoCreatedAt = cleanText(toString(r["repository_created_at"]))
			rec.PeriodLabel = periodLabel(r)
			rec.MentionPlatforms = toStringSlice(r["social_mention_platforms"])
			rec.LikeCount = toIntPtr(r["like_count"])
			rec.BookmarkCount = toIntPtr(r["bookmark_count"])
			rec.TrendshiftRepoID = toIntPtr(r["repository_id"])
		}

		out = append(out, rec)
	}
	return out
}

// normalizeJSONLD 把 JSON-LD 兜底数据归一化为记录。
//
// JSON-LD 的字段名与 Flight 完全不同（name / url / description / programmingLanguage），
// 不能走 normalizeRows 那条路，故单独实现。
func normalizeJSONLD(source string, items []JSONLDItem, snapshotDate, capturedAt string) []RepoRecord {
	out := make([]RepoRecord, 0, len(items))
	for i, it := range items {
		name := it.Name
		if !strings.Contains(name, "/") {
			continue
		}
		rank := it.Position
		if rank <= 0 {
			rank = i + 1
		}
		url := it.URL
		if url == "" {
			url = joinRepoURL(name)
		}
		out = append(out, RepoRecord{
			Source:           source,
			SnapshotDate:     snapshotDate,
			Rank:             rank,
			Repo:             name,
			RepoURL:          url,
			Language:         cleanText(it.Language),
			Description:      cleanText(it.Description),
			RepoCreatedAt:    cleanText(it.CreatedAt),
			Tags:             it.Keywords,
			MentionPlatforms: []string{},
			CapturedAt:       capturedAt,
		})
	}
	return out
}

// periodLabel 从周期字段拼出可读标签，移植自 Python 版 _period_label。
//
// 优先级：year+week → year+month → year+date → date → week_start → year。
//
// 与 Python 原版的唯一差异：末尾多了一档「只有 year」→ "2026"。
// 年榜（yearly）的载荷里只有 year、没有 date，Python 原版因此返回 None，
// 导致年榜的 period_label 长期为空（前端有 v-if="item.period_label" 的展示位，
// 但永远不显示）。这里补上这一档，其余分支的优先级与取值与原版完全一致。
func periodLabel(r map[string]any) string {
	year := toInt(r["year"])
	week := toInt(r["week"])
	month := toInt(r["month"])
	dateStr := toString(r["date"])
	weekStart := toString(r["week_start"])

	if year > 0 && week > 0 {
		return fmt.Sprintf("%d-W%02d", year, week)
	}
	if year > 0 && month > 0 {
		return fmt.Sprintf("%d-%02d", year, month)
	}
	if year > 0 && dateStr != "" {
		return strconv.Itoa(year)
	}
	if dateStr != "" {
		return trimDate(dateStr)
	}
	if weekStart != "" {
		return trimDate(weekStart)
	}
	if year > 0 {
		return strconv.Itoa(year)
	}
	return ""
}

// trimDate 取日期串的前 10 位（YYYY-MM-DD）。
func trimDate(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

// extractTags 解析 tags 数组：元素是对象时取 display_name（缺失则 name）。
func extractTags(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return []string{}
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		m, ok := e.(map[string]any)
		if !ok {
			continue
		}
		name := toString(m["display_name"])
		if name == "" {
			name = toString(m["name"])
		}
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

// extractLicense 解析 license 字段。
//
// 站点有两种形态：
//   - 对象 {"key":"other","name":"Other"}（live-mentions 页）
//   - 字符串 "$undefined"（github-trending 页，表示无许可证）
//
// Python 版读的是 license_name 字段，而载荷里根本没有这个键，
// 导致 license_name 列长期为 NULL。这里按实际载荷解析。
func extractLicense(v any) string {
	switch t := v.(type) {
	case string:
		// "$undefined" 是 Flight 对 undefined 的序列化占位，不是真实许可证。
		if t == "" || t == "$undefined" {
			return ""
		}
		return cleanText(t)
	case map[string]any:
		name := toString(t["name"])
		if name == "" {
			name = toString(t["key"])
		}
		return cleanText(name)
	default:
		return ""
	}
}

// ---------------------------------------------------------------------------
// 取值辅助
// ---------------------------------------------------------------------------

// toString 把任意值转成字符串；非字符串返回 ""。
func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	default:
		return ""
	}
}

// pickString 依次取多个候选键的第一个非空字符串值。
func pickString(r map[string]any, keys ...string) string {
	for _, k := range keys {
		if s := toString(r[k]); s != "" {
			return s
		}
	}
	return ""
}

// toInt 把任意值转成 int；无法转换时返回 0。
func toInt(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case int64:
		return int(t)
	case json.Number:
		n, err := t.Int64()
		if err != nil {
			f, ferr := t.Float64()
			if ferr != nil {
				return 0
			}
			return int(f)
		}
		return int(n)
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(t))
		if err != nil {
			return 0
		}
		return n
	default:
		return 0
	}
}

// toIntPtr 把任意值转成 *int64；nil / 空串 / 无法转换时返回 nil（表示「无值」）。
func toIntPtr(v any) *int64 {
	switch t := v.(type) {
	case nil:
		return nil
	case string:
		if strings.TrimSpace(t) == "" {
			return nil
		}
		n, err := strconv.ParseInt(strings.TrimSpace(t), 10, 64)
		if err != nil {
			return nil
		}
		return &n
	case bool:
		return nil
	default:
		n := int64(toInt(v))
		return &n
	}
}

// toStringSlice 把任意值转成字符串切片；非数组返回空切片。
func toStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return []string{}
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		if s := toString(e); s != "" {
			out = append(out, s)
		}
	}
	return out
}
