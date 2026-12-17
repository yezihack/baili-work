package health

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// dynamicProfile 描述不同动态错峰策略档位的算法系数。
type dynamicProfile struct {
	baseRatio          float64
	maxSafeRatio       float64
	maxSafeGapSec      int
	restWeight         float64
	maxRestRatio       float64
	maxRestBonusSec    int
	comfortExtraRatio  float64
	maxComfortExtraSec int
	maxSingleRatio     float64
	maxSingleSec       int
	maxCycleRatio      float64
	maxCycleSec        int
}

func dynamicProfileFor(strategy string) dynamicProfile {
	switch NormalizeDynamicStrategy(strategy) {
	case DynamicStrategyCompact:
		return dynamicProfile{
			baseRatio:          0.28,
			maxSafeRatio:       0.42,
			maxSafeGapSec:      8 * 60,
			restWeight:         0.75,
			maxRestRatio:       0.12,
			maxRestBonusSec:    120,
			comfortExtraRatio:  0.05,
			maxComfortExtraSec: 60,
			maxSingleRatio:     0.25,
			maxSingleSec:       10 * 60,
			maxCycleRatio:      0.35,
			maxCycleSec:        15 * 60,
		}
	case DynamicStrategyRelaxed:
		return dynamicProfile{
			baseRatio:          0.45,
			maxSafeRatio:       0.55,
			maxSafeGapSec:      15 * 60,
			restWeight:         1.25,
			maxRestRatio:       0.20,
			maxRestBonusSec:    240,
			comfortExtraRatio:  0.12,
			maxComfortExtraSec: 180,
			maxSingleRatio:     0.45,
			maxSingleSec:       20 * 60,
			maxCycleRatio:      0.60,
			maxCycleSec:        25 * 60,
		}
	default: // DynamicStrategyBalanced
		return dynamicProfile{
			baseRatio:          0.35,
			maxSafeRatio:       0.50,
			maxSafeGapSec:      12 * 60,
			restWeight:         1.0,
			maxRestRatio:       0.15,
			maxRestBonusSec:    180,
			comfortExtraRatio:  0.08,
			maxComfortExtraSec: 120,
			maxSingleRatio:     0.35,
			maxSingleSec:       15 * 60,
			maxCycleRatio:      0.50,
			maxCycleSec:        20 * 60,
		}
	}
}

type dynamicTaskSnapshot struct {
	id           string
	title        string
	icon         string
	isDaily      bool
	snoozed      bool
	intervalSec  int
	remainingSec int
	usedBoostSec int
	orderIdx     int
}

type dynamicPlanInput struct {
	tasks           []dynamicTaskSnapshot
	completedIDs    map[string]bool
	restDurationSec int
	strategy        string
	now             time.Time
}

type dynamicPlanResult struct {
	activeTaskCount int
	minIntervalSec  int
	safeGapSec      int
	adjustments     []DynamicAdjustmentItem
}

// computeDynamicSafeGapSec 根据当前活跃间隔任务的最短周期、本次休息时长与策略档位，
// 动态计算休息完成后应保障的安全专注冷却期（秒）。
func computeDynamicSafeGapSec(minIntervalSec, restDurationSec int, prof dynamicProfile) int {
	if minIntervalSec <= 0 {
		return 0
	}
	periodGap := int(math.Round(float64(minIntervalSec) * prof.baseRatio))

	restBonus := 0
	if restDurationSec > 0 {
		rawBonus := int(math.Round(float64(restDurationSec) * prof.restWeight))
		restCap := minInt(prof.maxRestBonusSec, int(math.Floor(float64(minIntervalSec)*prof.maxRestRatio)))
		if restCap < 0 {
			restCap = 0
		}
		restBonus = minInt(rawBonus, restCap)
	}

	minFloor := minInt(60, maxInt(15, minIntervalSec/4))
	maxCap := minInt(prof.maxSafeGapSec, int(math.Floor(float64(minIntervalSec)*prof.maxSafeRatio)))
	if maxCap < minFloor {
		maxCap = minFloor
	}
	return clampInt(periodGap+restBonus, minFloor, maxCap)
}

// planDynamicSpacing 纯函数实现多闹钟动态错峰排程（时间轴空隙寻优 + 单轮防饥饿配额）。
//
// 核心约束：
//  1. 仅当至少 2 个活跃闹钟同时开启时生效；
//  2. 安全间距 safeGapSec 随活跃任务最短周期、本次休息时长与策略档位动态计算；
//  3. 扫描已排期锚点（含刚重置的已休息任务、非临近任务与每日定点任务）之间的时间轴空隙，
//     为每个临近任务寻找最大化安全间距且不引发二次撞车的落点；
//  4. 多个临近任务同时落入警戒区时，按时间轴均分错峰，并将新落点实时加入锚点集合；
//  5. 每个任务在单周期内受累计追加上限约束，确保绝不会无限延迟（零饥饿）。
func planDynamicSpacing(input dynamicPlanInput) dynamicPlanResult {
	res := dynamicPlanResult{
		activeTaskCount: len(input.tasks),
	}
	if len(input.tasks) < 2 {
		return res
	}

	minIntervalSec := 0
	for _, t := range input.tasks {
		if t.isDaily || t.intervalSec <= 0 {
			continue
		}
		if minIntervalSec == 0 || t.intervalSec < minIntervalSec {
			minIntervalSec = t.intervalSec
		}
	}
	if minIntervalSec <= 0 {
		return res
	}

	prof := dynamicProfileFor(input.strategy)
	safeGapSec := computeDynamicSafeGapSec(minIntervalSec, input.restDurationSec, prof)
	res.minIntervalSec = minIntervalSec
	res.safeGapSec = safeGapSec
	if safeGapSec <= 0 {
		return res
	}

	var candidates []dynamicTaskSnapshot
	anchors := []int{0}
	for _, t := range input.tasks {
		if !input.completedIDs[t.id] && !t.isDaily && t.remainingSec < safeGapSec {
			candidates = append(candidates, t)
			continue
		}
		if t.remainingSec > 0 {
			anchors = append(anchors, t.remainingSec)
		}
	}
	if len(candidates) == 0 {
		return res
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].remainingSec != candidates[j].remainingSec {
			return candidates[i].remainingSec < candidates[j].remainingSec
		}
		return candidates[i].orderIdx < candidates[j].orderIdx
	})
	anchors = sortAndDedupeAnchors(anchors)

	minShift := 30
	if minIntervalSec < 300 {
		minShift = 15
	}

	adjustments := make([]DynamicAdjustmentItem, 0, len(candidates))
	for idx, cand := range candidates {
		maxSingle := minInt(prof.maxSingleSec, int(math.Floor(float64(cand.intervalSec)*prof.maxSingleRatio)))
		maxCycle := minInt(prof.maxCycleSec, int(math.Floor(float64(cand.intervalSec)*prof.maxCycleRatio)))
		budgetLeft := maxInt(0, maxCycle-cand.usedBoostSec)
		maxDelta := minInt(maxSingle, budgetLeft)
		if !cand.snoozed {
			roomInCycle := maxInt(0, cand.intervalSec-cand.remainingSec)
			maxDelta = minInt(maxDelta, roomInCycle)
		}
		if maxDelta < minShift {
			// 已接近单轮防饥饿上限或无余量，保留原排程并将其纳入锚点避免后续候选与其撞车
			if cand.remainingSec > 0 {
				anchors = insertAnchorSorted(anchors, cand.remainingSec)
			}
			continue
		}

		low := cand.remainingSec + minShift
		high := cand.remainingSec + maxDelta
		currentClearance := pointClearance(cand.remainingSec, anchors)
		comfortExtra := minInt(prof.maxComfortExtraSec, int(math.Floor(float64(cand.intervalSec)*prof.comfortExtraRatio)))
		remCandidates := len(candidates) - idx

		bestFound := false
		bestTarget := 0
		bestClearance := -1
		bestEff := -1
		bestDelta := 0
		bestSlotA := 0
		bestSlotB := 0 // 0 表示右端无界（+∞）

		consider := func(target, slotA, slotB int) {
			if target < low || target > high {
				return
			}
			var clearance int
			if slotB > 0 {
				if target <= slotA || target >= slotB {
					return
				}
				clearance = minInt(target-slotA, slotB-target)
			} else {
				if target <= slotA {
					return
				}
				clearance = target - slotA
			}
			eff := minInt(clearance, safeGapSec)
			delta := target - cand.remainingSec
			if !bestFound {
				bestFound = true
				bestTarget = target
				bestClearance = clearance
				bestEff = eff
				bestDelta = delta
				bestSlotA = slotA
				bestSlotB = slotB
				return
			}
			if eff != bestEff {
				if eff > bestEff {
					bestTarget, bestClearance, bestEff, bestDelta, bestSlotA, bestSlotB = target, clearance, eff, delta, slotA, slotB
				}
				return
			}
			if eff < safeGapSec {
				if clearance > bestClearance || (clearance == bestClearance && delta < bestDelta) {
					bestTarget, bestClearance, bestEff, bestDelta, bestSlotA, bestSlotB = target, clearance, eff, delta, slotA, slotB
				}
				return
			}
			// 均已达到安全间距时，优先选择变动更小的落点，贴近原计划节奏
			if delta < bestDelta {
				bestTarget, bestClearance, bestEff, bestDelta, bestSlotA, bestSlotB = target, clearance, eff, delta, slotA, slotB
			}
		}

		// 扫描相邻锚点间的有界空隙 (anchors[j], anchors[j+1])
		for j := 0; j < len(anchors)-1; j++ {
			a, b := anchors[j], anchors[j+1]
			if b <= low || a >= high {
				continue
			}
			slotWidth := b - a
			if slotWidth < 2 {
				continue
			}
			var ideal int
			if a == 0 && remCandidates > 1 {
				fairPos := b / (remCandidates + 1)
				if fairPos >= safeGapSec {
					ideal = minInt(fairPos, safeGapSec+comfortExtra)
				} else {
					ideal = fairPos
				}
			} else if slotWidth >= 2*safeGapSec {
				mid := a + slotWidth/2
				ideal = minInt(mid, a+safeGapSec+comfortExtra)
				ideal = clampInt(ideal, a+safeGapSec, b-safeGapSec)
			} else {
				ideal = a + slotWidth/2
			}
			loBound := maxInt(low, a+1)
			hiBound := minInt(high, b-1)
			if loBound <= hiBound {
				consider(clampInt(ideal, loBound, hiBound), a, b)
			}
		}

		// 扫描最后一个锚点之后的开放区间 (anchors[last], +∞)
		lastA := anchors[len(anchors)-1]
		if high > lastA {
			loBound := maxInt(low, lastA+1)
			ideal := lastA + safeGapSec + comfortExtra/2
			consider(clampInt(ideal, loBound, high), lastA, 0)
		}

		minImprove := maxInt(15, minShift/2)
		if !bestFound || (cand.remainingSec > 0 && bestClearance < currentClearance+minImprove) || (cand.remainingSec == 0 && bestClearance < minShift) {
			if cand.remainingSec > 0 {
				anchors = insertAnchorSorted(anchors, cand.remainingSec)
			}
			continue
		}

		rawDelta := bestTarget - cand.remainingSec
		finalDelta := roundDynamicDelta(rawDelta, cand.remainingSec, low, high, bestSlotA, bestSlotB, safeGapSec, bestClearance)
		finalTarget := cand.remainingSec + finalDelta
		finalClearance := slotClearance(finalTarget, bestSlotA, bestSlotB)
		if finalDelta < minShift || (cand.remainingSec > 0 && finalClearance < currentClearance+minImprove) {
			finalDelta = rawDelta
			finalTarget = bestTarget
		}

		nextAt := ""
		if !input.now.IsZero() {
			nextAt = input.now.Add(time.Duration(finalTarget) * time.Second).Format("15:04")
		}
		adjustments = append(adjustments, DynamicAdjustmentItem{
			TaskID:          cand.id,
			TaskTitle:       cand.title,
			TaskIcon:        cand.icon,
			OldRemainingSec: cand.remainingSec,
			AddedSec:        finalDelta,
			NewRemainingSec: finalTarget,
			NextTriggerAt:   nextAt,
			SafeGapSec:      safeGapSec,
		})
		anchors = insertAnchorSorted(anchors, finalTarget)
	}

	res.adjustments = adjustments
	return res
}

func roundDynamicDelta(rawDelta, rem, low, high, slotA, slotB, safeGapSec, baseClearance int) int {
	tryStep := func(step int) (int, bool) {
		if step <= 1 {
			return rawDelta, true
		}
		candidates := make([]int, 0, 3)
		nearest := ((rawDelta + step/2) / step) * step
		ceilVal := ((rawDelta + step - 1) / step) * step
		floorVal := (rawDelta / step) * step
		candidates = append(candidates, nearest, ceilVal, floorVal)

		bestD := 0
		bestScore := -1
		for _, d := range candidates {
			if d < low-rem || d > high-rem {
				continue
			}
			pos := rem + d
			c := slotClearance(pos, slotA, slotB)
			if c <= 0 {
				continue
			}
			// 圆整不得显著破坏安全间距（保持至少 85% 原始间距，且若原始已达 safeGapSec 则尽量保持）
			if baseClearance >= safeGapSec && c < safeGapSec {
				continue
			}
			if c*100 < baseClearance*85 {
				continue
			}
			score := minInt(c, safeGapSec)*10000 - absInt(d-rawDelta)
			if score > bestScore {
				bestScore = score
				bestD = d
			}
		}
		return bestD, bestScore >= 0
	}

	if rawDelta >= 120 {
		if d, ok := tryStep(60); ok {
			return d
		}
		if d, ok := tryStep(30); ok {
			return d
		}
	} else if rawDelta >= 30 {
		if d, ok := tryStep(15); ok {
			return d
		}
	} else {
		if d, ok := tryStep(5); ok {
			return d
		}
	}
	return rawDelta
}

func slotClearance(pos, slotA, slotB int) int {
	if slotB > 0 {
		if pos <= slotA || pos >= slotB {
			return 0
		}
		return minInt(pos-slotA, slotB-pos)
	}
	if pos <= slotA {
		return 0
	}
	return pos - slotA
}

func pointClearance(pos int, anchors []int) int {
	left := 0
	right := -1
	for _, a := range anchors {
		if a <= pos {
			left = a
		} else {
			right = a
			break
		}
	}
	distLeft := pos - left
	if right < 0 {
		return distLeft
	}
	return minInt(distLeft, right-pos)
}

func sortAndDedupeAnchors(anchors []int) []int {
	if len(anchors) <= 1 {
		return anchors
	}
	sort.Ints(anchors)
	out := anchors[:1]
	for _, v := range anchors[1:] {
		if v > out[len(out)-1] {
			out = append(out, v)
		}
	}
	return out
}

func insertAnchorSorted(anchors []int, val int) []int {
	idx := sort.SearchInts(anchors, val)
	if idx < len(anchors) && anchors[idx] == val {
		return anchors
	}
	anchors = append(anchors, 0)
	copy(anchors[idx+1:], anchors[idx:])
	anchors[idx] = val
	return anchors
}

// formatDynamicShiftLabel 格式化动态追加时长为中文紧凑表达（例如 "5 分钟"、"45 秒"、"1 分 30 秒"）。
func formatDynamicShiftLabel(sec int) string {
	if sec <= 0 {
		return "0 秒"
	}
	if sec%60 == 0 {
		return fmt.Sprintf("%d 分钟", sec/60)
	}
	if sec < 60 {
		return fmt.Sprintf("%d 秒", sec)
	}
	return fmt.Sprintf("%d 分 %d 秒", sec/60, sec%60)
}

// ---------------------------------------------------------------------------
// Engine 集成方法：实时执行动态错峰、锁屏预演与全局动态排程状态查询
// ---------------------------------------------------------------------------

// applyDynamicSpacing 在真实休息完成后，监听并动态追加临近闹钟的剩余时间。
func (e *Engine) applyDynamicSpacing(completedIDs map[string]bool, triggerTitle string, restDurationSec int, now time.Time) *DynamicAdjustEvent {
	if !e.cfg.Settings.EnableDynamicSpacing {
		return nil
	}
	snaps := e.collectActiveDynamicSnapshots(now)
	if len(snaps) < 2 {
		return nil
	}

	plan := planDynamicSpacing(dynamicPlanInput{
		tasks:           snaps,
		completedIDs:    completedIDs,
		restDurationSec: restDurationSec,
		strategy:        e.cfg.Settings.DynamicSpacingStrategy,
		now:             now,
	})
	if len(plan.adjustments) == 0 {
		return nil
	}

	keepFrozen := e.isGloballyFrozen()
	for _, adj := range plan.adjustments {
		ts, ok := e.tasks[adj.TaskID]
		if !ok {
			continue
		}
		ts.resetAt = ts.resetAt.Add(time.Duration(adj.AddedSec) * time.Second)
		ts.preNotified = false
		ts.triggered = false
		ts.dynamicShiftSec += adj.AddedSec
		ts.dynamicShiftCount++
		ts.dynamicReason = fmt.Sprintf(
			"%s 休息后原仅剩 %s，动态错峰自动追加 +%s",
			triggerTitle,
			formatDynamicShiftLabel(adj.OldRemainingSec),
			formatDynamicShiftLabel(adj.AddedSec),
		)
		if keepFrozen {
			freezeTask(ts, now)
		} else if ts.disabledAt == nil {
			clearTaskFreeze(ts)
		}
	}

	triggerIDs := make([]string, 0, len(completedIDs))
	for _, id := range e.order {
		if completedIDs[id] {
			triggerIDs = append(triggerIDs, id)
		}
	}
	ev := &DynamicAdjustEvent{
		TriggerTaskIDs:  triggerIDs,
		TriggerTitle:    triggerTitle,
		RestDurationSec: restDurationSec,
		SafeGapSec:      plan.safeGapSec,
		ActiveTaskCount: plan.activeTaskCount,
		Adjustments:     plan.adjustments,
		CreatedAt:       now.Unix(),
	}
	e.dynamicAdjustCount++
	e.lastDynamicEvent = cloneDynamicAdjustEvent(ev)
	e.pendingDynamicEvent = cloneDynamicAdjustEvent(ev)
	return ev
}

// collectActiveDynamicSnapshots 收集当前所有启用且未单任务暂停的闹钟快照。
func (e *Engine) collectActiveDynamicSnapshots(now time.Time) []dynamicTaskSnapshot {
	effNow := e.effectiveRuntimeNow(now)
	globallyFrozen := e.isGloballyFrozen()

	snaps := make([]dynamicTaskSnapshot, 0, len(e.order))
	for idx, id := range e.order {
		ts := e.tasks[id]
		if ts == nil || !ts.cfg.Enabled || ts.disabledAt != nil {
			continue
		}
		var rem int
		if globallyFrozen && ts.frozenRemaining != nil {
			rem = *ts.frozenRemaining
		} else {
			rem, _, _ = calcCountdown(ts, effNow, !globallyFrozen)
		}
		intervalSec := ts.cfg.IntervalMinutes * 60
		if intervalSec < 60 {
			intervalSec = 60
		}
		snaps = append(snaps, dynamicTaskSnapshot{
			id:           ts.cfg.ID,
			title:        ts.cfg.Title,
			icon:         ts.cfg.Icon,
			isDaily:      isDailyTask(ts.cfg),
			snoozed:      ts.snoozed,
			intervalSec:  intervalSec,
			remainingSec: rem,
			usedBoostSec: ts.dynamicShiftSec,
			orderIdx:     idx,
		})
	}
	return snaps
}

// planDynamicForActiveLock 预演当前进行中的锁屏休息完成后，将对哪些临近闹钟执行动态顺延。
func (e *Engine) planDynamicForActiveLock(sess *lockSession) []DynamicAdjustmentItem {
	if sess == nil || sess.isTest || !e.cfg.Settings.EnableDynamicSpacing {
		return nil
	}
	endAt := sess.endsAt
	snaps := e.collectActiveDynamicSnapshots(endAt)
	if len(snaps) < 2 {
		return nil
	}
	completedIDs := make(map[string]bool, len(sess.mergedTaskIDs))
	for _, id := range sess.mergedTaskIDs {
		completedIDs[id] = true
	}
	// 模拟本次锁屏完成后的瞬间状态：已合并任务重置回完整周期，其他任务维持冻结时的剩余秒数
	postSnaps := make([]dynamicTaskSnapshot, len(snaps))
	for i, s := range snaps {
		if completedIDs[s.id] {
			if s.isDaily {
				if ts := e.tasks[s.id]; ts != nil {
					s.remainingSec = dailyRemainingSeconds(ts.cfg, endAt.Add(time.Minute))
				}
			} else {
				s.remainingSec = s.intervalSec
			}
			s.snoozed = false
			s.usedBoostSec = 0
		}
		postSnaps[i] = s
	}
	plan := planDynamicSpacing(dynamicPlanInput{
		tasks:           postSnaps,
		completedIDs:    completedIDs,
		restDurationSec: sess.totalSec,
		strategy:        e.cfg.Settings.DynamicSpacingStrategy,
		now:             endAt,
	})
	if len(plan.adjustments) == 0 {
		return nil
	}
	return plan.adjustments
}

// previewNextDynamicAdjustments 实时推演下一场即将到来的休息完成后，是否有其他闹钟会被动态追加时间。
// 返回 map[taskID]DynamicAdjustmentItem 以及触发来源闹钟名称。
func (e *Engine) previewNextDynamicAdjustments(now time.Time) (map[string]DynamicAdjustmentItem, string, int) {
	if !e.cfg.Settings.EnableDynamicSpacing {
		return nil, "", 0
	}
	if e.activeLock != nil {
		if e.activeLock.isTest {
			return nil, "", 0
		}
		items := e.planDynamicForActiveLock(e.activeLock)
		if len(items) == 0 {
			return nil, e.activeLock.title, 0
		}
		out := make(map[string]DynamicAdjustmentItem, len(items))
		for _, it := range items {
			out[it.TaskID] = it
		}
		return out, e.activeLock.title, items[0].SafeGapSec
	}

	snaps := e.collectActiveDynamicSnapshots(now)
	if len(snaps) < 2 {
		return nil, "", 0
	}

	// 找到距离触发最近的活跃任务
	soonestIdx := -1
	for i, s := range snaps {
		if soonestIdx < 0 || s.remainingSec < snaps[soonestIdx].remainingSec {
			soonestIdx = i
		}
	}
	if soonestIdx < 0 {
		return nil, "", 0
	}
	soonest := snaps[soonestIdx]
	advanceSec := maxInt(0, soonest.remainingSec)
	simTriggerTime := now.Add(time.Duration(advanceSec) * time.Second)

	// 计算在 simTriggerTime 时哪些任务会随最近任务一起触发或被合并
	mergeThreshold := 0
	if e.cfg.Settings.EnableMerge && e.cfg.Settings.MergeThresholdSec > 0 {
		mergeThreshold = e.cfg.Settings.MergeThresholdSec
	}
	completedIDs := map[string]bool{soonest.id: true}
	var triggerTitles []string
	maxLockDur := 0
	if ts := e.tasks[soonest.id]; ts != nil {
		maxLockDur = ts.cfg.LockDurationSec
	}
	for _, s := range snaps {
		remAtTrigger := maxInt(0, s.remainingSec-advanceSec)
		if s.id == soonest.id || (mergeThreshold > 0 && remAtTrigger <= mergeThreshold) {
			completedIDs[s.id] = true
			triggerTitles = append(triggerTitles, s.title)
			if ts := e.tasks[s.id]; ts != nil && ts.cfg.LockDurationSec > maxLockDur {
				maxLockDur = ts.cfg.LockDurationSec
			}
		}
	}
	if maxLockDur < 5 {
		maxLockDur = 20
	}

	postRestTime := simTriggerTime.Add(time.Duration(maxLockDur) * time.Second)
	postSnaps := make([]dynamicTaskSnapshot, len(snaps))
	for i, s := range snaps {
		if completedIDs[s.id] {
			if s.isDaily {
				if ts := e.tasks[s.id]; ts != nil {
					s.remainingSec = dailyRemainingSeconds(ts.cfg, postRestTime.Add(time.Minute))
				}
			} else {
				s.remainingSec = s.intervalSec
			}
			s.snoozed = false
			s.usedBoostSec = 0
		} else {
			s.remainingSec = maxInt(0, s.remainingSec-advanceSec)
		}
		postSnaps[i] = s
	}

	plan := planDynamicSpacing(dynamicPlanInput{
		tasks:           postSnaps,
		completedIDs:    completedIDs,
		restDurationSec: maxLockDur,
		strategy:        e.cfg.Settings.DynamicSpacingStrategy,
		now:             postRestTime,
	})
	if len(plan.adjustments) == 0 {
		return nil, strings.Join(triggerTitles, " + "), plan.safeGapSec
	}
	out := make(map[string]DynamicAdjustmentItem, len(plan.adjustments))
	for _, it := range plan.adjustments {
		out[it.TaskID] = it
	}
	return out, strings.Join(triggerTitles, " + "), plan.safeGapSec
}

// DynamicScheduleState 返回多闹钟动态错峰算法的实时协作状态快照（用于 UI 显式呈现动态闹钟）。
func (e *Engine) DynamicScheduleState(now time.Time) DynamicScheduleState {
	strategy := NormalizeDynamicStrategy(e.cfg.Settings.DynamicSpacingStrategy)
	snaps := e.collectActiveDynamicSnapshots(now)
	state := DynamicScheduleState{
		Enabled:            e.cfg.Settings.EnableDynamicSpacing,
		Strategy:           strategy,
		ActiveTaskCount:    len(snaps),
		AdjustCountSession: e.dynamicAdjustCount,
		LastEvent:          cloneDynamicAdjustEvent(e.lastDynamicEvent),
	}

	minIntervalSec := 0
	soonestLockDur := 0
	soonestRem := -1
	for _, s := range snaps {
		if !s.isDaily && s.intervalSec > 0 && (minIntervalSec == 0 || s.intervalSec < minIntervalSec) {
			minIntervalSec = s.intervalSec
		}
		if soonestRem < 0 || s.remainingSec < soonestRem {
			soonestRem = s.remainingSec
			if ts := e.tasks[s.id]; ts != nil {
				soonestLockDur = ts.cfg.LockDurationSec
			}
		}
	}
	state.MinIntervalSec = minIntervalSec
	if state.Enabled && len(snaps) >= 2 && minIntervalSec > 0 {
		state.Active = true
		prof := dynamicProfileFor(strategy)
		state.SafeGapSec = computeDynamicSafeGapSec(minIntervalSec, soonestLockDur, prof)
	}
	return state
}

// ConsumePendingDynamicEvent 取出并清空最近一次尚未广播的动态错峰事件（供 Service 推送前端）。
func (e *Engine) ConsumePendingDynamicEvent() *DynamicAdjustEvent {
	if e.pendingDynamicEvent == nil {
		return nil
	}
	ev := cloneDynamicAdjustEvent(e.pendingDynamicEvent)
	e.pendingDynamicEvent = nil
	return ev
}

func cloneDynamicAdjustEvent(ev *DynamicAdjustEvent) *DynamicAdjustEvent {
	if ev == nil {
		return nil
	}
	cp := *ev
	cp.TriggerTaskIDs = append([]string(nil), ev.TriggerTaskIDs...)
	cp.Adjustments = append([]DynamicAdjustmentItem(nil), ev.Adjustments...)
	return &cp
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
