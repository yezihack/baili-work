package singleinstance

import "time"

// Result 描述单实例互斥锁的获取结果，便于启动阶段记录可排查日志与做出降级提示。
type Result struct {
	// IsFirst 为 true 表示本进程已取得单实例锁，可继续启动。
	IsFirst bool
	// Activated 为 true 表示检测到已有存活窗口并已尝试唤醒置前。
	Activated bool
	// Waited 记录因前序实例正在退出/初始化而等待重试的耗时。
	Waited time.Duration
	// StuckWithoutWindow 为 true 表示重试超时后互斥锁仍被占用，且系统中未找到任何工作台窗口。
	StuckWithoutWindow bool
}
