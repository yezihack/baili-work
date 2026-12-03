package investledger

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Analyze 从余额快照序列计算回撤、波动、胜率等可解释指标。
func Analyze(principal float64, snapshots []Snapshot) Analysis {
	out := Analysis{Observations: []string{}}
	if len(snapshots) == 0 {
		out.Observations = append(out.Observations, "暂无历史快照，先补录余额或刷新昨日收益后再分析。")
		return out
	}
	out.SampleDays = len(snapshots)
	out.StartDate = snapshots[0].Date
	out.EndDate = snapshots[len(snapshots)-1].Date
	lastBalance := snapshots[len(snapshots)-1].Balance
	if principal > 0 {
		out.CumulativeReturn = lastBalance/principal - 1
	}
	if len(snapshots) < 2 {
		out.Observations = append(out.Observations, "历史样本不足 2 天，暂无法计算波动与回撤。")
		return out
	}

	var returns []float64
	positive := 0
	peak := snapshots[0].Balance
	maxDD := 0.0
	for i := 1; i < len(snapshots); i++ {
		prev, cur := snapshots[i-1].Balance, snapshots[i].Balance
		if prev > 0 {
			r := cur/prev - 1
			returns = append(returns, r)
			if r > 0 {
				positive++
			}
			if out.BestDayDate == "" || r > out.BestDayReturn {
				out.BestDayReturn = r
				out.BestDayDate = snapshots[i].Date
			}
			if out.WorstDayDate == "" || r < out.WorstDayReturn {
				out.WorstDayReturn = r
				out.WorstDayDate = snapshots[i].Date
			}
		}
		if cur > peak {
			peak = cur
		}
		if peak > 0 {
			dd := cur/peak - 1
			if dd < maxDD {
				maxDD = dd
			}
		}
	}
	out.MaxDrawdown = maxDD
	if len(returns) > 0 {
		out.WinRate = float64(positive) / float64(len(returns))
		mean := 0.0
		for _, r := range returns {
			mean += r
		}
		mean /= float64(len(returns))
		variance := 0.0
		for _, r := range returns {
			variance += (r - mean) * (r - mean)
		}
		variance /= float64(len(returns))
		out.AnnualizedVolatility = math.Sqrt(variance) * math.Sqrt(252)
		out.CurrentStreak, out.StreakKind = endingStreak(returns)
	}

	idx := len(snapshots) - 31
	if idx < 0 {
		idx = 0
	}
	if snapshots[idx].Balance > 0 {
		out.Recent30Return = lastBalance/snapshots[idx].Balance - 1
	}

	out.Observations = buildObservations(out)
	return out
}

func endingStreak(returns []float64) (int, string) {
	if len(returns) == 0 {
		return 0, "flat"
	}
	last := returns[len(returns)-1]
	kind := "flat"
	if last > 0 {
		kind = "up"
	} else if last < 0 {
		kind = "down"
	}
	if kind == "flat" {
		return 0, kind
	}
	count := 0
	for i := len(returns) - 1; i >= 0; i-- {
		v := returns[i]
		if (kind == "up" && v > 0) || (kind == "down" && v < 0) {
			count++
			continue
		}
		break
	}
	return count, kind
}

func buildObservations(a Analysis) []string {
	obs := []string{}
	if a.SampleDays < 30 {
		obs = append(obs, fmt.Sprintf("当前仅有 %d 个历史快照，统计结论波动较大，建议补录更多历史数据后再做长期判断。", a.SampleDays))
	}
	if a.MaxDrawdown <= -0.1 {
		obs = append(obs, fmt.Sprintf("历史最大回撤 %.2f%%，回撤较深，需要确认是否在可接受风险范围内。", a.MaxDrawdown*100))
	} else if a.MaxDrawdown < 0 {
		obs = append(obs, fmt.Sprintf("历史最大回撤 %.2f%%，回撤幅度相对温和。", a.MaxDrawdown*100))
	}
	if a.AnnualizedVolatility >= 0.2 {
		obs = append(obs, fmt.Sprintf("年化波动率 %.2f%%，属于较高波动品种，短期收益不宜线性外推。", a.AnnualizedVolatility*100))
	} else if a.AnnualizedVolatility > 0 {
		obs = append(obs, fmt.Sprintf("年化波动率 %.2f%%，净值变化相对平稳。", a.AnnualizedVolatility*100))
	}
	if a.SampleDays >= 10 {
		obs = append(obs, fmt.Sprintf("上涨日占比 %.1f%%，近期处于%s状态（连续 %d 个交易日）。", a.WinRate*100, streakLabel(a.StreakKind), a.CurrentStreak))
	}
	if a.Recent30Return >= 0.05 {
		obs = append(obs, fmt.Sprintf("近 30 个交易日收益 %.2f%%，短期表现偏强，注意追高风险。", a.Recent30Return*100))
	} else if a.Recent30Return <= -0.05 {
		obs = append(obs, fmt.Sprintf("近 30 个交易日收益 %.2f%%，短期表现偏弱，可结合长期逻辑判断是否偏离预期。", a.Recent30Return*100))
	}
	if a.CumulativeReturn > 0 {
		obs = append(obs, fmt.Sprintf("相对本金累计收益 %.2f%%，收益来自持仓期间的净值变化。", a.CumulativeReturn*100))
	} else if a.CumulativeReturn < 0 {
		obs = append(obs, fmt.Sprintf("相对本金累计收益 %.2f%%，当前处于浮亏状态。", a.CumulativeReturn*100))
	}
	return obs
}

func streakLabel(kind string) string {
	switch kind {
	case "up":
		return "连涨"
	case "down":
		return "连跌"
	default:
		return "横盘"
	}
}

func pct(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	return fmt.Sprintf("%.2f%%", v*100)
}

func money(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

// MarkdownReport 生成基于历史数据的结构化报告。
func MarkdownReport(h Summary, snapshots []Snapshot, a Analysis) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# %s（%s）持仓分析报告\n\n", h.Name, h.Code))
	b.WriteString(fmt.Sprintf("- 平台：%s\n- 类型：%s\n- 首次买入：%s\n- 报告生成：%s\n\n",
		h.Platform, h.AssetTypeLabel, h.BuyDate, time.Now().Format("2006-01-02 15:04")))

	b.WriteString("## 收益概览\n\n")
	b.WriteString("| 指标 | 数值 |\n| --- | ---: |\n")
	b.WriteString(fmt.Sprintf("| 初始本金 | %s |\n", money(h.Principal)))
	b.WriteString(fmt.Sprintf("| 当前余额 | %s |\n", money(h.CurrentBalance)))
	b.WriteString(fmt.Sprintf("| 累计收益 | %s（%s） |\n", money(h.TotalProfit), pct(h.ProfitRate)))
	b.WriteString(fmt.Sprintf("| 昨日收益 | %s |\n", money(h.DailyProfit)))
	b.WriteString(fmt.Sprintf("| 年化收益率 | %s |\n", pct(h.AnnualizedRate)))
	b.WriteString(fmt.Sprintf("| 持有天数 | %d 天 |\n\n", h.HoldingDays))

	b.WriteString("## 历史数据洞察\n\n")
	b.WriteString("| 指标 | 数值 |\n| --- | ---: |\n")
	b.WriteString(fmt.Sprintf("| 样本区间 | %s ~ %s（%d 天） |\n", a.StartDate, a.EndDate, a.SampleDays))
	b.WriteString(fmt.Sprintf("| 年化波动率 | %s |\n", pct(a.AnnualizedVolatility)))
	b.WriteString(fmt.Sprintf("| 最大回撤 | %s |\n", pct(a.MaxDrawdown)))
	b.WriteString(fmt.Sprintf("| 上涨日占比 | %s |\n", pct(a.WinRate)))
	b.WriteString(fmt.Sprintf("| 最佳单日 | %s（%s） |\n", pct(a.BestDayReturn), a.BestDayDate))
	b.WriteString(fmt.Sprintf("| 最差单日 | %s（%s） |\n", pct(a.WorstDayReturn), a.WorstDayDate))
	b.WriteString(fmt.Sprintf("| 近 30 交易日收益 | %s |\n\n", pct(a.Recent30Return)))

	b.WriteString("## 关键发现\n\n")
	for _, obs := range a.Observations {
		b.WriteString(fmt.Sprintf("- %s\n", obs))
	}
	b.WriteString("\n")

	monthly := monthlyReturns(snapshots)
	if len(monthly) > 0 {
		b.WriteString("## 按月表现\n\n")
		b.WriteString("| 月份 | 期初余额 | 期末余额 | 月收益 |\n| --- | ---: | ---: | ---: |\n")
		for _, m := range monthly {
			b.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n", m.Month, money(m.Start), money(m.End), pct(m.Return)))
		}
		b.WriteString("\n")
	}

	recent := snapshots
	if len(recent) > 30 {
		recent = recent[len(recent)-30:]
	}
	if len(recent) > 0 {
		b.WriteString("## 最近 30 条快照\n\n")
		b.WriteString("| 日期 | 余额 | 净值 | 当日收益 | 累计收益 |\n| --- | ---: | ---: | ---: | ---: |\n")
		for i := len(recent) - 1; i >= 0; i-- {
			sn := recent[i]
			b.WriteString(fmt.Sprintf("| %s | %s | %.4f | %s | %s |\n", sn.Date, money(sn.Balance), sn.Nav,
				money(sn.DailyProfit), money(sn.CumulativeProfit)))
		}
		b.WriteString("\n")
	}
	b.WriteString("> 本报告由本地历史数据自动计算，仅用于记录与复盘，不构成投资建议。\n")
	return b.String()
}

type monthReturn struct {
	Month  string
	Start  float64
	End    float64
	Return float64
}

func monthlyReturns(snapshots []Snapshot) []monthReturn {
	if len(snapshots) == 0 {
		return nil
	}
	byMonth := map[string]*monthReturn{}
	for _, sn := range snapshots {
		month := sn.Date[:7]
		m, ok := byMonth[month]
		if !ok {
			m = &monthReturn{Month: month, Start: sn.Balance}
			byMonth[month] = m
		}
		m.End = sn.Balance
		if m.Start > 0 {
			m.Return = m.End/m.Start - 1
		}
	}
	out := make([]monthReturn, 0, len(byMonth))
	for _, m := range byMonth {
		out = append(out, *m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Month < out[j].Month })
	return out
}

// AnalysisSystemPrompt 是深度分析使用的系统消息。放在物料包内集中管理，
// 避免提示词散落在 app 层，便于单测锁定「不得编造 / 证据可追溯 / 条件式建议」等硬约束。
const AnalysisSystemPrompt = `你是机构级组合分析师兼数据审计者。你的任务不是复述输入，而是从原始序列重建事实、检验一致性，并给出可被第三方逐条复核的判断。

硬性规则：
1. 不得编造任何未提供的行情、新闻、财报或基准数据；数据缺失就写「数据不足，无法判断」并列出缺失项，禁止用常识填补。
2. 每个关键结论必须标注证据（日期+数值）与置信度：[事实] / [推断] / [假设]。
3. 事实、归因、行动条件三层严格分开，不得混写。
4. 行动建议只能是条件触发式（若…则…因为…），不得给无条件买卖或仓位指令。
5. 深度优先：每段最多 3 条要点，总字数不超过 1200 字；禁止原样抄录已给出的指标，每个数字后面必须跟一句解读。
6. 结尾必须附固定免责声明，不得省略或改写。`

// analysisDisclaimer 必须逐字出现在报告末尾，与金融场景固定文案一致。
const analysisDisclaimer = `**免责声明**：以上内容基于公开数据和量化分析，仅供参考，不构成投资建议。市场有风险，投资需谨慎。任何投资决策应结合个人风险承受能力、资金状况和投资目标独立判断，必要时咨询持牌专业机构。过往表现不预示未来收益。`

// analysisOutputContract 是放在素材之后的输出契约，确保模型先看到数据、后看到要求。
const analysisOutputContract = `## 输出要求（必须严格遵守）
按 0–7 段输出，不得跳段或加段。每段最多 3 条要点，总字数不超过 1200 字。

【0 数据审计｜不可跳过】
用下方「压缩快照」的原始序列重算：累计收益、年化波动、最大回撤及其起止日、回撤持续与修复天数、上涨日占比、近 30 日收益。
校验：余额≈份额×净值；当日收益≈两日余额差（有现金流须说明）。
引用「数据审计」给出的异常清单与可信度评级，并说明异常如何影响结论。

【1 事实层】仅写能从数据直接读出的结论，每条挂证据（日期+数值）与置信度标记。

【2 归因层】
- 有基准序列：算同期基准收益、超额收益、近似 beta，并说明可信区间。
- 无基准：明确写「缺少基准，无法判断相对表现」，不得用绝对收益代替。
- 对最大回撤做事件化定位：发生区间、之前可见信号、修复用时。

【3 风险层】滚动 20/60 日波动率与当前分位；历史模拟 VaR95/VaR99 与 CVaR95（注明样本局限，VaR 不是最大损失）；至少一个历史情景 + 一个假设冲击情景的估计损失与触发条件；样本足够时给偏度峰度。

【4 论点与反证】一句可证伪的持有逻辑；2–3 条会推翻它的具体证据（指标+阈值）；一条与市场共识相反的声音。

【5 触发式观察清单】3–5 条，格式：若[指标+阈值]发生 → 则[复核判断] → 因为[逻辑]。按优先级排序。

【6 缺口与自检】列出完成上述仍需的原始素材（逐笔流水/分红拆分公告/定期报告持仓/基准序列/其他持仓），并说明每项缺失导致哪条结论降级；重算值与引用值是否一致；列出无法验证的断言。

【7 免责声明】逐字输出下方固定文案，不得改写。`

// SnapshotAnomaly 是数据审计发现的一处口径异常，供模型在【0 数据审计】引用。
type SnapshotAnomaly struct {
	Date   string `json:"date"`
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
}

// SnapshotAudit 是本地程序重算后的数据可信度结论。
// 注意：审计由代码完成，不交给模型"自己判断数据干不干净"。
type SnapshotAudit struct {
	Anomalies   []SnapshotAnomaly `json:"anomalies"`
	SourceCount map[string]int    `json:"sourceCount"`
	Confidence  string            `json:"confidence"`
	MissingDays int               `json:"missingDays"`
}

// AnalysisMaterial 汇总深度分析所需的全部输入素材。
// Portfolio / Totals / Allocation 提供跨持仓视角，避免逐笔孤立分析。
type AnalysisMaterial struct {
	Holding    Summary
	Analysis   Analysis
	Snapshots  []Snapshot
	Focus      string
	Portfolio  []Summary
	Totals     Totals
	Allocation []Allocation
}

// auditSnapshots 在本地重算快照口径，输出模型可直接引用的异常清单。
// 人工录入快照的余额是用户真实值，不做 份额×净值 强校验；仅对行情来源快照校验。
func auditSnapshots(snapshots []Snapshot, shares float64) SnapshotAudit {
	out := SnapshotAudit{Anomalies: []SnapshotAnomaly{}, SourceCount: map[string]int{}, Confidence: "高"}
	for _, sn := range snapshots {
		src := sn.Source
		if src == "" {
			src = SourceManual
		}
		out.SourceCount[src]++
	}
	if len(snapshots) == 0 {
		out.Confidence = "低"
		return out
	}
	for i := 1; i < len(snapshots); i++ {
		prev, cur := snapshots[i-1], snapshots[i]
		if cur.Date == prev.Date {
			out.Anomalies = append(out.Anomalies, SnapshotAnomaly{Date: cur.Date, Kind: "重复日期", Detail: "同一自然日存在多条快照"})
			continue
		}
		d0, e0 := time.Parse(dateLayout, prev.Date)
		d1, e1 := time.Parse(dateLayout, cur.Date)
		if e0 == nil && e1 == nil {
			gap := int(d1.Sub(d0).Hours() / 24)
			if gap > 4 {
				out.MissingDays += gap - 1
				out.Anomalies = append(out.Anomalies, SnapshotAnomaly{
					Date: cur.Date, Kind: "日期跳空",
					Detail: fmt.Sprintf("与上一快照相隔 %d 天，中间可能缺失交易日；回撤与波动会被低估", gap),
				})
			}
		}
		if prev.Nav > 0 && cur.Nav > 0 {
			chg := cur.Nav/prev.Nav - 1
			if math.Abs(chg) > 0.10 {
				out.Anomalies = append(out.Anomalies, SnapshotAnomaly{
					Date: cur.Date, Kind: "净值跳变",
					Detail: fmt.Sprintf("净值单日变化 %.2f%%（%.4f → %.4f），需核对分红/份额折算或录入错误", chg*100, prev.Nav, cur.Nav),
				})
			}
		}
		if shares > 0 && cur.Nav > 0 && cur.Balance > 0 && cur.Source != SourceManual {
			expected := shares * cur.Nav
			if expected > 0 {
				if diff := math.Abs(cur.Balance-expected) / expected; diff > 0.01 {
					out.Anomalies = append(out.Anomalies, SnapshotAnomaly{
						Date: cur.Date, Kind: "余额口径不符",
						Detail: fmt.Sprintf("余额 %.2f 与份额×净值 %.2f 偏离 %.2f%%", cur.Balance, expected, diff*100),
					})
				}
			}
		}
		if prev.Balance > 0 {
			delta := cur.Balance - prev.Balance
			tolerance := math.Max(1, prev.Balance*0.005)
			if math.Abs(cur.DailyProfit-delta) > tolerance {
				out.Anomalies = append(out.Anomalies, SnapshotAnomaly{
					Date: cur.Date, Kind: "收益与余额差不符",
					Detail: fmt.Sprintf("当日收益 %.2f，余额变化 %.2f，差异超过容差 %.2f（可能存在未记录的现金流）", cur.DailyProfit, delta, tolerance),
				})
			}
		}
	}
	if len(snapshots) < 30 {
		out.Confidence = "低"
	} else if len(out.Anomalies) >= 3 {
		out.Confidence = "中"
	}
	return out
}

type compactedSnapshots struct {
	Monthly   []string
	Recent    []string
	Anomalous []string
	Total     int
}

func formatSnapshotLine(sn Snapshot) string {
	src := sn.Source
	if src == "" {
		src = SourceManual
	}
	return fmt.Sprintf("%s | 余额 %.2f | 净值 %.4f | 当日收益 %.2f | 累计收益 %.2f | 来源 %s",
		sn.Date, sn.Balance, sn.Nav, sn.DailyProfit, sn.CumulativeProfit, src)
}

// compactSnapshots 把全量快照压成三组：早期按月端点、近 90 日逐日、异常日明细。
// 这样既保留重算所需的连续序列，又不把长历史整段塞进上下文。
func compactSnapshots(snapshots []Snapshot, audit SnapshotAudit) compactedSnapshots {
	out := compactedSnapshots{Total: len(snapshots)}
	if len(snapshots) == 0 {
		return out
	}
	recentStart := len(snapshots) - 90
	if recentStart < 0 {
		recentStart = 0
	}

	monthLast := map[string]int{}
	for i, sn := range snapshots[:recentStart] {
		if len(sn.Date) >= 7 {
			monthLast[sn.Date[:7]] = i
		}
	}
	months := make([]int, 0, len(monthLast))
	for _, idx := range monthLast {
		months = append(months, idx)
	}
	sort.Ints(months)
	for _, idx := range months {
		out.Monthly = append(out.Monthly, formatSnapshotLine(snapshots[idx]))
	}
	for _, sn := range snapshots[recentStart:] {
		out.Recent = append(out.Recent, formatSnapshotLine(sn))
	}

	anomalyByDate := map[string]SnapshotAnomaly{}
	for _, an := range audit.Anomalies {
		anomalyByDate[an.Date] = an
	}
	dates := make([]string, 0, len(anomalyByDate))
	for d := range anomalyByDate {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	byDate := make(map[string]Snapshot, len(snapshots))
	for _, sn := range snapshots {
		byDate[sn.Date] = sn
	}
	for _, d := range dates {
		sn, ok := byDate[d]
		if !ok {
			continue
		}
		an := anomalyByDate[d]
		out.Anomalous = append(out.Anomalous, fmt.Sprintf("%s｜异常:%s｜%s", formatSnapshotLine(sn), an.Kind, an.Detail))
	}
	return out
}

func formatSourceCount(counts map[string]int) string {
	if len(counts) == 0 {
		return "无"
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d 条", k, counts[k]))
	}
	return strings.Join(parts, "，")
}

func labelOf(s Summary) string {
	if s.AssetTypeLabel != "" {
		return s.AssetTypeLabel
	}
	return AssetTypeLabel(s.AssetType)
}

// AnalysisPrompt 构造深度分析素材：本地重算的数据审计 + 全量压缩快照 + 跨持仓摘要。
// 与旧版只给「摘要指标 + 90 条余额」不同，这里让模型能自行从原始序列重算、验证并识别异常。
func AnalysisPrompt(m AnalysisMaterial) string {
	audit := auditSnapshots(m.Snapshots, m.Holding.Shares)
	compact := compactSnapshots(m.Snapshots, audit)
	a := m.Analysis
	h := m.Holding

	var b strings.Builder
	b.WriteString("# 深度分析任务\n\n")
	b.WriteString("以下数据来自用户的本地投资记录，可能含人工录入错误。先做数据审计，再进入分析；任何结论都必须能追溯到具体日期与数值。\n\n")

	b.WriteString("## 持仓信息\n")
	b.WriteString(fmt.Sprintf("- 名称/代码：%s（%s）｜平台：%s｜类型：%s\n", h.Name, h.Code, h.Platform, labelOf(h)))
	b.WriteString(fmt.Sprintf("- 买入日：%s｜份额：%.4f｜份额口径：%s\n", h.BuyDate, h.Shares, h.ShareBasis))
	b.WriteString(fmt.Sprintf("- 本金：%.2f｜当前余额：%.2f｜最新净值：%.4f（净值日期：%s）\n", h.Principal, h.CurrentBalance, h.Nav, navDateOrDash(h.NavDate)))
	b.WriteString(fmt.Sprintf("- 累计收益：%.2f（%.2f%%）｜年化收益率：%.2f%%｜昨日收益：%.2f\n", h.TotalProfit, h.ProfitRate*100, h.AnnualizedRate*100, h.DailyProfit))
	note := strings.TrimSpace(h.Note)
	if note == "" {
		note = "（未填写建仓笔记与退出条件）"
	}
	b.WriteString(fmt.Sprintf("- 建仓笔记 / 用户备注：%s\n\n", note))

	b.WriteString("## 结构化指标（本地重算，供对照；仍需用原始快照复核）\n")
	b.WriteString(fmt.Sprintf("- 样本：%d 日（%s ~ %s）｜累计收益：%.2f%%\n", a.SampleDays, a.StartDate, a.EndDate, a.CumulativeReturn*100))
	b.WriteString(fmt.Sprintf("- 年化波动率：%.2f%%｜最大回撤：%.2f%%｜上涨日占比：%.2f%%\n", a.AnnualizedVolatility*100, a.MaxDrawdown*100, a.WinRate*100))
	b.WriteString(fmt.Sprintf("- 最佳单日：%.2f%%（%s）｜最差单日：%.2f%%（%s）\n", a.BestDayReturn*100, a.BestDayDate, a.WorstDayReturn*100, a.WorstDayDate))
	b.WriteString(fmt.Sprintf("- 近 30 交易日收益：%.2f%%｜当前连续：%s %d 日\n\n", a.Recent30Return*100, streakLabel(a.StreakKind), a.CurrentStreak))

	b.WriteString("## 数据审计（由本地程序重算，非模型推测）\n")
	b.WriteString(fmt.Sprintf("- 可信度评级：%s｜来源分布：%s｜疑似缺失日：%d 天\n", audit.Confidence, formatSourceCount(audit.SourceCount), audit.MissingDays))
	if len(audit.Anomalies) == 0 {
		b.WriteString("- 异常清单：未发现口径异常（不代表数据一定正确，仍需用原始序列自查）\n")
	} else {
		b.WriteString(fmt.Sprintf("- 异常清单（%d 条）：\n", len(audit.Anomalies)))
		for _, an := range audit.Anomalies {
			b.WriteString(fmt.Sprintf("  - %s｜%s｜%s\n", an.Date, an.Kind, an.Detail))
		}
	}
	b.WriteString("\n")

	b.WriteString("## 压缩快照（原始序列，按日期升序）\n")
	b.WriteString(fmt.Sprintf("- 原始快照共 %d 条；近 90 日逐日给出，更早只保留月末端点，异常日单独列出。\n", compact.Total))
	if len(compact.Monthly) > 0 {
		b.WriteString("\n### 月度端点（近 90 日窗口之前）\n")
		for _, line := range compact.Monthly {
			b.WriteString("- " + line + "\n")
		}
	}
	if len(compact.Recent) > 0 {
		b.WriteString("\n### 近 90 日逐日\n")
		for _, line := range compact.Recent {
			b.WriteString("- " + line + "\n")
		}
	}
	if len(compact.Anomalous) > 0 {
		b.WriteString("\n### 异常日明细\n")
		for _, line := range compact.Anomalous {
			b.WriteString("- " + line + "\n")
		}
	}

	b.WriteString("\n## 跨持仓摘要（全部持仓，只读上下文）\n")
	t := m.Totals
	b.WriteString(fmt.Sprintf("- 总本金 %.2f｜总余额 %.2f｜总收益 %.2f（%.2f%%）\n", t.Principal, t.CurrentBalance, t.TotalProfit, t.ProfitRate*100))
	for _, alloc := range m.Allocation {
		b.WriteString(fmt.Sprintf("- 资产分布：%s 余额 %.2f（占比 %.2f%%）\n", alloc.Label, alloc.Balance, alloc.Ratio*100))
	}
	if len(m.Portfolio) > 0 {
		b.WriteString("- 持仓明细（用于集中度与重复暴露判断）：\n")
		for _, p := range m.Portfolio {
			ratio := 0.0
			if t.CurrentBalance > 0 {
				ratio = p.CurrentBalance / t.CurrentBalance
			}
			b.WriteString(fmt.Sprintf("  - %s（%s）｜%s｜余额 %.2f｜占全部持仓 %.2f%%｜累计收益 %.2f（%.2f%%）\n",
				p.Name, p.Code, labelOf(p), p.CurrentBalance, ratio*100, p.TotalProfit, p.ProfitRate*100))
		}
	}

	if focus := strings.TrimSpace(m.Focus); focus != "" {
		b.WriteString("\n## 用户本次关注点\n")
		b.WriteString(focus + "\n")
	}

	b.WriteString("\n" + analysisOutputContract + "\n\n")
	b.WriteString("## 固定免责声明文案（必须逐字输出）\n")
	b.WriteString(analysisDisclaimer + "\n")
	return b.String()
}

func navDateOrDash(v string) string {
	if strings.TrimSpace(v) == "" {
		return "（未提供）"
	}
	return v
}
