package tray

import "testing"

func TestFormatHeader(t *testing.T) {
	cases := []struct {
		title   string
		version string
		want    string
	}{
		{"百里觅码工作台", "1.0.0", "百里觅码工作台 v1.0.0"},
		{"百里觅码工作台", "v1.2.3", "百里觅码工作台 v1.2.3"},
		{"百里觅码工作台", "dev", "百里觅码工作台 · dev"},
		{"百里觅码工作台", "", "百里觅码工作台"},
		{"", "1.0.0", "百里觅码工作台 v1.0.0"},
	}
	for _, tc := range cases {
		if got := FormatHeader(tc.title, tc.version); got != tc.want {
			t.Errorf("FormatHeader(%q, %q) = %q, want %q", tc.title, tc.version, got, tc.want)
		}
	}
}

func TestNormalizeTheme(t *testing.T) {
	if got := NormalizeTheme("DARK"); got != "dark" {
		t.Fatalf("got %q, want dark", got)
	}
	if got := NormalizeTheme("light"); got != "light" {
		t.Fatalf("got %q, want light", got)
	}
	if got := NormalizeTheme("system"); got != "auto" {
		t.Fatalf("got %q, want auto", got)
	}
	if got := NormalizeTheme(""); got != "auto" {
		t.Fatalf("got %q, want auto", got)
	}
}

func TestIsModuleVisible(t *testing.T) {
	if !isModuleVisible(nil, "todo") {
		t.Fatal("nil map 应默认展示所有模块")
	}
	if !isModuleVisible(map[string]bool{"todo": false}, "") {
		t.Fatal("核心页面（空模块名）应始终展示")
	}
	if isModuleVisible(map[string]bool{"todo": false}, "todo") {
		t.Fatal("显式关闭的模块应隐藏")
	}
	if !isModuleVisible(map[string]bool{"todo": false}, "notes") {
		t.Fatal("未列出的模块默认展示")
	}
}

func TestQuickNavSpecsHaveUniqueViewKeys(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range quickNavSpecs {
		if s.Title == "" || s.ViewKey == "" {
			t.Fatalf("快速前往条目缺少标题或 viewKey: %+v", s)
		}
		if seen[s.ViewKey] {
			t.Fatalf("重复的快速前往 viewKey: %q", s.ViewKey)
		}
		seen[s.ViewKey] = true
	}
}
