package app

// zread.ai 仓库速览抓取。
//
// 只在用户打开仓库详情时按需请求，不落库、不进榜单更新链路；
// 抓不到（离线 / 页面改版 / 对方限流）时返回空字段，前端只隐藏速览区块，
// 「在 zread.ai 阅读全文」的外链始终可用。

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// ZreadBrief 从 zread.ai 概览页抽出的重点信息。
type ZreadBrief struct {
	Overview   string   `json:"overview"`
	Highlights []string `json:"highlights"`
	Latest     []string `json:"latest"`
	URL        string   `json:"url"`
}

// zreadRepoRE 只接受 owner/name 形式的 GitHub 仓库名，防止把内部请求
// 拼成任意 URL（SSRF）；允许 GitHub 仓库名常见的字母数字、点、下划线、连字符。
var zreadRepoRE = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)

var (
	// Go regexp 不支持反向引用，逐标签写死；新增噪音标签时在这里追加一条即可。
	zreadNoiseTagREs = []*regexp.Regexp{
		regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`),
		regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`),
		regexp.MustCompile(`(?is)<noscript\b[^>]*>.*?</noscript>`),
		regexp.MustCompile(`(?is)<svg\b[^>]*>.*?</svg>`),
	}
	zreadHeadingRE = regexp.MustCompile(`(?is)<h[1-3][^>]*>(.*?)</h[1-3]>`)
	zreadItemREs   = []*regexp.Regexp{
		regexp.MustCompile(`(?is)<li[^>]*>(.*?)</li>`),
		regexp.MustCompile(`(?is)<p[^>]*>(.*?)</p>`),
		regexp.MustCompile(`(?is)<td[^>]*>(.*?)</td>`),
	}
	zreadTagRE       = regexp.MustCompile(`(?s)<[^>]+>`)
	zreadLinkRE      = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	zreadSpaceRE     = regexp.MustCompile(`\s+`)
	zreadNoiseLineRE = regexp.MustCompile(`(?i)^(report issue|sources:.*|copy code|get started|level:|\d+\s*min.*|[✓✔]?\s*(stable|new|enhanced|available))$`)
)

// GetZreadBrief 抓取并提炼某个仓库在 zread.ai 上的概览要点。
func (a *App) GetZreadBrief(repo string) (ZreadBrief, error) {
	repo = strings.TrimSpace(repo)
	if !zreadRepoRE.MatchString(repo) {
		return ZreadBrief{}, fmt.Errorf("仓库名不合法：%q", repo)
	}
	parts := strings.Split(repo, "/")
	link := "https://zread.ai/" + url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1])

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return ZreadBrief{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Baili-work/1.0)")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9,zh-CN;q=0.8")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ZreadBrief{}, fmt.Errorf("读取 zread.ai 失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ZreadBrief{}, fmt.Errorf("zread.ai 返回 %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return ZreadBrief{}, fmt.Errorf("读取 zread.ai 内容失败：%w", err)
	}
	brief := parseZreadHTML(string(body))
	brief.URL = link
	return brief, nil
}

// parseZreadHTML 把页面转成「#标题# / - 条目」的纯文本行，再按区块取要点。
// 不依赖第三方 HTML 解析库，页面改版时最坏结果是返回空要点，不会 panic。
func parseZreadHTML(raw string) ZreadBrief {
	clean := raw
	for _, re := range zreadNoiseTagREs {
		clean = re.ReplaceAllString(clean, "")
	}
	clean = zreadHeadingRE.ReplaceAllString(clean, "\n#$1#\n")
	for _, re := range zreadItemREs {
		clean = re.ReplaceAllString(clean, "\n$1\n")
	}
	clean = strings.ReplaceAll(clean, "<br>", "\n")
	clean = strings.ReplaceAll(clean, "<br/>", "\n")
	// 块级标签已在上面插入换行，剩下的内联标签直接抹掉即可；
	// 若在这里插入换行，<strong>标题</strong>: 说明 会被拆成两条要点。
	clean = zreadTagRE.ReplaceAllString(clean, "")
	clean = html.UnescapeString(clean)

	lines := make([]string, 0, 128)
	for _, line := range strings.Split(clean, "\n") {
		line = zreadLinkRE.ReplaceAllString(line, "$1")
		line = strings.ReplaceAll(line, "**", "")
		line = strings.ReplaceAll(line, "`", "")
		line = zreadSpaceRE.ReplaceAllString(line, " ")
		line = strings.TrimSpace(line)
		if line == "" || zreadNoiseLineRE.MatchString(line) {
			continue
		}
		lines = append(lines, line)
	}

	brief := ZreadBrief{
		Highlights: []string{},
		Latest:     []string{},
	}
	for _, line := range sectionLines(lines, "Overview") {
		if !isZreadHeading(line) && len([]rune(line)) >= 40 {
			brief.Overview = clipRunes(line, 190)
			break
		}
	}
	brief.Highlights = pickPoints(sectionLines(lines, "Key Features"), 6, 110)
	if len(brief.Highlights) < 2 {
		brief.Highlights = pickPoints(sectionLines(lines, "Architecture Overview"), 5, 110)
	}
	for _, title := range []string{"Latest Developments", "New Features", "What's New"} {
		brief.Latest = pickPoints(sectionLines(lines, title), 4, 110)
		if len(brief.Latest) > 0 {
			break
		}
	}
	return brief
}

// sectionLines 返回某个标题之后、下一个标题之前的正文行。
func sectionLines(lines []string, title string) []string {
	for i, line := range lines {
		if !isZreadHeading(line) {
			continue
		}
		inner := strings.TrimSpace(strings.Trim(line, "#"))
		if !strings.Contains(strings.ToLower(inner), strings.ToLower(title)) {
			continue
		}
		out := []string{}
		for _, next := range lines[i+1:] {
			if isZreadHeading(next) {
				break
			}
			out = append(out, next)
		}
		return out
	}
	return nil
}

func isZreadHeading(line string) bool {
	return len(line) > 2 && strings.HasPrefix(line, "#") && strings.HasSuffix(line, "#")
}

// pickPoints 优先取列表条目，其次取较长正文；去掉列表符号并限长。
func pickPoints(lines []string, limit int, maxRunes int) []string {
	bullets := make([]string, 0, limit)
	plain := make([]string, 0, limit)
	for _, line := range lines {
		var text string
		switch {
		case strings.HasPrefix(line, "- "):
			text = strings.TrimSpace(strings.TrimPrefix(line, "- "))
		case strings.HasPrefix(line, "* "):
			text = strings.TrimSpace(strings.TrimPrefix(line, "* "))
		case strings.HasPrefix(line, "• "):
			text = strings.TrimSpace(strings.TrimPrefix(line, "• "))
		default:
			if len([]rune(line)) < 18 {
				continue
			}
			text = line
			plain = append(plain, clipRunes(text, maxRunes))
			continue
		}
		if text != "" {
			bullets = append(bullets, clipRunes(text, maxRunes))
		}
	}
	if len(bullets) == 0 {
		bullets = plain
	}
	if len(bullets) > limit {
		bullets = bullets[:limit]
	}
	return bullets
}

func clipRunes(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return strings.TrimSpace(string(runes[:max])) + "…"
}
