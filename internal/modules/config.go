// Package modules 定义可插拔模块的开关配置与导航过滤。
//
// 模块开关只控制「左侧导航父项是否下发」；真正的后端服务启停由装配层
// （internal/cli）在启动时按本配置决定，因此禁用模块需重启应用才会完全卸载。
// 配置本体存于 ~/.bailiwork 工作台库的 settings 表，由设置页即时读写。
package modules

import (
	"encoding/json"

	"github.com/yezihack/baili-work/internal/navigation"
	"github.com/yezihack/baili-work/internal/store"
)

// 可插拔模块 ID。取值与前端 settings.ts 的 MODULE_* 常量一一对应。
const (
	Todo       = "todo"
	Invest     = "invest"
	Music      = "music"
	Notes      = "notes"
	TrendShift = "trendshift"
	AINews     = "ainews"
	Health     = "health"
	Tools      = "tools"

	// System 是设置页所在的父项（group.system），永不参与插拔：
	// 隐藏它会导致用户无法再进入设置页恢复其他模块。
	System = "system"
)

// 导航父节点 ID → 模块 ID。根级页面（仪表盘）不在表内，始终可见。
var groupToModule = map[string]string{
	"group.demo":       Todo,
	"group.invest":     Invest,
	"group.music":      Music,
	"group.notes":      Notes,
	"group.trendshift": TrendShift,
	"group.ainews":     AINews,
	"group.health":     Health,
	"group.tools":      Tools,
}

// AllIDs 返回全部可插拔模块 ID（稳定顺序，供设置页展示与测试使用）。
func AllIDs() []string {
	return []string{Todo, Invest, Music, Notes, TrendShift, AINews, Health, Tools}
}

// Config 是模块开关的持久化结构，JSON 字段与前端 AppSettings.modules 对齐。
type Config struct {
	Todo       bool `json:"todo"`
	Invest     bool `json:"invest"`
	Music      bool `json:"music"`
	Notes      bool `json:"notes"`
	TrendShift bool `json:"trendshift"`
	AINews     bool `json:"ainews"`
	Health     bool `json:"health"`
	Tools      bool `json:"tools"`
}

// Default 返回全启用配置（首次安装及旧版本无该键时的行为）。
func Default() Config {
	return Config{Todo: true, Invest: true, Music: true, Notes: true, TrendShift: true, AINews: true, Health: true, Tools: true}
}

// Normalize 把外部传入的开关收敛为完整配置；未知 ID 忽略。
func Normalize(c Config) Config {
	return c
}

// Enabled 判断模块是否启用。系统管理恒为启用。
func (c Config) Enabled(id string) bool {
	switch id {
	case Todo:
		return c.Todo
	case Invest:
		return c.Invest
	case Music:
		return c.Music
	case Notes:
		return c.Notes
	case TrendShift:
		return c.TrendShift
	case AINews:
		return c.AINews
	case Health:
		return c.Health
	case Tools:
		return c.Tools
	case System:
		return true
	default:
		// 未知 ID（含仪表盘等根级页面）默认可见，避免误伤。
		return true
	}
}

// Load 从工作台库读取模块开关；库不可用、无此键或 JSON 损坏时回退全启用。
func Load(st *store.Store) Config {
	def := Default()
	if st == nil {
		return def
	}
	raw, ok, err := st.GetSetting(store.SettingModules)
	if err != nil || !ok || raw == "" {
		return def
	}
	// 从全启用默认值出发反序列化：旧版本已持久化的 JSON 缺少新增模块字段时，
	// 新模块自动保持默认启用，而非被零值误关。
	c := def
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return def
	}
	return c
}

// Save 持久化模块开关。store 不可用时静默成功，与主题等偏好的降级策略一致。
func Save(st *store.Store, c Config) error {
	if st == nil {
		return nil
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return st.PutSetting(store.SettingModules, string(raw))
}

// FilterTree 过滤导航树：移除被禁用父项及其整棵子树。
// 传入的 roots 应已是快照（navigation.Service.Tree），本函数不修改入参节点。
func (c Config) FilterTree(roots []*navigation.Node) []*navigation.Node {
	out := make([]*navigation.Node, 0, len(roots))
	for _, n := range roots {
		if id, ok := groupToModule[n.ID]; ok && !c.Enabled(id) {
			continue
		}
		out = append(out, n)
	}
	return out
}

// AllowsViewKey 判断某个 viewKey 在当前开关下是否可见。
// 根级页面（仪表盘）与未知 viewKey 视为可见；分组下的页面按父分组模块判断。
func (c Config) AllowsViewKey(roots []*navigation.Node, viewKey string) bool {
	for _, root := range roots {
		if root.ViewKey == viewKey {
			return true
		}
		for _, child := range root.Children {
			if child.ViewKey == viewKey {
				return c.Enabled(groupToModule[root.ID])
			}
		}
	}
	return true
}
