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

// AnalysisPrompt 构造给大模型的分析素材，限制历史条数避免超出上下文。
func AnalysisPrompt(h Summary, a Analysis, snapshots []Snapshot, focus string) string {
	var b strings.Builder
	b.WriteString("你是一位严谨的中文投资分析师。请基于下方本地账本数据做客观分析，禁止编造未给出的新闻、财报或市场数据，明确区分事实与推测，并提示风险。请用 Markdown 输出，包含：1) 数据摘要；2) 收益与风险解读；3) 值得关注的历史信号；4) 后续观察清单；5) 免责声明。\n\n")
	b.WriteString(fmt.Sprintf("## 持仓信息\n- 名称：%s（%s）\n- 平台：%s\n- 类型：%s\n- 买入日：%s\n- 本金：%.2f\n- 当前余额：%.2f\n- 累计收益：%.2f（%.2f%%）\n- 年化收益率：%.2f%%\n- 昨日收益：%.2f\n\n",
		h.Name, h.Code, h.Platform, h.AssetTypeLabel, h.BuyDate, h.Principal, h.CurrentBalance,
		h.TotalProfit, h.ProfitRate*100, h.AnnualizedRate*100, h.DailyProfit))
	b.WriteString(fmt.Sprintf("## 历史指标\n- 样本数：%d\n- 区间：%s ~ %s\n- 年化波动率：%.2f%%\n- 最大回撤：%.2f%%\n- 上涨日占比：%.2f%%\n- 近30交易日收益：%.2f%%\n\n",
		a.SampleDays, a.StartDate, a.EndDate, a.AnnualizedVolatility*100, a.MaxDrawdown*100,
		a.WinRate*100, a.Recent30Return*100))
	if focus != "" {
		b.WriteString(fmt.Sprintf("## 用户关注点\n%s\n\n", focus))
	}
	b.WriteString("## 最近历史快照（日期, 余额, 净值, 当日收益）\n")
	start := len(snapshots) - 90
	if start < 0 {
		start = 0
	}
	for _, sn := range snapshots[start:] {
		b.WriteString(fmt.Sprintf("- %s, %.2f, %.4f, %.2f\n", sn.Date, sn.Balance, sn.Nav, sn.DailyProfit))
	}
	return b.String()
}
