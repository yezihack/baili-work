package favorites

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	path := filepath.Join(t.TempDir(), "favorites-test.db")
	svc, err := New(path)
	if err != nil {
		t.Fatalf("open favorites service: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	return svc
}

func TestAddListRemoveExistsSetNote(t *testing.T) {
	svc := newTestService(t)

	// 空 repo 应被拒绝
	if err := svc.Add(Input{Repo: "  "}); err == nil {
		t.Fatalf("空 repo 应被拒绝")
	}

	first := Input{
		Repo:            "owner/alpha",
		Source:          "weekly",
		RepoURL:         "https://github.com/owner/alpha",
		Language:        "Go",
		Description:     "alpha desc",
		DescriptionZh:   "阿尔法",
		ProblemSolvedZh: "解决 X",
		Tags:            []string{"cli", "tool"},
		Stars:           1200,
		Forks:           30,
		Score:           99,
	}
	if err := svc.Add(first); err != nil {
		t.Fatalf("add first: %v", err)
	}

	// 第二、三条
	if err := svc.Add(Input{Repo: "owner/beta", Source: "daily", Stars: 5}); err != nil {
		t.Fatalf("add beta: %v", err)
	}
	if err := svc.Add(Input{Repo: "owner/gamma", Source: "yearly"}); err != nil {
		t.Fatalf("add gamma: %v", err)
	}

	// 列表应按收藏时间倒序：gamma, beta, alpha
	list, err := svc.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("expected 3 favorites, got %d", len(list))
	}
	if list[0].Repo != "owner/gamma" || list[2].Repo != "owner/alpha" {
		t.Fatalf("排序错误: %+v", list)
	}
	// alpha 标签应正确解析
	if len(list[2].Tags) != 2 || list[2].Tags[0] != "cli" {
		t.Fatalf("标签解析错误: %+v", list[2].Tags)
	}
	if list[2].ProblemSolvedZh != "解决 X" {
		t.Fatalf("problem_solved_zh 错误: %q", list[2].ProblemSolvedZh)
	}

	// Exists
	ok, err := svc.Exists("owner/alpha")
	if err != nil || !ok {
		t.Fatalf("alpha 应已收藏: ok=%v err=%v", ok, err)
	}
	ok, _ = svc.Exists("owner/missing")
	if ok {
		t.Fatalf("missing 不应被收藏")
	}

	// 幂等重加：更新来源与快照，但保留 created_at
	origCreated := list[2].CreatedAt
	if err := svc.Add(Input{Repo: "owner/alpha", Source: "monthly", Stars: 1300}); err != nil {
		t.Fatalf("re-add alpha: %v", err)
	}
	again, err := svc.List()
	if err != nil {
		t.Fatalf("list after re-add: %v", err)
	}
	var alpha Favorite
	for _, f := range again {
		if f.Repo == "owner/alpha" {
			alpha = f
		}
	}
	if alpha.Source != "monthly" || alpha.Stars != 1300 {
		t.Fatalf("重加未更新快照: %+v", alpha)
	}
	if alpha.CreatedAt != origCreated {
		t.Fatalf("重加不应改变 created_at: before=%d after=%d", origCreated, alpha.CreatedAt)
	}

	// SetNote
	if err := svc.SetNote("owner/alpha", "值得长期关注"); err != nil {
		t.Fatalf("set note: %v", err)
	}
	if err := svc.SetNote("owner/missing", "x"); err == nil {
		t.Fatalf("对不存在的收藏设备注应报错")
	}
	again, _ = svc.List()
	for _, f := range again {
		if f.Repo == "owner/alpha" && f.Note != "值得长期关注" {
			t.Fatalf("备注未保存: %q", f.Note)
		}
	}

	// Remove（幂等：删不存在也不报错）
	if err := svc.Remove("owner/beta"); err != nil {
		t.Fatalf("remove beta: %v", err)
	}
	if err := svc.Remove("owner/beta"); err != nil {
		t.Fatalf("重复 remove 应成功: %v", err)
	}
	if err := svc.Remove(""); err == nil {
		t.Fatalf("空 repo 删除应报错")
	}
	list, _ = svc.List()
	if len(list) != 2 {
		t.Fatalf("删除后应为 2 条，实际 %d", len(list))
	}
}

// TestInputJSONTags 锁死「前端 snake_case 入参 → Go Input」的映射。
//
// Wails 绑定按 json tag 生成 TS 模型；tag 一旦丢失，RepoURL / DescriptionZh /
// ProblemSolvedZh 会退化成 PascalCase，前端传的三字段会被静默丢掉，
// 表现就是收藏卡片只剩英文描述、没有 AI 解读（本次修复的 bug）。
func TestInputJSONTags(t *testing.T) {
	payload := `{
		"repo": "anomalyco/rune",
		"source": "daily",
		"repo_url": "https://github.com/anomalyco/rune",
		"language": "Rust",
		"description": "Rune: Native UI framework.",
		"description_zh": "用 Rust 写的原生 UI 框架",
		"problem_solved_zh": "不用为每个平台重写 UI",
		"tags": ["ui"],
		"stars": 833,
		"forks": 27,
		"score": 5994
	}`
	var in Input
	if err := json.Unmarshal([]byte(payload), &in); err != nil {
		t.Fatalf("解析前端入参失败: %v", err)
	}
	if in.Repo != "anomalyco/rune" || in.Source != "daily" {
		t.Fatalf("基础字段映射错误: %+v", in)
	}
	if in.RepoURL != "https://github.com/anomalyco/rune" {
		t.Errorf("repo_url 丢失: %q", in.RepoURL)
	}
	if in.DescriptionZh != "用 Rust 写的原生 UI 框架" {
		t.Errorf("description_zh 丢失: %q", in.DescriptionZh)
	}
	if in.ProblemSolvedZh != "不用为每个平台重写 UI" {
		t.Errorf("problem_solved_zh 丢失: %q", in.ProblemSolvedZh)
	}
	if in.Stars != 833 || in.Forks != 27 || in.Score != 5994 || len(in.Tags) != 1 {
		t.Errorf("数值/标签字段映射错误: %+v", in)
	}
	// 反向再确认一次：序列化出去的 key 也必须是 snake_case（Wails 生成绑定的依据）。
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("序列化 Input 失败: %v", err)
	}
	var keys map[string]any
	if err := json.Unmarshal(data, &keys); err != nil {
		t.Fatalf("解析序列化结果失败: %v", err)
	}
	for _, k := range []string{"repo_url", "description_zh", "problem_solved_zh"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("序列化结果缺少 key %q", k)
		}
	}
}

// TestFillInterpretation 验证解读回填只补空列，不覆盖已有内容、不动备注。
func TestFillInterpretation(t *testing.T) {
	svc := newTestService(t)
	if err := svc.Add(Input{Repo: "owner/alpha", DescriptionZh: "原有简介"}); err != nil {
		t.Fatalf("add alpha: %v", err)
	}
	if err := svc.Add(Input{Repo: "owner/beta"}); err != nil {
		t.Fatalf("add beta: %v", err)
	}
	if err := svc.SetNote("owner/alpha", "值得长期关注"); err != nil {
		t.Fatalf("set note: %v", err)
	}

	if err := svc.FillInterpretation("owner/alpha", "想覆盖的简介", "补上的问题"); err != nil {
		t.Fatalf("fill alpha: %v", err)
	}
	if err := svc.FillInterpretation("owner/beta", "新简介", "新问题"); err != nil {
		t.Fatalf("fill beta: %v", err)
	}

	list, err := svc.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	got := map[string]Favorite{}
	for _, f := range list {
		got[f.Repo] = f
	}
	if got["owner/alpha"].DescriptionZh != "原有简介" {
		t.Errorf("已有简介不应被覆盖: %q", got["owner/alpha"].DescriptionZh)
	}
	if got["owner/alpha"].ProblemSolvedZh != "补上的问题" {
		t.Errorf("空的 problem_solved_zh 应被补上: %q", got["owner/alpha"].ProblemSolvedZh)
	}
	if got["owner/alpha"].Note != "值得长期关注" {
		t.Errorf("备注不应被改动: %q", got["owner/alpha"].Note)
	}
	if got["owner/beta"].DescriptionZh != "新简介" || got["owner/beta"].ProblemSolvedZh != "新问题" {
		t.Errorf("两列都空时应全部补上: %+v", got["owner/beta"])
	}

	// 边界：空 repo 报错；未收藏的 repo、空解读内容都不报错且无副作用。
	if err := svc.FillInterpretation("", "x", "y"); err == nil {
		t.Fatal("空 repo 应报错")
	}
	if err := svc.FillInterpretation("owner/missing", "x", "y"); err != nil {
		t.Fatalf("未收藏的 repo 不应报错: %v", err)
	}
	if err := svc.FillInterpretation("owner/beta", "", ""); err != nil {
		t.Fatalf("空解读不应报错: %v", err)
	}
	list, _ = svc.List()
	for _, f := range list {
		if f.Repo == "owner/beta" && (f.DescriptionZh != "新简介" || f.ProblemSolvedZh != "新问题") {
			t.Errorf("空解读回填不应改动已有值: %+v", f)
		}
	}
}

// TestAddKeepsInterpretation 验证「重加收藏」不会把已生成的解读抹成空串。
func TestAddKeepsInterpretation(t *testing.T) {
	svc := newTestService(t)
	if err := svc.Add(Input{
		Repo: "owner/alpha", DescriptionZh: "中文简介", ProblemSolvedZh: "解决了什么", Stars: 100,
	}); err != nil {
		t.Fatalf("add: %v", err)
	}
	// 模拟从历史日期视图重新收藏：新快照没带解读，但数字字段应照常刷新。
	if err := svc.Add(Input{Repo: "owner/alpha", Stars: 200}); err != nil {
		t.Fatalf("re-add: %v", err)
	}
	list, _ := svc.List()
	f := list[0]
	if f.DescriptionZh != "中文简介" || f.ProblemSolvedZh != "解决了什么" {
		t.Errorf("重加不应抹掉解读: %+v", f)
	}
	if f.Stars != 200 {
		t.Errorf("重加仍应刷新其它快照字段: stars=%d", f.Stars)
	}
	// 新快照带了新解读时，按正常快照语义更新。
	if err := svc.Add(Input{Repo: "owner/alpha", DescriptionZh: "新简介"}); err != nil {
		t.Fatalf("re-add with new interp: %v", err)
	}
	list, _ = svc.List()
	if list[0].DescriptionZh != "新简介" {
		t.Errorf("新解读应生效: %q", list[0].DescriptionZh)
	}
}
