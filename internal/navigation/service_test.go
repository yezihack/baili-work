package navigation

import "testing"

// TestDefaultTreeKeepsRootPageFirst 验证「仪表盘」以根级页面节点形式排在最前。
//
// 背景：首页曾包在 group.overview 分组下的 page.home「总览」里；去掉这层后
// 根级出现页面节点，若排序仍强制「分组在前」，仪表盘会被挤到导航最底部。
func TestDefaultTreeKeepsRootPageFirst(t *testing.T) {
	svc, err := New(DefaultTree())
	if err != nil {
		t.Fatalf("构造导航服务失败: %v", err)
	}
	// 模拟 cli.go 的挂载顺序：业务分组追加到根，系统管理置底。
	appended := &Node{ID: "group.appended", Label: "追加分组", Kind: KindGroup, Children: []*Node{
		{ID: "page.appended", Label: "追加页面", Kind: KindPage, ViewKey: "appended"},
	}}
	if err := svc.Mount("", appended); err != nil {
		t.Fatalf("挂载根级分组失败: %v", err)
	}
	svc.MoveToEnd("group.system")

	roots := svc.Tree()
	if len(roots) == 0 {
		t.Fatal("导航树为空")
	}

	first := roots[0]
	if first.ID != "page.home" {
		t.Fatalf("首个根节点应为 page.home，实际为 %q", first.ID)
	}
	if !first.IsPage() {
		t.Fatalf("仪表盘应为页面节点，实际 Kind=%q", first.Kind)
	}
	if first.ViewKey != "home" {
		t.Fatalf("仪表盘视图键应为 home，实际为 %q", first.ViewKey)
	}
	if first.Label != "仪表盘" {
		t.Fatalf("仪表盘标题应为「仪表盘」，实际为 %q", first.Label)
	}

	last := roots[len(roots)-1]
	if last.ID != "group.system" {
		t.Fatalf("系统管理应固定置底，实际末位为 %q", last.ID)
	}

	// 根级页面不应被当成子页面：parentOf 为空，Describe 的分组名为空。
	desc, err := svc.Describe("home")
	if err != nil {
		t.Fatalf("Describe(home) 失败: %v", err)
	}
	if desc.GroupLabel != "" {
		t.Fatalf("根级页面的分组名应为空，实际为 %q", desc.GroupLabel)
	}
}

// TestLabelWidthLimit 验证左侧导航标题严格受限于「最多 4 个汉字（等效宽度 <= 8）」。
func TestLabelWidthLimit(t *testing.T) {
	valid := []struct {
		label string
		want  int
	}{
		{"仪表盘", 6},
		{"TODO", 4},
		{"AI 新闻", 7},
		{"GPU 监控", 8},
		{"我的喜欢", 8},
		{"开源榜单", 8},
		{"趋势榜", 6},
	}
	for _, tc := range valid {
		if got := LabelWidth(tc.label); got != tc.want {
			t.Errorf("LabelWidth(%q) = %d, want %d", tc.label, got, tc.want)
		}
		n := &Node{ID: "page.ok", Label: tc.label, Kind: KindPage, ViewKey: "ok"}
		if err := n.Validate(); err != nil {
			t.Errorf("合法标题 %q 不应校验失败: %v", tc.label, err)
		}
	}

	invalid := []string{
		"",
		"   ",
		"我喜欢的音乐",
		"五个字标题",
		"GitHub 榜单",
		"GitHub 趋势",
	}
	for _, label := range invalid {
		n := &Node{ID: "page.bad", Label: label, Kind: KindPage, ViewKey: "bad"}
		if err := n.Validate(); err == nil {
			t.Errorf("超长或空白标题 %q 应被 Validate 拒绝", label)
		}
	}

	// Mount 也必须拦截超长标题
	svc, err := New(DefaultTree())
	if err != nil {
		t.Fatalf("DefaultTree 校验失败: %v", err)
	}
	badGroup := &Node{
		ID:    "group.bad",
		Label: "这是一个超长分组",
		Kind:  KindGroup,
	}
	if err := svc.Mount("", badGroup); err == nil {
		t.Fatal("Mount 应拒绝超长分组标题")
	}
}
