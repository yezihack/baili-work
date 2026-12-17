package health

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/store"
)

func TestDynamicSpacingThreeAlarmsAvoidsBackToBackBreak(t *testing.T) {
	base := time.Date(2026, 12, 17, 12, 0, 0, 0, time.Local)
	cfg := DefaultConfig()
	// 复现用户截图中的三闹钟配置：久坐 45m(锁屏30s)、喝水 60m(锁屏20s)、护眼 20m(锁屏60s)
	cfg.Tasks[0].IntervalMinutes = 45
	cfg.Tasks[0].LockDurationSec = 30
	cfg.Tasks[1].IntervalMinutes = 60
	cfg.Tasks[1].LockDurationSec = 20
	cfg.Tasks[2].IntervalMinutes = 20
	cfg.Tasks[2].LockDurationSec = 60
	cfg.Settings.EnableDynamicSpacing = true
	cfg.Settings.DynamicSpacingStrategy = DynamicStrategyBalanced
	e := NewEngine(cfg, base)

	ds0 := e.DynamicScheduleState(base)
	if !ds0.Enabled || !ds0.Active || ds0.ActiveTaskCount != 3 || ds0.MinIntervalSec != 20*60 {
		t.Fatalf("三闹钟开启时应处于动态联动激活态: %+v", ds0)
	}
	if ds0.SafeGapSec != 480 {
		t.Fatalf("20m 最短周期 + 60s 护眼休息的动态安全间距应为 480s(8m)，实际=%d", ds0.SafeGapSec)
	}

	// 第 1 次护眼（t=20m）触发并完成：久坐剩 25m、喝水剩 40m，均未临近，不应调整
	t20 := base.Add(20 * time.Minute)
	fx1 := e.Tick(t20, 0)
	if fx1.LockStarted == nil || fx1.LockStarted.PrimaryTaskID != "eye" {
		t.Fatalf("20m 应触发护眼提醒: %+v", fx1.LockStarted)
	}
	if len(fx1.LockStarted.PlannedDynamicAdjustments) != 0 {
		t.Fatalf("第 1 次护眼后无临近闹钟，不应预演顺延: %+v", fx1.LockStarted.PlannedDynamicAdjustments)
	}
	t21 := t20.Add(60 * time.Second)
	fx1Done := e.Tick(t21, 0)
	if !fx1Done.LockCompleted || fx1Done.DynamicAdjust != nil {
		t.Fatalf("第 1 次护眼完成不应触发动态顺延: completed=%v dyn=%+v", fx1Done.LockCompleted, fx1Done.DynamicAdjust)
	}

	// 第 1 次护眼刚结束时：下一轮（20m 后）护眼结束时久坐将只剩 5m，实时推演应提前预警久坐将被动态错峰 +5m
	rtsAfter1 := e.Runtimes(t21)
	rtSitPreview := findRuntime(t, rtsAfter1, "sit")
	if rtSitPreview.DynamicPreviewAddSec != 300 || rtSitPreview.DynamicPreviewSource != "护眼提醒" {
		t.Fatalf("应实时推演出下轮护眼后久坐预计顺延 +300s，实际 add=%d src=%q", rtSitPreview.DynamicPreviewAddSec, rtSitPreview.DynamicPreviewSource)
	}

	// 第 2 次护眼（t=41m）触发：此时久坐仅剩 5m，锁屏对象应携带预演提示
	t41 := t21.Add(20 * time.Minute)
	fx2 := e.Tick(t41, 0)
	if fx2.LockStarted == nil || fx2.LockStarted.PrimaryTaskID != "eye" {
		t.Fatalf("第 2 轮应触发护眼提醒: %+v", fx2.LockStarted)
	}
	if len(fx2.LockStarted.PlannedDynamicAdjustments) != 1 || fx2.LockStarted.PlannedDynamicAdjustments[0].TaskID != "sit" {
		t.Fatalf("锁屏中应预演久坐提醒将被动态顺延: %+v", fx2.LockStarted.PlannedDynamicAdjustments)
	}

	// 护眼休息 60s 完成（t=42m）：动态算法应为久坐自动追加 +5 分钟（从 5m -> 10m），刚好与下一次护眼/喝水(20m)居中错峰！
	t42 := t41.Add(60 * time.Second)
	fx2Done := e.Tick(t42, 0)
	if !fx2Done.LockCompleted {
		t.Fatal("第 2 次护眼应自动解锁完成")
	}
	if fx2Done.DynamicAdjust == nil || len(fx2Done.DynamicAdjust.Adjustments) != 1 {
		t.Fatalf("护眼完成后应触发一次久坐动态顺延事件，实际=%+v", fx2Done.DynamicAdjust)
	}
	adj := fx2Done.DynamicAdjust.Adjustments[0]
	if adj.TaskID != "sit" || adj.OldRemainingSec != 300 || adj.AddedSec != 300 || adj.NewRemainingSec != 600 {
		t.Fatalf("久坐动态顺延计算异常: %+v", adj)
	}

	rtSitAfter := findRuntime(t, e.Runtimes(t42), "sit")
	if rtSitAfter.RemainingSec != 600 || rtSitAfter.DynamicShiftSec != 300 || rtSitAfter.DynamicShiftCount != 1 || rtSitAfter.DynamicReason == "" {
		t.Fatalf("久坐运行时应反映动态追加 +300s 与原因说明: %+v", rtSitAfter)
	}
	dsAfter := e.DynamicScheduleState(t42)
	if dsAfter.AdjustCountSession != 1 || dsAfter.LastEvent == nil {
		t.Fatalf("DynamicScheduleState 应累计动态避让次数并记录最近事件: %+v", dsAfter)
	}

	// 10 分钟后久坐触发并完成：此时护眼和喝水均剩 10m (>= safeGap)，不应再多余顺延
	t52 := t42.Add(10 * time.Minute)
	fxSit := e.Tick(t52, 0)
	if fxSit.LockStarted == nil || fxSit.LockStarted.PrimaryTaskID != "sit" {
		t.Fatalf("10 分钟后应准时触发久坐提醒: %+v", fxSit.LockStarted)
	}
	t52Done := t52.Add(30 * time.Second)
	fxSitDone := e.Tick(t52Done, 0)
	if !fxSitDone.LockCompleted || fxSitDone.DynamicAdjust != nil {
		t.Fatalf("久坐完成后护眼/喝水已距 10m，不应引发链式顺延: %+v", fxSitDone.DynamicAdjust)
	}
	// 久坐完成自身周期后，动态追加计数应清零
	rtSitReset := findRuntime(t, e.Runtimes(t52Done), "sit")
	if rtSitReset.DynamicShiftSec != 0 || rtSitReset.DynamicShiftCount != 0 {
		t.Fatalf("任务完成休息重置后应清空本轮动态追加统计: %+v", rtSitReset)
	}
}

func TestDynamicSpacingTwoAlarmsActiveVsSingleAlarm(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)

	// 仅开启 1 个闹钟时：动态联动不激活
	cfgSingle := DefaultConfig()
	cfgSingle.Tasks[0].Enabled = false
	cfgSingle.Tasks[1].Enabled = false
	cfgSingle.Tasks[2].Enabled = true
	eSingle := NewEngine(cfgSingle, base)
	dsSingle := eSingle.DynamicScheduleState(base)
	if dsSingle.Active || dsSingle.ActiveTaskCount != 1 {
		t.Fatalf("单闹钟模式动态联动应处于待命状态: %+v", dsSingle)
	}

	// 开启 2 个闹钟（久坐 45m，喝水 50m，护眼关闭）：45m 久坐完成后喝水仅剩 5m，应动态追加到合理安全间距
	cfgTwo := DefaultConfig()
	cfgTwo.Tasks[0].IntervalMinutes = 45
	cfgTwo.Tasks[0].LockDurationSec = 60
	cfgTwo.Tasks[1].IntervalMinutes = 50
	cfgTwo.Tasks[1].LockDurationSec = 20
	cfgTwo.Tasks[2].Enabled = false
	eTwo := NewEngine(cfgTwo, base)
	dsTwo := eTwo.DynamicScheduleState(base)
	if !dsTwo.Active || dsTwo.ActiveTaskCount != 2 {
		t.Fatalf("双闹钟同时开启时应激活动态联动: %+v", dsTwo)
	}

	t45 := base.Add(45 * time.Minute)
	if fx := eTwo.Tick(t45, 0); fx.LockStarted == nil || fx.LockStarted.PrimaryTaskID != "sit" {
		t.Fatalf("45m 应触发久坐: %+v", fx.LockStarted)
	}
	t46 := t45.Add(60 * time.Second)
	fxDone := eTwo.Tick(t46, 0)
	if fxDone.DynamicAdjust == nil || len(fxDone.DynamicAdjust.Adjustments) != 1 {
		t.Fatalf("双闹钟下久坐完成后应动态顺延临近喝水提醒: %+v", fxDone.DynamicAdjust)
	}
	rtWater := findRuntime(t, eTwo.Runtimes(t46), "water")
	if rtWater.RemainingSec < 12*60 {
		t.Fatalf("45m/50m 双闹钟顺延后喝水剩余时间应至少达到 12m 安全间距，实际=%ds", rtWater.RemainingSec)
	}
}

func TestDynamicSpacingMultipleImminentTasksSpreadEvenly(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	// 纯函数验证：护眼(20m)刚结束，此时久坐仅剩 3m、喝水仅剩 6m（两项同时落入警戒区）
	plan := planDynamicSpacing(dynamicPlanInput{
		tasks: []dynamicTaskSnapshot{
			{id: "sit", title: "久坐提醒", icon: "sit", intervalSec: 45 * 60, remainingSec: 3 * 60, orderIdx: 0},
			{id: "water", title: "喝水提醒", icon: "water", intervalSec: 60 * 60, remainingSec: 6 * 60, orderIdx: 1},
			{id: "eye", title: "护眼提醒", icon: "eye", intervalSec: 20 * 60, remainingSec: 20 * 60, orderIdx: 2},
		},
		completedIDs:    map[string]bool{"eye": true},
		restDurationSec: 60,
		strategy:        DynamicStrategyBalanced,
		now:             base,
	})
	if len(plan.adjustments) != 2 {
		t.Fatalf("两项同时临近的任务均应获得动态错峰安排，实际=%+v", plan.adjustments)
	}
	sitAdj := plan.adjustments[0]
	waterAdj := plan.adjustments[1]
	// 均分 [0, 20m] 区间后，两者相互间距以及与 0m / 20m 锚点的间距都应 >= 5 分钟，绝不互相撞车
	gap0 := sitAdj.NewRemainingSec
	gap1 := waterAdj.NewRemainingSec - sitAdj.NewRemainingSec
	gap2 := 20*60 - waterAdj.NewRemainingSec
	if gap0 < 5*60 || gap1 < 5*60 || gap2 < 5*60 {
		t.Fatalf("双临近任务未均匀错峰（可能产生二次撞车）: sit=%ds water=%ds gaps=(%d, %d, %d)",
			sitAdj.NewRemainingSec, waterAdj.NewRemainingSec, gap0, gap1, gap2)
	}
}

func TestDynamicSpacingDoesNotTriggerOnSnoozeTestModeOrEmergencySkip(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	cfg := DefaultConfig()
	cfg.Tasks[0].IntervalMinutes = 24 // 久坐 24m
	cfg.Tasks[2].IntervalMinutes = 20 // 护眼 20m（触发时久坐仅剩 4m）
	cfg.Settings.StrictMode = false
	cfg.Settings.EnableDynamicSpacing = true

	// 1) testMode=true 快速测试锁屏绝不改动真实闹钟
	eTest := NewEngine(cfg, base)
	t19 := base.Add(19 * time.Minute)
	if _, _, err := eTest.TriggerNow("eye", true, 10, t19); err != nil {
		t.Fatalf("TriggerNow testMode 失败: %v", err)
	}
	fxTest := eTest.Tick(t19.Add(10*time.Second), 0)
	if !fxTest.LockCompleted || fxTest.DynamicAdjust != nil {
		t.Fatalf("testMode 完成绝不能触发动态顺延: %+v", fxTest.DynamicAdjust)
	}
	if rt := findRuntime(t, eTest.Runtimes(t19.Add(10*time.Second)), "sit"); rt.DynamicShiftSec != 0 || rt.RemainingSec != 5*60 {
		t.Fatalf("testMode 污染了久坐倒计时: %+v", rt)
	}

	// 2) Snooze（推迟，并未休息）不触发其他闹钟顺延
	eSnz := NewEngine(cfg, base)
	t20 := base.Add(20 * time.Minute)
	eSnz.Tick(t20, 0)
	if _, _, err := eSnz.SnoozeActiveLock(t20.Add(2 * time.Second)); err != nil {
		t.Fatalf("推迟失败: %v", err)
	}
	if rt := findRuntime(t, eSnz.Runtimes(t20.Add(2*time.Second)), "sit"); rt.DynamicShiftSec != 0 || rt.RemainingSec != 4*60 {
		t.Fatalf("推迟未休息时不应动态顺延其他闹钟: %+v", rt)
	}

	// 3) EmergencyUnlock（提前跳过休息）不触发其他闹钟顺延
	eSkip := NewEngine(cfg, base)
	eSkip.Tick(t20, 0)
	if _, _, err := eSkip.EmergencyUnlock(t20.Add(3 * time.Second)); err != nil {
		t.Fatalf("紧急解锁失败: %v", err)
	}
	if rt := findRuntime(t, eSkip.Runtimes(t20.Add(3*time.Second)), "sit"); rt.DynamicShiftSec != 0 || rt.RemainingSec != 4*60 {
		t.Fatalf("紧急解锁跳过休息不应触发其他闹钟动态顺延: %+v", rt)
	}

	// 4) 关闭 EnableDynamicSpacing 后完全静默
	cfgOff := cfg
	cfgOff.Settings.EnableDynamicSpacing = false
	eOff := NewEngine(cfgOff, base)
	eOff.Tick(t20, 0)
	fxOff := eOff.Tick(t20.Add(time.Duration(cfgOff.Tasks[2].LockDurationSec)*time.Second), 0)
	if fxOff.DynamicAdjust != nil {
		t.Fatalf("关闭动态错峰后不得产生顺延事件: %+v", fxOff.DynamicAdjust)
	}
	if rt := findRuntime(t, eOff.Runtimes(t20.Add(time.Duration(cfgOff.Tasks[2].LockDurationSec)*time.Second)), "sit"); rt.RemainingSec != 4*60 {
		t.Fatalf("关闭动态错峰后久坐应保持原剩余 240s，实际=%d", rt.RemainingSec)
	}
}

func TestDynamicSpacingAntiStarvationAndDailyAnchorProtection(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	// 防饥饿测试：sit(20m) 已累计动态顺延满 10m(50% 上限)，不得继续无限顺延
	planStarve := planDynamicSpacing(dynamicPlanInput{
		tasks: []dynamicTaskSnapshot{
			{id: "sit", title: "久坐提醒", icon: "sit", intervalSec: 20 * 60, remainingSec: 2 * 60, usedBoostSec: 10 * 60, orderIdx: 0},
			{id: "eye", title: "护眼提醒", icon: "eye", intervalSec: 20 * 60, remainingSec: 20 * 60, orderIdx: 1},
		},
		completedIDs:    map[string]bool{"eye": true},
		restDurationSec: 30,
		strategy:        DynamicStrategyBalanced,
		now:             base,
	})
	if len(planStarve.adjustments) != 0 {
		t.Fatalf("已达到单轮防饥饿上限的任务不得继续顺延: %+v", planStarve.adjustments)
	}

	// 每日定点任务不可被推移，但应作为锚点被间隔任务主动避让
	planDaily := planDynamicSpacing(dynamicPlanInput{
		tasks: []dynamicTaskSnapshot{
			{id: "stretch", title: "定点拉伸", icon: "stretch", isDaily: true, intervalSec: 60 * 60, remainingSec: 4 * 60, orderIdx: 0},
			{id: "eye", title: "护眼提醒", icon: "eye", intervalSec: 20 * 60, remainingSec: 20 * 60, orderIdx: 1},
		},
		completedIDs:    map[string]bool{"eye": true},
		restDurationSec: 30,
		strategy:        DynamicStrategyBalanced,
		now:             base,
	})
	if len(planDaily.adjustments) != 0 {
		t.Fatalf("每日定点任务不得被动态顺延: %+v", planDaily.adjustments)
	}
}

func TestDynamicSpacingStrategiesAndRestDurationAdaptability(t *testing.T) {
	minIv := 20 * 60
	gCompact := computeDynamicSafeGapSec(minIv, 30, dynamicProfileFor(DynamicStrategyCompact))
	gBalanced := computeDynamicSafeGapSec(minIv, 30, dynamicProfileFor(DynamicStrategyBalanced))
	gRelaxed := computeDynamicSafeGapSec(minIv, 30, dynamicProfileFor(DynamicStrategyRelaxed))
	if !(gCompact < gBalanced && gBalanced < gRelaxed) {
		t.Fatalf("策略档位安全间距应严格递增: compact=%d balanced=%d relaxed=%d", gCompact, gBalanced, gRelaxed)
	}

	gShortRest := computeDynamicSafeGapSec(minIv, 20, dynamicProfileFor(DynamicStrategyBalanced))
	gLongRest := computeDynamicSafeGapSec(minIv, 180, dynamicProfileFor(DynamicStrategyBalanced))
	if !(gLongRest > gShortRest) {
		t.Fatalf("较长休息(180s)应动态获得比短休息(20s)更大的安全间距: short=%d long=%d", gShortRest, gLongRest)
	}
}

func TestServiceDynamicAdjustHookPersistenceAndLegacyConfigMigration(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "health-dynamic.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开测试工作台库失败: %v", err)
	}
	defer st.Close()

	// 模拟老版本已落盘 JSON（不含 enableDynamicSpacing / dynamicSpacingStrategy 字段）
	legacyJSON := `{"tasks":[],"settings":{"strictMode":false,"autoUnlock":false,"lockMediaMode":"all","maxSnoozeCount":2,"enableMerge":true,"mergeThresholdSec":60,"resetOnIdle":true,"idleThresholdSec":300,"soundEnabled":true,"soundPreset":"chime","soundVolume":80}}`
	if err := st.PutSetting(store.SettingHealth, legacyJSON); err != nil {
		t.Fatalf("写入旧配置失败: %v", err)
	}

	now := time.Date(2026, 12, 17, 14, 0, 0, 0, time.Local)
	svc, err := newService(st, &fakePlatform{}, zerolog.Nop(), func() time.Time { return now })
	if err != nil {
		t.Fatalf("初始化服务失败: %v", err)
	}
	defer svc.Close()

	snap := svc.Snapshot()
	if !snap.Config.Settings.EnableDynamicSpacing || snap.Config.Settings.DynamicSpacingStrategy != DynamicStrategyBalanced {
		t.Fatalf("旧配置升级后应默认启用均衡动态错峰策略: %+v", snap.Config.Settings)
	}

	// 将久坐调为 24m，护眼保持 20m，并开启手动确认解锁（AutoUnlock=false）测试 CompleteActiveLock 回调链路
	sitCfg := snap.Config.Tasks[0]
	sitCfg.IntervalMinutes = 24
	if _, err := svc.SaveTask(sitCfg); err != nil {
		t.Fatalf("更新久坐周期失败: %v", err)
	}

	var events []DynamicAdjustEvent
	svc.SetHooks(EventHooks{
		OnDynamicAdjust: func(ev DynamicAdjustEvent) {
			events = append(events, ev)
		},
	})

	// 推进 20 分钟触发护眼，再过 30 秒（护眼默认锁屏时长）进入等待确认，再调用 CompleteActiveLock
	now = now.Add(20 * time.Minute)
	svc.StepOnce()
	now = now.Add(30 * time.Second)
	svc.StepOnce()
	afterConfirm, err := svc.CompleteActiveLock()
	if err != nil {
		t.Fatalf("CompleteActiveLock 失败: %v", err)
	}
	if len(events) != 1 || len(events[0].Adjustments) != 1 || events[0].Adjustments[0].TaskID != "sit" {
		t.Fatalf("手动确认休息完成后应广播 OnDynamicAdjust: %+v", events)
	}
	if afterConfirm.DynamicSchedule.AdjustCountSession != 1 || afterConfirm.DynamicSchedule.LastEvent == nil {
		t.Fatalf("快照中的 DynamicSchedule 应已记录本次动态顺延: %+v", afterConfirm.DynamicSchedule)
	}

	// 切换为 relaxed 策略并持久化，重启后保持生效
	s := afterConfirm.Config.Settings
	s.DynamicSpacingStrategy = DynamicStrategyRelaxed
	if _, err := svc.UpdateSettings(s); err != nil {
		t.Fatalf("保存动态策略失败: %v", err)
	}
	svc2, err := newService(st, &fakePlatform{}, zerolog.Nop(), func() time.Time { return now })
	if err != nil {
		t.Fatalf("重启服务失败: %v", err)
	}
	defer svc2.Close()
	if svc2.Snapshot().Config.Settings.DynamicSpacingStrategy != DynamicStrategyRelaxed {
		t.Fatalf("重启后动态策略未持久化保留: %+v", svc2.Snapshot().Config.Settings)
	}
}
