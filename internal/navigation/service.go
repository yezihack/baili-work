package navigation

import (
	"fmt"
	"sort"
	"sync"

	"github.com/samber/lo"
)

// Service 维护左侧导航树，并对外提供只读查询与运行时挂载能力。
//
// 设计目标：
//   - 树结构最多两级（MaxDepth），分组 -> 页面；
//   - 业务模块可在启动阶段通过 Mount 把自己的页面挂到已有分组下，
//     从而做到「新增功能只加一个文件，不动核心代码」；
//   - 对外返回的始终是深拷贝，调用方无法篡改内部状态。
type Service struct {
	mu    sync.RWMutex
	roots []*Node
	index map[string]*Node // id -> node
	pages map[string]*Node // viewKey -> page node
}

// New 使用给定的根节点构造服务，返回前会做一次完整校验。
func New(roots []*Node) (*Service, error) {
	s := &Service{
		index: make(map[string]*Node),
		pages: make(map[string]*Node),
	}
	if err := s.replace(roots); err != nil {
		return nil, err
	}
	return s, nil
}

// Tree 返回导航树快照（深拷贝）。
func (s *Service) Tree() []*Node {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return lo.Map(s.roots, func(n *Node, _ int) *Node { return n.Clone() })
}

// Find 按节点 ID 查找节点。
func (s *Service) Find(id string) (*Node, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	node, ok := s.index[id]
	if !ok {
		return nil, false
	}
	return node.Clone(), true
}

// FindByViewKey 按视图键查找页面节点。
func (s *Service) FindByViewKey(viewKey string) (*Node, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	node, ok := s.pages[viewKey]
	if !ok {
		return nil, false
	}
	return node.Clone(), true
}

// Describe 返回页面节点的描述信息，供前端生成选项卡。
func (s *Service) Describe(viewKey string) (*PageDescriptor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	node, ok := s.pages[viewKey]
	if !ok {
		return nil, fmt.Errorf("视图 %q 不存在", viewKey)
	}
	group := s.groupLabelLocked(node.ID)
	return &PageDescriptor{
		ID:          node.ID,
		Label:       node.Label,
		Icon:        node.Icon,
		ViewKey:     node.ViewKey,
		GroupLabel:  group,
		Description: node.Description,
	}, nil
}

// Mount 将若干页面节点挂载到指定分组下（parentID 为空则挂到根，仅允许分组节点）。
// 该方法是导航树唯一的运行时扩展入口。
func (s *Service) Mount(parentID string, nodes ...*Node) error {
	if len(nodes) == 0 {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	var parent *Node
	if parentID != "" {
		p, ok := s.index[parentID]
		if !ok {
			return fmt.Errorf("父节点 %q 不存在", parentID)
		}
		if !p.IsGroup() {
			return fmt.Errorf("节点 %q 不是分组，无法挂载子节点", parentID)
		}
		parent = p
	}

	for _, node := range nodes {
		if err := s.validateWithDepth(node, s.depthOf(parent)); err != nil {
			return err
		}
		if _, dup := s.index[node.ID]; dup {
			return fmt.Errorf("节点 ID 重复: %q", node.ID)
		}
	}

	for _, node := range nodes {
		if parent == nil {
			s.roots = append(s.roots, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		s.registerLocked(node, parentID)
	}
	s.sortLocked()
	return nil
}

// MoveToEnd 将指定的根分组移动到导航树末尾（保持它们之间的相对顺序）。
// 用于把「系统管理」这类固定分组始终置底，使其不受后续通过 Mount 追加的业务分组影响。
func (s *Service) MoveToEnd(ids ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}

	kept := make([]*Node, 0, len(s.roots))
	moved := make([]*Node, 0, len(ids))
	for _, n := range s.roots {
		if set[n.ID] {
			moved = append(moved, n)
		} else {
			kept = append(kept, n)
		}
	}
	s.roots = append(kept, moved...)
	s.sortLocked()
}

// replace 全量替换导航树。
func (s *Service) replace(roots []*Node) error {
	for _, root := range roots {
		if err := s.validateWithDepth(root, 0); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.roots = nil
	s.index = make(map[string]*Node)
	s.pages = make(map[string]*Node)

	for _, root := range roots {
		if _, dup := s.index[root.ID]; dup {
			return fmt.Errorf("节点 ID 重复: %q", root.ID)
		}
		s.roots = append(s.roots, root)
		s.registerLocked(root, "")
	}
	s.sortLocked()
	return nil
}

// registerLocked 递归登记节点，调用前必须持有写锁。
func (s *Service) registerLocked(node *Node, parentID string) {
	s.index[node.ID] = node
	if node.IsPage() {
		s.pages[node.ViewKey] = node
	}
	for _, child := range node.Children {
		s.registerLocked(child, node.ID)
	}
}

// sortLocked 按 Order（此处以注册顺序为准）保持稳定，同时保证分组在前。
func (s *Service) sortLocked() {
	sort.SliceStable(s.roots, func(i, j int) bool {
		return kindRank(s.roots[i]) < kindRank(s.roots[j])
	})
}

func kindRank(n *Node) int {
	if n.IsGroup() {
		return 0
	}
	return 1
}

// validateWithDepth 校验节点及子树的层级不超过 MaxDepth。
// base 为父节点所在层级（根节点为 0）。
func (s *Service) validateWithDepth(node *Node, base int) error {
	if node == nil {
		return fmt.Errorf("节点不能为空")
	}
	depth := base + 1
	if depth > MaxDepth {
		return fmt.Errorf("节点 %q 超出最大层级 %d", node.ID, MaxDepth)
	}
	if err := node.Validate(); err != nil {
		return err
	}
	// 只有分组节点可以承载子节点，因此子节点层级最多为 2
	for _, child := range node.Children {
		if err := s.validateWithDepth(child, depth); err != nil {
			return err
		}
	}
	return nil
}

// depthOf 计算节点所在层级，parent 为 nil 时返回 0。
func (s *Service) depthOf(parent *Node) int {
	if parent == nil {
		return 0
	}
	return s.depthLocked(parent.ID)
}

func (s *Service) depthLocked(id string) int {
	for _, root := range s.roots {
		if root.ID == id {
			return 1
		}
		for _, child := range root.Children {
			if child.ID == id {
				return 2
			}
		}
	}
	return 0
}

// groupLabelLocked 返回节点所属分组的名称（当前仅支持两级）。
func (s *Service) groupLabelLocked(id string) string {
	for _, root := range s.roots {
		for _, child := range root.Children {
			if child.ID == id {
				return root.Label
			}
		}
	}
	return ""
}
