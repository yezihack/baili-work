package app

import (
	"fmt"
	"strings"

	"github.com/yezihack/baili-work/internal/store"
	"github.com/yezihack/baili-work/internal/tray"
	"github.com/yezihack/baili-work/internal/winui"
)

const (
	LocaleAuto = "auto"
	LocaleZhCN = "zh-CN"
	LocaleEn   = "en"
	LocaleJa   = "ja"

	defaultAppTitleZh = "百里觅码工作台"
	defaultAppTitleEn = "Baili Workbench"
	defaultAppTitleJa = "百里ワークベンチ"
)

// systemLocaleTagsFn 抽成包级变量以便单元测试注入模拟系统语言。
var systemLocaleTagsFn = winui.SystemLocaleTags

// normalizeLocaleMode 规范化用户保存的语言模式："auto" | "zh-CN" | "en" | "ja"。
func normalizeLocaleMode(v string) string {
	s := strings.ToLower(strings.TrimSpace(v))
	if s == "" || s == LocaleAuto || s == "system" {
		return LocaleAuto
	}
	if matched := matchSupportedLocale(s); matched != "" {
		return matched
	}
	return LocaleAuto
}

// matchSupportedLocale 将 BCP-47 / POSIX 语言标签映射到支持的三种语言；不支持返回空串。
func matchSupportedLocale(tag string) string {
	s := strings.TrimSpace(tag)
	if s == "" {
		return ""
	}
	if idx := strings.IndexAny(s, ".@"); idx >= 0 {
		s = s[:idx]
	}
	s = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "_", "-"))
	switch {
	case s == "" || s == "c" || s == "posix":
		return ""
	case s == "zh" || strings.HasPrefix(s, "zh-"):
		return LocaleZhCN
	case s == "ja" || strings.HasPrefix(s, "ja-") || s == "jp":
		return LocaleJa
	case s == "en" || strings.HasPrefix(s, "en-"):
		return LocaleEn
	default:
		return ""
	}
}

// detectSystemLocaleFromTags 从系统语言偏好列表中选出最匹配的支持语言。
// 若列表包含有效非 C/POSIX 语言但不在中/英/日中（如 fr-FR），回退到英文 "en"；
// 若列表完全为空或仅含 C/POSIX，返回空串以便前端进一步参考 navigator.languages。
func detectSystemLocaleFromTags(tags []string) string {
	hasUsableTag := false
	for _, raw := range tags {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		upper := strings.ToUpper(trimmed)
		if upper == "C" || upper == "POSIX" || strings.HasPrefix(upper, "C.") || strings.HasPrefix(upper, "POSIX.") {
			continue
		}
		hasUsableTag = true
		if matched := matchSupportedLocale(trimmed); matched != "" {
			return matched
		}
	}
	if hasUsableTag {
		return LocaleEn
	}
	return ""
}

// resolveEffectiveLocale 解析最终生效语言（必定返回 zh-CN / en / ja 之一）。
func resolveEffectiveLocale(mode string, systemTags []string) string {
	norm := normalizeLocaleMode(mode)
	if norm != LocaleAuto {
		return norm
	}
	if sys := detectSystemLocaleFromTags(systemTags); sys != "" {
		return sys
	}
	return LocaleEn
}

// localizedAppTitle 返回当前语言下的窗口主标题。
// 若用户在配置中自定义了非默认标题，保持自定义值不变。
func localizedAppTitle(locale, configuredTitle string) string {
	custom := strings.TrimSpace(configuredTitle)
	if custom != "" && custom != defaultAppTitleZh && custom != defaultAppTitleEn && custom != defaultAppTitleJa {
		return custom
	}
	switch locale {
	case LocaleEn:
		return defaultAppTitleEn
	case LocaleJa:
		return defaultAppTitleJa
	default:
		return defaultAppTitleZh
	}
}

// localizedHealthPreNotify 按当前界面语言生成健康提醒的预告系统通知文案。
func localizedHealthPreNotify(locale, title string, seconds int) (string, string) {
	switch locale {
	case LocaleEn:
		return fmt.Sprintf("Upcoming: %s", title), fmt.Sprintf("Rest lock starts in %d seconds — please save your work.", seconds)
	case LocaleJa:
		return fmt.Sprintf("まもなく通知：%s", title), fmt.Sprintf("あと %d 秒で休息ロックに入ります。作業を保存してください。", seconds)
	default:
		return fmt.Sprintf("即将休息：%s", title), fmt.Sprintf("还有 %d 秒进入休息提醒，请先保存手头工作。", seconds)
	}
}

// GetLocale 返回当前持久化的界面语言模式（"auto" / "zh-CN" / "en" / "ja"）。
func (a *App) GetLocale() string {
	if a.store != nil {
		if v, ok, err := a.store.GetSetting(store.SettingLocale); err == nil && ok && v != "" {
			return normalizeLocaleMode(v)
		}
	}
	if a.cfg != nil {
		return normalizeLocaleMode(a.cfg.UI.Locale)
	}
	return LocaleAuto
}

// GetSystemLocale 返回由操作系统检测到的语言（"zh-CN" / "en" / "ja"；无法判定时返回空串）。
func (a *App) GetSystemLocale() string {
	return detectSystemLocaleFromTags(systemLocaleTagsFn())
}

// SetLocale 切换界面语言模式并持久化到工作台库，同时同步原生窗口标题与系统托盘文案。
//
// locale 接受 "auto"（跟随系统）/ "zh-CN" / "en" / "ja"；非法值按 "auto" 处理。
func (a *App) SetLocale(locale string) error {
	mode := normalizeLocaleMode(locale)
	if a.store != nil {
		if err := a.store.PutSetting(store.SettingLocale, mode); err != nil {
			a.log.Warn().Err(err).Msg("持久化界面语言失败")
		}
	}
	a.applyLocale(mode)
	return nil
}

func (a *App) applyLocale(mode string) {
	resolved := resolveEffectiveLocale(mode, systemLocaleTagsFn())
	a.localeMu.Lock()
	a.resolvedLocale = resolved
	a.localeMu.Unlock()

	tray.SetLocale(resolved)

	// 立即刷新窗口标题与托盘悬浮提示，无需等待下一轮 2 秒采样。
	a.titleMu.Lock()
	suffix := a.windowTitleSuffix
	a.titleMu.Unlock()
	a.syncWindowTitle(suffix)

	a.resourceCacheMu.RLock()
	r := a.resourceCache
	a.resourceCacheMu.RUnlock()
	if r.GeneratedAt != "" {
		tray.SetTooltip(formatResourceTooltip(r, resolved))
		tray.SetStatusSummary(formatTrayStatus(r, resolved))
	}
}

func (a *App) currentLocale() string {
	a.localeMu.RLock()
	loc := a.resolvedLocale
	a.localeMu.RUnlock()
	if loc != "" {
		return loc
	}
	return resolveEffectiveLocale(a.GetLocale(), systemLocaleTagsFn())
}

func (a *App) currentAppTitle() string {
	configured := ""
	if a.cfg != nil {
		configured = a.cfg.App.Title
	}
	return localizedAppTitle(a.currentLocale(), configured)
}
