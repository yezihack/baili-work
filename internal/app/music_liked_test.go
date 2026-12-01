package app

import (
	"errors"
	"testing"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/music"
)

// 用户视角：红心曲目先落本地，云端同步成功时给出完整反馈；
// 列表 / 状态读取不依赖登录态与网络。
func TestMusicLikeSetPersistsLocallyAndSyncsCloud(t *testing.T) {
	cat := &fakeCatalog{}
	a, _ := newMusicTestApp(t, cat)
	// 写入凭证，令云端同步分支生效
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("save credential: %v", err)
	}

	res := a.MusicLikeSet("5001", "晴天", "周杰伦", "叶惠美", "http://x/1.jpg", 269000, true)
	if res.Reason != musicReasonOK || !res.Liked || !res.CloudSynced {
		t.Fatalf("like result = %+v; want ok + liked + cloud synced", res)
	}

	state := a.MusicLikeState()
	if len(state.IDs) != 1 || state.IDs[0] != "5001" {
		t.Fatalf("like state = %+v; want [5001]", state)
	}
	list := a.MusicLikedList()
	if list.Reason != musicReasonOK || len(list.Tracks) != 1 {
		t.Fatalf("liked list = %+v; want 1 track", list)
	}
	if list.Tracks[0].Title != "晴天" || list.Tracks[0].Duration != 269000 {
		t.Fatalf("liked snapshot lost: %+v", list.Tracks[0])
	}

	// 取消红心：本地移除，云端同步
	res = a.MusicLikeSet("5001", "晴天", "周杰伦", "叶惠美", "http://x/1.jpg", 269000, false)
	if res.Reason != musicReasonOK || res.Liked || !res.CloudSynced {
		t.Fatalf("unlike result = %+v; want ok + not liked + cloud synced", res)
	}
	state = a.MusicLikeState()
	if len(state.IDs) != 0 {
		t.Fatalf("after unlike state = %+v; want empty", state)
	}
}

// 用户视角：未登录时红心仍保存到本地，云端失败不影响本地结果（本地为准）。
func TestMusicLikeSetCloudFailureKeepsLocal(t *testing.T) {
	cat := &fakeCatalog{setTrackLikeErr: errors.New("非官方接口失效")}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("save credential: %v", err)
	}

	res := a.MusicLikeSet("6001", "稻香", "周杰伦", "", "", 223000, true)
	if res.Reason != musicReasonOK || !res.Liked {
		t.Fatalf("like result = %+v; want local success", res)
	}
	if res.CloudSynced {
		t.Fatalf("cloud sync should be false on failure: %+v", res)
	}
	if res.CloudMessage == "" {
		t.Fatalf("cloud failure should surface a hint: %+v", res)
	}
	list := a.MusicLikedList()
	if len(list.Tracks) != 1 || list.Tracks[0].TrackID != "6001" {
		t.Fatalf("local like should survive cloud failure: %+v", list)
	}
}

// 用户视角：完全未登录时红心保存到本地，并提示登录后同步。
func TestMusicLikeSetLoggedOutKeepsLocal(t *testing.T) {
	a, _ := newMusicTestApp(t, &fakeCatalog{})
	res := a.MusicLikeSet("7001", "夜曲", "周杰伦", "", "", 200000, true)
	if res.Reason != musicReasonOK || !res.Liked || res.CloudSynced {
		t.Fatalf("like result = %+v; want local success without cloud", res)
	}
	if a.MusicLikeState().Reason != musicReasonOK {
		t.Fatalf("state should be available when logged out")
	}
}

// 本地库不可用（nil 服务）时红心写入返回明确失败，不误报成功。
func TestMusicLikeSetWithoutStoreFails(t *testing.T) {
	a := &App{log: zerolog.Nop(), musicCatalog: &fakeCatalog{}}
	res := a.MusicLikeSet("8001", "曲目", "", "", "", 0, true)
	if res.Reason != musicReasonUnavailable || res.Liked {
		t.Fatalf("like without store = %+v; want unavailable", res)
	}
}
