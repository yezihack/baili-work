package stockmarket

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/yezihack/baili-work/internal/ai"
)

const policySystemPrompt = `你是宏观政策与 A 股产业链传导分析师。你的任务是基于用户提供的当日真实快讯与盘面数据，拆解政策/重大事件对 A 股行业与产业链的传导路径。

硬性纪律：
1. 只能基于提供的快讯与盘面事实进行分析，严禁编造未出现的政策条款、数据或上市公司公告。
2. 明确区分 [事实] 与 [推断]，审慎评估影响持续性，不夸大短线消息。
3. 必须先输出一个用 ` + "```policy-json" + ` 包裹的合法 JSON 数组，再输出精炼的 Markdown 复盘正文（400–900 字），末尾附固定免责声明。`

const policyOutputContract = `## 输出契约
第一步：输出结构化影响矩阵 JSON（仅限数组，3–6 条核心影响；单条快讯分析可输出 1–4 条产业链环节）：
` + "```policy-json" + `
[
  {
    "event": "核心政策或事件简述（不超过24字）",
    "direction": "bullish",
    "sector": "受影响板块名称",
    "logic": "一句话传导逻辑（政策/事件 -> 供需/成本/估值 -> 板块）",
    "stocks": [{"code": "600519", "name": "贵州茅台"}],
    "sustainability": "中期催化"
  }
]
` + "```" + `
字段约束：direction 仅限 "bullish"（利好）/ "bearish"（利空）/ "neutral"（中性分化）；sustainability 仅限 "短线事件" / "中期催化" / "长期主线"；stocks 仅列素材中出现或行业公认的代表 A 股（6位代码，无法确认代码时可留空数组）。

第二步：输出精炼 Markdown 复盘（含【核心脉络】【受益与承压方向】【盘面验证与风险提示】），结尾逐字附带：
` + StockAIDisclaimer

var policyJSONFenceRE = regexp.MustCompile("(?s)```(?:policy-json|json)\\s*([\\[{].*?[\\]}])\\s*```")

// ParsePolicyImpacts 宽容解析政策/快讯 AI 输出的 JSON 影响矩阵与 Markdown 正文。
func ParsePolicyImpacts(raw string) ([]PolicyImpactItem, string) {
	raw = strings.TrimSpace(raw)
	impacts := []PolicyImpactItem{}
	markdown := raw

	if loc := policyJSONFenceRE.FindStringSubmatchIndex(raw); len(loc) == 4 {
		block := strings.TrimSpace(raw[loc[2]:loc[3]])
		type rawImpact struct {
			Event          string         `json:"event"`
			Direction      string         `json:"direction"`
			Sector         string         `json:"sector"`
			Logic          string         `json:"logic"`
			Stocks         []NewsStockRef `json:"stocks"`
			Sustainability string         `json:"sustainability"`
			Persistence    string         `json:"persistence"`
		}
		var list []rawImpact
		if err := unmarshalTolerantJSON(block, &list); err != nil {
			var wrapped struct {
				Impacts []rawImpact `json:"impacts"`
			}
			if err2 := unmarshalTolerantJSON(block, &wrapped); err2 == nil {
				list = wrapped.Impacts
			}
		}
		for _, r := range list {
			if strings.TrimSpace(r.Sector) == "" && strings.TrimSpace(r.Event) == "" {
				continue
			}
			sust := strings.TrimSpace(r.Sustainability)
			if sust == "" {
				sust = r.Persistence
			}
			cleanStocks := make([]NewsStockRef, 0, len(r.Stocks))
			for _, st := range r.Stocks {
				c := normalizeStockCode(st.Code)
				if len(c) == 6 {
					cleanStocks = append(cleanStocks, NewsStockRef{Code: c, Name: strings.TrimSpace(st.Name)})
				}
			}
			impacts = append(impacts, PolicyImpactItem{
				Event:          strings.TrimSpace(r.Event),
				Direction:      normalizePolicyDirection(r.Direction),
				Sector:         strings.TrimSpace(r.Sector),
				Logic:          strings.TrimSpace(r.Logic),
				Stocks:         cleanStocks,
				Sustainability: normalizePolicyPersistence(sust),
			})
		}

		before := strings.TrimSpace(raw[:loc[0]])
		after := strings.TrimSpace(raw[loc[1]:])
		switch {
		case before != "" && after != "":
			markdown = before + "\n\n" + after
		case after != "":
			markdown = after
		default:
			markdown = before
		}
	}

	return impacts, ensureDisclaimer(markdown)
}

func normalizePolicyDirection(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "bullish", "利好", "正面", "偏多":
		return "bullish"
	case "bearish", "利空", "负面", "偏空":
		return "bearish"
	default:
		return "neutral"
	}
}

func normalizePolicyPersistence(v string) string {
	s := strings.TrimSpace(v)
	switch {
	case strings.Contains(s, "长"):
		return "长期主线"
	case strings.Contains(s, "中"):
		return "中期催化"
	default:
		return "短线事件"
	}
}

func buildDailyPolicyPrompt(barometer *MarketBarometer, newsList []NewsItem, tradeDate string) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# %s A 股盘面与政策要闻素材\n\n", tradeDate))
	if barometer != nil {
		b.WriteString("## 今日盘面晴雨表\n")
		b.WriteString(fmt.Sprintf("- 情绪温度：%.1f 分（%s）｜上涨 %d / 下跌 %d｜涨停 %d / 跌停 %d｜两市成交 %.2f 万亿｜主力净流入 %+.2f 亿\n",
			barometer.Sentiment.Score, barometer.Sentiment.Level,
			barometer.Breadth.UpCount, barometer.Breadth.DownCount,
			barometer.Breadth.LimitUpCount, barometer.Breadth.LimitDownCount,
			barometer.Breadth.TotalAmount/1e12, barometer.Breadth.MainNetInflow/1e8))
		if len(barometer.Indices) > 0 {
			parts := make([]string, 0, len(barometer.Indices))
			for _, idx := range barometer.Indices {
				parts = append(parts, fmt.Sprintf("%s %+.2f%%", idx.Name, idx.ChangePct))
			}
			b.WriteString("- 指数表现：" + strings.Join(parts, "｜") + "\n")
		}
		if len(barometer.LeadIndustries) > 0 {
			parts := make([]string, 0, 6)
			for i, s := range barometer.LeadIndustries {
				if i >= 6 {
					break
				}
				parts = append(parts, fmt.Sprintf("%s(%+.2f%%)", s.Name, s.ChangePct))
			}
			b.WriteString("- 领涨行业：" + strings.Join(parts, "、") + "\n")
		}
		if len(barometer.LagIndustries) > 0 {
			parts := make([]string, 0, 5)
			for i, s := range barometer.LagIndustries {
				if i >= 5 {
					break
				}
				parts = append(parts, fmt.Sprintf("%s(%+.2f%%)", s.Name, s.ChangePct))
			}
			b.WriteString("- 领跌行业：" + strings.Join(parts, "、") + "\n")
		}
		if len(barometer.LeadConcepts) > 0 {
			parts := make([]string, 0, 6)
			for i, s := range barometer.LeadConcepts {
				if i >= 6 {
					break
				}
				parts = append(parts, fmt.Sprintf("%s(%+.2f%%)", s.Name, s.ChangePct))
			}
			b.WriteString("- 领涨概念：" + strings.Join(parts, "、") + "\n")
		}
		b.WriteString("\n")
	}

	selected := selectTopPolicyNews(newsList, 25)
	b.WriteString(fmt.Sprintf("## 精选快讯（共 %d 条）\n", len(selected)))
	for i, n := range selected {
		secStr := ""
		if len(n.RelatedSectors) > 0 {
			secStr = "｜关联板块:" + strings.Join(n.RelatedSectors, "/")
		}
		b.WriteString(fmt.Sprintf("%d. [%s][%s%s] %s\n", i+1, n.TimeText, n.Category, secStr, n.Summary))
	}
	b.WriteString("\n" + policyOutputContract)
	return b.String()
}

func selectTopPolicyNews(all []NewsItem, limit int) []NewsItem {
	if len(all) <= limit {
		return all
	}
	out := make([]NewsItem, 0, limit)
	used := make([]bool, len(all))
	pick := func(pred func(NewsItem) bool) {
		for i, it := range all {
			if len(out) >= limit {
				return
			}
			if !used[i] && pred(it) {
				used[i] = true
				out = append(out, it)
			}
		}
	}
	pick(func(n NewsItem) bool { return n.Category == "policy" })
	pick(func(n NewsItem) bool { return n.Importance == "highlight" })
	pick(func(n NewsItem) bool { return n.Category == "industry" || n.Category == "global" })
	pick(func(n NewsItem) bool { return true })
	return out
}

func buildSingleNewsPrompt(item NewsItem, barometer *MarketBarometer) string {
	var b strings.Builder
	b.WriteString("# 单条快讯产业链传导拆解任务\n\n")
	b.WriteString(fmt.Sprintf("- 标题：%s\n- 时间：%s｜来源：%s｜分类：%s\n", item.Title, item.TimeText, item.Source, item.Category))
	b.WriteString(fmt.Sprintf("- 正文：%s\n", item.Summary))
	if len(item.RelatedSectors) > 0 {
		b.WriteString("- 初步命中板块：" + strings.Join(item.RelatedSectors, "、") + "\n")
	}
	if len(item.RelatedStocks) > 0 {
		parts := make([]string, 0, len(item.RelatedStocks))
		for _, st := range item.RelatedStocks {
			parts = append(parts, fmt.Sprintf("%s(%s)", st.Name, st.Code))
		}
		b.WriteString("- 初步关联个股：" + strings.Join(parts, "、") + "\n")
	}
	if barometer != nil {
		b.WriteString(fmt.Sprintf("\n## 当日大盘参考\n- 情绪温度 %.1f（%s）｜两市成交 %.2f 万亿\n",
			barometer.Sentiment.Score, barometer.Sentiment.Level, barometer.Breadth.TotalAmount/1e12))
	}
	b.WriteString("\n请拆解这条快讯对 A 股产业链上下游（直接利好/间接传导/潜在承压方向）的影响。\n\n")
	b.WriteString(policyOutputContract)
	return b.String()
}

// AnalyzeDailyPolicy 执行当日政策与盘面 AI 复盘（纯函数封装，便于独立单测）。
func AnalyzeDailyPolicy(ctx context.Context, client ai.Client, barometer *MarketBarometer, newsList []NewsItem, tradeDate string) (PolicyDigest, error) {
	if len(newsList) == 0 {
		return PolicyDigest{}, fmt.Errorf("暂无可用快讯素材，请先刷新 7x24 快讯")
	}
	prompt := buildDailyPolicyPrompt(barometer, newsList, tradeDate)
	raw, modelName, err := chatWithModel(ctx, client, []ai.Message{
		{Role: "system", Content: policySystemPrompt},
		{Role: "user", Content: prompt},
	})
	if err != nil {
		return PolicyDigest{}, err
	}
	impacts, md := ParsePolicyImpacts(raw)
	title := fmt.Sprintf("%s 政策与盘面影响复盘", tradeDate)
	return PolicyDigest{
		Kind:      "daily_policy",
		Title:     title,
		SourceRef: tradeDate,
		Impacts:   impacts,
		Content:   md,
		ModelName: modelName,
	}, nil
}

// AnalyzeSingleNews 对单条快讯进行产业链传导 AI 拆解。
func AnalyzeSingleNews(ctx context.Context, client ai.Client, item NewsItem, barometer *MarketBarometer) (PolicyDigest, error) {
	if strings.TrimSpace(item.Title) == "" && strings.TrimSpace(item.Summary) == "" {
		return PolicyDigest{}, fmt.Errorf("快讯内容为空")
	}
	prompt := buildSingleNewsPrompt(item, barometer)
	raw, modelName, err := chatWithModel(ctx, client, []ai.Message{
		{Role: "system", Content: policySystemPrompt},
		{Role: "user", Content: prompt},
	})
	if err != nil {
		return PolicyDigest{}, err
	}
	impacts, md := ParsePolicyImpacts(raw)
	title := item.Title
	if r := []rune(title); len(r) > 40 {
		title = string(r[:40]) + "…"
	}
	return PolicyDigest{
		Kind:      "single_news",
		Title:     title,
		SourceRef: item.ID,
		Impacts:   impacts,
		Content:   md,
		ModelName: modelName,
	}, nil
}

// keep json import used even if refactored later
var _ = json.Valid
