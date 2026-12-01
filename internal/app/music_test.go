package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/music"
	"github.com/yezihack/baili-work/internal/music/liked"
	"github.com/yezihack/baili-work/internal/store"
)

// fakeCatalog 是曲库服务的替身：按预设顺序吐出扫码状态，不依赖真实网络。
type fakeCatalog struct {
	qr           *music.QRCode
	progress     []*music.QRProgress
	calls        int
	verifyErr    error
	searchResult *music.SearchResult
	searchErr    error
	playURL      *music.PlayURL
	playErr      error
	// ticket 03：歌单浏览与批量播放（只新增字段，不改动 ticket 01/02 的替身行为）
	playlists         map[string][]*music.Playlist
	playlistErr       error
	playlistDetail    *music.PlaylistDetail
	playlistDetailErr error
	lyrics            *music.WordLyrics
	lyricsErr         error
	discovery         *music.Discovery
	discoveryErr      error
	setTrackLikeErr   error
}

func (f *fakeCatalog) CreateQRCode(ctx context.Context) (*music.QRCode, error) {
	return f.qr, nil
}

func (f *fakeCatalog) QueryQRCode(ctx context.Context, key string) (*music.QRProgress, error) {
	if len(f.progress) == 0 {
		return &music.QRProgress{Key: key, Status: music.QRStatusExpired}, nil
	}
	if f.calls >= len(f.progress) {
		return f.progress[len(f.progress)-1], nil
	}
	p := f.progress[f.calls]
	f.calls++
	return p, nil
}

func (f *fakeCatalog) VerifyCredential(ctx context.Context, credential *music.Credential) error {
	return f.verifyErr
}

func (f *fakeCatalog) Search(ctx context.Context, credential *music.Credential, keyword string, limit int) (*music.SearchResult, error) {
	return f.searchResult, f.searchErr
}

func (f *fakeCatalog) GetPlayURL(ctx context.Context, credential *music.Credential, trackID string) (*music.PlayURL, error) {
	return f.playURL, f.playErr
}

// ticket 03：歌单列表按归属返回替身数据，不依赖真实网络。
func (f *fakeCatalog) ListPlaylists(ctx context.Context, credential *music.Credential, kind string) ([]*music.Playlist, error) {
	return f.playlists[kind], f.playlistErr
}

// ticket 03：歌单详情返回替身数据，不依赖真实网络。
func (f *fakeCatalog) GetPlaylistDetail(ctx context.Context, credential *music.Credential, playlistID string) (*music.PlaylistDetail, error) {
	return f.playlistDetail, f.playlistDetailErr
}

func (f *fakeCatalog) GetWordLyrics(ctx context.Context, credential *music.Credential, trackID string) (*music.WordLyrics, error) {
	return f.lyrics, f.lyricsErr
}

func (f *fakeCatalog) GetDiscovery(ctx context.Context, credential *music.Credential) (*music.Discovery, error) {
	return f.discovery, f.discoveryErr
}

// 红心同步替身：记录最近一次调用，不依赖真实网络。
func (f *fakeCatalog) SetTrackLike(ctx context.Context, credential *music.Credential, trackID string, like bool) error {
	return f.setTrackLikeErr
}

func newMusicTestApp(t *testing.T, catalog music.Catalog) (*App, *store.Store) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"), nil)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	likedSvc, err := liked.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("初始化红心表失败: %v", err)
	}
	cfg := config.Default()
	cfg.ConfigFilePath = filepath.Join(dir, "config.yaml")
	return &App{cfg: cfg, store: st, log: zerolog.Nop(), musicCatalog: catalog, musicLiked: likedSvc}, st
}

// 用户视角：发起扫码 → 等待扫码 → 待确认 → 成功；成功后音乐凭证加密落库，
// 二维码内容与凭证原文都不得下发前端。
func TestMusicQRLoginFlowPersistsCredential(t *testing.T) {
	cat := &fakeCatalog{
		qr: &music.QRCode{Key: "k-1", URL: "https://example.test/qr", ExpiresIn: 180, Status: music.QRStatusWaitingScan},
		progress: []*music.QRProgress{
			{Key: "k-1", Status: music.QRStatusWaitingScan},
			{Key: "k-1", Status: music.QRStatusWaitingConfirm},
			{Key: "k-1", Status: music.QRStatusSuccess, Credential: &music.Credential{
				UserID: "u-1", Nickname: "小王", Cookie: "MUSIC_U=secret-cookie",
			}},
		},
	}
	a, st := newMusicTestApp(t, cat)

	session, err := a.MusicQRStart()
	if err != nil {
		t.Fatalf("发起扫码登录失败: %v", err)
	}
	if session.Key != "k-1" || session.QRURL != "https://example.test/qr" {
		t.Fatalf("二维码内容不正确: %+v", session)
	}
	if session.Status != music.QRStatusWaitingScan || session.ExpiresIn != 180 {
		t.Fatalf("初始状态与倒计时不正确: %+v", session)
	}
	if !strings.Contains(session.Message, "扫码") {
		t.Fatalf("初始状态应给出扫码引导，实际: %q", session.Message)
	}

	waiting, err := a.MusicQRCheck("k-1")
	if err != nil || waiting.Status != music.QRStatusWaitingScan {
		t.Fatalf("等待扫码状态不正确: %+v err=%v", waiting, err)
	}
	confirm, err := a.MusicQRCheck("k-1")
	if err != nil || confirm.Status != music.QRStatusWaitingConfirm {
		t.Fatalf("待确认状态不正确: %+v err=%v", confirm, err)
	}
	success, err := a.MusicQRCheck("k-1")
	if err != nil {
		t.Fatalf("确认登录失败: %v", err)
	}
	if success.Status != music.QRStatusSuccess || !success.LoggedIn {
		t.Fatalf("成功状态应标识已登录: %+v", success)
	}
	if strings.Contains(success.Message, "secret-cookie") || strings.Contains(success.Message, "MUSIC_U") {
		t.Fatalf("状态文案不得泄漏凭证原文: %q", success.Message)
	}

	// 音乐凭证落在独立 secrets 键位，解密读回正确。
	credJSON, ok, err := st.GetSecret(store.SecretMusicCredential)
	if err != nil || !ok {
		t.Fatalf("音乐凭证未落库: ok=%v err=%v", ok, err)
	}
	if !strings.Contains(credJSON, "secret-cookie") || !strings.Contains(credJSON, "u-1") {
		t.Fatalf("解密后的音乐凭证内容不正确: %s", credJSON)
	}

	// settings 表不应出现凭证明文。
	rows, err := st.DB().Query("SELECT v FROM settings")
	if err != nil {
		t.Fatalf("读取 settings 失败: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			t.Fatalf("扫描 settings 失败: %v", err)
		}
		if strings.Contains(v, "secret-cookie") || strings.Contains(v, "MUSIC_U") {
			t.Fatalf("settings 表不应出现音乐凭证明文: %s", v)
		}
	}
}

// 用户视角：登录状态可查询且只回显账号标识；音乐凭证与 AI 密钥分键存放，
// 清除音乐凭证不会让 AI 密钥失效，反之亦然。
func TestMusicCredentialIsolatedFromAIKey(t *testing.T) {
	cat := &fakeCatalog{
		qr: &music.QRCode{Key: "k-2", URL: "https://example.test/qr2", ExpiresIn: 180, Status: music.QRStatusWaitingScan},
		progress: []*music.QRProgress{{Key: "k-2", Status: music.QRStatusSuccess, Credential: &music.Credential{
			UserID: "u-2", Nickname: "小李", Cookie: "MUSIC_U=cookie-2",
		}}},
	}
	a, st := newMusicTestApp(t, cat)

	if err := a.saveAIToStore(AISettings{
		Enabled:    true,
		Candidates: []AICandidate{{APIKey: "ai-secret-key", Model: "m-ai"}},
	}); err != nil {
		t.Fatalf("保存 AI 密钥失败: %v", err)
	}
	if _, err := a.MusicQRStart(); err != nil {
		t.Fatalf("发起扫码登录失败: %v", err)
	}
	if _, err := a.MusicQRCheck("k-2"); err != nil {
		t.Fatalf("完成扫码登录失败: %v", err)
	}

	state := a.MusicLoginState()
	if !state.LoggedIn || state.UserID != "u-2" || state.Nickname != "小李" {
		t.Fatalf("登录状态不正确: %+v", state)
	}
	if strings.Contains(state.Message, "cookie-2") || strings.Contains(state.Message, "MUSIC_U") {
		t.Fatalf("登录状态不得回显凭证原文: %q", state.Message)
	}

	// 清除音乐凭证：AI 密钥仍可读，音乐凭证记录消失。
	if err := a.MusicClearCredential(); err != nil {
		t.Fatalf("清除音乐凭证失败: %v", err)
	}
	if _, ok, err := st.GetSecret(store.SecretMusicCredential); err != nil || ok {
		t.Fatalf("音乐凭证应已清除: ok=%v err=%v", ok, err)
	}
	ai := a.getAISettings()
	if len(ai.Candidates) != 1 || ai.Candidates[0].APIKey != "ai-secret-key" {
		t.Fatalf("清除音乐凭证不应影响 AI 密钥: %+v", ai)
	}

	// 重新写入音乐凭证也不影响 AI 密钥。
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-3", Nickname: "小王", Cookie: "cookie-3"}); err != nil {
		t.Fatalf("重新写入音乐凭证失败: %v", err)
	}
	if got := a.getAISettings().Candidates[0].APIKey; got != "ai-secret-key" {
		t.Fatalf("音乐凭证写入不应影响 AI 密钥，实际: %q", got)
	}
}

// 用户视角：凭证失效时音乐模块给出明确提示与重新登录引导，
// 不把曲库服务的原始错误抛给用户，也不影响设置页等其他模块。
func TestMusicLoginStateReportsInvalidCredential(t *testing.T) {
	cat := &fakeCatalog{verifyErr: music.ErrCredentialInvalid}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{
		UserID: "u-stale", Nickname: "失效账号", Cookie: "stale-cookie",
	}); err != nil {
		t.Fatalf("写入测试凭证失败: %v", err)
	}

	state := a.MusicLoginState()
	if state.LoggedIn {
		t.Fatal("凭证失效时不应显示为已登录")
	}
	if state.Reason != "credential_invalid" {
		t.Fatalf("应给出凭证失效原因，实际: %q", state.Reason)
	}
	if !strings.Contains(state.Message, "失效") || !strings.Contains(state.Message, "重新扫码") {
		t.Fatalf("失效提示应可理解且给出恢复动作: %q", state.Message)
	}
	if strings.Contains(state.Message, "stale-cookie") {
		t.Fatalf("失效提示不得泄漏凭证原文: %q", state.Message)
	}

	// 凭证失效不得拖垮其他模块：设置读取仍正常。
	_ = a.GetSettings()
	if got := a.GetTheme(); got == "" {
		t.Fatal("音乐凭证失效不应影响主题设置读取")
	}
}

// 曲库服务整体不可用时给出可理解文案，且与凭证失效区分。
func TestMusicLoginStateReportsCatalogUnavailable(t *testing.T) {
	cat := &fakeCatalog{verifyErr: music.ErrCatalogUnavailable}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-4", Cookie: "cookie-4"}); err != nil {
		t.Fatalf("写入测试凭证失败: %v", err)
	}
	state := a.MusicLoginState()
	if state.LoggedIn || state.Reason != "unavailable" {
		t.Fatalf("曲库服务不可用时应给出独立状态: %+v", state)
	}
	if !strings.Contains(state.Message, "暂不可用") {
		t.Fatalf("不可用文案应可理解: %q", state.Message)
	}
}

// 用户视角：未登录时状态明确；二维码过期后可直接在原界面重新生成。
func TestMusicQRExpiredCanRegenerate(t *testing.T) {
	cat := &fakeCatalog{
		qr: &music.QRCode{Key: "fresh-key", URL: "https://example.test/fresh", ExpiresIn: 120, Status: music.QRStatusWaitingScan},
		progress: []*music.QRProgress{
			{Key: "expired-key", Status: music.QRStatusExpired},
		},
	}
	a, _ := newMusicTestApp(t, cat)

	state := a.MusicLoginState()
	if state.LoggedIn || state.Reason != "logged_out" {
		t.Fatalf("未登录状态不正确: %+v", state)
	}

	expired, err := a.MusicQRCheck("expired-key")
	if err != nil || expired.Status != music.QRStatusExpired {
		t.Fatalf("过期状态不正确: %+v err=%v", expired, err)
	}
	if !strings.Contains(expired.Message, "过期") {
		t.Fatalf("过期文案应提示重新生成: %q", expired.Message)
	}

	fresh, err := a.MusicQRStart()
	if err != nil || fresh.Key != "fresh-key" || fresh.Status != music.QRStatusWaitingScan {
		t.Fatalf("应可在原界面重新生成二维码: %+v err=%v", fresh, err)
	}
}

// 用户视角：发现音乐一次性给出热门推荐、个性化推荐、每日推荐与榜单。
func TestMusicDiscoverReturnsAllSections(t *testing.T) {
	cat := &fakeCatalog{
		discovery: &music.Discovery{
			HotPlaylists: []*music.DiscoveryPlaylist{{
				Playlist:  &music.Playlist{ID: "10", Name: "热门歌单", CoverURL: "https://example.test/hot.jpg", TrackCount: 20},
				PlayCount: 1234,
			}},
			PersonalPlaylists: []*music.DiscoveryPlaylist{{
				Playlist: &music.Playlist{ID: "11", Name: "私人雷达", CoverURL: "https://example.test/radar.jpg", TrackCount: 30},
			}},
			DailyTracks: []*music.Track{{ID: "20", Title: "每日一曲", Artist: "歌手", Duration: 180000}},
			Charts: []*music.DiscoveryPlaylist{{
				Playlist:        &music.Playlist{ID: "30", Name: "飙升榜", CoverURL: "https://example.test/chart.jpg", TrackCount: 100},
				UpdateFrequency: "每天更新",
			}},
		},
	}
	a, _ := newMusicTestApp(t, cat)
	if err := a.saveMusicCredential(&music.Credential{UserID: "u-5", Cookie: "cookie-5"}); err != nil {
		t.Fatalf("写入测试凭证失败: %v", err)
	}
	res := a.MusicDiscover()
	if res.Reason != musicReasonOK {
		t.Fatalf("发现页应加载成功: %+v", res)
	}
	if len(res.HotPlaylists) != 1 || len(res.PersonalPlaylists) != 1 || len(res.DailyTracks) != 1 || len(res.Charts) != 1 {
		t.Fatalf("四个段落都应返回数据: %+v", res)
	}
	if res.HotPlaylists[0].PlayCount != 1234 || res.Charts[0].UpdateFrequency != "每天更新" {
		t.Fatalf("发现页扩展字段丢失: %+v", res)
	}
}

// 用户视角：未登录访问发现音乐只给出原因码与文案，不抛原始错误。
func TestMusicDiscoverRequiresLogin(t *testing.T) {
	a, _ := newMusicTestApp(t, &fakeCatalog{})
	res := a.MusicDiscover()
	if res.Reason != musicReasonLoggedOut {
		t.Fatalf("未登录时原因码不正确: %+v", res)
	}
	if res.Message == "" || len(res.DailyTracks) != 0 {
		t.Fatalf("未登录时应给出空状态与文案: %+v", res)
	}
}
