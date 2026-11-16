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
