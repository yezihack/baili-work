package app

import (
	"fmt"
	"strings"

	"github.com/yezihack/baili-work/internal/modules"
	"github.com/yezihack/baili-work/internal/note"
	"github.com/yezihack/baili-work/internal/todo"
)

// WorkbenchSearchHit 是全局命令面板（Ctrl+K）的一条跨模块检索命中。
type WorkbenchSearchHit struct {
	// Kind 归属类别：note | todo | countdown | favorite | holding
	Kind string `json:"kind"`
	// ID 条目唯一标识（字符串化以便前端统一作为 key）
	ID string `json:"id"`
	// Title 主标题
	Title string `json:"title"`
	// Subtitle 摘要 / 来源 / 状态等辅助说明
	Subtitle string `json:"subtitle"`
	// ViewKey 点击后应打开的目标视图键
	ViewKey string `json:"viewKey"`
	// Extra 可选扩展信息（如笔记 ID、收藏仓库外链等）
	Extra string `json:"extra,omitempty"`
}

// WorkbenchSearchResult 是全局聚合检索结果。
type WorkbenchSearchResult struct {
	Query string               `json:"query"`
	Hits  []WorkbenchSearchHit `json:"hits"`
}

// WorkbenchSearch 聚合检索当前已启用模块的本地业务数据（笔记、TODO、仓库收藏、投资持仓）。
//
// 严格遵循 ADR-0009：已被模块开关禁用的模块不参与检索，避免绕过隐藏入口。
func (a *App) WorkbenchSearch(query string, limitPerKind int) WorkbenchSearchResult {
	q := strings.TrimSpace(query)
	out := WorkbenchSearchResult{
		Query: q,
		Hits:  []WorkbenchSearchHit{},
	}
	if q == "" {
		return out
	}
	if limitPerKind <= 0 {
		limitPerKind = 5
	}
	if limitPerKind > 20 {
		limitPerKind = 20
	}

	kw := strings.ToLower(q)
	mods := a.currentModules()

	// 1. 笔记
	if mods.Enabled(modules.Notes) && a.noteSvc != nil {
		if notes, err := a.noteSvc.List(note.ListOptions{Query: q}); err == nil {
			for i, n := range notes {
				if i >= limitPerKind {
					break
				}
				sub := n.Excerpt
				if len(n.Tags) > 0 {
					tagPrefix := "#" + strings.Join(n.Tags, " #")
					if sub != "" {
						sub = tagPrefix + " · " + sub
					} else {
						sub = tagPrefix
					}
				}
				out.Hits = append(out.Hits, WorkbenchSearchHit{
					Kind:     "note",
					ID:       fmt.Sprintf("note-%d", n.ID),
					Title:    n.Title,
					Subtitle: sub,
					ViewKey:  "notes",
					Extra:    fmt.Sprintf("%d", n.ID),
				})
			}
		}
	}

	// 2. TODO 任务
	if mods.Enabled(modules.Todo) && a.todo != nil {
		if tasks, err := a.todo.List(todo.ListOptions{Search: q}); err == nil {
			for i, t := range tasks {
				if i >= limitPerKind {
					break
				}
				statusText := todoStatusLabel(t.Status)
				sub := statusText
				if strings.TrimSpace(t.Note) != "" {
					sub = statusText + " · " + strings.TrimSpace(t.Note)
				}
				out.Hits = append(out.Hits, WorkbenchSearchHit{
					Kind:     "todo",
					ID:       fmt.Sprintf("todo-%d", t.ID),
					Title:    t.Title,
					Subtitle: sub,
					ViewKey:  "todo",
					Extra:    fmt.Sprintf("%d", t.ID),
				})
			}
		}
	}

	// 2b. TODO 倒计时
	if mods.Enabled(modules.Todo) && a.countdown != nil {
		if items, err := a.countdown.Search(q, limitPerKind); err == nil {
			loc := a.currentLocale()
			for _, item := range items {
				cat := countdownCategoryLabel(loc, item.Category)
				sub := fmt.Sprintf("%s · %s", cat, item.NextSolarDate)
				if strings.TrimSpace(item.Note) != "" {
					sub += " · " + strings.TrimSpace(item.Note)
				}
				out.Hits = append(out.Hits, WorkbenchSearchHit{
					Kind:     "countdown",
					ID:       fmt.Sprintf("countdown-%d", item.ID),
					Title:    item.Title,
					Subtitle: sub,
					ViewKey:  "todo-countdown",
					Extra:    fmt.Sprintf("%d", item.ID),
				})
			}
		}
	}

	// 3. 仓库收藏
	if mods.Enabled(modules.TrendShift) && a.fav != nil {
		if favs, err := a.fav.List(); err == nil {
			count := 0
			for _, f := range favs {
				if !matchesAny(kw, f.Repo, f.DescriptionZh, f.Description, f.ProblemSolvedZh, f.Note, f.Language) {
					continue
				}
				sub := firstNonEmpty(f.DescriptionZh, f.Description, f.Note, f.Language)
				out.Hits = append(out.Hits, WorkbenchSearchHit{
					Kind:     "favorite",
					ID:       "fav-" + f.Repo,
					Title:    f.Repo,
					Subtitle: sub,
					ViewKey:  "trend-favorites",
					Extra:    f.RepoURL,
				})
				count++
				if count >= limitPerKind {
					break
				}
			}
		}
	}

	// 4. 投资持仓
	if mods.Enabled(modules.Invest) && a.ledger != nil {
		if ov, err := a.ledger.Overview(); err == nil {
			count := 0
			for _, h := range ov.Holdings {
				if !matchesAny(kw, h.Name, h.Code, h.Platform, h.Note) {
					continue
				}
				sub := fmt.Sprintf("%s · %s · 余额 %.2f", h.Code, h.Platform, h.CurrentBalance)
				out.Hits = append(out.Hits, WorkbenchSearchHit{
					Kind:     "holding",
					ID:       fmt.Sprintf("holding-%d", h.ID),
					Title:    h.Name,
					Subtitle: sub,
					ViewKey:  "invest-ledger",
					Extra:    h.Code,
				})
				count++
				if count >= limitPerKind {
					break
				}
			}
		}
	}

	return out
}

func matchesAny(kw string, fields ...string) bool {
	for _, f := range fields {
		if f != "" && strings.Contains(strings.ToLower(f), kw) {
			return true
		}
	}
	return false
}

func todoStatusLabel(status string) string {
	switch status {
	case "done":
		return "已完成"
	case "frozen":
		return "已冻结"
	case "abandoned":
		return "已放弃"
	case "failed":
		return "已失败"
	default:
		return "待办"
	}
}
