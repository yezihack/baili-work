package liked

import (
	"path/filepath"
	"testing"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	path := filepath.Join(t.TempDir(), "liked-test.db")
	svc, err := New(path)
	if err != nil {
		t.Fatalf("open liked service: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	return svc
}

func TestAddListRemoveExists(t *testing.T) {
	svc := newTestService(t)

	// 空 track_id 应被拒绝
	if err := svc.Add(Track{TrackID: "  "}); err == nil {
		t.Fatalf("空 track_id 应被拒绝")
	}

	first := Track{TrackID: "1001", Title: "晴天", Artist: "周杰伦", Album: "叶惠美", CoverURL: "http://x/1.jpg", Duration: 269000}
	if err := svc.Add(first); err != nil {
		t.Fatalf("add first: %v", err)
	}
	if err := svc.Add(Track{TrackID: "1002", Title: "稻香"}); err != nil {
		t.Fatalf("add second: %v", err)
	}

	exists, err := svc.Exists("1001")
	if err != nil || !exists {
		t.Fatalf("exists 1001 = %v, %v; want true", exists, err)
	}
	exists, err = svc.Exists("9999")
	if err != nil || exists {
		t.Fatalf("exists 9999 = %v, %v; want false", exists, err)
	}

	list, err := svc.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 tracks, got %d", len(list))
	}
	if list[0].TrackID != "1002" {
		t.Fatalf("最近红心的应在最前，got %s", list[0].TrackID)
	}
	if list[1].Title != "晴天" || list[1].Artist != "周杰伦" || list[1].Duration != 269000 {
		t.Fatalf("快照字段丢失: %+v", list[1])
	}
}

func TestAddIdempotentKeepsCreatedAt(t *testing.T) {
	svc := newTestService(t)
	if err := svc.Add(Track{TrackID: "2001", Title: "旧标题"}); err != nil {
		t.Fatalf("add: %v", err)
	}
	before, err := svc.List()
	if err != nil || len(before) != 1 {
		t.Fatalf("list before: %+v, %v", before, err)
	}
	createdAt := before[0].CreatedAt

	// 重复红心：更新展示字段但保留首次时间
	if err := svc.Add(Track{TrackID: "2001", Title: "新标题", Artist: "新歌手"}); err != nil {
		t.Fatalf("re-add: %v", err)
	}
	after, err := svc.List()
	if err != nil {
		t.Fatalf("list after: %v", err)
	}
	if len(after) != 1 {
		t.Fatalf("重复红心不应产生新行, got %d", len(after))
	}
	if after[0].Title != "新标题" || after[0].Artist != "新歌手" {
		t.Fatalf("展示快照未更新: %+v", after[0])
	}
	if after[0].CreatedAt != createdAt {
		t.Fatalf("重复红心不应改变首次时间: %d -> %d", createdAt, after[0].CreatedAt)
	}
}

func TestRemoveIdempotent(t *testing.T) {
	svc := newTestService(t)
	if err := svc.Add(Track{TrackID: "3001", Title: "曲目"}); err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := svc.Remove("3001"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if err := svc.Remove("3001"); err != nil {
		t.Fatalf("重复 remove 应幂等: %v", err)
	}
	list, err := svc.List()
	if err != nil || len(list) != 0 {
		t.Fatalf("after remove list = %+v, %v; want empty", list, err)
	}
}
