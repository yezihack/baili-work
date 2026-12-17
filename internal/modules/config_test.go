package modules

import (
	"path/filepath"
	"testing"

	"github.com/yezihack/baili-work/internal/navigation"
	"github.com/yezihack/baili-work/internal/store"
)

func testTree() []*navigation.Node {
	group := func(id, viewKey string) *navigation.Node {
		return &navigation.Node{
			ID:    id,
			Kind:  navigation.KindGroup,
			Label: id,
			Children: []*navigation.Node{
				{ID: id + ".page", Kind: navigation.KindPage, Label: id, ViewKey: viewKey},
			},
		}
	}
	return []*navigation.Node{
		{ID: "page.home", Kind: navigation.KindPage, Label: "仪表盘", ViewKey: "home"},
		group("group.demo", "todo"),
		group("group.invest", "invest-ledger"),
		group("group.music", "music-discover"),
		group("group.notes", "notes"),
		group("group.trendshift", "trend-daily"),
		group("group.ainews", "ainews-feed"),
		group("group.health", "health-overview"),
		group("group.tools", "system-ports"),
		group("group.system", "settings"),
	}
}

func TestDefaultAllEnabled(t *testing.T) {
	c := Default()
	for _, id := range AllIDs() {
		if !c.Enabled(id) {
			t.Fatalf("默认配置应启用所有可插拔模块，%s 被禁用", id)
		}
	}
	if !c.Enabled(System) {
		t.Fatal("系统管理父项应恒为启用")
	}
}

func TestFilterTreeRemovesWholeGroup(t *testing.T) {
	c := Default()
	c.Todo = false
	filtered := c.FilterTree(testTree())

	for _, n := range filtered {
		if n.ID == "group.demo" {
			t.Fatal("禁用 TODO 后 group.demo 仍出现在导航树中")
		}
		if n.ID == "page.home" || n.ID == "group.system" {
			continue
		}
		if n.ID == "" {
			t.Fatal("过滤后出现空节点")
		}
	}
	if len(filtered) != len(testTree())-1 {
		t.Fatalf("过滤后节点数 = %d，期望 %d", len(filtered), len(testTree())-1)
	}
}

func TestAllowsViewKey(t *testing.T) {
	c := Default()
	c.Music = false
	tree := testTree()

	if c.AllowsViewKey(tree, "music-discover") {
		t.Fatal("禁用音乐模块后 music-discover 仍被允许")
	}
	if !c.AllowsViewKey(tree, "home") {
		t.Fatal("根级页面（仪表盘）不应受模块开关影响")
	}
	if !c.AllowsViewKey(tree, "settings") {
		t.Fatal("系统管理父项不应受模块开关影响")
	}
}

func TestLoadSaveRoundTrip(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "modules.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	defer st.Close()

	// 无键时回退全启用
	if got := Load(st); !got.Todo || !got.Tools {
		t.Fatal("无模块开关键时应回退全启用")
	}

	want := Default()
	want.Invest = false
	want.Tools = false
	if err := Save(st, want); err != nil {
		t.Fatalf("保存模块开关失败: %v", err)
	}

	got := Load(st)
	if got.Invest || got.Tools {
		t.Fatalf("读回的开关与保存值不一致: %+v", got)
	}
	if !got.Todo || !got.Music || !got.AINews {
		t.Fatalf("未被改动的模块应保持启用: %+v", got)
	}
}

func TestLoadLegacyJSONDefaultsNewModulesEnabled(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "legacy-modules.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	defer st.Close()

	// 模拟新增 ainews 模块前落库的旧版配置 JSON
	if err := st.PutSetting(store.SettingModules, `{"todo":true,"invest":false,"music":true,"notes":true,"trendshift":true,"tools":true}`); err != nil {
		t.Fatalf("写入旧版配置失败: %v", err)
	}
	got := Load(st)
	if got.Invest {
		t.Fatalf("旧配置中明确关闭的 invest 应保持关闭: %+v", got)
	}
	if !got.AINews {
		t.Fatalf("旧配置缺少的 ainews 字段升级后应默认启用: %+v", got)
	}
	if !got.Health {
		t.Fatalf("旧配置缺少的 health 字段升级后应默认启用: %+v", got)
	}
}
