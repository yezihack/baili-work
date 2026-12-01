package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/yezihack/baili-work/internal/music"
)

// 用户视角：搜索「周杰伦」拿到曲目列表，封面、曲名、歌手、专辑与时长都正确
// 映射到绑定结构，且字段名为 snake_case（Wails 生成的前端类型依赖此契约）。
func TestMusicSearchMapsTracksWithSnakeCaseFields(t *testing.T) {
	cat := &fakeCatalog{searchResult: &music.SearchResult{Tracks: []*music.Track{
		{ID: "42", Title: "晴天", Artist: "周杰伦", Album: "叶惠美", CoverURL: "https://img.test/42", Duration: 269000},
		{ID: "43", Title: "七里香", Artist: "周杰伦", Album: "七里香", CoverURL: "https://img.test/43", Duration: 299000},
	}}}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("写入音乐凭证失败: %v", err)
	}

	got := a.MusicSearch("周杰伦")
	if got.Reason != musicReasonOK || len(got.Tracks) != 2 {
		t.Fatalf("搜索结果不正确: %+v", got)
	}
	first := got.Tracks[0]
	if first.ID != "42" || first.Title != "晴天" || first.Artist != "周杰伦" ||
		first.Album != "叶惠美" || first.CoverURL != "https://img.test/42" || first.Duration != 269000 {
		t.Fatalf("曲目字段映射不正确: %+v", first)
	}

	// 锁定 snake_case 绑定契约：不得出现 camelCase 字段名。
	blob, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("序列化搜索结果失败: %v", err)
	}
	for _, key := range []string{`"cover_url"`, `"duration_ms"`, `"reason"`, `"message"`, `"tracks"`} {
		if !strings.Contains(string(blob), key) {
			t.Fatalf("绑定结果缺少 snake_case 字段 %s: %s", key, blob)
		}
	}
	for _, key := range []string{`"coverUrl"`, `"durationMs"`} {
		if strings.Contains(string(blob), key) {
			t.Fatalf("绑定结果不应出现 camelCase 字段 %s: %s", key, blob)
		}
	}
}

// 用户视角：同一关键词的搜索结果区分曲目、歌单与歌手三类，各字段按 snake_case 映射。
func TestMusicSearchDistinguishesTracksPlaylistsAndArtists(t *testing.T) {
	cat := &fakeCatalog{searchResult: &music.SearchResult{
		Tracks: []*music.Track{
			{ID: "42", Title: "晴天", Artist: "周杰伦", Album: "叶惠美", CoverURL: "https://img.test/42", Duration: 269000},
		},
		Playlists: []*music.Playlist{
			{ID: "101", Name: "周杰伦精选", CoverURL: "https://img.test/101", TrackCount: 30},
		},
		Artists: []*music.Artist{
			{ID: "1001", Name: "周杰伦", CoverURL: "https://img.test/artist"},
		},
	}}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("写入音乐凭证失败: %v", err)
	}

	got := a.MusicSearch("周杰伦")
	if got.Reason != musicReasonOK {
		t.Fatalf("搜索结果不正确: %+v", got)
	}
	if len(got.Tracks) != 1 || len(got.Playlists) != 1 || len(got.Artists) != 1 {
		t.Fatalf("三类搜索结果都应返回: %+v", got)
	}
	if got.Tracks[0].ID != "42" {
		t.Fatalf("曲目映射不正确: %+v", got.Tracks[0])
	}
	playlist := got.Playlists[0]
	if playlist.ID != "101" || playlist.Name != "周杰伦精选" || playlist.CoverURL != "https://img.test/101" || playlist.TrackCount != 30 {
		t.Fatalf("歌单字段映射不正确: %+v", playlist)
	}
	artist := got.Artists[0]
	if artist.ID != "1001" || artist.Name != "周杰伦" || artist.CoverURL != "https://img.test/artist" {
		t.Fatalf("歌手字段映射不正确: %+v", artist)
	}

	blob, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("序列化搜索结果失败: %v", err)
	}
	for _, key := range []string{`"tracks"`, `"playlists"`, `"artists"`, `"track_count"`, `"cover_url"`, `"name"`} {
		if !strings.Contains(string(blob), key) {
			t.Fatalf("绑定结果缺少 snake_case 字段 %s: %s", key, blob)
		}
	}
	if strings.Contains(string(blob), "coverUrl") || strings.Contains(string(blob), "trackCount") {
		t.Fatalf("绑定结果不应出现 camelCase 字段: %s", blob)
	}
}

// 用户视角：无结果时给出空状态文案，而不是抛错或白屏。
func TestMusicSearchEmptyResult(t *testing.T) {
	a, _ := newMusicTestApp(t, &fakeCatalog{searchResult: &music.SearchResult{}})
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("写入音乐凭证失败: %v", err)
	}

	got := a.MusicSearch("一首不存在的歌")
	if got.Reason != musicReasonEmpty || len(got.Tracks) != 0 {
		t.Fatalf("空结果状态不正确: %+v", got)
	}
	if !strings.Contains(got.Message, "未找到") {
		t.Fatalf("空结果文案应可理解: %q", got.Message)
	}
}

// 用户视角：搜索失败按凭证失效 / 接口失效分别给出恢复动作，不抛原始错误。
func TestMusicSearchReportsDomainErrors(t *testing.T) {
	cases := []struct {
		name       string
		cat        *fakeCatalog
		loggedIn   bool
		wantReason string
		wantText   string
	}{
		{
			name:       "曲库服务不可用",
			cat:        &fakeCatalog{searchErr: music.ErrCatalogUnavailable},
			loggedIn:   true,
			wantReason: musicReasonUnavailable,
			wantText:   "暂不可用",
		},
		{
			name:       "音乐凭证失效",
			cat:        &fakeCatalog{searchErr: music.ErrCredentialInvalid},
			loggedIn:   true,
			wantReason: musicReasonCredentialInvalid,
			wantText:   "重新扫码",
		},
		{
			name:       "尚未登录",
			cat:        &fakeCatalog{},
			loggedIn:   false,
			wantReason: musicReasonLoggedOut,
			wantText:   "登录",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := newMusicTestApp(t, tc.cat)
			if tc.loggedIn {
				if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
					t.Fatalf("写入音乐凭证失败: %v", err)
				}
			}
			got := a.MusicSearch("关键词")
			if got.Reason != tc.wantReason {
				t.Fatalf("错误原因不正确: want=%s got=%+v", tc.wantReason, got)
			}
			if !strings.Contains(got.Message, tc.wantText) {
				t.Fatalf("错误文案应可理解并给出恢复动作: %q", got.Message)
			}
			if strings.Contains(got.Message, "chaunsin") || strings.Contains(got.Message, "request:") {
				t.Fatalf("不应上抛第三方库原始错误: %q", got.Message)
			}
		})
	}
}

// 用户视角：点击曲目后解析播放地址成功，前端拿到曲目标识与时长；
// 上游地址不出现在绑定结果中。
func TestMusicPlayResolvesAndHidesUpstreamURL(t *testing.T) {
	cat := &fakeCatalog{playURL: &music.PlayURL{
		URL: "https://cdn.test/secret-signed-url", Duration: 269000, ExpiresIn: 1200,
	}}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("写入音乐凭证失败: %v", err)
	}

	got := a.MusicPlay("42")
	if got.Reason != musicReasonOK || got.TrackID != "42" || got.Duration != 269000 {
		t.Fatalf("播放解析结果不正确: %+v", got)
	}
	blob, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("序列化播放结果失败: %v", err)
	}
	if strings.Contains(string(blob), "secret-signed-url") || strings.Contains(string(blob), "cdn.test") {
		t.Fatalf("上游播放地址不得越过绑定边界: %s", blob)
	}
	if !strings.Contains(string(blob), `"track_id"`) || !strings.Contains(string(blob), `"duration_ms"`) {
		t.Fatalf("播放结果字段应为 snake_case: %s", blob)
	}
}

// 用户视角：播放地址解析失败时按曲目不可播 / 接口失效 / 凭证失效分别给出文案。
func TestMusicPlayReportsDomainErrors(t *testing.T) {
	cases := []struct {
		name       string
		cat        *fakeCatalog
		loggedIn   bool
		wantReason string
		wantText   string
	}{
		{
			name:       "曲目不可播放",
			cat:        &fakeCatalog{playErr: music.ErrTrackUnavailable},
			loggedIn:   true,
			wantReason: musicReasonTrackUnavailable,
			wantText:   "换一首",
		},
		{
			name:       "曲库服务不可用",
			cat:        &fakeCatalog{playErr: music.ErrCatalogUnavailable},
			loggedIn:   true,
			wantReason: musicReasonUnavailable,
			wantText:   "稍后重试",
		},
		{
			name:       "音乐凭证失效",
			cat:        &fakeCatalog{playErr: music.ErrCredentialInvalid},
			loggedIn:   true,
			wantReason: musicReasonCredentialInvalid,
			wantText:   "重新扫码",
		},
		{
			name:       "尚未登录",
			cat:        &fakeCatalog{},
			loggedIn:   false,
			wantReason: musicReasonLoggedOut,
			wantText:   "登录",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := newMusicTestApp(t, tc.cat)
			if tc.loggedIn {
				if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
					t.Fatalf("写入音乐凭证失败: %v", err)
				}
			}
			got := a.MusicPlay("42")
			if got.Reason != tc.wantReason {
				t.Fatalf("错误原因不正确: want=%s got=%+v", tc.wantReason, got)
			}
			if !strings.Contains(got.Message, tc.wantText) {
				t.Fatalf("错误文案应可理解并给出恢复动作: %q", got.Message)
			}
			if strings.Contains(got.Message, "request:") || strings.Contains(got.Message, "403") {
				t.Fatalf("不应上抛原始错误: %q", got.Message)
			}
		})
	}
}
