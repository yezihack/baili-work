package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/ainews"
	"github.com/yezihack/baili-work/internal/store"
)

// AINewsNotifySettings 是 AI 新闻额度重置桌面通知的持久化配置。
type AINewsNotifySettings struct {
	Enabled         bool     `json:"enabled"`
	IntervalMinutes int      `json:"intervalMinutes"` // 最小 5 分钟，默认 10 分钟
	Providers       []string `json:"providers"`       // codex | antigravity | claude | grok-bot
}

// AINewsResetAlert 是触发额度重置提醒时广播给前端的实时事件载荷（ainews:reset:alert）。
type AINewsResetAlert struct {
	Provider     string `json:"provider"`
	ProviderName string `json:"providerName"`
	EventID      string `json:"eventId"`
	Title        string `json:"title"`
	DisplayLabel string `json:"displayLabel"`
	Status       string `json:"status"`
	Scope        string `json:"scope"`
	URL          string `json:"url"`
}

// sendDesktopNotification 抽成包级函数变量，便于单元测试断言通知内容而无需依赖 Wails 运行时。
var sendDesktopNotification = func(ctx context.Context, opts wailsruntime.NotificationOptions) error {
	return wailsruntime.SendNotification(ctx, opts)
}

var validResetProviders = map[string]string{
	"codex":       "Codex",
	"antigravity": "Antigravity",
	"claude":      "Claude",
	"grok-bot":    "Grok Bot",
}

// defaultAINewsNotifySettings 返回默认通知配置：默认关闭，勾选常用开发工具，10 分钟温和轮询。
func defaultAINewsNotifySettings() AINewsNotifySettings {
	return AINewsNotifySettings{
		Enabled:         false,
		IntervalMinutes: 10,
		Providers:       []string{"codex", "antigravity", "claude"},
	}
}

func normalizeAINewsNotifySettings(in AINewsNotifySettings) AINewsNotifySettings {
	if in.IntervalMinutes < 5 {
		in.IntervalMinutes = 10
	}
	if in.IntervalMinutes > 120 {
		in.IntervalMinutes = 120
	}
	seen := make(map[string]bool)
	cleaned := make([]string, 0, len(in.Providers))
	for _, p := range in.Providers {
		k := strings.ToLower(strings.TrimSpace(p))
		if _, ok := validResetProviders[k]; ok && !seen[k] {
			seen[k] = true
			cleaned = append(cleaned, k)
		}
	}
	in.Providers = cleaned
	return in
}

func (a *App) getAINewsNotifySettings() AINewsNotifySettings {
	def := defaultAINewsNotifySettings()
	if a.store == nil {
		return def
	}
	raw, ok, err := a.store.GetSetting(store.SettingAINewsNotify)
	if err != nil || !ok || raw == "" {
		return def
	}
	var cfg AINewsNotifySettings
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return def
	}
	return normalizeAINewsNotifySettings(cfg)
}

func (a *App) saveAINewsNotifySettings(in AINewsNotifySettings) error {
	if a.store == nil {
		return nil
	}
	norm := normalizeAINewsNotifySettings(in)
	raw, err := json.Marshal(norm)
	if err != nil {
		return err
	}
	return a.store.PutSetting(store.SettingAINewsNotify, string(raw))
}

// startAINewsNotify 按当前配置启动额度重置后台温和轮询。
func (a *App) startAINewsNotify() {
	if a.aiNews == nil || a.ctx == nil {
		return
	}
	cfg := a.getAINewsNotifySettings()
	if !cfg.Enabled || len(cfg.Providers) == 0 {
		return
	}
	a.ensureNotificationsInit()

	a.aiNewsNotifyMu.Lock()
	if a.aiNewsNotifyStop != nil {
		a.aiNewsNotifyMu.Unlock()
		return
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	a.aiNewsNotifyStop = stop
	a.aiNewsNotifyDone = done
	a.aiNewsNotifyMu.Unlock()

	interval := time.Duration(cfg.IntervalMinutes) * time.Minute
	providers := append([]string(nil), cfg.Providers...)

	go func() {
		defer close(done)
		// 启动后稍延迟 15 秒执行首轮基线同步，避免与首屏初始化争抢网络与主线程资源。
		initTimer := time.NewTimer(15 * time.Second)
		select {
		case <-stop:
			initTimer.Stop()
			return
		case <-initTimer.C:
		}

		a.pollAINewsResetsOnce(providers)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				a.pollAINewsResetsOnce(providers)
			}
		}
	}()
}

// stopAINewsNotify 停止后台额度重置轮询并等待 goroutine 退出。
func (a *App) stopAINewsNotify() {
	a.aiNewsNotifyMu.Lock()
	stop := a.aiNewsNotifyStop
	done := a.aiNewsNotifyDone
	a.aiNewsNotifyStop = nil
	a.aiNewsNotifyDone = nil
	a.aiNewsNotifyMu.Unlock()

	if stop != nil {
		close(stop)
		<-done
	}
}

func (a *App) restartAINewsNotify() {
	a.stopAINewsNotify()
	a.startAINewsNotify()
}

// seenResetState 按产品记录已见过的事件 ID → 上次观测到的展示状态。
// 若产品尚无条目（nil map），首轮拉取仅建立基线、不触发历史通知。
type seenResetState map[string]map[string]string

func (a *App) loadSeenResets() seenResetState {
	out := make(seenResetState)
	if a.store == nil {
		return out
	}
	raw, ok, err := a.store.GetSetting(store.SettingAINewsSeenResets)
	if err != nil || !ok || raw == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func (a *App) saveSeenResets(state seenResetState) {
	if a.store == nil {
		return
	}
	raw, err := json.Marshal(state)
	if err != nil {
		return
	}
	if err := a.store.PutSetting(store.SettingAINewsSeenResets, string(raw)); err != nil {
		a.log.Warn().Err(err).Msg("持久化 AI 额度重置去重基线失败")
	}
}

// pollAINewsResetsOnce 拉取各受监控产品的 /recent 并比对去重基线；
// 仅对「新增事件」或「首次确认（confirmed）」发系统通知与前端事件。
func (a *App) pollAINewsResetsOnce(providers []string) []AINewsResetAlert {
	if a.aiNews == nil || len(providers) == 0 {
		return nil
	}
	state := a.loadSeenResets()
	dirty := false
	var alerts []AINewsResetAlert

	for _, provider := range providers {
		ctx, cancel := context.WithTimeout(context.Background(), aiNewsRequestTimeout)
		res, err := a.aiNews.GetResets(ctx, provider, true, false)
		cancel()
		if err != nil {
			a.log.Debug().Str("provider", provider).Err(err).Msg("轮询 AI 额度重置失败，跳过本轮")
			continue
		}

		prevMap, hasBaseline := state[provider]
		if !hasBaseline {
			// 首轮只建立基线，不把历史事件误弹给用户。
			baseline := make(map[string]string, len(res.Events))
			for _, ev := range res.Events {
				baseline[ev.ID] = effectiveResetStatus(ev)
			}
			state[provider] = baseline
			dirty = true
			continue
		}

		if prevMap == nil {
			prevMap = make(map[string]string)
			state[provider] = prevMap
		}

		for _, ev := range res.Events {
			curStatus := effectiveResetStatus(ev)
			oldStatus, existed := prevMap[ev.ID]
			shouldNotify := !existed || (oldStatus != "confirmed" && curStatus == "confirmed")
			if !existed || oldStatus != curStatus {
				prevMap[ev.ID] = curStatus
				dirty = true
			}
			if !shouldNotify {
				continue
			}

			provName := validResetProviders[provider]
			if provName == "" {
				provName = provider
			}
			label := firstNonEmpty(ev.DisplayLabel, ev.Label, "额度重置")
			scope := ""
			if ev.Presentation != nil {
				scope = firstNonEmpty(ev.Presentation.ScopeLabel, ev.Presentation.AudienceZh)
			}
			if scope == "" {
				scope = ev.Scope
			}

			alert := AINewsResetAlert{
				Provider:     provider,
				ProviderName: provName,
				EventID:      ev.ID,
				Title:        ev.Title,
				DisplayLabel: label,
				Status:       curStatus,
				Scope:        scope,
				URL:          ev.URL,
			}
			alerts = append(alerts, alert)

			body := ev.Title
			if scope != "" {
				body = fmt.Sprintf("%s · %s", ev.Title, scope)
			}
			if a.ctx != nil {
				notifTitle := fmt.Sprintf("%s %s提醒", provName, label)
				switch a.currentLocale() {
				case LocaleEn:
					notifTitle = fmt.Sprintf("%s %s Alert", provName, label)
				case LocaleJa:
					notifTitle = fmt.Sprintf("%s %s通知", provName, label)
				}
				if err := sendDesktopNotification(a.ctx, wailsruntime.NotificationOptions{
					ID:    fmt.Sprintf("ainews-reset-%s-%s-%s", provider, ev.ID, curStatus),
					Title: notifTitle,
					Body:  body,
				}); err != nil {
					a.log.Warn().Err(err).Str("provider", provider).Str("event", ev.ID).Msg("发送额度重置桌面通知失败")
				}
				emitEvent(a.ctx, "ainews:reset:alert", alert)
			}
		}
	}

	if dirty {
		a.saveSeenResets(state)
	}
	return alerts
}

func effectiveResetStatus(ev ainews.ResetEvent) string {
	if ev.Presentation != nil && strings.TrimSpace(ev.Presentation.Status) != "" {
		return strings.TrimSpace(ev.Presentation.Status)
	}
	return strings.TrimSpace(ev.Status)
}
