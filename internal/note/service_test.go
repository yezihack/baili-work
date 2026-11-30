package note

import (
	"database/sql"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "test.db")+"?_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	svc, err := NewWithDB(db, filepath.Join(dir, "assets"))
	if err != nil {
		t.Fatalf("初始化笔记服务失败: %v", err)
	}
	return svc
}

func TestNewWithDBIsIdempotent(t *testing.T) {
	svc := newTestService(t)
	if _, err := NewWithDB(svc.db, svc.assetsDir); err != nil {
		t.Fatalf("重复初始化失败: %v", err)
	}
	// 模拟旧库：删掉 deleted_at 列不可用，这里只验证重复执行不报错。
}

func TestCreateGetUpdate(t *testing.T) {
	svc := newTestService(t)
	n, err := svc.Create("   ")
	if err != nil {
		t.Fatalf("新建失败: %v", err)
	}
	if n.Title != "无标题笔记" {
		t.Fatalf("默认标题错误: %q", n.Title)
	}
	body := "# 标题\n\n```go\nfmt.Println(\"hi\")\n```\n"
	if err := svc.Update(n.ID, "我的笔记", body, `["想法","代码","想法"]`); err != nil {
		t.Fatalf("更新失败: %v", err)
	}
	got, err := svc.Get(n.ID)
	if err != nil {
		t.Fatalf("读取失败: %v", err)
	}
	if got.Title != "我的笔记" || got.Body != body {
		t.Fatalf("内容不符: title=%q body=%q", got.Title, got.Body)
	}
	if len(got.Tags) != 2 || got.Tags[0] != "想法" || got.Tags[1] != "代码" {
		t.Fatalf("标签去重失败: %#v", got.Tags)
	}
	if got.CreatedAt <= 0 || got.UpdatedAt < got.CreatedAt {
		t.Fatalf("时间戳异常: created=%d updated=%d", got.CreatedAt, got.UpdatedAt)
	}
}

func TestSoftDeleteRestorePurge(t *testing.T) {
	svc := newTestService(t)
	n, _ := svc.Create("待删除")
	if err := svc.SoftDelete(n.ID); err != nil {
		t.Fatalf("软删除失败: %v", err)
	}
	if _, err := svc.Get(n.ID); err != ErrNotFound {
		t.Fatalf("软删除后仍能读取: %v", err)
	}
	list, err := svc.List(ListOptions{IncludeDeleted: true})
	if err != nil || len(list) != 1 {
		t.Fatalf("回收站列表错误: len=%d err=%v", len(list), err)
	}
	if err := svc.Restore(n.ID); err != nil {
		t.Fatalf("恢复失败: %v", err)
	}
	list, _ = svc.List(ListOptions{})
	if len(list) != 1 {
		t.Fatalf("恢复后列表为空")
	}
	if err := svc.Purge(n.ID); err != nil {
		t.Fatalf("彻底删除失败: %v", err)
	}
	if _, err := svc.Get(n.ID); err != ErrNotFound {
		t.Fatalf("彻底删除后仍能读取")
	}
}

func TestListSearchAndTag(t *testing.T) {
	svc := newTestService(t)
	a, _ := svc.Create("Go 笔记")
	_ = svc.Update(a.ID, "Go 笔记", "一段代码 ```go fmt.Println```", `["代码"]`)
	b, _ := svc.Create("日记")
	_ = svc.Update(b.ID, "日记", "今天天气不错", `["生活"]`)

	list, err := svc.List(ListOptions{Query: "fmt.Println"})
	if err != nil || len(list) != 1 || list[0].ID != a.ID {
		t.Fatalf("正文搜索失败: %#v err=%v", list, err)
	}
	list, _ = svc.List(ListOptions{Tag: "生活"})
	if len(list) != 1 || list[0].ID != b.ID {
		t.Fatalf("标签筛选失败: %#v", list)
	}
	list, _ = svc.List(ListOptions{Query: "%"})
	if len(list) != 0 {
		t.Fatalf("LIKE 通配符未转义: %#v", list)
	}
	list, _ = svc.List(ListOptions{})
	for _, item := range list {
		if item.Excerpt == "" || strings.Contains(item.Excerpt, "```") {
			t.Fatalf("摘要异常: %q", item.Excerpt)
		}
	}
}

func TestSaveAssetValidation(t *testing.T) {
	svc := newTestService(t)
	png := base64.StdEncoding.EncodeToString([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 1, 2})
	ref, err := svc.SaveAsset(png, ".PNG")
	if err != nil {
		t.Fatalf("保存 PNG 失败: %v", err)
	}
	if !strings.HasPrefix(ref, AssetRefPrefix) || !strings.HasSuffix(ref, ".png") {
		t.Fatalf("引用格式错误: %q", ref)
	}
	path := filepath.Join(svc.assetsDir, strings.TrimPrefix(ref, AssetRefPrefix))
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("图片文件未落盘: %v", err)
	}
	if _, err := svc.SaveAsset(png, "exe"); err != ErrAssetType {
		t.Fatalf("未拒绝非法格式: %v", err)
	}
	if _, err := svc.SaveAsset(base64.StdEncoding.EncodeToString([]byte("not an image")), "png"); err != ErrAssetType {
		t.Fatalf("未拒绝伪造图片: %v", err)
	}
	tooBig := make([]byte, MaxAssetBytes+1)
	copy(tooBig, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	if _, err := svc.SaveAsset(base64.StdEncoding.EncodeToString(tooBig), "png"); err != ErrAssetTooLarge {
		t.Fatalf("未拒绝超大图片: %v", err)
	}
}

func TestAssetMiddlewareServesOnlyValidNames(t *testing.T) {
	svc := newTestService(t)
	png := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 1, 2, 3}
	ref, err := svc.SaveAsset(base64.StdEncoding.EncodeToString(png), "png")
	if err != nil {
		t.Fatalf("保存图片失败: %v", err)
	}
	name := strings.TrimPrefix(ref, AssetRefPrefix)
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	h := svc.AssetMiddleware(next)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, AssetURLPrefix+name, nil))
	if rec.Code != http.StatusOK || rec.Body.Bytes()[0] != 0x89 {
		t.Fatalf("图片未正确返回: code=%d body=%x", rec.Code, rec.Body.Bytes())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("Content-Type 错误: %q", ct)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, AssetURLPrefix+"../secret.txt", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("路径穿越未被拦截: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/other", nil))
	if rec.Code != http.StatusTeapot {
		t.Fatalf("非图片请求未透传: %d", rec.Code)
	}
}

func TestDeletedAtMigrationOnLegacyTable(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, _ = db.Exec(`CREATE TABLE journal (
		id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT, body TEXT, tags TEXT,
		created_at TIMESTAMP NOT NULL, updated_at TIMESTAMP NOT NULL)`)
	now := time.Now().Unix()
	_, _ = db.Exec(`INSERT INTO journal(title, body, tags, created_at, updated_at) VALUES(?,?,?,?,?)`,
		"旧笔记", "旧正文", `["旧"]`, now, now)
	if _, err := NewWithDB(db, filepath.Join(dir, "assets")); err != nil {
		t.Fatalf("旧库迁移失败: %v", err)
	}
	list, err := NewWithDB(db, filepath.Join(dir, "assets"))
	if err != nil {
		t.Fatal(err)
	}
	items, err := list.List(ListOptions{})
	if err != nil || len(items) != 1 || items[0].Title != "旧笔记" {
		t.Fatalf("旧数据读取失败: %#v err=%v", items, err)
	}
}
