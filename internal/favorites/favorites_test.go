package favorites

import (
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
