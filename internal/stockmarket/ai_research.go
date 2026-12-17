package stockmarket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/yezihack/baili-work/internal/ai"
)

// StockAIDisclaimer 是所有个股研报与政策复盘末尾必须附带的固定免责声明。
const StockAIDisclaimer = `**免责声明**：以上内容基于公开数据和量化分析，仅供参考，不构成投资建议。市场有风险，投资需谨慎。任何投资决策应结合个人风险承受能力、资金状况和投资目标独立判断，必要时咨询持牌专业机构。过往表现不预示未来收益。`

// StockResearchSystemPrompt 严格约束个股 AI 投研的证据分层、禁止编造与输出契约。
const StockResearchSystemPrompt = `你是机构级 A 股权益投研总监兼风控审计官。你的任务不是复述行情数字，而是基于下方已核验的多维量化事实，做出严谨、可证伪、分层的投研分析。

硬性纪律：
1. 严禁编造任何未提供的行情、财报、估值、公告、新闻或行业数据；某项数据缺失时必须明示「数据不足，无法判断」并列出缺失项，不得用记忆填补。
2. 关键判断必须注明证据（日期+数值）和置信度标记：[事实] / [推断] / [假设]，三层严格分开。
3. 严禁给出无条件的“建议买入/满仓/重仓/卖出”等指令；所有策略必须写成条件触发式：若[具体指标+阈值] → 则[动作/复核] → 因为[逻辑]。
4. 必须先输出一个用 ` + "```decision-json" + ` 包裹的合法 JSON 决策卡，随后严格按【1】至【6】六段输出 Markdown 研报，总正文控制在 900–1600 字，精炼有力。
5. 结尾必须逐字附带固定免责声明，不得省略或改写。`

const stockResearchOutputContract = `## 输出契约（必须严格遵守）

第一步：先输出决策卡 JSON 代码块（必须为合法 JSON，字段名严格一致）：
` + "```decision-json" + `
{
  "score": 68,
  "rating": "偏多观察",
  "trend": "震荡上行，多头排列初成",
  "valuationLevel": "适中（5年PE分位42%）",
  "riskLevel": "中",
  "supportLevels": [1480.0, 1420.0],
  "resistanceLevels": [1560.0, 1620.0],
  "oneLineThesis": "一句话核心结论，不超过45字",
  "catalysts": ["主要催化1", "主要催化2"],
  "risks": ["核心风险1", "核心风险2"]
}
` + "```" + `
其中 rating 仅限："偏多观察" / "中性震荡" / "谨慎防守" / "风险预警"；riskLevel 仅限："低" / "中" / "高"；score 范围 0–100。

第二步：紧接着输出以下 6 段结构化研报（不要重复输出 JSON）：
【1 核心事实与数据校验】提炼 3 条最关键的盘口、量价与技术事实（每条附日期+数值与 [事实] 标记），指出数据缺口。
【2 历史水平与估值锚】结合 52 周位置、1Y/3Y/5Y PE/PB 历史分位与同行业中位数，判断当前性价比与估值安全边际。
【3 基本面与资金面体检】穿透多期财报（营收/归母/扣非增速、ROE/ROIC、毛净利率、负债率、现金流净现比）与近 20 日主力资金流向，区分质地与资金共识。
【4 政策/新闻催化与板块共振】结合当日市场晴雨表情绪、所属行业/概念强弱、最新公告与相关政策快讯，判断是否有板块共振。
【5 多空论点与反证清单】给出一句可证伪的核心逻辑 + 2–3 条能直接推翻该逻辑的具体指标阈值（反证清单）。
【6 条件触发式观察策略】给出 3–4 条按优先级排序的条件式观察清单，格式：若[指标+阈值] → 则[复核/观察动作] → 因为[逻辑]。

最后逐字输出固定免责声明：
` + StockAIDisclaimer

const bullRoleSystemPrompt = `你是 A 股多头基本面与技术面研究员。请严格基于给定素材，禁止编造任何未提供的数据，提炼该标的「值得跟踪的积极信号与多头论据」。
要求：
1. 仅使用提供的数据与事实，每条论据必须带日期+数值与 [事实]/[推断] 标记；
2. 分 3 部分（不超过 550 字）：① 景气与基本面亮点 ② 估值安全边际与相对收益 ③ 技术形态与资金/催化共振；
3. 如素材本身偏弱，需如实指出“多头依据有限”，不得强行吹捧。`

const bearRoleSystemPrompt = `你是独立的 A 股空头风控与反证审查官。你将看到原始量化素材以及多头研究员的陈述，你的任务是挑刺、压力测试并列出「最可能导致亏损或逻辑证伪的风险清单」。
要求：
1. 严格基于原始素材，禁止编造数据；逐条审视多头陈述中可能存在的乐观外推或忽视的隐患；
2. 分 3 部分（不超过 550 字）：① 财务质量/增速与估值下行风险 ② 技术破位/波动回撤与资金流出隐患 ③ 逻辑证伪触发阈值清单；
3. 客观犀利，每条风险附数据依据与 [事实]/[推断] 标记。`

var (
	decisionJSONFenceRE = regexp.MustCompile("(?s)```(?:decision-json|json)\\s*(\\{.*?\\})\\s*```")
	trailingCommaRE     = regexp.MustCompile(`,\s*([}\]])`)
)

// metaChatClient 兼容 *ai.Router 的 ChatWithMeta 能力，用于记录实际命中的模型名。
type metaChatClient interface {
	ChatWithMeta(ctx context.Context, messages []ai.Message) (text string, modelName string, err error)
}

func chatWithModel(ctx context.Context, client ai.Client, messages []ai.Message) (string, string, error) {
	if client == nil {
		return "", "", errors.New("AI 服务未配置，请先在「系统管理 → 设置」配置至少一个可用模型")
	}
	if mc, ok := client.(metaChatClient); ok {
		return mc.ChatWithMeta(ctx, messages)
	}
	text, err := client.Chat(ctx, messages)
	return text, "", err
}

// BuildStockAnalysisMaterial 将个股全景数据、大盘晴雨表与相关快讯压缩为高信噪比投研素材（约 2500–4200 字）。
func BuildStockAnalysisMaterial(profile StockDeepProfile, barometer *MarketBarometer, marketNews []NewsItem, focus string) string {
	var b strings.Builder
	q := profile.Quote
	t := profile.Technical
	v := profile.Valuation

	b.WriteString(fmt.Sprintf("# 个股投研量化素材：%s（%s）\n\n", q.Name, q.Code))

	// 1. 盘口与身份
	b.WriteString("## 1. 基本身份与实时盘口\n")
	b.WriteString(fmt.Sprintf("- 标的：%s（%s）｜交易所：%s｜板块：%s｜所属行业：%s\n",
		q.Name, q.Code, q.Exchange, q.Board, emptyDash(profile.Industry)))
	if len(profile.Concepts) > 0 {
		tags := profile.Concepts
		if len(tags) > 8 {
			tags = tags[:8]
		}
		b.WriteString(fmt.Sprintf("- 核心概念标签：%s\n", strings.Join(tags, "、")))
	}
	b.WriteString(fmt.Sprintf("- 实时报价：现价 %.2f（涨跌 %+.2f%% / %+.2f）｜昨收 %.2f｜今开 %.2f｜高 %.2f｜低 %.2f｜更新：%s\n",
		q.Price, q.ChangePct, q.Change, q.PrevClose, q.Open, q.High, q.Low, emptyDash(q.UpdatedAt)))
	b.WriteString(fmt.Sprintf("- 量能与规模：成交额 %.2f 亿元｜换手率 %.2f%%｜量比 %.2f｜振幅 %.2f%%｜总市值 %.2f 亿元｜流通市值 %.2f 亿元\n",
		q.Amount/1e8, q.Turnover, q.VolumeRatio, q.Amplitude, q.MarketCap/1e8, q.FloatCap/1e8))
	b.WriteString(fmt.Sprintf("- 估值即时读数：PE(TTM) %.2f｜PB(MRQ) %.2f｜是否已持仓：%v\n\n",
		q.PE, q.PB, profile.InPortfolio))

	// 2. 技术指标与风险收益
	b.WriteString("## 2. 技术指标与风险相对收益（本地纯 Go 精确计算）\n")
	if len(profile.KLine) == 0 {
		b.WriteString("- K 线数据缺失，无法计算技术指标。\n\n")
	} else {
		b.WriteString(fmt.Sprintf("- 均线系统：MA5=%.2f｜MA10=%.2f｜MA20=%.2f｜MA60=%.2f｜排列：%s\n",
			t.MA5, t.MA10, t.MA20, t.MA60, t.MAAlignment))
		b.WriteString(fmt.Sprintf("- 动量与通道：MACD(DIF %.4f / DEA %.4f / HIST %.4f, %s)｜RSI14=%.1f（%s）｜BOLL(上 %.2f / 中 %.2f / 下 %.2f, 位置 %.1f%%)\n",
			t.MACDDif, t.MACDDea, t.MACDHist, t.MACDSignal, t.RSI14, t.RSIState, t.BollUpper, t.BollMid, t.BollLower, t.BollPosition))
		b.WriteString(fmt.Sprintf("- 52 周位置：高点 %.2f｜低点 %.2f｜当前所处区间分位 %.1f%%\n",
			t.High52W, t.Low52W, t.Price52WPct))
		b.WriteString(fmt.Sprintf("- 波动与回撤：20日年化波动 %.2f%%｜60日年化波动 %.2f%%｜近1年最大回撤 %.2f%%（%s 至 %s）\n",
			t.Volatility20D, t.Volatility60D, t.MaxDrawdown1Y, emptyDash(t.MaxDrawdownStart), emptyDash(t.MaxDrawdownEnd)))
		b.WriteString(fmt.Sprintf("- 区间收益：近1月 %+.2f%%（超额沪深300 %+.2f%%）｜近3月 %+.2f%%（超额 %+.2f%%）｜近6月 %+.2f%%（超额 %+.2f%%）｜近1年 %+.2f%%（超额 %+.2f%%）｜近似 Beta %.2f\n",
			t.Return1M, t.Excess1M, t.Return3M, t.Excess3M, t.Return6M, t.Excess6M, t.Return1Y, t.Excess1Y, t.Beta))

		// 近 10 根 K 线简表，供支撑/压力位参考
		start := len(profile.KLine) - 10
		if start < 0 {
			start = 0
		}
		b.WriteString("- 近 10 个交易日走势（日期|开|收|高|低|涨跌%|换手%）：\n")
		for _, bar := range profile.KLine[start:] {
			b.WriteString(fmt.Sprintf("  - %s | %.2f | %.2f | %.2f | %.2f | %+.2f%% | %.2f%%\n",
				bar.Date, bar.Open, bar.Close, bar.High, bar.Low, bar.ChangePct, bar.Turnover))
		}
		b.WriteString("\n")
	}

	// 3. 历史估值锚
	b.WriteString("## 3. 历史估值分位与行业对比\n")
	b.WriteString(fmt.Sprintf("- 综合估值水位：%s（PE %s / PB %s）｜当前 PE_TTM=%.2f｜当前 PB_MRQ=%.2f\n", v.Level, v.PELevel, v.PBLevel, v.PETTM, v.PBMRQ))
	b.WriteString(fmt.Sprintf("- PE 历史分位：近1年 %s｜近3年 %s｜近5年 %s（5年中位 %.2f，区间 %.2f~%.2f，样本 %d 天）\n",
		fmtPctOrNA(v.PEPct1Y), fmtPctOrNA(v.PEPct3Y), fmtPctOrNA(v.PEPct5Y), v.PEMedian, v.PEMin, v.PEMax, v.SampleDays))
	b.WriteString(fmt.Sprintf("- PB 历史分位：近1年 %s｜近3年 %s｜近5年 %s（5年中位 %.2f，区间 %.2f~%.2f）\n",
		fmtPctOrNA(v.PBPct1Y), fmtPctOrNA(v.PBPct3Y), fmtPctOrNA(v.PBPct5Y), v.PBMedian, v.PBMin, v.PBMax))
	if v.IndustryPeerCount > 0 {
		b.WriteString(fmt.Sprintf("- 同行业对比（%s，共 %d 家在市同业）：行业 PE 中位数 %.2f｜行业 PB 中位数 %.2f\n\n",
			emptyDash(profile.Industry), v.IndustryPeerCount, v.IndustryPEMedian, v.IndustryPBMedian))
	} else {
		b.WriteString("- 同行业中位数对比：本地主表同业样本不足。\n\n")
	}

	// 4. F10 核心财报
	b.WriteString("## 4. F10 核心财报（最近多期）\n")
	if len(profile.Financials) == 0 {
		b.WriteString("- 财报数据暂缺。\n\n")
	} else {
		limit := len(profile.Financials)
		if limit > 6 {
			limit = 6
		}
		for _, f := range profile.Financials[:limit] {
			b.WriteString(fmt.Sprintf("- %s（%s）：营收 %.2f亿（同比%+.2f%%）｜归母净利 %.2f亿（同比%+.2f%%）｜扣非同比 %+.2f%%｜ROE %.2f%%｜ROIC %.2f%%｜毛利率 %.2f%%｜净利率 %.2f%%｜负债率 %.2f%%｜净现比 %.2f\n",
				f.ReportName, f.ReportDate, f.Revenue/1e8, f.RevenueYoY, f.NetProfit/1e8, f.NetProfitYoY,
				f.DeductNetProfitYoY, f.ROE, f.ROIC, f.GrossMargin, f.NetMargin, f.DebtRatio, f.CashProfitRatio))
		}
		b.WriteString("\n")
	}

	// 5. 主力资金流
	b.WriteString("## 5. 近 20 日主力资金流\n")
	if len(profile.CapitalFlow) == 0 {
		b.WriteString("- 资金流数据暂缺。\n\n")
	} else {
		sum5, sum10, sum20 := sumFlowWindow(profile.CapitalFlow, 5), sumFlowWindow(profile.CapitalFlow, 10), sumFlowWindow(profile.CapitalFlow, 20)
		b.WriteString(fmt.Sprintf("- 区间累计主力净流入：近5日 %+.2f亿元｜近10日 %+.2f亿元｜近20日 %+.2f亿元\n",
			sum5/1e8, sum10/1e8, sum20/1e8))
		start := len(profile.CapitalFlow) - 5
		if start < 0 {
			start = 0
		}
		for _, f := range profile.CapitalFlow[start:] {
			b.WriteString(fmt.Sprintf("  - %s：主力 %+.2f亿（占比 %+.2f%%）｜超大单 %+.2f亿｜大单 %+.2f亿\n",
				f.Date, f.MainNet/1e8, f.MainRatio, f.SuperLargeNet/1e8, f.LargeNet/1e8))
		}
		b.WriteString("\n")
	}

	// 6. 大盘晴雨表环境
	if barometer != nil {
		b.WriteString("## 6. 当日大盘晴雨表环境\n")
		b.WriteString(fmt.Sprintf("- 市场情绪温度：%.1f 分（%s）｜上涨 %d / 下跌 %d｜涨停 %d / 跌停 %d / 炸板率 %.1f%%｜两市成交 %.2f 万亿｜大盘主力净流入 %+.2f 亿\n",
			barometer.Sentiment.Score, barometer.Sentiment.Level,
			barometer.Breadth.UpCount, barometer.Breadth.DownCount,
			barometer.Breadth.LimitUpCount, barometer.Breadth.LimitDownCount, barometer.Breadth.BrokenBoardRate,
			barometer.Breadth.TotalAmount/1e12, barometer.Breadth.MainNetInflow/1e8))
		if len(barometer.Indices) > 0 {
			parts := make([]string, 0, len(barometer.Indices))
			for _, idx := range barometer.Indices {
				parts = append(parts, fmt.Sprintf("%s %+.2f%%", idx.Name, idx.ChangePct))
			}
			b.WriteString("- 核心指数：" + strings.Join(parts, "｜") + "\n")
		}
		if len(barometer.LeadIndustries) > 0 {
			parts := make([]string, 0, 4)
			for i, sec := range barometer.LeadIndustries {
				if i >= 4 {
					break
				}
				parts = append(parts, fmt.Sprintf("%s(%+.2f%%)", sec.Name, sec.ChangePct))
			}
			b.WriteString("- 今日领涨行业：" + strings.Join(parts, "、") + "\n")
		}
		b.WriteString("\n")
	}

	// 7. 个股公告、新闻与关联政策快讯
	b.WriteString("## 7. 个股公告、资讯与相关政策要闻\n")
	if len(profile.Notices) > 0 {
		b.WriteString("- 近期公告：\n")
		for i, n := range profile.Notices {
			if i >= 5 {
				break
			}
			b.WriteString(fmt.Sprintf("  - [%s][%s] %s\n", n.Date, n.Category, n.Title))
		}
	} else {
		b.WriteString("- 近期公告：暂无。\n")
	}
	if len(profile.News) > 0 {
		b.WriteString("- 关联个股资讯：\n")
		for i, n := range profile.News {
			if i >= 5 {
				break
			}
			b.WriteString(fmt.Sprintf("  - [%s] %s\n", n.Date, n.Title))
		}
	}
	relNews := pickRelevantMarketNews(marketNews, q.Code, q.Name, profile.Industry, profile.Concepts, 6)
	if len(relNews) > 0 {
		b.WriteString("- 当日相关市场/政策快讯：\n")
		for _, n := range relNews {
			b.WriteString(fmt.Sprintf("  - [%s][%s] %s\n", n.TimeText, n.Category, n.Title))
		}
	}

	if len(profile.Warnings) > 0 {
		b.WriteString("\n## 数据源降级提示\n")
		for _, w := range profile.Warnings {
			b.WriteString("- " + w + "\n")
		}
	}

	if f := strings.TrimSpace(focus); f != "" {
		b.WriteString("\n## 用户本次重点关注\n" + f + "\n")
	}

	return b.String()
}

func sumFlowWindow(flows []CapitalFlowDay, n int) float64 {
	start := len(flows) - n
	if start < 0 {
		start = 0
	}
	total := 0.0
	for _, f := range flows[start:] {
		total += f.MainNet
	}
	return total
}

func pickRelevantMarketNews(all []NewsItem, code, name, industry string, concepts []string, limit int) []NewsItem {
	if len(all) == 0 || limit <= 0 {
		return nil
	}
	out := make([]NewsItem, 0, limit)
	seen := map[string]bool{}
	// 第一优先级：直接命中该股或行业/概念的快讯
	for _, it := range all {
		if len(out) >= limit {
			break
		}
		matched := false
		for _, st := range it.RelatedStocks {
			if st.Code == code {
				matched = true
				break
			}
		}
		text := it.Title + " " + it.Summary
		if !matched && name != "" && strings.Contains(text, name) {
			matched = true
		}
		if !matched && industry != "" && strings.Contains(text, industry) {
			matched = true
		}
		if !matched {
			for _, tag := range concepts {
				if len([]rune(tag)) >= 2 && strings.Contains(text, tag) {
					matched = true
					break
				}
			}
		}
		if matched && !seen[it.ID] {
			seen[it.ID] = true
			out = append(out, it)
		}
	}
	// 第二优先级：补齐当日宏观政策/重点快讯
	for _, it := range all {
		if len(out) >= limit {
			break
		}
		if seen[it.ID] {
			continue
		}
		if it.Category == "policy" || it.Importance == "highlight" {
			seen[it.ID] = true
			out = append(out, it)
		}
	}
	return out
}

// ParseAIDecisionCard 宽容解析模型输出中的 decision-json 代码块与 Markdown 正文。
// 即使小模型 JSON 存在尾逗号、缺字段或完全缺失，也绝不报错丢弃完整研报。
func ParseAIDecisionCard(raw string, fallbackProfile *StockDeepProfile) (AIDecisionCard, string) {
	raw = strings.TrimSpace(raw)
	card := AIDecisionCard{
		Score:            50,
		Rating:           "中性震荡",
		RiskLevel:        "中",
		SupportLevels:    []float64{},
		ResistanceLevels: []float64{},
		Catalysts:        []string{},
		Risks:            []string{},
	}
	if fallbackProfile != nil {
		if fallbackProfile.Technical.MAAlignment != "" && fallbackProfile.Technical.MAAlignment != "数据不足" {
			card.Trend = fallbackProfile.Technical.MAAlignment
		}
		if fallbackProfile.Valuation.Level != "" {
			card.ValuationLevel = fallbackProfile.Valuation.Level
		}
	}

	markdown := raw
	if loc := decisionJSONFenceRE.FindStringSubmatchIndex(raw); len(loc) == 4 {
		jsonBlock := raw[loc[2]:loc[3]]
		var parsed AIDecisionCard
		if err := unmarshalTolerantJSON(jsonBlock, &parsed); err == nil {
			card = mergeDecisionCard(card, parsed)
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

	markdown = ensureDisclaimer(markdown)
	return normalizeDecisionCard(card), markdown
}

func unmarshalTolerantJSON(raw string, dst any) error {
	cleaned := strings.TrimSpace(raw)
	if err := json.Unmarshal([]byte(cleaned), dst); err == nil {
		return nil
	}
	// 宽容修复尾逗号与中文标点引号
	cleaned = trailingCommaRE.ReplaceAllString(cleaned, "$1")
	cleaned = strings.ReplaceAll(cleaned, "“", `"`)
	cleaned = strings.ReplaceAll(cleaned, "”", `"`)
	return json.Unmarshal([]byte(cleaned), dst)
}

func mergeDecisionCard(base, parsed AIDecisionCard) AIDecisionCard {
	if parsed.Score > 0 {
		if parsed.Score > 100 {
			parsed.Score = 100
		}
		base.Score = parsed.Score
	}
	if r := strings.TrimSpace(parsed.Rating); r != "" {
		base.Rating = r
	} else {
		base.Rating = ratingFromScore(base.Score)
	}
	if s := strings.TrimSpace(parsed.Trend); s != "" {
		base.Trend = s
	}
	if s := strings.TrimSpace(parsed.ValuationLevel); s != "" {
		base.ValuationLevel = s
	}
	if r := strings.TrimSpace(parsed.RiskLevel); r != "" {
		base.RiskLevel = r
	}
	if len(parsed.SupportLevels) > 0 {
		base.SupportLevels = parsed.SupportLevels
	}
	if len(parsed.ResistanceLevels) > 0 {
		base.ResistanceLevels = parsed.ResistanceLevels
	}
	if s := strings.TrimSpace(parsed.OneLineThesis); s != "" {
		base.OneLineThesis = s
	}
	if len(parsed.Catalysts) > 0 {
		base.Catalysts = parsed.Catalysts
	}
	if len(parsed.Risks) > 0 {
		base.Risks = parsed.Risks
	}
	return normalizeDecisionCard(base)
}

func ratingFromScore(score int) string {
	switch {
	case score >= 70:
		return "偏多观察"
	case score >= 50:
		return "中性震荡"
	case score >= 35:
		return "谨慎防守"
	default:
		return "风险预警"
	}
}

func ensureDisclaimer(md string) string {
	md = strings.TrimSpace(md)
	if md == "" {
		return StockAIDisclaimer
	}
	if strings.Contains(md, "不构成投资建议") && strings.Contains(md, "过往表现不预示未来收益") {
		return md
	}
	return md + "\n\n---\n\n" + StockAIDisclaimer
}

func runQuickStockAnalysis(
	ctx context.Context,
	client ai.Client,
	profile StockDeepProfile,
	material string,
	progress ProgressFunc,
) (card AIDecisionCard, markdown, modelName string, err error) {
	emitProgress(progress, "analyze", "正在综合基本面、估值、技术面与资讯生成深度研报...", 45)
	userPrompt := material + "\n" + stockResearchOutputContract
	raw, usedModel, err := chatWithModel(ctx, client, []ai.Message{
		{Role: "system", Content: StockResearchSystemPrompt},
		{Role: "user", Content: userPrompt},
	})
	if err != nil {
		return AIDecisionCard{}, "", usedModel, err
	}
	emitProgress(progress, "parse", "正在校验决策卡与归档研报...", 90)
	card, markdown = ParseAIDecisionCard(raw, &profile)
	return card, markdown, usedModel, nil
}

func runDebateStockAnalysis(
	ctx context.Context,
	client ai.Client,
	profile StockDeepProfile,
	material string,
	progress ProgressFunc,
) (card AIDecisionCard, markdown, debateLog, modelName string, err error) {
	emitProgress(progress, "bull", "第 1/3 步：多头研究员正在梳理基本面、估值与技术面亮点...", 25)
	bullOut, m1, err := chatWithModel(ctx, client, []ai.Message{
		{Role: "system", Content: bullRoleSystemPrompt},
		{Role: "user", Content: material},
	})
	if err != nil {
		return AIDecisionCard{}, "", "", m1, fmt.Errorf("多头立论阶段失败: %w", err)
	}

	emitProgress(progress, "bear", "第 2/3 步：空头风控官正在审查漏洞与反证风险...", 55)
	bearPrompt := material + "\n\n## 多头研究员陈述（请逐条审视并提出反证）\n" + bullOut
	bearOut, m2, err := chatWithModel(ctx, client, []ai.Message{
		{Role: "system", Content: bearRoleSystemPrompt},
		{Role: "user", Content: bearPrompt},
	})
	if err != nil {
		return AIDecisionCard{}, "", "", m2, fmt.Errorf("空头风控反证阶段失败: %w", err)
	}

	emitProgress(progress, "verdict", "第 3/3 步：投委会终审正在权衡多空分歧并输出最终研报...", 80)
	verdictPrompt := material +
		"\n\n## 多头研究员立论\n" + bullOut +
		"\n\n## 空头风控官反证\n" + bearOut +
		"\n\n请作为投委会终审，客观权衡上述多空双方论点与原始事实（不得盲从任何一方），严格按下方契约输出最终决策卡与 6 段研报：\n" +
		stockResearchOutputContract

	finalRaw, m3, err := chatWithModel(ctx, client, []ai.Message{
		{Role: "system", Content: StockResearchSystemPrompt},
		{Role: "user", Content: verdictPrompt},
	})
	if err != nil {
		return AIDecisionCard{}, "", "", m3, fmt.Errorf("投委会终审阶段失败: %w", err)
	}

	modelName = firstNonEmpty(m3, m2, m1)
	card, markdown = ParseAIDecisionCard(finalRaw, &profile)
	debateLog = fmt.Sprintf("### 多头立论（基本面与技术面）\n\n%s\n\n---\n\n### 空头风控反证（风险与估值质疑）\n\n%s",
		strings.TrimSpace(bullOut), strings.TrimSpace(bearOut))
	return card, markdown, debateLog, modelName, nil
}

func emitProgress(fn ProgressFunc, stage, msg string, pct int) {
	if fn != nil {
		fn(stage, msg, pct)
	}
}

func fmtPctOrNA(v float64) string {
	if v < 0 {
		return "样本不足"
	}
	return fmt.Sprintf("%.1f%%", v)
}

func emptyDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return strings.TrimSpace(s)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
