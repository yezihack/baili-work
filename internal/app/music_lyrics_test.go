package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/yezihack/baili-work/internal/music"
)

// 逐字歌词替身：只覆盖歌词读取，其余曲库能力沿用通用替身，不依赖真实网络。
type lyricFakeCatalog struct {
	*fakeCatalog
	lyrics    *music.WordLyrics
	lyricsErr error
}

func (f *lyricFakeCatalog) GetWordLyrics(ctx context.Context, credential *music.Credential, trackID string) (*music.WordLyrics, error) {
	return f.lyrics, f.lyricsErr
}

// 用户视角：播放曲目时能拿到带时间轴的逐字歌词，字级起止时间都映射到绑定结构；
// 字段名保持 snake_case，不为前端引入 camelCase 的额外契约。
func TestMusicLyricsMapsWordTimelineWithSnakeCaseFields(t *testing.T) {
	cat := &lyricFakeCatalog{
		fakeCatalog: &fakeCatalog{},
		lyrics: &music.WordLyrics{
			TrackID: "42",
			Lines: []music.LyricLine{
				{
					StartMs: 1200,
					EndMs:   3600,
					Text:    "想说却还没说的",
					Words: []music.LyricWord{
						{Text: "想", StartMs: 1200, EndMs: 1500},
						{Text: "说", StartMs: 1500, EndMs: 1800},
					},
				},
				{
					StartMs: 4000,
					EndMs:   6500,
					Text:    "还很多",
					Words: []music.LyricWord{
						{Text: "还", StartMs: 4000, EndMs: 4300},
					},
				},
			},
		},
	}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-1", Cookie: "MUSIC_U=token"}); err != nil {
		t.Fatalf("写入音乐凭证失败: %v", err)
	}

	got := a.MusicLyrics("42")
	if got.Reason != musicReasonOK || got.TrackID != "42" || len(got.Lines) != 2 {
		t.Fatalf("逐字歌词读取结果不正确: %+v", got)
	}
	first := got.Lines[0]
	if first.StartMs != 1200 || first.EndMs != 3600 || first.Text != "想说却还没说的" {
		t.Fatalf("歌词行时间轴与文本映射不正确: %+v", first)
	}
	if len(first.Words) != 2 {
		t.Fatalf("字级时间轴映射不正确: %+v", first)
	}
	word := first.Words[1]
	if word.Text != "说" || word.StartMs != 1500 || word.EndMs != 1800 {
		t.Fatalf("字词时间区间映射不正确: %+v", word)
	}

	blob, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("序列化歌词结果失败: %v", err)
	}
	for _, key := range []string{`"track_id"`, `"lines"`, `"start_ms"`, `"end_ms"`, `"words"`, `"text"`, `"reason"`, `"message"`} {
		if !strings.Contains(string(blob), key) {
			t.Fatalf("绑定结果缺少 snake_case 字段 %s: %s", key, blob)
		}
	}
	for _, key := range []string{`"trackId"`, `"startMs"`, `"endMs"`} {
		if strings.Contains(string(blob), key) {
			t.Fatalf("绑定结果不应出现 camelCase 字段 %s: %s", key, blob)
		}
	}
}

// 用户视角：无歌词与歌词加载失败都返回可渲染的空状态与可理解文案，
// 不上抛第三方库原始错误，也不影响播放器继续播放。
func TestMusicLyricsEmptyAndDomainErrors(t *testing.T) {
	cases := []struct {
		name       string
		trackID    string
		cat        *lyricFakeCatalog
		loggedIn   bool
		wantReason string
		wantText   string
		noRawErr   bool
	}{
		{
			name:       "曲目暂无歌词",
			trackID:    "42",
			cat:        &lyricFakeCatalog{fakeCatalog: &fakeCatalog{}, lyrics: &music.WordLyrics{TrackID: "42"}},
			loggedIn:   true,
			wantReason: musicReasonEmpty,
			wantText:   "暂无歌词",
		},
		{
			name:       "曲库服务不可用",
			trackID:    "42",
			cat:        &lyricFakeCatalog{fakeCatalog: &fakeCatalog{}, lyricsErr: music.ErrCatalogUnavailable},
			loggedIn:   true,
			wantReason: musicReasonUnavailable,
			wantText:   "稍后重试",
		},
		{
			name:       "音乐凭证失效",
			trackID:    "42",
			cat:        &lyricFakeCatalog{fakeCatalog: &fakeCatalog{}, lyricsErr: music.ErrCredentialInvalid},
			loggedIn:   true,
			wantReason: musicReasonCredentialInvalid,
			wantText:   "重新扫码",
		},
		{
			name:       "尚未登录",
			trackID:    "42",
			cat:        &lyricFakeCatalog{fakeCatalog: &fakeCatalog{}},
			loggedIn:   false,
			wantReason: musicReasonLoggedOut,
			wantText:   "登录",
		},
		{
			name:       "未选择曲目",
			trackID:    "   ",
			cat:        &lyricFakeCatalog{fakeCatalog: &fakeCatalog{}},
			loggedIn:   true,
			wantReason: musicReasonTrackUnavailable,
			wantText:   "未选择曲目",
		},
		{
			name:       "原始错误不上抛",
			trackID:    "42",
			cat:        &lyricFakeCatalog{fakeCatalog: &fakeCatalog{}, lyricsErr: fmt.Errorf("request: 403 secret detail")},
			loggedIn:   true,
			wantReason: musicReasonUnavailable,
			wantText:   "稍后重试",
			noRawErr:   true,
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
			got := a.MusicLyrics(tc.trackID)
			if got.Reason != tc.wantReason {
				t.Fatalf("错误原因不正确: want=%s got=%+v", tc.wantReason, got)
			}
			if !strings.Contains(got.Message, tc.wantText) {
				t.Fatalf("文案应可理解并给出恢复动作: %q", got.Message)
			}
			if got.Lines == nil {
				t.Fatal("空状态也应返回非 nil 的行切片，前端可直接渲染")
			}
			if tc.noRawErr && (strings.Contains(got.Message, "request:") || strings.Contains(got.Message, "403")) {
				t.Fatalf("不应上抛第三方库原始错误: %q", got.Message)
			}
		})
	}
}
