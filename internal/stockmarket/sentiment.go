package stockmarket

import (
	"fmt"
	"math"
	"time"
)

var shanghaiLoc = loadShanghaiLocation()

func loadShanghaiLocation() *time.Location {
	if loc, err := time.LoadLocation("Asia/Shanghai"); err == nil {
		return loc
	}
	return time.FixedZone("CST", 8*3600)
}

// IsCNTradingSession 判断给定时刻是否处于 A 股交易时段（Asia/Shanghai 周一至周五 09:15–15:05）。
func IsCNTradingSession(t time.Time) bool {
	cn := t.In(shanghaiLoc)
	wd := cn.Weekday()
	if wd == time.Saturday || wd == time.Sunday {
		return false
	}
	mins := cn.Hour()*60 + cn.Minute()
	return mins >= 9*60+15 && mins <= 15*60+5
}

// CNTradeDate 返回给定时刻对应的北京时间日期字符串（YYYY-MM-DD）。
func CNTradeDate(t time.Time) string {
	return t.In(shanghaiLoc).Format("2006-01-02")
}

// ComputeSentiment 基于 5 项透明加权因子计算 0–100 股市情绪温度：
// 1. 市场宽度分 (30%)：上涨家数占比
// 2. 涨跌停强弱分 (25%)：涨停占比 + 涨停绝对家数强度
// 3. 封板稳定性分 (15%)：1 - 炸板率映射
// 4. 核心指数动能分 (15%)：上证/深证/创业板/科创50 等权涨跌幅
// 5. 成交量能分 (15%)：两市成交额水平与较前日放缩量
func ComputeSentiment(breadth MarketBreadth, indices []IndexQuote) SentimentScore {
	// 1. 市场宽度分（30%）
	breadthScore := 50.0
	breadthSummary := "暂无全市场涨跌分布数据"
	if denom := breadth.UpCount + breadth.DownCount; denom > 0 {
		ratio := float64(breadth.UpCount) / float64(denom)
		breadthScore = clampFloat(ratio*100, 0, 100)
		breadthSummary = fmt.Sprintf("上涨 %d / 下跌 %d（涨跌比 %.1f%%）", breadth.UpCount, breadth.DownCount, ratio*100)
	}

	// 2. 涨跌停强弱分（25%）
	limitScore := 50.0
	limitSummary := "暂无涨跌停池统计"
	if breadth.LimitUpCount+breadth.LimitDownCount > 0 {
		ztRatio := float64(breadth.LimitUpCount) / float64(breadth.LimitUpCount+breadth.LimitDownCount) * 100
		ztIntensity := clampFloat(float64(breadth.LimitUpCount)/80.0*100, 0, 100)
		limitScore = clampFloat(ztRatio*0.6+ztIntensity*0.4, 0, 100)
		limitSummary = fmt.Sprintf("涨停 %d 家 / 跌停 %d 家", breadth.LimitUpCount, breadth.LimitDownCount)
	}

	// 3. 封板稳定性分（15%）
	sealScore := 50.0
	sealSummary := "暂无炸板统计"
	if breadth.LimitUpCount+breadth.BrokenBoardCount > 0 {
		sealScore = clampFloat(100-breadth.BrokenBoardRate*1.4, 5, 100)
		sealSummary = fmt.Sprintf("炸板 %d 家，炸板率 %.1f%%", breadth.BrokenBoardCount, breadth.BrokenBoardRate)
	}

	// 4. 核心指数动能分（15%）
	indexScore := 50.0
	indexSummary := "暂无核心指数报价"
	coreCodes := map[string]bool{"000001": true, "399001": true, "399006": true, "000688": true}
	var sumPct float64
	var cnt int
	for _, idx := range indices {
		if idx.Region == "cn" && coreCodes[idx.Code] && idx.Price > 0 {
			sumPct += idx.ChangePct
			cnt++
		}
	}
	if cnt == 0 {
		for _, idx := range indices {
			if idx.Region == "cn" && idx.Price > 0 {
				sumPct += idx.ChangePct
				cnt++
			}
		}
	}
	if cnt > 0 {
		avgPct := sumPct / float64(cnt)
		indexScore = clampFloat(50+avgPct*20, 0, 100)
		indexSummary = fmt.Sprintf("核心指数均值 %+.2f%%", avgPct)
	}

	// 5. 成交量能分（15%）
	volumeScore := 50.0
	volumeSummary := "暂无两市成交额数据"
	if breadth.TotalAmount > 0 {
		trillion := breadth.TotalAmount / 1e12 // 万亿元
		// 0.5 万亿 -> 20 分，1.0 万亿 -> 55 分，1.5 万亿 -> 78 分，2.0 万亿+ -> 95 分
		base := 55.0
		switch {
		case trillion <= 0.5:
			base = 20 * (trillion / 0.5)
		case trillion <= 1.0:
			base = 20 + (trillion-0.5)/0.5*35
		case trillion <= 2.0:
			base = 55 + (trillion-1.0)*40
		default:
			base = 95
		}
		deltaAdj := clampFloat(breadth.AmountDeltaRatio*0.5, -15, 15)
		volumeScore = clampFloat(base+deltaAdj, 0, 100)
		if breadth.PrevTotalAmount > 0 {
			volumeSummary = fmt.Sprintf("两市成交 %.2f 万亿（较前日 %+.1f%%）", trillion, breadth.AmountDeltaRatio)
		} else {
			volumeSummary = fmt.Sprintf("两市成交 %.2f 万亿", trillion)
		}
	}

	factors := []SentimentFactor{
		{Key: "breadth", Label: "市场宽度", Score: round1(breadthScore), Weight: 0.30, Detail: breadthSummary},
		{Key: "limit", Label: "涨跌停强弱", Score: round1(limitScore), Weight: 0.25, Detail: limitSummary},
		{Key: "seal", Label: "封板稳定性", Score: round1(sealScore), Weight: 0.15, Detail: sealSummary},
		{Key: "index", Label: "核心指数动能", Score: round1(indexScore), Weight: 0.15, Detail: indexSummary},
		{Key: "volume", Label: "成交量能", Score: round1(volumeScore), Weight: 0.15, Detail: volumeSummary},
	}

	total := 0.0
	for _, f := range factors {
		total += f.Score * f.Weight
	}
	total = round1(clampFloat(total, 0, 100))

	level, levelKey, summary := classifySentimentLevel(total)
	return SentimentScore{
		Score:    total,
		Level:    level,
		LevelKey: levelKey,
		Summary:  summary,
		Factors:  factors,
	}
}

func classifySentimentLevel(score float64) (level, key, summary string) {
	switch {
	case score < 25:
		return "冰点", "freezing", "情绪极度低迷，亏钱效应扩散，留意极端缩量后的左侧企稳信号"
	case score < 42:
		return "谨慎", "cautious", "场内风险偏好偏低，承接力度不足，以防守和观察主线抗跌方向为主"
	case score < 58:
		return "震荡", "neutral", "多空力量相对均衡，市场呈结构性轮动，重个股逻辑轻指数追高"
	case score < 75:
		return "偏暖", "warm", "赚钱效应回升，成交与封板承接良好，关注核心主线趋势延续性"
	default:
		return "过热", "overheated", "情绪进入高热区间，短线一致性偏强，警惕高位放量分歧与回撤风险"
	}
}

func clampFloat(v, minV, maxV float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return minV
	}
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}
