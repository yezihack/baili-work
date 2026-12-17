// Package health 提供健康管理模块：久坐、喝水、护眼与自定义提醒排程、
// 空闲检测、系统锁屏冻结、临近任务合并、多闹钟动态错峰防连环休息、最大推迟次数控制、
// 多屏强制锁屏、Windows 低级键盘屏蔽、锁屏媒体处理与内置提示音合成。
package health

import (
	"errors"
	"strings"
)

// 模块边界错误定义（前后端共用语义，供测试断言与界面提示）。
var (
	ErrTaskNotFound         = errors.New("未找到指定的健康提醒任务")
	ErrBuiltinTaskProtected = errors.New("内置健康提醒任务不可删除，可选择停用")
	ErrInvalidTaskTitle     = errors.New("提醒名称不能为空")
	ErrInvalidDailyTime     = errors.New("定点时间格式应为 HH:mm（00:00–23:59）")
	ErrNoActiveLock         = errors.New("当前未处于锁屏休息状态")
	ErrSnoozeLimitReached   = errors.New("已达到最大推迟次数上限，请先休息一下")
	ErrSnoozeDisabled       = errors.New("当前配置已禁止推迟")
	ErrStrictSnoozeDisabled = errors.New("强制休息模式已禁止推迟")
	ErrForcedRestActive     = errors.New("强制休息模式已启用，禁止紧急解锁")
	ErrLockCountdownRunning = errors.New("休息倒计时尚未结束")
	ErrInvalidSoundPreset   = errors.New("不支持的内置提示音")
	ErrInvalidMediaMode     = errors.New("不支持的锁屏媒体处理模式")
	ErrInvalidAssetType     = errors.New("不支持的本地文件格式")
)

// 调度模式常量。
const (
	ScheduleInterval = "interval"
	ScheduleDaily    = "daily"
)

// 锁屏媒体处理模式常量（与 Health-reminder v1.9.0 三档对齐）。
const (
	MediaModeNone  = "none"  // 不暂停媒体
	MediaModeVideo = "video" // 仅暂停系统明确识别为视频的媒体
	MediaModeAll   = "all"   // 暂停全部活动媒体（含浏览器、本地播放器与内置音乐）
)

// 内置提示音预设 ID（默认提供 3 个，前后端 parity 由 scripts/check-conventions.mjs 锁定）。
const (
	SoundPresetChime = "chime" // 清泉风铃
	SoundPresetZen   = "zen"   // 空灵颂钵
	SoundPresetPulse = "pulse" // 轻快双音
)

// 动态错峰排程策略档位（决定多闹钟协作时的动态安全间距与顺延幅度）。
const (
	DynamicStrategyCompact  = "compact"  // 紧凑保频：最小化偏离原周期
	DynamicStrategyBalanced = "balanced" // 智能均衡（默认）：专注连续性与健康频率平衡
	DynamicStrategyRelaxed  = "relaxed"  // 深度专注：优先保障较长的无打扰专注段
)

// NormalizeDynamicStrategy 将未知值收敛到合法动态错峰策略（默认 balanced）。
func NormalizeDynamicStrategy(strategy string) string {
	switch strings.ToLower(strings.TrimSpace(strategy)) {
	case DynamicStrategyCompact:
		return DynamicStrategyCompact
	case DynamicStrategyBalanced:
		return DynamicStrategyBalanced
	case DynamicStrategyRelaxed:
		return DynamicStrategyRelaxed
	default:
		return DynamicStrategyBalanced
	}
}

// 休息记录类型。
const (
	LogKindCompleted = "completed"
	LogKindSnoozed   = "snoozed"
	LogKindSkipped   = "skipped"
)

// SoundPreset 描述一个内置提示音选项。
type SoundPreset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// BuiltinSoundPresets 返回默认提供的 3 个内置提示音（稳定顺序）。
func BuiltinSoundPresets() []SoundPreset {
	return []SoundPreset{
		{ID: SoundPresetChime, Name: "清泉风铃", Description: "清澈温暖的大三和弦风铃音，舒缓不刺耳"},
		{ID: SoundPresetZen, Name: "空灵颂钵", Description: "柔和悠长的泛音颂钵声，适合闭目放松"},
		{ID: SoundPresetPulse, Name: "轻快双音", Description: "清晰利落的现代双音敲击，提示辨识度高"},
	}
}

// IsValidSoundPreset 检查是否为 3 个内置提示音之一。
func IsValidSoundPreset(id string) bool {
	switch id {
	case SoundPresetChime, SoundPresetZen, SoundPresetPulse:
		return true
	default:
		return false
	}
}

// NormalizeMediaMode 将未知值收敛到合法模式（默认 all：暂停全部媒体）。
func NormalizeMediaMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case MediaModeNone:
		return MediaModeNone
	case MediaModeVideo:
		return MediaModeVideo
	case MediaModeAll:
		return MediaModeAll
	default:
		return MediaModeAll
	}
}

// TaskConfig 单个健康提醒任务的持久化配置。
type TaskConfig struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	Desc             string   `json:"desc"`
	Icon             string   `json:"icon"`             // sit | water | eye | stretch | custom
	Builtin          bool     `json:"builtin"`          // 内置任务不可删除，只可停用
	Enabled          bool     `json:"enabled"`          // 是否启用
	ScheduleType     string   `json:"scheduleType"`     // interval | daily
	IntervalMinutes  int      `json:"intervalMinutes"`  // 间隔分钟数（1–720）
	DailyTimes       []string `json:"dailyTimes"`       // 定点时间列表，如 ["11:00", "16:30"]
	LockDurationSec  int      `json:"lockDurationSec"`  // 本任务锁屏休息时长（秒，5–600）
	PreNotifySec     int      `json:"preNotifySec"`     // 提前预告秒数（0–60，0 为关闭）
	SnoozeMinutes    int      `json:"snoozeMinutes"`    // 每次推迟分钟数（1–60）
	AutoResetOnIdle  bool     `json:"autoResetOnIdle"`  // 系统空闲/锁屏后自动重置计时
}

// Settings 健康模块的全局行为设置。
type Settings struct {
	// 强制休息模式：开启后隐藏紧急解锁、禁止后端紧急解锁，并启用 Windows 低级键盘钩子
	// （WH_KEYBOARD_LL）全面屏蔽键盘输入，直到休息倒计时结束。
	StrictMode        bool   `json:"strictMode"`
	AllowStrictSnooze bool   `json:"allowStrictSnooze"` // 强制休息时是否仍允许推迟（默认 false）
	AutoUnlock        bool   `json:"autoUnlock"`        // 倒计时结束自动解锁（false 时需手动点确认）
	LockMediaMode     string `json:"lockMediaMode"`     // none | video | all
	MaxSnoozeCount         int    `json:"maxSnoozeCount"`         // 最大推迟次数（0–10，0=禁止推迟）
	EnableMerge            bool   `json:"enableMerge"`            // 合并临近任务
	MergeThresholdSec      int    `json:"mergeThresholdSec"`      // 合并阈值（秒，10–600）
	EnableDynamicSpacing   bool   `json:"enableDynamicSpacing"`   // 多闹钟动态错峰排程（监听休息完成后自动顺延临近闹钟）
	DynamicSpacingStrategy string `json:"dynamicSpacingStrategy"` // compact | balanced | relaxed
	ResetOnIdle            bool   `json:"resetOnIdle"`            // 启用空闲自动重置并暂停
	IdleThresholdSec  int    `json:"idleThresholdSec"`  // 空闲判定阈值（秒，60–3600）
	SoundEnabled      bool   `json:"soundEnabled"`      // 提醒时播放提示音
	SoundPreset       string `json:"soundPreset"`       // chime | zen | pulse
	SoundVolume       int    `json:"soundVolume"`       // 音量（0–100）
	CustomSoundPath   string `json:"customSoundPath"`   // 可选本地音频文件路径
	LockBgImagePath   string `json:"lockBgImagePath"`   // 可选本地锁屏背景图路径
	PreNotifyToast    bool   `json:"preNotifyToast"`    // 提前预告时发送系统通知
}

// Config 健康模块持久化根结构（存入工作台库 settings 表 health 键）。
type Config struct {
	Tasks    []TaskConfig `json:"tasks"`
	Settings Settings     `json:"settings"`
}

// DefaultTasks 返回内置 3 项严格健康导向推荐任务（久坐 40m/180s · 喝水 60m/30s · 护眼 20m/30s）。
func DefaultTasks() []TaskConfig {
	return []TaskConfig{
		{
			ID:              "sit",
			Title:           "久坐提醒",
			Desc:            "该起来活动筋骨了，起身走动两三分钟、舒展一下肩颈吧",
			Icon:            "sit",
			Builtin:         true,
			Enabled:         true,
			ScheduleType:    ScheduleInterval,
			IntervalMinutes: 40,
			DailyTimes:      []string{},
			LockDurationSec: 180,
			PreNotifySec:    20,
			SnoozeMinutes:   5,
			AutoResetOnIdle: true,
		},
		{
			ID:              "water",
			Title:           "喝水提醒",
			Desc:            "补水时间到，喝几口温水保持专注与代谢",
			Icon:            "water",
			Builtin:         true,
			Enabled:         true,
			ScheduleType:    ScheduleInterval,
			IntervalMinutes: 60,
			DailyTimes:      []string{},
			LockDurationSec: 30,
			PreNotifySec:    10,
			SnoozeMinutes:   5,
			AutoResetOnIdle: true,
		},
		{
			ID:              "eye",
			Title:           "护眼提醒",
			Desc:            "遵循 20-20-20 法则，向 6 米外远眺放松睫状肌",
			Icon:            "eye",
			Builtin:         true,
			Enabled:         true,
			ScheduleType:    ScheduleInterval,
			IntervalMinutes: 20,
			DailyTimes:      []string{},
			LockDurationSec: 30,
			PreNotifySec:    10,
			SnoozeMinutes:   3,
			AutoResetOnIdle: true,
		},
	}
}

// DefaultSettings 返回安全且开箱即用的默认设置。
func DefaultSettings() Settings {
	return Settings{
		StrictMode:        false,
		AllowStrictSnooze: false,
		AutoUnlock:        true,
		LockMediaMode:     MediaModeAll,
		MaxSnoozeCount:         2,
		EnableMerge:            true,
		MergeThresholdSec:      60,
		EnableDynamicSpacing:   true,
		DynamicSpacingStrategy: DynamicStrategyBalanced,
		ResetOnIdle:            true,
		IdleThresholdSec:  300, // 5 分钟
		SoundEnabled:      true,
		SoundPreset:       SoundPresetChime,
		SoundVolume:       80,
		CustomSoundPath:   "",
		LockBgImagePath:   "",
		PreNotifyToast:    true,
	}
}

// DefaultConfig 返回首次安装时的默认健康配置。
func DefaultConfig() Config {
	return Config{
		Tasks:    DefaultTasks(),
		Settings: DefaultSettings(),
	}
}

// DynamicAdjustmentItem 描述动态错峰算法对单个临近闹钟的一次自动追加记录。
type DynamicAdjustmentItem struct {
	TaskID          string `json:"taskId"`
	TaskTitle       string `json:"taskTitle"`
	TaskIcon        string `json:"taskIcon"`
	OldRemainingSec int    `json:"oldRemainingSec"`
	AddedSec        int    `json:"addedSec"`
	NewRemainingSec int    `json:"newRemainingSec"`
	NextTriggerAt   string `json:"nextTriggerAt"`
	SafeGapSec      int    `json:"safeGapSec"`
}

// DynamicAdjustEvent 某次休息完成后，动态算法为其他临近闹钟追加时间的事件载荷。
type DynamicAdjustEvent struct {
	TriggerTaskIDs  []string                `json:"triggerTaskIds"`
	TriggerTitle    string                  `json:"triggerTitle"`
	RestDurationSec int                     `json:"restDurationSec"`
	SafeGapSec      int                     `json:"safeGapSec"`
	ActiveTaskCount int                     `json:"activeTaskCount"`
	Adjustments     []DynamicAdjustmentItem `json:"adjustments"`
	CreatedAt       int64                   `json:"createdAt"`
}

// DynamicScheduleState 描述多闹钟动态错峰算法的实时协作状态。
type DynamicScheduleState struct {
	Enabled            bool                `json:"enabled"`
	Active             bool                `json:"active"`             // 已启用且至少 2 个活跃闹钟同时开启
	Strategy           string              `json:"strategy"`           // compact | balanced | relaxed
	ActiveTaskCount    int                 `json:"activeTaskCount"`    // 当前活跃闹钟数
	MinIntervalSec     int                 `json:"minIntervalSec"`     // 活跃间隔任务的最短周期（秒）
	SafeGapSec         int                 `json:"safeGapSec"`         // 当前动态计算的安全专注间距（秒）
	AdjustCountSession int                 `json:"adjustCountSession"` // 本次运行累计动态顺延次数
	LastEvent          *DynamicAdjustEvent `json:"lastEvent"`          // 最近一次动态错峰事件
}

// TaskRuntime 单个任务的实时计时快照（每秒广播给前端与仪表盘）。
type TaskRuntime struct {
	ID                   string `json:"id"`
	RemainingSec         int    `json:"remainingSec"`
	TotalSec             int    `json:"totalSec"`
	Enabled              bool   `json:"enabled"`
	TaskPaused           bool   `json:"taskPaused"`
	Snoozed              bool   `json:"snoozed"`
	SnoozeRemaining      int    `json:"snoozeRemaining"`
	SnoozeCount          int    `json:"snoozeCount"`
	NextTriggerAt        string `json:"nextTriggerAt"`        // HH:mm 估算，便于展示
	DynamicShiftSec      int    `json:"dynamicShiftSec"`      // 本轮累计由动态算法追加的秒数
	DynamicShiftCount    int    `json:"dynamicShiftCount"`    // 本轮被动态顺延次数
	DynamicReason        string `json:"dynamicReason"`        // 最近一次动态顺延原因说明
	DynamicPreviewAddSec int    `json:"dynamicPreviewAddSec"` // 实时推演：若下一轮临近休息完成，本项预计追加的秒数
	DynamicPreviewSource string `json:"dynamicPreviewSource"` // 预计触发动态避让的来源闹钟名称
}

// ActiveLock 描述当前正在进行的锁屏休息会话。
type ActiveLock struct {
	SessionID         string   `json:"sessionId"`
	PrimaryTaskID     string   `json:"primaryTaskId"`
	MergedTaskIDs     []string `json:"mergedTaskIds"`
	Title             string   `json:"title"`
	Desc              string   `json:"desc"`
	Icon              string   `json:"icon"`
	TotalSec          int      `json:"totalSec"`
	RemainingSec      int      `json:"remainingSec"`
	StrictMode        bool     `json:"strictMode"`
	KeyboardLocked    bool     `json:"keyboardLocked"` // Windows 低级键盘钩子是否已生效
	WaitingConfirm    bool     `json:"waitingConfirm"`
	CanSnooze         bool     `json:"canSnooze"`
	SnoozeBlockedHint string   `json:"snoozeBlockedHint"`
	SnoozeMinutes     int      `json:"snoozeMinutes"`
	CurrentSnooze     int      `json:"currentSnooze"`
	MaxSnoozeCount    int      `json:"maxSnoozeCount"`
	BgImageURL                string                  `json:"bgImageUrl"`
	StartedAt                 int64                   `json:"startedAt"`
	PlannedDynamicAdjustments []DynamicAdjustmentItem `json:"plannedDynamicAdjustments"`
}

// PreNotifyEvent 任务触发前的预告事件载荷。
type PreNotifyEvent struct {
	TaskID           string `json:"taskId"`
	Title            string `json:"title"`
	Desc             string `json:"desc"`
	RemainingSeconds int    `json:"remainingSeconds"`
}

// IdleResetEvent 空闲恢复后提示横幅事件载荷。
type IdleResetEvent struct {
	IdleSeconds int      `json:"idleSeconds"`
	ResetTasks  []string `json:"resetTasks"`
}

// DailyStats 当日健康休息统计。
type DailyStats struct {
	Day         string `json:"day"`
	SitBreaks   int    `json:"sitBreaks"`
	WaterCups   int    `json:"waterCups"`
	EyeRests    int    `json:"eyeRests"`
	CustomRests int    `json:"customRests"`
	TotalRests  int    `json:"totalRests"`
	TotalSnooze int    `json:"totalSnooze"`
	WorkMinutes int    `json:"workMinutes"`
}

// DailyTrendPoint 近 N 天每日休息趋势点。
type DailyTrendPoint struct {
	Day         string `json:"day"`
	TotalRests  int    `json:"totalRests"`
	WorkMinutes int    `json:"workMinutes"`
}

// LogEntry 单条休息/推迟历史记录。
type LogEntry struct {
	ID          int64  `json:"id"`
	Day         string `json:"day"`
	TaskID      string `json:"taskId"`
	TaskTitle   string `json:"taskTitle"`
	TaskIcon    string `json:"taskIcon"`
	Kind        string `json:"kind"` // completed | snoozed | skipped
	DurationSec int    `json:"durationSec"`
	CreatedAt   int64  `json:"createdAt"`
}

// Capabilities 描述当前操作系统可用的原生健康锁屏能力。
type Capabilities struct {
	Platform               string `json:"platform"`
	KeyboardHookSupported  bool   `json:"keyboardHookSupported"`
	MultiMonitorSupported  bool   `json:"multiMonitorSupported"`
	MediaControlSupported  bool   `json:"mediaControlSupported"`
	IdleDetectionSupported bool   `json:"idleDetectionSupported"`
	SessionLockSupported   bool   `json:"sessionLockSupported"`
	NativeAudioSupported   bool   `json:"nativeAudioSupported"`
}

// Snapshot 一次性返回前端渲染健康模块所需的完整状态。
type Snapshot struct {
	Config          Config               `json:"config"`
	Runtimes        []TaskRuntime        `json:"runtimes"`
	Paused          bool                 `json:"paused"`
	SystemLocked    bool                 `json:"systemLocked"`
	IsIdle          bool                 `json:"isIdle"`
	IdleSeconds     int                  `json:"idleSeconds"`
	ActiveLock      *ActiveLock          `json:"activeLock"`
	DynamicSchedule DynamicScheduleState `json:"dynamicSchedule"`
	TodayStats      DailyStats           `json:"todayStats"`
	Trend7Days      []DailyTrendPoint    `json:"trend7Days"`
	RecentLogs      []LogEntry           `json:"recentLogs"`
	SoundPresets    []SoundPreset        `json:"soundPresets"`
	Capabilities    Capabilities         `json:"capabilities"`
}
