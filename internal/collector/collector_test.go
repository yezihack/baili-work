package collector

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// loadFixture 读取 testdata 下的真实页面样本。
func loadFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name+".html"))
	if err != nil {
		t.Fatalf("读取 fixture %s 失败: %v", name, err)
	}
	return string(data)
}

// TestDecodeFlight 确保 Flight 片段被正确拼接与反转义。
func TestDecodeFlight(t *testing.T) {
	html := loadFixture(t, "daily")
	blob := DecodeFlight(html)
	if blob == "" {
		t.Fatal("Flight 载荷解码结果为空")
	}
	// 反转义后不应再残留 \" 这样的转义引号（说明反转义生效）。
	if strings.Contains(blob, `\"`) {
		t.Error("Flight 载荷中仍存在未反转义的引号")
	}
}

// TestExtractJSONArrayThreeKeys 覆盖 Flight 载荷的三种 key。
//
// 这是本模块最核心的契约：daily/weekly/monthly/yearly 用 initialData，
// github-trending 用 repositories，live-mentions 用 data。
// 三者任一改版都会导致对应榜单抓不到数据，故显式覆盖。
func TestExtractJSONArrayThreeKeys(t *testing.T) {
	cases := []struct {
		fixture string
		key     string
	}{
		{"daily", "initialData"},
		{"weekly", "initialData"},
		{"monthly", "initialData"},
		{"yearly", "initialData"},
		{"github-trending", "repositories"},
		{"live-mentions", "data"},
	}
	for _, tc := range cases {
		t.Run(tc.fixture+"/"+tc.key, func(t *testing.T) {
			blob := DecodeFlight(loadFixture(t, tc.fixture))
			rows, err := ExtractJSONArray(blob, tc.key)
			if err != nil {
				t.Fatalf("提取 %s 失败: %v", tc.key, err)
			}
			if len(rows) == 0 {
				t.Fatalf("%s 的 %s 数组为空", tc.fixture, tc.key)
			}
			// 每条至少要有仓库全名，否则无法归一化。
			for i, r := range rows {
				fn, _ := r["full_name"].(string)
				if !strings.Contains(fn, "/") {
					t.Fatalf("%s 第 %d 条缺 full_name: %+v", tc.fixture, i, r)
				}
			}
		})
	}
}

// TestExtractJSONArrayMissingKey 不存在的 key 应返回明确错误。
func TestExtractJSONArrayMissingKey(t *testing.T) {
	blob := DecodeFlight(loadFixture(t, "daily"))
	if _, err := ExtractJSONArray(blob, "noSuchKey"); err == nil {
		t.Error("不存在的 key 应返回错误")
	}
}

// TestNormalizeInitialData 校验 initialData 四榜（daily/weekly/monthly/yearly）的归一化。
func TestNormalizeInitialData(t *testing.T) {
	cases := []struct {
		fixture     string
		source      string
		wantPeriod  string
		wantHasRank bool
	}{
		{"daily", "daily", "2026-11-04", true},
		{"weekly", "weekly", "2026-W45", true},
		{"monthly", "monthly", "2026-11", true},
		{"yearly", "yearly", "2026", true},
	}
	for _, tc := range cases {
		t.Run(tc.source, func(t *testing.T) {
			html := loadFixture(t, tc.fixture)
			rows, err := ExtractJSONArray(DecodeFlight(html), "initialData")
			if err != nil {
				t.Fatalf("提取失败: %v", err)
			}
			recs := normalizeRows(tc.source, rows, "2026-11-04", "2026-11-04T10:00:00")
			if len(recs) == 0 {
				t.Fatal("归一化后无记录")
			}
			r0 := recs[0]
			if r0.Source != tc.source {
				t.Errorf("source 期望 %s，实际 %s", tc.source, r0.Source)
			}
			if r0.Repo == "" || !strings.Contains(r0.Repo, "/") {
				t.Errorf("repo 非法: %q", r0.Repo)
			}
			if r0.RepoURL != "https://github.com/"+r0.Repo {
				t.Errorf("repo_url 期望 https://github.com/%s，实际 %s", r0.Repo, r0.RepoURL)
			}
			if r0.SnapshotDate != "2026-11-04" {
				t.Errorf("snapshot_date 期望 2026-11-04，实际 %s", r0.SnapshotDate)
			}
			if tc.wantHasRank && r0.Rank != 1 {
				t.Errorf("首条 rank 期望 1，实际 %d", r0.Rank)
			}
			if r0.PeriodLabel != tc.wantPeriod {
				t.Errorf("period_label 期望 %s，实际 %s", tc.wantPeriod, r0.PeriodLabel)
			}
			// initialData 的数值字段必须能解析出来
			if r0.Stars == nil {
				t.Error("stars 应有值")
			}
			if r0.Score == nil {
				t.Error("score 应有值")
			}
			if r0.StarsGained == nil {
				t.Error("stars_gained 应有值")
			}
			if r0.Language == "" {
				t.Error("language 不应为空")
			}
			if r0.TrendshiftRepoID == nil {
				t.Error("trendshift_repo_id 应有值")
			}
			if r0.CapturedAt != "2026-11-04T10:00:00" {
				t.Errorf("captured_at 期望 2026-11-04T10:00:00，实际 %s", r0.CapturedAt)
			}
		})
	}
}

// TestNormalizeTrendingRepositories 校验 github-trending 的归一化。
//
// 该页用 best_ranking 当名次、watchers 当 star 数，且 license 是字符串 "$undefined"。
func TestNormalizeTrendingRepositories(t *testing.T) {
	html := loadFixture(t, "github-trending")
	rows, err := ExtractJSONArray(DecodeFlight(html), "repositories")
	if err != nil {
		t.Fatalf("提取失败: %v", err)
	}
	recs := normalizeRows("github-trending", rows, "2026-11-04", "2026-11-04T10:00:00")
	if len(recs) == 0 {
		t.Fatal("归一化后无记录")
	}
	r0 := recs[0]
	if r0.Rank != 1 {
		t.Errorf("首条 rank（取自 best_ranking）期望 1，实际 %d", r0.Rank)
	}
	if r0.BestRanking == nil {
		t.Error("best_ranking 应有值")
	}
	if r0.Stars == nil || *r0.Stars <= 0 {
		t.Errorf("stars（取自 watchers）应有值，实际 %v", r0.Stars)
	}
	if r0.Contributors == nil {
		t.Error("contributors 应有值")
	}
	if r0.FeaturedCount == nil {
		t.Error("featured_count 应有值")
	}
	// license 字段是 "$undefined" 时应归一化为空串
	if r0.LicenseName != "" {
		t.Errorf("license_name 期望空串（载荷为 $undefined），实际 %q", r0.LicenseName)
	}
	// 分数在 github-trending 页不存在
	if r0.Score != nil {
		t.Errorf("score 期望 nil（该页无此字段），实际 %v", *r0.Score)
	}
}

// TestNormalizeLiveMentions 校验 live-mentions 的归一化。
//
// 该页无 rank 字段，名次取数组下标+1。
func TestNormalizeLiveMentions(t *testing.T) {
	html := loadFixture(t, "live-mentions")
	rows, err := ExtractJSONArray(DecodeFlight(html), "data")
	if err != nil {
		t.Fatalf("提取失败: %v", err)
	}
	recs := normalizeRows("live-mentions", rows, "2026-11-04", "2026-11-04T10:00:00")
	if len(recs) == 0 {
		t.Fatal("归一化后无记录")
	}
	for i, r := range recs {
		if r.Rank != i+1 {
			t.Fatalf("第 %d 条 rank 期望 %d，实际 %d", i, i+1, r.Rank)
		}
	}
	if recs[0].Stars == nil {
		t.Error("stars（取自 watchers）应有值")
	}
	if recs[0].LicenseName == "" {
		t.Error("license_name 应从 license 对象解析出名称")
	}
}

// TestNormalizeTagsMonthly monthly 榜的 tags 是对象数组，应解析出 display_name。
func TestNormalizeTagsMonthly(t *testing.T) {
	html := loadFixture(t, "monthly")
	rows, err := ExtractJSONArray(DecodeFlight(html), "initialData")
	if err != nil {
		t.Fatalf("提取失败: %v", err)
	}
	recs := normalizeRows("monthly", rows, "2026-11-04", "2026-11-04T10:00:00")
	found := false
	for _, r := range recs {
		for _, tag := range r.Tags {
			if tag == "AI agent" {
				found = true
			}
			if strings.Contains(tag, "{") {
				t.Errorf("tag 不应是原始对象: %q", tag)
			}
		}
	}
	if !found {
		t.Error("未解析出 display_name 形式的标签（期望含 \"AI agent\"）")
	}
}

// TestExtractJSONLD 校验 JSON-LD 兜底路径。
func TestExtractJSONLD(t *testing.T) {
	html := loadFixture(t, "daily")
	items := ExtractJSONLD(html)
	if len(items) == 0 {
		t.Fatal("JSON-LD 兜底应解析出条目")
	}
	it := items[0]
	if it.Position != 1 {
		t.Errorf("position 期望 1，实际 %d", it.Position)
	}
	if !strings.Contains(it.Name, "/") {
		t.Errorf("name 应为 owner/name 形式，实际 %q", it.Name)
	}
	if it.URL == "" {
		t.Error("url 不应为空")
	}
	if it.Description == "" {
		t.Error("description 不应为空")
	}
	if it.Language == "" {
		t.Error("language 不应为空")
	}
}

// TestNormalizeJSONLD 校验 JSON-LD 兜底数据的归一化。
//
// Python 版把 JSON-LD 条目直接喂给 normalize_initial_data，
// 但两者的字段名完全不同（name vs full_name），导致兜底路径实际产不出记录。
// Go 版用独立的 normalizeJSONLD 修正了这一点。
func TestNormalizeJSONLD(t *testing.T) {
	items := ExtractJSONLD(loadFixture(t, "daily"))
	recs := normalizeJSONLD("daily", items, "2026-11-04", "2026-11-04T10:00:00")
	if len(recs) == 0 {
		t.Fatal("JSON-LD 归一化后无记录")
	}
	r0 := recs[0]
	if !strings.Contains(r0.Repo, "/") {
		t.Errorf("repo 应为 owner/name 形式，实际 %q", r0.Repo)
	}
	if r0.Rank != 1 {
		t.Errorf("rank 期望 1，实际 %d", r0.Rank)
	}
	if r0.Description == "" {
		t.Error("description 不应为空")
	}
}

// TestJSONLDFallbackProducesRecords 验证「Flight 解析失败时 JSON-LD 兜底能出记录」。
//
// 这是 Python 版的一个缺陷：兜底路径产出的记录恒为空。
func TestJSONLDFallbackProducesRecords(t *testing.T) {
	html := loadFixture(t, "daily")
	// 模拟 Flight 载荷缺失（站点改版 / 抓取到残页）
	stripped := stripFlight(html)
	if _, err := ExtractJSONArray(DecodeFlight(stripped), "initialData"); err == nil {
		t.Fatal("构造的样本本应解析不出 initialData")
	}
	items := ExtractJSONLD(stripped)
	if len(items) == 0 {
		t.Fatal("JSON-LD 应仍可解析")
	}
	recs := normalizeJSONLD("daily", items, "2026-11-04", "2026-11-04T10:00:00")
	if len(recs) == 0 {
		t.Error("JSON-LD 兜底应产出记录（Python 版此处恒为空）")
	}
}

// stripFlight 去掉页面中所有 Flight 片段，只留 JSON-LD。
func stripFlight(html string) string {
	var sb strings.Builder
	for _, part := range strings.Split(html, "\n") {
		if strings.Contains(part, "self.__next_f.push") {
			continue
		}
		sb.WriteString(part)
		sb.WriteString("\n")
	}
	return sb.String()
}

// TestUnescapeJSLiteral 校验 JS 字符串字面量的反转义规则。
func TestUnescapeJSLiteral(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{`abc`, "abc"},
		{`a\"b`, `a"b`},
		{`a\\b`, `a\b`},
		{`a\nb`, "a\nb"},
		{`a\tb`, "a\tb"},
		{`\u4f60\u597d`, "你好"},
		{`\x41`, "A"},
		{`\u{1F600}`, "\U0001F600"},
		{`\ud83d\ude00`, "\U0001F600"}, // 代理对
		{`\/`, "/"},
	}
	for _, tc := range cases {
		if got := unescapeJSLiteral(tc.in); got != tc.want {
			t.Errorf("unescape(%s) 期望 %q，实际 %q", tc.in, tc.want, got)
		}
	}
}

// TestPeriodLabel 校验周期标签的拼接优先级。
func TestPeriodLabel(t *testing.T) {
	cases := []struct {
		raw  map[string]any
		want string
	}{
		{map[string]any{"year": 2026.0, "week": 45.0}, "2026-W45"},
		{map[string]any{"year": 2026.0, "month": 11.0}, "2026-11"},
		{map[string]any{"year": 2026.0, "date": "2026-11-04T00:00:00Z"}, "2026"},
		{map[string]any{"date": "2026-11-04T00:00:00Z"}, "2026-11-04"},
		{map[string]any{"week_start": "2026-11-02T00:00:00Z"}, "2026-11-02"},
		// 年榜载荷只有 year 没有 date：Python 原版返回 None，这里补上 "2026"。
		{map[string]any{"year": 2026.0}, "2026"},
		{map[string]any{}, ""},
	}
	for _, tc := range cases {
		if got := periodLabel(tc.raw); got != tc.want {
			t.Errorf("periodLabel(%v) 期望 %q，实际 %q", tc.raw, tc.want, got)
		}
	}
}

// TestExtractLicense 校验 license 字段的两种形态。
func TestExtractLicense(t *testing.T) {
	if got := extractLicense("$undefined"); got != "" {
		t.Errorf("$undefined 应归一化为空串，实际 %q", got)
	}
	if got := extractLicense(map[string]any{"key": "other", "name": "Other"}); got != "Other" {
		t.Errorf("期望 Other，实际 %q", got)
	}
	if got := extractLicense(map[string]any{"key": "mit"}); got != "mit" {
		t.Errorf("缺 name 时应回退到 key，期望 mit，实际 %q", got)
	}
	if got := extractLicense(nil); got != "" {
		t.Errorf("nil 应返回空串，实际 %q", got)
	}
}

// TestSourcePagesConsistency 校验榜单定义自洽。
func TestSourcePagesConsistency(t *testing.T) {
	if len(SourceOrder) != 6 {
		t.Fatalf("期望 6 个榜单，实际 %d", len(SourceOrder))
	}
	for _, src := range SourceOrder {
		page, ok := SourcePages[src]
		if !ok {
			t.Fatalf("SourceOrder 中的 %q 在 SourcePages 里缺失", src)
		}
		if page.Key != src {
			t.Errorf("%s 的 Key 字段应为 %q，实际 %q", src, src, page.Key)
		}
		if page.Label == "" || page.URL == "" {
			t.Errorf("%s 的 label/url 不应为空", src)
		}
	}
}

// TestFetchSourceUnknownSource 未知榜单应返回明确错误。
func TestFetchSourceUnknownSource(t *testing.T) {
	c := NewClient(0, 1)
	if _, err := c.FetchSource(nil, "no-such-board", "2026-11-04", "2026-11-04T10:00:00"); err == nil {
		t.Error("未知榜单应返回错误")
	}
}
