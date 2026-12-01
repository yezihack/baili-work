package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/ai"
	"github.com/yezihack/baili-work/internal/processes"
)

type fakeProcessNameClient struct {
	reply string
	err   error
	calls atomic.Int32
}

func (f *fakeProcessNameClient) Chat(_ context.Context, _ []ai.Message) (string, error) {
	f.calls.Add(1)
	return f.reply, f.err
}

func newTestNameResolver(t *testing.T, factory func() (ai.Client, error)) (*processNameResolver, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data", "process-names.zh.json")
	r := newProcessNameResolver(zerolog.Nop(), path, factory, func() time.Duration { return 2 * time.Second })
	t.Cleanup(r.Close)
	return r, path
}

func waitForName(t *testing.T, r *processNameResolver, exe, want string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if r.Resolve(exe).Zh == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("等待 AI 补全 %q=%q 超时，实际 %q", exe, want, r.Resolve(exe).Zh)
}

// waitForFile 等磁盘缓存落盘。
//
// applyResults 先更新内存缓存（waitForName 立刻能命中）再写盘，两者之间有一个
// 极短的窗口；直接 Stat 会偶发「文件不存在」，等一会儿才是稳定的断言。
func waitForFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("缓存文件未落盘: %s", path)
}

func TestParseProcessNameReply(t *testing.T) {
	keys := []string{"foo.exe", "bar.exe"}
	cases := []struct {
		name string
		raw  string
		want map[string]string
	}{
		{
			name: "标准 JSON",
			raw:  `{"foo.exe":"示例软件","bar.exe":"另一个软件"}`,
			want: map[string]string{"foo.exe": "示例软件", "bar.exe": "另一个软件"},
		},
		{
			name: "代码块与前导说明，并带幻觉 key / 空值 / 纯英文",
			raw:  "好的，结果如下：\n```json\n{\"foo.exe\": \"【示例软件】\", \"bar.exe\": \"unknown\", \"madeup.exe\": \"幻觉软件\"}\n```",
			want: map[string]string{"foo.exe": "示例软件"},
		},
		{
			name: "键大小写不敏感",
			raw:  `{"FOO.EXE":"大写键软件"}`,
			want: map[string]string{"foo.exe": "大写键软件"},
		},
		{
			name: "值为对象",
			raw:  `{"foo.exe":{"zh":"中文名称","en":"Foo App"},"bar.exe":{"zh":"不知道"}}`,
			want: map[string]string{"foo.exe": "中文名称"},
		},
		{
			name: "全不可信",
			raw:  `{"foo.exe":"Some English Name","bar.exe":""}`,
			want: map[string]string{},
		},
		{
			name: "垃圾输出",
			raw:  "抱歉，我无法完成",
			want: map[string]string{},
		},
		{
			name: "超长中文丢弃",
			raw:  `{"foo.exe":"这是一个非常非常非常非常非常非常非常冗长的进程中文名称绝对不应该被展示出来"}`,
			want: map[string]string{},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := parseProcessNameReply(c.raw, keys)
			if len(got) != len(c.want) {
				t.Fatalf("解析到 %d 项，期望 %d 项：%#v", len(got), len(c.want), got)
			}
			for k, want := range c.want {
				if got[k].Zh != want {
					t.Errorf("%q = %q，期望 %q", k, got[k].Zh, want)
				}
			}
		})
	}
}

func TestProcessNameResolverAIFlow(t *testing.T) {
	client := &fakeProcessNameClient{reply: `{"foo.exe":"示例软件","bar.exe":"另一个软件"}`}
	var path string
	var r *processNameResolver
	r, path = newTestNameResolver(t, func() (ai.Client, error) { return client, nil })

	// dwm.exe 内置命中、中文 exe 名直接推断，都不应进入 AI 请求
	r.Enqueue([]string{"dwm.exe", "百度翻译.exe", "foo.exe", "bar.exe", "FOO.EXE"}, false)
	waitForName(t, r, "foo.exe", "示例软件")
	if got := r.Resolve("bar.exe").Zh; got != "另一个软件" {
		t.Errorf("bar.exe = %q", got)
	}
	if got := r.Resolve("dwm.exe"); got.Zh != "桌面窗口管理器" || got.En != "Desktop Window Manager" {
		t.Errorf("内置项被覆盖：%#v", got)
	}
	if got := r.Resolve("百度翻译.exe").Zh; got != "百度翻译" {
		t.Errorf("中文 exe 名应直接推断，实际 %q", got)
	}
	if calls := client.calls.Load(); calls != 1 {
		t.Errorf("AI 请求次数 = %d，期望 1（批量）", calls)
	}
	st := r.Status(true)
	if st.CachedCount != 2 || st.BuiltinCount != processes.BuiltinNameCount() {
		t.Errorf("状态计数异常：%#v", st)
	}
	waitForFile(t, path)

	// 重启后直接读磁盘缓存，不再请求 AI
	r2 := newProcessNameResolver(zerolog.Nop(), path,
		func() (ai.Client, error) { return nil, errors.New("不应请求 AI") },
		func() time.Duration { return time.Second })
	defer r2.Close()
	if got := r2.Resolve("foo.exe").Zh; got != "示例软件" {
		t.Errorf("重启后缓存丢失: %q", got)
	}
}

func TestProcessNameResolverDisabledWithoutAI(t *testing.T) {
	calls := atomic.Int32{}
	r, _ := newTestNameResolver(t, func() (ai.Client, error) {
		calls.Add(1)
		return nil, errors.New("AI 功能未启用")
	})
	r.Enqueue([]string{"unknown-a.exe", "unknown-b.exe"}, false)

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && calls.Load() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if calls.Load() == 0 {
		t.Fatal("AI 不可用时应至少探测一次并记录原因")
	}
	// 等 worker 写完状态再断言
	for time.Now().Before(deadline) && !strings.Contains(r.Status(false).Message, "AI 功能未启用") {
		time.Sleep(10 * time.Millisecond)
	}
	st := r.Status(false)
	if st.AIEnabled {
		t.Error("AIEnabled 应为 false")
	}
	if got := r.Resolve("unknown-a.exe").Zh; got != "" {
		t.Errorf("未配置 AI 时名称必须留空，实际 %q", got)
	}
	if !strings.Contains(st.Message, "AI 功能未启用") {
		t.Errorf("状态文案应说明原因，实际 %q", st.Message)
	}

	// 静默期内重复入队不应再探测
	r.Enqueue([]string{"unknown-a.exe", "unknown-b.exe"}, false)
	time.Sleep(50 * time.Millisecond)
	if calls.Load() > 1 {
		t.Errorf("AI 未启用时重复探测 %d 次", calls.Load())
	}
}
