package stockmarket

import (
	"math"
	"sort"
)

// ComputeTechnicalSnapshot 基于前复权 K 线序列与基准指数（如沪深 300）在本地纯 Go 计算全套技术面与风险指标。
func ComputeTechnicalSnapshot(bars []KLineBar, benchBars []KLineBar, period string) TechnicalSnapshot {
	out := TechnicalSnapshot{
		MAAlignment: "数据不足",
		MACDSignal:  "中性",
		RSIState:    "中性",
		Signals:     []string{},
		Series: KLineIndicatorSeries{
			MA5:       []*float64{},
			MA10:      []*float64{},
			MA20:      []*float64{},
			MA60:      []*float64{},
			DIF:       []*float64{},
			DEA:       []*float64{},
			MACDHist:  []*float64{},
			RSI14:     []*float64{},
			BollUpper: []*float64{},
			BollMid:   []*float64{},
			BollLower: []*float64{},
		},
	}
	n := len(bars)
	if n == 0 {
		return out
	}

	closes := make([]float64, n)
	for i, b := range bars {
		closes[i] = b.Close
	}

	ma5 := calcSMA(closes, 5)
	ma10 := calcSMA(closes, 10)
	ma20 := calcSMA(closes, 20)
	ma60 := calcSMA(closes, 60)
	dif, dea, hist := calcMACD(closes, 12, 26, 9)
	rsi14 := calcWilderRSI(closes, 14)
	bollUpper, bollMid, bollLower := calcBollinger(closes, 20, 2.0)

	out.Series = KLineIndicatorSeries{
		MA5:       ma5,
		MA10:      ma10,
		MA20:      ma20,
		MA60:      ma60,
		DIF:       dif,
		DEA:       dea,
		MACDHist:  hist,
		RSI14:     rsi14,
		BollUpper: bollUpper,
		BollMid:   bollMid,
		BollLower: bollLower,
	}

	last := n - 1
	out.MA5 = derefFloat(ma5[last])
	out.MA10 = derefFloat(ma10[last])
	out.MA20 = derefFloat(ma20[last])
	out.MA60 = derefFloat(ma60[last])
	out.MACDDif = derefFloat(dif[last])
	out.MACDDea = derefFloat(dea[last])
	out.MACDHist = derefFloat(hist[last])
	out.RSI14 = derefFloat(rsi14[last])
	out.BollUpper = derefFloat(bollUpper[last])
	out.BollMid = derefFloat(bollMid[last])
	out.BollLower = derefFloat(bollLower[last])

	if out.BollUpper > out.BollLower {
		out.BollPosition = round1((closes[last] - out.BollLower) / (out.BollUpper - out.BollLower) * 100)
	}

	// 均线排列判定
	if out.MA5 > 0 && out.MA10 > 0 && out.MA20 > 0 {
		switch {
		case out.MA5 > out.MA10 && out.MA10 > out.MA20 && (out.MA60 == 0 || out.MA20 >= out.MA60):
			out.MAAlignment = "多头排列"
		case out.MA5 < out.MA10 && out.MA10 < out.MA20 && (out.MA60 == 0 || out.MA20 <= out.MA60):
			out.MAAlignment = "空头排列"
		default:
			out.MAAlignment = "均线缠绕"
		}
	}

	// MACD 信号判定（近 3 根 K 线优先识别金叉/死叉）
	out.MACDSignal = detectMACDSignal(dif, dea, hist)

	// RSI14 状态判定
	if rsi14[last] != nil {
		switch {
		case out.RSI14 >= 70:
			out.RSIState = "超买"
		case out.RSI14 <= 30:
			out.RSIState = "超卖"
		case out.RSI14 >= 55:
			out.RSIState = "偏强"
		case out.RSI14 <= 45:
			out.RSIState = "偏弱"
		default:
			out.RSIState = "中性"
		}
	}

	// 5 日量比
	if n >= 6 {
		sumVol := 0.0
		for i := n - 6; i < n-1; i++ {
			sumVol += bars[i].Volume
		}
		if avg := sumVol / 5; avg > 0 && bars[last].Volume > 0 {
			out.VolumeRatio = round2(bars[last].Volume / avg)
		}
	}

	// 周期参数
	annualFactor, win1M, win3M, win6M, win1Y := periodWindows(period)

	// 波动率（20 / 60 周期年化，单位 %）
	returns := calcBarReturns(closes)
	out.Volatility20D = calcAnnualizedVol(returns, 20, annualFactor)
	out.Volatility60D = calcAnnualizedVol(returns, 60, annualFactor)

	// 近 1 年最大回撤与 52 周高低分位
	windowStart := n - win1Y
	if windowStart < 0 {
		windowStart = 0
	}
	subBars := bars[windowStart:]
	out.MaxDrawdown1Y, out.MaxDrawdownStart, out.MaxDrawdownEnd = calcMaxDrawdown(subBars)
	out.High52W, out.Low52W, out.Price52WPct = calc52WRange(subBars, closes[last])

	// 区间收益率（%）
	out.Return1M = calcWindowReturn(closes, win1M)
	out.Return3M = calcWindowReturn(closes, win3M)
	out.Return6M = calcWindowReturn(closes, win6M)
	out.Return1Y = calcWindowReturn(closes, win1Y)

	// 相对基准超额收益与 Beta
	if len(benchBars) >= 2 {
		out.Excess1M, out.Excess3M, out.Excess6M, out.Excess1Y, out.Beta = calcBenchmarkMetrics(bars, benchBars, win1M, win3M, win6M, win1Y)
	}

	// 汇总技术面标签
	if out.MAAlignment != "数据不足" {
		out.Signals = append(out.Signals, out.MAAlignment)
	}
	if out.MACDSignal != "" && out.MACDSignal != "中性" {
		out.Signals = append(out.Signals, "MACD"+out.MACDSignal)
	}
	if rsi14[last] != nil {
		out.Signals = append(out.Signals, "RSI"+out.RSIState)
	}
	if out.BollUpper > out.BollLower {
		if out.BollPosition >= 95 {
			out.Signals = append(out.Signals, "触及布林上轨")
		} else if out.BollPosition <= 5 {
			out.Signals = append(out.Signals, "触及布林下轨")
		}
	}
	return out
}

func periodWindows(period string) (annualFactor float64, win1M, win3M, win6M, win1Y int) {
	switch period {
	case "week":
		return 52, 4, 13, 26, 52
	case "month":
		return 12, 1, 3, 6, 12
	default:
		return 252, 20, 60, 120, 250
	}
}

func floatPtr(v float64) *float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	r := round2(v)
	return &r
}

func floatPtr4(v float64) *float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	r := round4(v)
	return &r
}

func derefFloat(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

func calcSMA(closes []float64, window int) []*float64 {
	n := len(closes)
	out := make([]*float64, n)
	if window <= 0 || n < window {
		return out
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		sum += closes[i]
		if i >= window {
			sum -= closes[i-window]
		}
		if i >= window-1 {
			out[i] = floatPtr(sum / float64(window))
		}
	}
	return out
}

func calcEMA(closes []float64, period int) []float64 {
	n := len(closes)
	out := make([]float64, n)
	if n == 0 {
		return out
	}
	k := 2.0 / float64(period+1)
	out[0] = closes[0]
	for i := 1; i < n; i++ {
		out[i] = closes[i]*k + out[i-1]*(1-k)
	}
	return out
}

func calcMACD(closes []float64, fast, slow, signal int) (dif, dea, hist []*float64) {
	n := len(closes)
	dif = make([]*float64, n)
	dea = make([]*float64, n)
	hist = make([]*float64, n)
	if n == 0 {
		return dif, dea, hist
	}
	emaFast := calcEMA(closes, fast)
	emaSlow := calcEMA(closes, slow)
	difRaw := make([]float64, n)
	for i := 0; i < n; i++ {
		difRaw[i] = emaFast[i] - emaSlow[i]
	}
	deaRaw := calcEMA(difRaw, signal)
	for i := 0; i < n; i++ {
		dif[i] = floatPtr4(difRaw[i])
		dea[i] = floatPtr4(deaRaw[i])
		hist[i] = floatPtr4(2.0 * (difRaw[i] - deaRaw[i]))
	}
	return dif, dea, hist
}

func detectMACDSignal(dif, dea, hist []*float64) string {
	n := len(dif)
	if n < 2 {
		return "中性"
	}
	start := n - 3
	if start < 1 {
		start = 1
	}
	for i := n - 1; i >= start; i-- {
		if dif[i] == nil || dea[i] == nil || dif[i-1] == nil || dea[i-1] == nil {
			continue
		}
		if *dif[i-1] <= *dea[i-1] && *dif[i] > *dea[i] {
			return "金叉"
		}
		if *dif[i-1] >= *dea[i-1] && *dif[i] < *dea[i] {
			return "死叉"
		}
	}
	cur := derefFloat(hist[n-1])
	prev := derefFloat(hist[n-2])
	switch {
	case cur > 0 && cur > prev:
		return "红柱放大"
	case cur > 0:
		return "红柱缩短"
	case cur < 0 && cur < prev:
		return "绿柱放大"
	case cur < 0:
		return "绿柱缩短"
	default:
		return "中性"
	}
}

func calcWilderRSI(closes []float64, period int) []*float64 {
	n := len(closes)
	out := make([]*float64, n)
	if n <= period || period <= 0 {
		return out
	}
	var sumGain, sumLoss float64
	for i := 1; i <= period; i++ {
		diff := closes[i] - closes[i-1]
		if diff > 0 {
			sumGain += diff
		} else {
			sumLoss -= diff
		}
	}
	avgGain := sumGain / float64(period)
	avgLoss := sumLoss / float64(period)
	out[period] = floatPtr(rsiFromAvg(avgGain, avgLoss))
	for i := period + 1; i < n; i++ {
		diff := closes[i] - closes[i-1]
		gain, loss := 0.0, 0.0
		if diff > 0 {
			gain = diff
		} else {
			loss = -diff
		}
		avgGain = (avgGain*float64(period-1) + gain) / float64(period)
		avgLoss = (avgLoss*float64(period-1) + loss) / float64(period)
		out[i] = floatPtr(rsiFromAvg(avgGain, avgLoss))
	}
	return out
}

func rsiFromAvg(avgGain, avgLoss float64) float64 {
	if avgLoss == 0 {
		if avgGain == 0 {
			return 50
		}
		return 100
	}
	rs := avgGain / avgLoss
	return 100 - 100/(1+rs)
}

func calcBollinger(closes []float64, window int, mult float64) (upper, mid, lower []*float64) {
	n := len(closes)
	upper = make([]*float64, n)
	mid = make([]*float64, n)
	lower = make([]*float64, n)
	if window <= 0 || n < window {
		return upper, mid, lower
	}
	for i := window - 1; i < n; i++ {
		sum := 0.0
		for j := i - window + 1; j <= i; j++ {
			sum += closes[j]
		}
		mean := sum / float64(window)
		variance := 0.0
		for j := i - window + 1; j <= i; j++ {
			d := closes[j] - mean
			variance += d * d
		}
		std := math.Sqrt(variance / float64(window))
		mid[i] = floatPtr(mean)
		upper[i] = floatPtr(mean + mult*std)
		lower[i] = floatPtr(mean - mult*std)
	}
	return upper, mid, lower
}

func calcBarReturns(closes []float64) []float64 {
	if len(closes) < 2 {
		return nil
	}
	out := make([]float64, 0, len(closes)-1)
	for i := 1; i < len(closes); i++ {
		if closes[i-1] > 0 {
			out = append(out, closes[i]/closes[i-1]-1)
		}
	}
	return out
}

func calcAnnualizedVol(returns []float64, window int, annualFactor float64) float64 {
	if len(returns) < 2 {
		return 0
	}
	slice := returns
	if len(slice) > window {
		slice = slice[len(slice)-window:]
	}
	if len(slice) < 2 {
		return 0
	}
	mean := 0.0
	for _, r := range slice {
		mean += r
	}
	mean /= float64(len(slice))
	variance := 0.0
	for _, r := range slice {
		d := r - mean
		variance += d * d
	}
	variance /= float64(len(slice) - 1)
	return round2(math.Sqrt(variance) * math.Sqrt(annualFactor) * 100)
}

func calcMaxDrawdown(bars []KLineBar) (maxDD float64, peakDate, troughDate string) {
	if len(bars) < 2 {
		return 0, "", ""
	}
	peakVal := bars[0].Close
	curPeakDate := bars[0].Date
	for i := 1; i < len(bars); i++ {
		c := bars[i].Close
		if c > peakVal {
			peakVal = c
			curPeakDate = bars[i].Date
		}
		if peakVal > 0 {
			dd := (c/peakVal - 1) * 100
			if dd < maxDD {
				maxDD = dd
				peakDate = curPeakDate
				troughDate = bars[i].Date
			}
		}
	}
	return round2(maxDD), peakDate, troughDate
}

func calc52WRange(bars []KLineBar, lastClose float64) (high, low, pct float64) {
	if len(bars) == 0 {
		return 0, 0, 0
	}
	high = bars[0].High
	low = bars[0].Low
	if high <= 0 {
		high = bars[0].Close
	}
	if low <= 0 {
		low = bars[0].Close
	}
	for _, b := range bars[1:] {
		h := b.High
		if h <= 0 {
			h = b.Close
		}
		l := b.Low
		if l <= 0 {
			l = b.Close
		}
		if h > high {
			high = h
		}
		if l > 0 && (low <= 0 || l < low) {
			low = l
		}
	}
	if high > low && lastClose > 0 {
		p := (lastClose - low) / (high - low) * 100
		if p < 0 {
			p = 0
		}
		if p > 100 {
			p = 100
		}
		pct = round1(p)
	}
	return round2(high), round2(low), pct
}

func calcWindowReturn(closes []float64, window int) float64 {
	n := len(closes)
	if n < 2 || window <= 0 {
		return 0
	}
	idx := n - 1 - window
	if idx < 0 {
		idx = 0
	}
	if closes[idx] <= 0 {
		return 0
	}
	return round2((closes[n-1]/closes[idx] - 1) * 100)
}

func calcBenchmarkMetrics(bars, benchBars []KLineBar, win1M, win3M, win6M, win1Y int) (ex1M, ex3M, ex6M, ex1Y, beta float64) {
	benchByDate := make(map[string]float64, len(benchBars))
	for _, b := range benchBars {
		if b.Close > 0 {
			benchByDate[b.Date] = b.Close
		}
	}

	type alignedPair struct {
		date  string
		stock float64
		bench float64
	}
	pairs := make([]alignedPair, 0, len(bars))
	for _, b := range bars {
		if b.Close <= 0 {
			continue
		}
		if bc, ok := benchByDate[b.Date]; ok {
			pairs = append(pairs, alignedPair{date: b.Date, stock: b.Close, bench: bc})
		}
	}
	if len(pairs) < 2 {
		return 0, 0, 0, 0, 0
	}

	excessFor := func(window int) float64 {
		idx := len(pairs) - 1 - window
		if idx < 0 {
			idx = 0
		}
		last := pairs[len(pairs)-1]
		base := pairs[idx]
		if base.stock <= 0 || base.bench <= 0 {
			return 0
		}
		sRet := (last.stock/base.stock - 1) * 100
		bRet := (last.bench/base.bench - 1) * 100
		return round2(sRet - bRet)
	}
	ex1M = excessFor(win1M)
	ex3M = excessFor(win3M)
	ex6M = excessFor(win6M)
	ex1Y = excessFor(win1Y)

	// Beta = Cov(r_stock, r_bench) / Var(r_bench)，使用近 win1Y 对齐收益率
	start := len(pairs) - 1 - win1Y
	if start < 0 {
		start = 0
	}
	sub := pairs[start:]
	if len(sub) >= 15 {
		sr := make([]float64, 0, len(sub)-1)
		br := make([]float64, 0, len(sub)-1)
		for i := 1; i < len(sub); i++ {
			sr = append(sr, sub[i].stock/sub[i-1].stock-1)
			br = append(br, sub[i].bench/sub[i-1].bench-1)
		}
		var sMean, bMean float64
		for i := range sr {
			sMean += sr[i]
			bMean += br[i]
		}
		sMean /= float64(len(sr))
		bMean /= float64(len(br))
		var cov, bVar float64
		for i := range sr {
			cov += (sr[i] - sMean) * (br[i] - bMean)
			bVar += (br[i] - bMean) * (br[i] - bMean)
		}
		if bVar > 1e-12 {
			beta = round2(cov / bVar)
		}
	}
	return ex1M, ex3M, ex6M, ex1Y, beta
}

// ComputeValuationLevel 计算个股 1Y/3Y/5Y PE_TTM 与 PB_MRQ 历史分位、中位数极值、水位判定及采样走势曲线。
func ComputeValuationLevel(
	currentPE, currentPB float64,
	rawPoints []ValuationPoint,
	industryName string,
	industryPEMedian, industryPBMedian float64,
	industryPeerCount int,
) ValuationLevel {
	out := ValuationLevel{
		PETTM:             round2(currentPE),
		PBMRQ:             round2(currentPB),
		PEPct1Y:           -1,
		PEPct3Y:           -1,
		PEPct5Y:           -1,
		PBPct1Y:           -1,
		PBPct3Y:           -1,
		PBPct5Y:           -1,
		PELevel:           "数据不足",
		PBLevel:           "数据不足",
		Level:             "数据不足",
		IndustryName:      industryName,
		IndustryPEMedian:  round2(industryPEMedian),
		IndustryPBMedian:  round2(industryPBMedian),
		IndustryPeerCount: industryPeerCount,
		History:           []ValuationPoint{},
	}

	if len(rawPoints) == 0 {
		return out
	}

	pts := make([]ValuationPoint, len(rawPoints))
	copy(pts, rawPoints)
	sort.Slice(pts, func(i, j int) bool { return pts[i].Date < pts[j].Date })

	// 若实时报价未给 PE/PB，回退用最新历史点
	latest := pts[len(pts)-1]
	if out.PETTM == 0 && latest.PE != 0 {
		out.PETTM = round2(latest.PE)
	}
	if out.PBMRQ == 0 && latest.PB != 0 {
		out.PBMRQ = round2(latest.PB)
	}

	// 截取 1Y(250)、3Y(750)、5Y(1250) 交易日窗口
	w1Y := tailPoints(pts, 250)
	w3Y := tailPoints(pts, 750)
	w5Y := tailPoints(pts, 1250)

	out.PEPct1Y = calcMetricPercentile(w1Y, out.PETTM, func(p ValuationPoint) float64 { return p.PE }, 500)
	out.PEPct3Y = calcMetricPercentile(w3Y, out.PETTM, func(p ValuationPoint) float64 { return p.PE }, 500)
	out.PEPct5Y = calcMetricPercentile(w5Y, out.PETTM, func(p ValuationPoint) float64 { return p.PE }, 500)

	out.PBPct1Y = calcMetricPercentile(w1Y, out.PBMRQ, func(p ValuationPoint) float64 { return p.PB }, 100)
	out.PBPct3Y = calcMetricPercentile(w3Y, out.PBMRQ, func(p ValuationPoint) float64 { return p.PB }, 100)
	out.PBPct5Y = calcMetricPercentile(w5Y, out.PBMRQ, func(p ValuationPoint) float64 { return p.PB }, 100)

	peVals := filterValidMetric(w5Y, func(p ValuationPoint) float64 { return p.PE }, 500)
	if len(peVals) > 0 {
		out.PEMedian, out.PEMin, out.PEMax = statsFloat(peVals)
	}
	pbVals := filterValidMetric(w5Y, func(p ValuationPoint) float64 { return p.PB }, 100)
	if len(pbVals) > 0 {
		out.PBMedian, out.PBMin, out.PBMax = statsFloat(pbVals)
	}
	out.SampleDays = len(w5Y)

	peAnchor := firstValidPct(out.PEPct5Y, out.PEPct3Y, out.PEPct1Y)
	pbAnchor := firstValidPct(out.PBPct5Y, out.PBPct3Y, out.PBPct1Y)
	out.PELevel = valuationZoneLabel(peAnchor)
	out.PBLevel = valuationZoneLabel(pbAnchor)

	// 综合水位优先按 PE 分位，若亏损无正 PE 则回退 PB 分位
	anchor := firstValidPct(peAnchor, pbAnchor)
	out.Level = valuationZoneLabel(anchor)
	out.History = downsampleValuationPoints(w5Y, 180)
	return out
}

func tailPoints(pts []ValuationPoint, maxLen int) []ValuationPoint {
	if len(pts) <= maxLen {
		return pts
	}
	return pts[len(pts)-maxLen:]
}

func filterValidMetric(pts []ValuationPoint, get func(ValuationPoint) float64, maxCap float64) []float64 {
	out := make([]float64, 0, len(pts))
	for _, p := range pts {
		v := get(p)
		if v > 0 && v < maxCap && !math.IsNaN(v) && !math.IsInf(v, 0) {
			out = append(out, v)
		}
	}
	return out
}

func calcMetricPercentile(pts []ValuationPoint, current float64, get func(ValuationPoint) float64, maxCap float64) float64 {
	if current <= 0 || current >= maxCap {
		return -1
	}
	vals := filterValidMetric(pts, get, maxCap)
	if len(vals) < 20 {
		return -1
	}
	le := 0
	for _, v := range vals {
		if v <= current {
			le++
		}
	}
	return round1(float64(le) / float64(len(vals)) * 100)
}

func statsFloat(vals []float64) (med, minV, maxV float64) {
	cp := make([]float64, len(vals))
	copy(cp, vals)
	sort.Float64s(cp)
	minV = round2(cp[0])
	maxV = round2(cp[len(cp)-1])
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		med = round2(cp[mid])
	} else {
		med = round2((cp[mid-1] + cp[mid]) / 2)
	}
	return med, minV, maxV
}

func firstValidPct(vals ...float64) float64 {
	for _, v := range vals {
		if v >= 0 {
			return v
		}
	}
	return -1
}

func valuationZoneLabel(pct float64) string {
	switch {
	case pct < 0:
		return "数据不足"
	case pct <= 20:
		return "低估"
	case pct <= 50:
		return "适中"
	case pct <= 80:
		return "偏高"
	default:
		return "极高"
	}
}

func downsampleValuationPoints(pts []ValuationPoint, maxPoints int) []ValuationPoint {
	if len(pts) <= maxPoints || maxPoints <= 2 {
		out := make([]ValuationPoint, len(pts))
		for i, p := range pts {
			out[i] = ValuationPoint{Date: p.Date, PE: round2(p.PE), PB: round2(p.PB)}
		}
		return out
	}
	out := make([]ValuationPoint, 0, maxPoints)
	step := float64(len(pts)-1) / float64(maxPoints-1)
	for i := 0; i < maxPoints; i++ {
		idx := int(math.Round(float64(i) * step))
		if idx >= len(pts) {
			idx = len(pts) - 1
		}
		p := pts[idx]
		out = append(out, ValuationPoint{Date: p.Date, PE: round2(p.PE), PB: round2(p.PB)})
	}
	return out
}
