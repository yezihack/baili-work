package health

import "context"

// LockOverlaySpec 传给原生平台锁屏控制器的展示与拦截参数。
type LockOverlaySpec struct {
	Title          string
	Desc           string
	RemainingSec   int
	StrictMode     bool // true 时启用 Windows WH_KEYBOARD_LL 全局键盘屏蔽
	BlockKeyboard  bool
}

// Platform 抽象健康模块对操作系统的原生能力边界，便于单测替身注入与跨平台构建。
type Platform interface {
	Capabilities() Capabilities
	// IdleSeconds 返回系统无键鼠输入空闲秒数。
	IdleSeconds() int
	// StartSessionMonitor 开始监听系统锁屏/解锁（如 Win+L），返回停止函数。
	StartSessionMonitor(onLockChange func(locked bool)) func()
	// EnterLock 在所有副屏铺设原生遮罩并在 BlockKeyboard=true 时开启底层键盘屏蔽。
	// 主窗口全屏由宿主的 Wails WindowFullscreen 负责，原生层不接管主窗口。
	// 返回键盘底层钩子是否已成功激活。
	EnterLock(spec LockOverlaySpec) (keyboardLocked bool, err error)
	// UpdateLockCountdown 更新副屏原生遮罩上的倒计时读数。
	UpdateLockCountdown(title string, remainingSec int, waitingConfirm bool, strictMode bool)
	// ExitLock 解除底层键盘屏蔽、销毁所有副屏遮罩并停掉保活看门狗；不触碰主窗口。
	ExitLock()
	// PauseMedia 按模式（none/video/all）暂停系统正在播放的媒体（带超时兜底）。
	PauseMedia(ctx context.Context, mode string) (paused bool, err error)
	// PlaySound 播放内置预设（WAV 字节）或本地自定义音频；自定义音频失败自动回退预设。
	PlaySound(preset string, customPath string, volume int) error
}
