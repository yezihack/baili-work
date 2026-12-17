// Package navigation 定义工作台左侧导航树的数据模型。
package navigation

import (
	"fmt"
	"strings"
)

// MaxDepth 导航树最大层级数（一级分组 + 二级页面）。
const MaxDepth = 2

// MaxLabelWidth 左侧导航节点显示名的最大视觉宽度（ASCII/半角计 1，汉字/全角计 2；8 = 最多 4 个汉字）。
const MaxLabelWidth = 8

// LabelWidth 计算导航节点名称的视觉等效宽度：ASCII 字符计 1，非 ASCII（汉字/全角）计 2。
func LabelWidth(label string) int {
	width := 0
	for _, r := range label {
		if r < 0x80 {
			width++
		} else {
			width += 2
		}
	}
	return width
}

// Kind 节点类型。
type Kind string

const (
	// KindGroup 分组节点：仅用于折叠展开，承载子节点。
	KindGroup Kind = "group"
	// KindPage 页面节点：叶子节点，点击后在右侧打开选项卡。
	KindPage Kind = "page"
)

// Node 导航树节点。一级节点为分组，二级节点为页面。
type Node struct {
	// ID 节点唯一标识，同时作为树节点的 key
	ID string `json:"id"`
	// Label 显示名称
	Label string `json:"label"`
	// Icon Element Plus 图标组件名，例如 "HomeFilled"
	Icon string `json:"icon,omitempty"`
	// Kind 节点类型：group / page
	Kind Kind `json:"kind"`
	// ViewKey 页面节点对应的前端视图键，前端据此渲染内容组件
	ViewKey string `json:"viewKey,omitempty"`
	// Badge 右侧角标文案（可选）
	Badge string `json:"badge,omitempty"`
	// Disabled 是否禁用（禁用节点不可点击）
	Disabled bool `json:"disabled,omitempty"`
	// Description 简介，用于占位页与选项卡提示
	Description string `json:"description,omitempty"`
	// Children 子节点，仅一级分组节点允许存在
	Children []*Node `json:"children,omitempty"`
}

// IsGroup 是否为分组节点。
func (n *Node) IsGroup() bool { return n.Kind == KindGroup }

// IsPage 是否为页面节点。
func (n *Node) IsPage() bool { return n.Kind == KindPage }

// Clone 深拷贝节点及其子树，避免外部修改污染服务内部状态。
func (n *Node) Clone() *Node {
	if n == nil {
		return nil
	}
	cp := *n
	if len(n.Children) > 0 {
		cp.Children = make([]*Node, 0, len(n.Children))
		for _, child := range n.Children {
			cp.Children = append(cp.Children, child.Clone())
		}
	}
	return &cp
}

// Validate 校验节点自身是否合法（不校验子树）。
func (n *Node) Validate() error {
	if n == nil {
		return fmt.Errorf("节点不能为空")
	}
	if n.ID == "" {
		return fmt.Errorf("节点缺少 ID")
	}
	if strings.TrimSpace(n.Label) == "" {
		return fmt.Errorf("节点 %s 缺少 Label", n.ID)
	}
	if w := LabelWidth(n.Label); w > MaxLabelWidth {
		return fmt.Errorf("节点 %s 的 Label %q 超出左侧导航最大长度（最多 4 个汉字，当前等效宽度 %d/%d）", n.ID, n.Label, w, MaxLabelWidth)
	}
	switch n.Kind {
	case KindGroup:
		if n.ViewKey != "" {
			return fmt.Errorf("分组节点 %s 不应设置 ViewKey", n.ID)
		}
	case KindPage:
		if n.ViewKey == "" {
			return fmt.Errorf("页面节点 %s 缺少 ViewKey", n.ID)
		}
		if len(n.Children) > 0 {
			return fmt.Errorf("页面节点 %s 不允许包含子节点", n.ID)
		}
	default:
		return fmt.Errorf("节点 %s 的 Kind 非法: %q", n.ID, n.Kind)
	}
	return nil
}

// PageDescriptor 页面描述信息，用于生成右侧选项卡。
type PageDescriptor struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Icon        string `json:"icon,omitempty"`
	ViewKey     string `json:"viewKey"`
	GroupLabel  string `json:"groupLabel,omitempty"`
	Description string `json:"description,omitempty"`
}
