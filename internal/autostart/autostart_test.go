package autostart

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsEphemeralExecutable(t *testing.T) {
	goBuildTmp := filepath.Join(os.TempDir(), "go-build123456", "b001", "exe", "main.exe")

	cases := []struct {
		name      string
		path      string
		ephemeral bool
		testOrRun bool
	}{
		{"正式安装路径", `C:\Program Files\bailiwork\bailiwork.exe`, false, false},
		{"构建产物路径", `G:\work\build\bin\bailiwork.exe`, false, false},
		{"macOS 应用包", `/Applications/bailiwork.app/Contents/MacOS/bailiwork`, false, false},
		{"Linux 二进制", `/usr/local/bin/bailiwork`, false, false},
		{"Wails dev 构建", `G:\work\build\bin\bailiwork-dev.exe`, true, false},
		{"go test 二进制", `C:\Temp\app.test.exe`, true, true},
		{"go run 临时构建", goBuildTmp, true, true},
		{"空路径", "", true, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsEphemeralExecutable(tc.path); got != tc.ephemeral {
				t.Errorf("IsEphemeralExecutable(%q) = %v, want %v", tc.path, got, tc.ephemeral)
			}
			if got := IsTestOrGoRunBinary(tc.path); got != tc.testOrRun {
				t.Errorf("IsTestOrGoRunBinary(%q) = %v, want %v", tc.path, got, tc.testOrRun)
			}
		})
	}
}

func TestWindowsCommandFormatAndParse(t *testing.T) {
	exe := filepath.Clean(`C:\Program Files\百里觅码\bailiwork.exe`)
	cmd := FormatWindowsCommand(exe)
	if cmd != `"`+exe+`"` {
		t.Fatalf("FormatWindowsCommand = %q, want quoted path", cmd)
	}
	if got := ParseWindowsCommand(cmd); got != exe {
		t.Fatalf("ParseWindowsCommand(%q) = %q, want %q", cmd, got, exe)
	}
	if got := ParseWindowsCommand(cmd + " --minimized"); got != exe {
		t.Fatalf("带参数的命令行应提取出可执行路径: got=%q want=%q", got, exe)
	}
	if got := ParseWindowsCommand(`D:\Tools\bailiwork.exe --flag`); got != filepath.Clean(`D:\Tools\bailiwork.exe`) {
		t.Fatalf("无引号命令行解析错误: %q", got)
	}
	if got := ParseWindowsCommand("   "); got != "" {
		t.Fatalf("空串应返回空: %q", got)
	}
}

func TestRenderLaunchAgentPlist(t *testing.T) {
	plist := RenderLaunchAgentPlist(MacLabel, `/Applications/Baili & Work.app/Contents/MacOS/bailiwork`)
	if !strings.Contains(plist, "<string>com.yezihack.bailiwork</string>") {
		t.Fatalf("plist 缺少 Label: %s", plist)
	}
	if !strings.Contains(plist, "Baili &amp; Work.app") {
		t.Fatalf("plist 路径未做 XML 转义: %s", plist)
	}
	if !strings.Contains(plist, "<key>RunAtLoad</key>\n\t<true/>") {
		t.Fatalf("plist 缺少 RunAtLoad=true: %s", plist)
	}
}

func TestRenderLinuxDesktopEntry(t *testing.T) {
	desktop := RenderLinuxDesktopEntry(DisplayName, `/opt/baili work/bailiwork`)
	if !strings.Contains(desktop, "Name=百里觅码工作台") {
		t.Fatalf("desktop 缺少 Name: %s", desktop)
	}
	if !strings.Contains(desktop, `Exec="`) || !strings.Contains(desktop, "X-GNOME-Autostart-enabled=true") {
		t.Fatalf("desktop 内容异常: %s", desktop)
	}
}
