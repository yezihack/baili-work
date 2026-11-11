package processes

import "testing"

func TestBuiltinName(t *testing.T) {
	cases := []struct {
		in   string
		zh   string
		en   string
		want bool
	}{
		{"dwm.exe", "桌面窗口管理器", "Desktop Window Manager", true},
		{"DWM.EXE", "桌面窗口管理器", "Desktop Window Manager", true},
		{"  Dwm  ", "桌面窗口管理器", "Desktop Window Manager", true},
		{"MSMPENG.EXE", "Microsoft Defender 反恶意软件服务", "", true},
		{"System", "系统", "System", true},
		{"not-in-the-dictionary.exe", "", "", false},
		{"", "", "", false},
	}
	for _, c := range cases {
		got, ok := BuiltinName(c.in)
		if ok != c.want {
			t.Fatalf("BuiltinName(%q) 命中=%v，期望 %v", c.in, ok, c.want)
		}
		if got.Zh != c.zh {
			t.Errorf("BuiltinName(%q).Zh=%q，期望 %q", c.in, got.Zh, c.zh)
		}
		if c.en != "" && got.En != c.en {
			t.Errorf("BuiltinName(%q).En=%q，期望 %q", c.in, got.En, c.en)
		}
	}
}

func TestInferFromChineseExe(t *testing.T) {
	cases := []struct {
		in   string
		zh   string
		want bool
	}{
		{"百度翻译.exe", "百度翻译", true},
		{"语雀.EXE", "语雀", true},
		{"  微信桌面版.exe  ", "微信桌面版", true},
		{"chrome.exe", "", false},
		{"dwm.exe", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := InferFromChineseExe(c.in)
		if ok != c.want {
			t.Fatalf("InferFromChineseExe(%q) 命中=%v，期望 %v", c.in, ok, c.want)
		}
		if got.Zh != c.zh {
			t.Errorf("InferFromChineseExe(%q).Zh=%q，期望 %q", c.in, got.Zh, c.zh)
		}
	}
}

func TestBuiltinDictionaryIntegrity(t *testing.T) {
	if BuiltinNameCount() < 100 {
		t.Errorf("内置字典条目过少：%d", BuiltinNameCount())
	}
	for key, info := range builtinNames {
		if key != NormalizeExeKey(key) {
			t.Errorf("内置字典 key 必须是规范化小写：%q", key)
		}
		if info.Zh == "" {
			t.Errorf("内置字典 %q 缺中文标注", key)
		}
	}
}
