package app

import (
	"encoding/json"
	"strings"
	"testing"

	"workbench/internal/music"
)

// 用户视角：在「我创建的 / 我收藏的」之间切换，拿到各自的歌单卡片数据，
// 封面、名称与曲目数都正确映射到绑定结构，且不泄漏第三方库字段。
func TestMusicPlaylistsListsCreatedAndCollected(t *testing.T) {
	cat := &fakeCatalog{playlists: map[string][]*music.Playlist{
		music.PlaylistKindCreated: {
			{ID: "101", Name: "我喜欢的音乐", CoverURL: "https://img.test/101", TrackCount: 42, Ownership: music.PlaylistKindCreated},
			{ID: "102", Name: "通勤", CoverURL: "https://img.test/102", TrackCount: 18, Ownership: music.PlaylistKindCreated},
		},
		music.PlaylistKindCollected: {
			{ID: "201", Name: "深夜电台", CoverURL: "https://img.test/201", TrackCount: 66, Ownership: music.PlaylistKindCollected},
		},
	}}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("写入音乐凭证失败: %v", err)
	}

	created := a.MusicPlaylists(music.PlaylistKindCreated)
	if created.Reason != musicReasonOK || len(created.Playlists) != 2 {
		t.Fatalf("我创建的歌单列表不正确: %+v", created)
	}
	first := created.Playlists[0]
	if first.ID != "101" || first.Name != "我喜欢的音乐" || first.CoverURL != "https://img.test/101" ||
		first.TrackCount != 42 || first.Ownership != music.PlaylistKindCreated {
		t.Fatalf("歌单字段映射不正确: %+v", first)
	}
	if created.Playlists[1].ID != "102" {
		t.Fatalf("第二张歌单不正确: %+v", created.Playlists[1])
	}

	collected := a.MusicPlaylists(music.PlaylistKindCollected)
	if collected.Reason != musicReasonOK || len(collected.Playlists) != 1 {
		t.Fatalf("我收藏的歌单列表不正确: %+v", collected)
	}
	if collected.Playlists[0].ID != "201" || collected.Playlists[0].Ownership != music.PlaylistKindCollected {
		t.Fatalf("收藏歌单归属不正确: %+v", collected.Playlists[0])
	}

	// 锁定 snake_case 绑定契约，Wails 生成的前端类型依赖此形状。
	blob, err := json.Marshal(created)
	if err != nil {
		t.Fatalf("序列化歌单列表失败: %v", err)
	}
	for _, key := range []string{`"playlists"`, `"cover_url"`, `"track_count"`, `"reason"`, `"message"`} {
		if !strings.Contains(string(blob), key) {
			t.Fatalf("绑定结果缺少 snake_case 字段 %s: %s", key, blob)
		}
	}
}

// 用户视角：点进歌单详情，按云端顺序看到全部曲目，字段正确映射且上游地址不泄漏。
func TestMusicPlaylistDetailMapsOrderedTracks(t *testing.T) {
	cat := &fakeCatalog{playlistDetail: &music.PlaylistDetail{
		Playlist: &music.Playlist{ID: "101", Name: "通勤", CoverURL: "https://img.test/101", TrackCount: 2, Ownership: music.PlaylistKindCreated},
		Tracks: []*music.Track{
			{ID: "42", Title: "晴天", Artist: "周杰伦", Album: "叶惠美", CoverURL: "https://img.test/42", Duration: 269000},
			{ID: "43", Title: "七里香", Artist: "周杰伦", Album: "七里香", CoverURL: "https://img.test/43", Duration: 299000},
		},
	}}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("写入音乐凭证失败: %v", err)
	}

	got := a.MusicPlaylistDetail("101")
	if got.Reason != musicReasonOK || len(got.Tracks) != 2 {
		t.Fatalf("歌单详情不正确: %+v", got)
	}
	if got.Playlist.ID != "101" || got.Playlist.Name != "通勤" || got.Playlist.TrackCount != 2 {
		t.Fatalf("歌单元信息不正确: %+v", got.Playlist)
	}
	if got.Tracks[0].ID != "42" || got.Tracks[0].Title != "晴天" || got.Tracks[0].CoverURL != "https://img.test/42" ||
		got.Tracks[0].Duration != 269000 {
		t.Fatalf("曲目字段映射不正确: %+v", got.Tracks[0])
	}
	if got.Tracks[1].ID != "43" {
		t.Fatalf("曲目顺序不正确: %+v", got.Tracks)
	}

	blob, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("序列化歌单详情失败: %v", err)
	}
	for _, key := range []string{`"playlist"`, `"tracks"`, `"cover_url"`, `"duration_ms"`, `"reason"`} {
		if !strings.Contains(string(blob), key) {
			t.Fatalf("绑定结果缺少 snake_case 字段 %s: %s", key, blob)
		}
	}
	if strings.Contains(string(blob), "MUSIC_U") {
		t.Fatalf("歌单详情不得泄漏凭证原文: %s", blob)
	}
}

// 用户视角：歌单读取失败、凭证失效与歌单不存在分别给出可理解文案，不抛原始错误。
func TestMusicPlaylistDetailReportsDomainErrors(t *testing.T) {
	cases := []struct {
		name       string
		cat        *fakeCatalog
		loggedIn   bool
		wantReason string
		wantText   string
	}{
		{name: "曲库服务不可用", cat: &fakeCatalog{playlistDetailErr: music.ErrCatalogUnavailable}, loggedIn: true, wantReason: musicReasonUnavailable, wantText: "稍后重试"},
		{name: "凭证失效", cat: &fakeCatalog{playlistDetailErr: music.ErrCredentialInvalid}, loggedIn: true, wantReason: musicReasonCredentialInvalid, wantText: "重新扫码"},
		{name: "歌单不存在", cat: &fakeCatalog{playlistDetailErr: music.ErrPlaylistUnavailable}, loggedIn: true, wantReason: musicReasonPlaylistUnavailable, wantText: "重新选择"},
		{name: "尚未登录", cat: &fakeCatalog{}, loggedIn: false, wantReason: musicReasonLoggedOut, wantText: "登录"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := newMusicTestApp(t, tc.cat)
			if tc.loggedIn {
				if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
					t.Fatalf("写入音乐凭证失败: %v", err)
				}
			}
			got := a.MusicPlaylistDetail("101")
			if got.Reason != tc.wantReason {
				t.Fatalf("错误原因不正确: want=%s got=%+v", tc.wantReason, got)
			}
			if !strings.Contains(got.Message, tc.wantText) {
				t.Fatalf("错误文案应可理解并给出恢复动作: %q", got.Message)
			}
			if strings.Contains(got.Message, "request:") || strings.Contains(got.Message, "chaunsin") {
				t.Fatalf("不应上抛第三方库原始错误: %q", got.Message)
			}
		})
	}
}

// 用户视角：点「播放全部」后，整张歌单的曲目按云端顺序返回给前端填充播放队列，
// 首曲同时完成播放地址解析；上游地址不得越过绑定边界。
func TestMusicPlayAllFillsOrderedQueueAndResolvesFirstTrack(t *testing.T) {
	cat := &fakeCatalog{
		playlistDetail: &music.PlaylistDetail{
			Playlist: &music.Playlist{ID: "101", Name: "通勤", TrackCount: 3, Ownership: music.PlaylistKindCreated},
			Tracks: []*music.Track{
				{ID: "42", Title: "晴天", Artist: "周杰伦", Duration: 269000},
				{ID: "43", Title: "七里香", Artist: "周杰伦", Duration: 299000},
				{ID: "44", Title: "稻香", Artist: "周杰伦", Duration: 223000},
			},
		},
		playURL: &music.PlayURL{URL: "https://cdn.test/secret-signed-url", Duration: 269000, ExpiresIn: 1200},
	}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("写入音乐凭证失败: %v", err)
	}

	got := a.MusicPlayAll("101")
	if got.Reason != musicReasonOK || len(got.Tracks) != 3 {
		t.Fatalf("批量播放结果不正确: %+v", got)
	}
	if got.PlaylistID != "101" || got.Tracks[0].ID != "42" || got.Tracks[1].ID != "43" || got.Tracks[2].ID != "44" {
		t.Fatalf("队列曲目顺序不正确: %+v", got.Tracks)
	}
	if got.First.Reason != musicReasonOK || got.First.TrackID != "42" || got.First.Duration != 269000 {
		t.Fatalf("首曲播放解析不正确: %+v", got.First)
	}
	blob, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("序列化批量播放结果失败: %v", err)
	}
	if strings.Contains(string(blob), "secret-signed-url") || strings.Contains(string(blob), "cdn.test") {
		t.Fatalf("上游播放地址不得越过绑定边界: %s", blob)
	}
	for _, key := range []string{`"playlist_id"`, `"tracks"`, `"first"`, `"track_id"`, `"reason"`} {
		if !strings.Contains(string(blob), key) {
			t.Fatalf("绑定结果缺少 snake_case 字段 %s: %s", key, blob)
		}
	}
}

// 用户视角：首曲不可播时仍把整张歌单填入队列，提示用户可换一首，而不是整页失败。
func TestMusicPlayAllKeepsQueueWhenFirstTrackUnavailable(t *testing.T) {
	cat := &fakeCatalog{
		playlistDetail: &music.PlaylistDetail{
			Playlist: &music.Playlist{ID: "101", Name: "通勤", TrackCount: 2, Ownership: music.PlaylistKindCreated},
			Tracks: []*music.Track{
				{ID: "42", Title: "晴天", Duration: 269000},
				{ID: "43", Title: "七里香", Duration: 299000},
			},
		},
		playErr: music.ErrTrackUnavailable,
	}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("写入音乐凭证失败: %v", err)
	}

	got := a.MusicPlayAll("101")
	if got.Reason != musicReasonOK || len(got.Tracks) != 2 {
		t.Fatalf("首曲不可播不应清空队列: %+v", got)
	}
	if got.First.Reason != musicReasonTrackUnavailable {
		t.Fatalf("应给出首曲不可播原因: %+v", got.First)
	}
	if !strings.Contains(got.Message, "换一首") {
		t.Fatalf("应提示用户可换一首: %q", got.Message)
	}
}

// 用户视角：歌单读取失败时给出可理解文案，不返回半截队列。
func TestMusicPlayAllReportsDetailError(t *testing.T) {
	a, _ := newMusicTestApp(t, &fakeCatalog{playlistDetailErr: music.ErrCredentialInvalid})
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("写入音乐凭证失败: %v", err)
	}
	got := a.MusicPlayAll("101")
	if got.Reason != musicReasonCredentialInvalid || len(got.Tracks) != 0 {
		t.Fatalf("详情失败时不应返回队列: %+v", got)
	}
	if !strings.Contains(got.Message, "重新扫码") {
		t.Fatalf("错误文案应给出恢复动作: %q", got.Message)
	}
}
