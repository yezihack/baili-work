package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yezihack/baili-work/internal/music"
	"github.com/yezihack/baili-work/internal/store"
)

// 音乐模块的绑定数据结构。字段统一 snake_case，与 Wails 生成的 TS 绑定一致。
// 注意：这里只暴露领域视图，凭证原文（Cookie 等）绝不出现在返回值中。

// MusicQRSession 扫码登录的二维码会话。
type MusicQRSession struct {
	Key       string `json:"key"`        // 会话标识，供前端轮询
	QRURL     string `json:"qr_url"`     // 二维码内容
	QRImage   string `json:"qr_image"`   // 可直接显示的 PNG data URL
	ExpiresIn int    `json:"expires_in"` // 有效期（秒）
	Status    int    `json:"status"`     // 初始状态码
	Message   string `json:"message"`    // 状态文案
}

// MusicQRProgress 扫码轮询结果。
type MusicQRProgress struct {
	Key      string `json:"key"`
	Status   int    `json:"status"`
	Message  string `json:"message"`
	LoggedIn bool   `json:"logged_in"` // 803 成功且凭证已落库时为 true
}

// MusicCredentialState 登录状态视图。
//
// Reason 取 logged_out / logged_in / credential_invalid / unavailable，
// 前端据此展示引导或重新登录入口； Nickname / UserID 仅为账号标识，
// 凭证原文（Cookie）绝不出现在其中。
type MusicCredentialState struct {
	LoggedIn bool   `json:"logged_in"`
	Reason   string `json:"reason"`
	Message  string `json:"message"`
	Nickname string `json:"nickname"`
	UserID   string `json:"user_id"`
}

// musicRequestTimeout 单次曲库请求的超时，避免接口失效时前端一直等待。
const musicRequestTimeout = 15 * time.Second

// MusicQRStart 发起扫码登录，返回二维码与倒计时。
//
// 二维码过期后前端可在原界面再次调用本方法重新生成，无需重启应用。
func (a *App) MusicQRStart() (MusicQRSession, error) {
	if a.musicCatalog == nil {
		return MusicQRSession{}, fmt.Errorf("曲库服务尚未就绪，无法发起扫码登录")
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	qr, err := a.musicCatalog.CreateQRCode(ctx)
	if err != nil {
		a.log.Warn().Err(err).Msg("获取曲库服务二维码失败")
		return MusicQRSession{}, fmt.Errorf("获取二维码失败：%w", err)
	}
	return MusicQRSession{
		Key:       qr.Key,
		QRURL:     qr.URL,
		QRImage:   qr.ImageDataURL,
		ExpiresIn: qr.ExpiresIn,
		Status:    qr.Status,
		Message:   music.StatusMessage(qr.Status),
	}, nil
}

// MusicQRCheck 查询扫码状态（801 等待扫码 / 802 待确认 / 803 成功 / 800 过期）。
//
// 803 成功时把音乐凭证加密落入工作台库 secrets，成功后仅回传状态，
// 凭证原文不参与绑定返回值。800 过期由前端引导重新生成二维码。
func (a *App) MusicQRCheck(key string) (MusicQRProgress, error) {
	if a.musicCatalog == nil {
		return MusicQRProgress{}, fmt.Errorf("曲库服务尚未就绪，无法查询扫码状态")
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	p, err := a.musicCatalog.QueryQRCode(ctx, key)
	if err != nil {
		a.log.Warn().Err(err).Msg("查询曲库服务扫码状态失败")
		return MusicQRProgress{}, fmt.Errorf("查询扫码状态失败：%w", err)
	}
	out := MusicQRProgress{
		Key:     p.Key,
		Status:  p.Status,
		Message: music.StatusMessage(p.Status),
	}
	if p.Status == music.QRStatusSuccess && p.Credential != nil {
		if err := a.saveMusicCredential(p.Credential); err != nil {
			return MusicQRProgress{}, err
		}
		out.LoggedIn = true
	}
	return out, nil
}

// saveMusicCredential 把音乐凭证整体加密写入 secrets 的独立键位。
// settings 表不写任何凭证字段，明文只在内存与加密产物中出现。
func (a *App) saveMusicCredential(c *music.Credential) error {
	if a.store == nil {
		return fmt.Errorf("本地数据库未就绪，无法保存音乐凭证（请检查 SQLite 库路径权限）")
	}
	blob, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("序列化音乐凭证失败：%w", err)
	}
	if err := a.store.PutSecret(store.SecretMusicCredential, string(blob)); err != nil {
		return fmt.Errorf("保存音乐凭证失败：%w", err)
	}
	return nil
}

// loadMusicCredential 从工作台库 secrets 读取并解密音乐凭证。
func (a *App) loadMusicCredential() (*music.Credential, bool, error) {
	if a.store == nil {
		return nil, false, nil
	}
	blob, ok, err := a.store.GetSecret(store.SecretMusicCredential)
	if err != nil || !ok {
		return nil, false, err
	}
	var c music.Credential
	if err := json.Unmarshal([]byte(blob), &c); err != nil {
		return nil, false, fmt.Errorf("解析音乐凭证失败：%w", err)
	}
	return &c, true, nil
}

// MusicLoginState 查询音乐凭证的登录状态。
//
// 只暴露账号标识与可理解文案；凭证失效时给出明确提示与重新登录引导，
// 不抛出第三方库的原始错误，也不影响工作台其他模块。
func (a *App) MusicLoginState() MusicCredentialState {
	c, ok, err := a.loadMusicCredential()
	if err != nil {
		a.log.Warn().Err(err).Msg("读取音乐凭证失败")
		return MusicCredentialState{Reason: "unavailable", Message: "音乐凭证读取失败，请重新扫码登录"}
	}
	if !ok || c == nil {
		return MusicCredentialState{Reason: "logged_out", Message: "尚未登录音乐模块，请扫码登录"}
	}
	// 凭证存在时向曲库服务校验一次：失效与接口不可用分别给出可理解的恢复提示。
	// 替身注入使这条分支无需真实网络即可测试。
	if a.musicCatalog != nil {
		ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
		defer cancel()
		if err := a.musicCatalog.VerifyCredential(ctx, c); err != nil {
			if errors.Is(err, music.ErrCredentialInvalid) {
				return MusicCredentialState{
					Reason: "credential_invalid", Message: music.ErrCredentialInvalid.Error(),
					Nickname: c.Nickname, UserID: c.UserID,
				}
			}
			a.log.Warn().Err(err).Msg("校验音乐凭证失败")
			return MusicCredentialState{
				Reason: "unavailable", Message: music.ErrCatalogUnavailable.Error(),
				Nickname: c.Nickname, UserID: c.UserID,
			}
		}
	}
	return MusicCredentialState{
		LoggedIn: true,
		Reason:   "logged_in",
		Message:  "音乐模块已登录",
		Nickname: c.Nickname,
		UserID:   c.UserID,
	}
}

// MusicClearCredential 清除本机音乐凭证与加密会话（重新登录入口），幂等。
// 只删除音乐模块独立键位，不动 AI 密钥或其它模块数据。
func (a *App) MusicClearCredential() error {
	if clearable, ok := a.musicCatalog.(interface{ ClearSession() }); ok {
		clearable.ClearSession()
	}
	if a.store == nil {
		return nil
	}
	if err := a.store.DeleteSecret(store.SecretMusicCredential); err != nil {
		return fmt.Errorf("清除音乐凭证失败：%w", err)
	}
	if err := a.store.DeleteSecret(store.SecretMusicSessionJar); err != nil {
		return fmt.Errorf("清除音乐会话缓存失败：%w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// 搜索与播放绑定结构（ticket 02）
//
// 字段统一 snake_case；上游播放地址与第三方库类型都不越过此边界。失败时通过
// Reason + Message 给出可理解文案与恢复动作，前端无需捕获原始错误。
// ---------------------------------------------------------------------------

// MusicTrack 曲目视图，只含前端展示所需字段。
type MusicTrack struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	CoverURL string `json:"cover_url"`
	Duration int    `json:"duration_ms"`
}

// toMusicTrack 把领域曲目映射为绑定视图，消除搜索与歌单详情间的字段复制。
func toMusicTrack(tr *music.Track) MusicTrack {
	if tr == nil {
		return MusicTrack{}
	}
	return MusicTrack{
		ID:       tr.ID,
		Title:    tr.Title,
		Artist:   tr.Artist,
		Album:    tr.Album,
		CoverURL: tr.CoverURL,
		Duration: tr.Duration,
	}
}

// toMusicPlaylist 把领域歌单映射为绑定视图，供歌单列表、详情与搜索结果共用。
func toMusicPlaylist(p *music.Playlist) MusicPlaylist {
	if p == nil {
		return MusicPlaylist{}
	}
	return MusicPlaylist{
		ID:         p.ID,
		Name:       p.Name,
		CoverURL:   p.CoverURL,
		TrackCount: p.TrackCount,
		Ownership:  p.Ownership,
	}
}

// MusicArtist 歌手视图，供搜索结果的「歌手」分类展示。
type MusicArtist struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	CoverURL string `json:"cover_url"`
}

// MusicSearchResult 搜索结果，分曲目、歌单与歌手三类。
// Reason: ok / empty / logged_out / credential_invalid / unavailable。
type MusicSearchResult struct {
	Tracks    []MusicTrack    `json:"tracks"`
	Playlists []MusicPlaylist `json:"playlists"`
	Artists   []MusicArtist   `json:"artists"`
	Reason    string          `json:"reason"`
	Message   string          `json:"message"`
}

// MusicPlayback 播放解析结果。Reason: ok / logged_out / credential_invalid /
// unavailable / track_unavailable。真实音频地址不在此处下发，前端用
// MusicAudioProxyBase 与 track_id 拼出本地转发地址。
type MusicPlayback struct {
	TrackID  string `json:"track_id"`
	Duration int    `json:"duration_ms"`
	Reason   string `json:"reason"`
	Message  string `json:"message"`
}

const (
	musicReasonOK                  = "ok"
	musicReasonEmpty               = "empty"
	musicReasonLoggedOut           = "logged_out"
	musicReasonCredentialInvalid   = "credential_invalid"
	musicReasonUnavailable         = "unavailable"
	musicReasonTrackUnavailable    = "track_unavailable"
	musicReasonPlaylistUnavailable = "playlist_unavailable"
)

// musicSearchLimit 单次搜索返回的曲目上限。
const musicSearchLimit = 30

// musicReasonFromErr 把领域错误转换为前端可理解的原因码，绝不把第三方库
// 的原始错误（含请求细节）越过绑定边界。
func musicReasonFromErr(err error) string {
	switch {
	case errors.Is(err, music.ErrCredentialInvalid):
		return musicReasonCredentialInvalid
	case errors.Is(err, music.ErrTrackUnavailable):
		return musicReasonTrackUnavailable
	case errors.Is(err, music.ErrCatalogUnavailable):
		return musicReasonUnavailable
	case errors.Is(err, music.ErrPlaylistUnavailable):
		return musicReasonPlaylistUnavailable
	default:
		return musicReasonUnavailable
	}
}

// musicMessageFromReason 给出原因码对应的中文文案与恢复动作。
func musicMessageFromReason(reason string) string {
	switch reason {
	case musicReasonLoggedOut:
		return "尚未登录音乐模块，请先在「基础设置」扫码登录"
	case musicReasonCredentialInvalid:
		return music.ErrCredentialInvalid.Error()
	case musicReasonUnavailable:
		return music.ErrCatalogUnavailable.Error()
	case musicReasonTrackUnavailable:
		return music.ErrTrackUnavailable.Error()
	case musicReasonPlaylistUnavailable:
		return music.ErrPlaylistUnavailable.Error()
	case musicReasonEmpty:
		return "未找到相关结果，换个关键词试试"
	default:
		return "操作失败，请稍后重试"
	}
}

// loadMusicCredentialForBinding 读取凭证并把读取失败统一转成领域原因码，
// 供搜索与播放两个绑定方法共用。
func (a *App) loadMusicCredentialForBinding() (*music.Credential, string) {
	c, ok, err := a.loadMusicCredential()
	if err != nil {
		a.log.Warn().Err(err).Msg("读取音乐凭证失败")
		return nil, musicReasonUnavailable
	}
	if !ok || c == nil {
		return nil, musicReasonLoggedOut
	}
	return c, ""
}

// MusicSearch 关键词搜索，返回曲目、歌单与歌手三类可直接渲染的视图。
func (a *App) MusicSearch(keyword string) MusicSearchResult {
	if a.musicCatalog == nil {
		return MusicSearchResult{Reason: musicReasonUnavailable, Message: musicMessageFromReason(musicReasonUnavailable)}
	}
	credential, reason := a.loadMusicCredentialForBinding()
	if reason != "" {
		return MusicSearchResult{Reason: reason, Message: musicMessageFromReason(reason)}
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	result, err := a.musicCatalog.Search(ctx, credential, keyword, musicSearchLimit)
	if err != nil {
		r := musicReasonFromErr(err)
		a.log.Warn().Err(err).Str("keyword", keyword).Msg("搜索失败")
		return MusicSearchResult{Reason: r, Message: musicMessageFromReason(r)}
	}

	out := MusicSearchResult{
		Tracks:    make([]MusicTrack, 0),
		Playlists: make([]MusicPlaylist, 0),
		Artists:   make([]MusicArtist, 0),
	}
	if result != nil {
		for _, tr := range result.Tracks {
			if tr != nil {
				out.Tracks = append(out.Tracks, toMusicTrack(tr))
			}
		}
		for _, p := range result.Playlists {
			if p != nil {
				out.Playlists = append(out.Playlists, toMusicPlaylist(p))
			}
		}
		for _, artist := range result.Artists {
			if artist == nil {
				continue
			}
			out.Artists = append(out.Artists, MusicArtist{
				ID:       artist.ID,
				Name:     artist.Name,
				CoverURL: artist.CoverURL,
			})
		}
	}
	total := len(out.Tracks) + len(out.Playlists) + len(out.Artists)
	if total == 0 {
		return MusicSearchResult{
			Tracks: out.Tracks, Playlists: out.Playlists, Artists: out.Artists,
			Reason: musicReasonEmpty, Message: musicMessageFromReason(musicReasonEmpty),
		}
	}
	out.Reason = musicReasonOK
	out.Message = fmt.Sprintf("找到 %d 条结果", total)
	return out
}

// MusicPlay 解析曲目播放地址。真实音频流由本地转发端点提供，
// 本方法只做前置校验并把结果交给前端拼装代理地址。
func (a *App) MusicPlay(trackID string) MusicPlayback {
	if strings.TrimSpace(trackID) == "" {
		return MusicPlayback{Reason: musicReasonTrackUnavailable, Message: "未选择曲目，请重试"}
	}
	if a.musicCatalog == nil {
		return MusicPlayback{Reason: musicReasonUnavailable, Message: musicMessageFromReason(musicReasonUnavailable)}
	}
	credential, reason := a.loadMusicCredentialForBinding()
	if reason != "" {
		return MusicPlayback{Reason: reason, Message: musicMessageFromReason(reason)}
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	playURL, err := a.musicCatalog.GetPlayURL(ctx, credential, trackID)
	if err != nil {
		reason := musicReasonFromErr(err)
		a.log.Warn().Err(err).Str("track_id", trackID).Msg("解析播放地址失败")
		return MusicPlayback{Reason: reason, Message: musicMessageFromReason(reason)}
	}
	duration := 0
	if playURL != nil {
		duration = playURL.Duration
	}
	return MusicPlayback{
		TrackID:  trackID,
		Duration: duration,
		Reason:   musicReasonOK,
		Message:  "已获取播放地址",
	}
}

// MusicAudioProxyBase 返回本地音频转发基址（形如 http://127.0.0.1:PORT）。
// 未启动时返回空串，前端据此降级提示，不会白屏。
func (a *App) MusicAudioProxyBase() string {
	if a == nil || a.musicStreamProxy == nil {
		return ""
	}
	return a.musicStreamProxy.BaseURL()
}

// ---------------------------------------------------------------------------
// 歌单浏览与批量播放绑定结构（ticket 03）
//
// 歌单是账号云端数据，播放队列是本地会话状态（见 GLOSSARY.md）：这里只把
// 歌单与曲目以领域视图下发，队列本身由前端 Pinia store 持有与排序。
// ---------------------------------------------------------------------------

// MusicPlaylist 歌单卡片视图，供网格展示封面、名称与曲目数。
type MusicPlaylist struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	CoverURL   string `json:"cover_url"`
	TrackCount int    `json:"track_count"`
	Ownership  string `json:"ownership"` // created / collected
}

// MusicPlaylistsResult 歌单列表结果。Reason: ok / empty / logged_out /
// credential_invalid / unavailable / playlist_unavailable。
type MusicPlaylistsResult struct {
	Playlists []MusicPlaylist `json:"playlists"`
	Reason    string          `json:"reason"`
	Message   string          `json:"message"`
}

// MusicPlaylists 读取账号下「我创建的 / 我收藏的」歌单。
// 读取失败与凭证失效都通过 Reason + Message 给出可理解文案，不阻断其他模块。
func (a *App) MusicPlaylists(kind string) MusicPlaylistsResult {
	if kind != music.PlaylistKindCreated && kind != music.PlaylistKindCollected {
		return MusicPlaylistsResult{Reason: musicReasonUnavailable, Message: "歌单分类无效，请重新选择"}
	}
	if a.musicCatalog == nil {
		return MusicPlaylistsResult{Reason: musicReasonUnavailable, Message: musicMessageFromReason(musicReasonUnavailable)}
	}
	credential, reason := a.loadMusicCredentialForBinding()
	if reason != "" {
		return MusicPlaylistsResult{Reason: reason, Message: musicMessageFromReason(reason)}
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	list, err := a.musicCatalog.ListPlaylists(ctx, credential, kind)
	if err != nil {
		reason := musicReasonFromErr(err)
		a.log.Warn().Err(err).Str("kind", kind).Msg("读取歌单列表失败")
		return MusicPlaylistsResult{Reason: reason, Message: musicMessageFromReason(reason)}
	}
	out := make([]MusicPlaylist, 0, len(list))
	for _, p := range list {
		if p == nil {
			continue
		}
		out = append(out, toMusicPlaylist(p))
	}
	if len(out) == 0 {
		return MusicPlaylistsResult{Reason: musicReasonEmpty, Message: "这里还没有歌单，去曲库服务里创建或收藏一张吧"}
	}
	return MusicPlaylistsResult{
		Playlists: out,
		Reason:    musicReasonOK,
		Message:   fmt.Sprintf("共 %d 张歌单", len(out)),
	}
}

// MusicPlaylistDetailResult 歌单详情结果。Tracks 按歌单云端顺序排列，
// 供前端「播放全部」一次性填入本地播放队列；Reason 同上。
type MusicPlaylistDetailResult struct {
	Playlist MusicPlaylist `json:"playlist"`
	Tracks   []MusicTrack  `json:"tracks"`
	Reason   string        `json:"reason"`
	Message  string        `json:"message"`
}

// MusicPlaylistDetail 读取歌单详情与曲目列表。
func (a *App) MusicPlaylistDetail(playlistID string) MusicPlaylistDetailResult {
	if strings.TrimSpace(playlistID) == "" {
		return MusicPlaylistDetailResult{Reason: musicReasonPlaylistUnavailable, Message: "未选择歌单，请重新选择"}
	}
	if a.musicCatalog == nil {
		return MusicPlaylistDetailResult{Reason: musicReasonUnavailable, Message: musicMessageFromReason(musicReasonUnavailable)}
	}
	credential, reason := a.loadMusicCredentialForBinding()
	if reason != "" {
		return MusicPlaylistDetailResult{Reason: reason, Message: musicMessageFromReason(reason)}
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	detail, err := a.musicCatalog.GetPlaylistDetail(ctx, credential, playlistID)
	if err != nil {
		reason := musicReasonFromErr(err)
		a.log.Warn().Err(err).Str("playlist_id", playlistID).Msg("读取歌单详情失败")
		return MusicPlaylistDetailResult{Reason: reason, Message: musicMessageFromReason(reason)}
	}
	if detail == nil || detail.Playlist == nil {
		return MusicPlaylistDetailResult{Reason: musicReasonPlaylistUnavailable, Message: musicMessageFromReason(musicReasonPlaylistUnavailable)}
	}
	playlist := detail.Playlist
	out := make([]MusicTrack, 0, len(detail.Tracks))
	for _, tr := range detail.Tracks {
		if tr == nil {
			continue
		}
		out = append(out, toMusicTrack(tr))
	}
	message := "这张歌单还没有曲目"
	if len(out) > 0 {
		message = fmt.Sprintf("共 %d 首曲目", len(out))
	}
	return MusicPlaylistDetailResult{
		Playlist: toMusicPlaylist(playlist),
		Tracks:   out,
		Reason:   musicReasonOK,
		Message:  message,
	}
}

// MusicPlayAllResult 批量播放结果：Tracks 是待填入本地播放队列的有序曲目，
// First 是首曲的播放解析（真实音频地址仍不下发）。Reason: ok / empty /
// logged_out / credential_invalid / unavailable / playlist_unavailable。
type MusicPlayAllResult struct {
	PlaylistID string        `json:"playlist_id"`
	Tracks     []MusicTrack  `json:"tracks"`
	First      MusicPlayback `json:"first"`
	Reason     string        `json:"reason"`
	Message    string        `json:"message"`
}

// MusicPlayAll 「播放全部」：读取歌单详情，先解析首曲播放地址，成功后才把
// 曲目按云端顺序交给前端填充本地播放队列。首曲不可播时直接返回失败原因且
// 不下发队列——一个无法开始播放的队列没有意义（见 ticket 03 L12）。
// 队列本身是本地会话状态，由前端 Pinia store 持有与排序，不影响云端歌单。
func (a *App) MusicPlayAll(playlistID string) MusicPlayAllResult {
	detail := a.MusicPlaylistDetail(playlistID)
	if detail.Reason != musicReasonOK {
		return MusicPlayAllResult{Reason: detail.Reason, Message: detail.Message}
	}
	if len(detail.Tracks) == 0 {
		return MusicPlayAllResult{PlaylistID: playlistID, Reason: musicReasonEmpty, Message: "这张歌单还没有曲目"}
	}

	credential, reason := a.loadMusicCredentialForBinding()
	if reason != "" {
		return MusicPlayAllResult{PlaylistID: playlistID, Reason: reason, Message: musicMessageFromReason(reason)}
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	playURL, err := a.musicCatalog.GetPlayURL(ctx, credential, detail.Tracks[0].ID)
	if err != nil {
		playReason := musicReasonFromErr(err)
		a.log.Warn().Err(err).Str("track_id", detail.Tracks[0].ID).Msg("解析歌单首曲播放地址失败")
		return MusicPlayAllResult{PlaylistID: playlistID, Reason: playReason, Message: musicMessageFromReason(playReason)}
	}

	first := MusicPlayback{
		TrackID: detail.Tracks[0].ID,
		Reason:  musicReasonOK,
		Message: "已获取播放地址",
	}
	if playURL != nil {
		first.Duration = playURL.Duration
	}
	return MusicPlayAllResult{
		PlaylistID: playlistID,
		Tracks:     detail.Tracks,
		First:      first,
		Reason:     musicReasonOK,
		Message:    fmt.Sprintf("已将 %d 首曲目加入播放队列", len(detail.Tracks)),
	}
}

// ---------------------------------------------------------------------------
// 发现音乐绑定结构
//
// 发现页数据来自曲库服务的推荐与榜单接口，不落入工作台库（见 ADR-0003）。
// 歌单卡片复用歌单详情入口播放；每日推荐曲目直接交给本地播放队列。
// ---------------------------------------------------------------------------

// MusicDiscoveryPlaylist 发现页歌单/榜单卡片视图。
type MusicDiscoveryPlaylist struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	CoverURL        string `json:"cover_url"`
	TrackCount      int    `json:"track_count"`
	PlayCount       int64  `json:"play_count"`
	UpdateFrequency string `json:"update_frequency"`
	Description     string `json:"description"`
}

// MusicDiscoveryResult 发现页数据。Reason: ok / empty / logged_out /
// credential_invalid / unavailable。单个段落无数据时返回空数组。
type MusicDiscoveryResult struct {
	HotPlaylists      []MusicDiscoveryPlaylist `json:"hot_playlists"`
	PersonalPlaylists []MusicDiscoveryPlaylist `json:"personal_playlists"`
	DailyTracks       []MusicTrack             `json:"daily_tracks"`
	Charts            []MusicDiscoveryPlaylist `json:"charts"`
	Reason            string                   `json:"reason"`
	Message           string                   `json:"message"`
}

// toMusicDiscoveryPlaylist 把领域发现页歌单映射为绑定视图。
func toMusicDiscoveryPlaylist(p *music.DiscoveryPlaylist) MusicDiscoveryPlaylist {
	if p == nil {
		return MusicDiscoveryPlaylist{}
	}
	out := MusicDiscoveryPlaylist{
		PlayCount:       p.PlayCount,
		UpdateFrequency: p.UpdateFrequency,
		Description:     p.Description,
	}
	if p.Playlist != nil {
		out.ID = p.Playlist.ID
		out.Name = p.Playlist.Name
		out.CoverURL = p.Playlist.CoverURL
		out.TrackCount = p.Playlist.TrackCount
	}
	return out
}

// MusicDiscover 读取发现音乐数据：热门推荐、个性化推荐、每日推荐与榜单。
// 失败统一返回 Reason + Message，不把曲库服务的原始错误抛给前端。
func (a *App) MusicDiscover() MusicDiscoveryResult {
	if a.musicCatalog == nil {
		return MusicDiscoveryResult{Reason: musicReasonUnavailable, Message: musicMessageFromReason(musicReasonUnavailable)}
	}
	credential, reason := a.loadMusicCredentialForBinding()
	if reason != "" {
		return MusicDiscoveryResult{Reason: reason, Message: musicMessageFromReason(reason)}
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	discovery, err := a.musicCatalog.GetDiscovery(ctx, credential)
	if err != nil {
		r := musicReasonFromErr(err)
		a.log.Warn().Err(err).Msg("读取发现音乐数据失败")
		return MusicDiscoveryResult{Reason: r, Message: musicMessageFromReason(r)}
	}
	out := MusicDiscoveryResult{
		HotPlaylists:      make([]MusicDiscoveryPlaylist, 0),
		PersonalPlaylists: make([]MusicDiscoveryPlaylist, 0),
		DailyTracks:       make([]MusicTrack, 0),
		Charts:            make([]MusicDiscoveryPlaylist, 0),
	}
	if discovery == nil {
		return MusicDiscoveryResult{
			HotPlaylists: out.HotPlaylists, PersonalPlaylists: out.PersonalPlaylists,
			DailyTracks: out.DailyTracks, Charts: out.Charts,
			Reason: musicReasonEmpty, Message: "发现音乐暂不可用，请稍后重试",
		}
	}
	for _, p := range discovery.HotPlaylists {
		if p != nil {
			out.HotPlaylists = append(out.HotPlaylists, toMusicDiscoveryPlaylist(p))
		}
	}
	for _, p := range discovery.PersonalPlaylists {
		if p != nil {
			out.PersonalPlaylists = append(out.PersonalPlaylists, toMusicDiscoveryPlaylist(p))
		}
	}
	for _, tr := range discovery.DailyTracks {
		if tr != nil {
			out.DailyTracks = append(out.DailyTracks, toMusicTrack(tr))
		}
	}
	for _, p := range discovery.Charts {
		if p != nil {
			out.Charts = append(out.Charts, toMusicDiscoveryPlaylist(p))
		}
	}
	count := len(out.HotPlaylists) + len(out.PersonalPlaylists) + len(out.DailyTracks) + len(out.Charts)
	if count == 0 {
		return MusicDiscoveryResult{
			HotPlaylists: out.HotPlaylists, PersonalPlaylists: out.PersonalPlaylists,
			DailyTracks: out.DailyTracks, Charts: out.Charts,
			Reason: musicReasonEmpty, Message: "发现音乐暂不可用，请稍后重试",
		}
	}
	out.Reason = musicReasonOK
	out.Message = fmt.Sprintf("已加载 %d 条发现内容", count)
	return out
}

// 逐字歌词绑定结构（ticket 04）
//
// 逐字歌词与普通歌词共用同一份领域数据：Words 非空时前端做字级高亮，
// 普通歌词视图只读每行的 Text。所有时间轴均为毫秒，与播放器进度口径一致。
// ---------------------------------------------------------------------------

// MusicLyricWord 一个字/词及其时间区间，单位毫秒。
type MusicLyricWord struct {
	Text    string `json:"text"`
	StartMs int    `json:"start_ms"`
	EndMs   int    `json:"end_ms"`
}

// MusicLyricLine 一行歌词，带整行时间轴与行内字级时间轴。
type MusicLyricLine struct {
	StartMs int              `json:"start_ms"`
	EndMs   int              `json:"end_ms"`
	Text    string           `json:"text"`
	Words   []MusicLyricWord `json:"words"`
}

// MusicLyrics 逐字歌词读取结果。
// Reason: ok / empty / logged_out / credential_invalid / unavailable。
// 无论成功或失败都返回结构一致的视图，前端据此渲染空状态，不阻断播放。
type MusicLyrics struct {
	TrackID string           `json:"track_id"`
	Lines   []MusicLyricLine `json:"lines"`
	Reason  string           `json:"reason"`
	Message string           `json:"message"`
}

// MusicLyrics 读取当前曲目的逐字歌词。
//
// 只暴露领域视图，第三方库的歌词结构与原始请求错误都不越过绑定边界；
// 曲目无歌词、加载失败时同样返回可渲染的空状态，前端不因此中断播放。
func (a *App) MusicLyrics(trackID string) MusicLyrics {
	if strings.TrimSpace(trackID) == "" {
		return MusicLyrics{Reason: musicReasonTrackUnavailable, Message: "未选择曲目，暂无歌词", Lines: []MusicLyricLine{}}
	}
	if a.musicCatalog == nil {
		return MusicLyrics{Reason: musicReasonUnavailable, Message: musicMessageFromReason(musicReasonUnavailable), Lines: []MusicLyricLine{}}
	}
	credential, reason := a.loadMusicCredentialForBinding()
	if reason != "" {
		return MusicLyrics{Reason: reason, Message: musicMessageFromReason(reason), Lines: []MusicLyricLine{}}
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	lyrics, err := a.musicCatalog.GetWordLyrics(ctx, credential, trackID)
	if err != nil {
		r := musicReasonFromErr(err)
		a.log.Warn().Err(err).Str("track_id", trackID).Msg("读取逐字歌词失败")
		return MusicLyrics{Reason: r, Message: musicMessageFromReason(r), Lines: []MusicLyricLine{}}
	}
	if lyrics == nil || len(lyrics.Lines) == 0 {
		return MusicLyrics{Reason: musicReasonEmpty, Message: "该曲目暂无歌词，先安心听歌吧", Lines: []MusicLyricLine{}}
	}
	lines := make([]MusicLyricLine, 0, len(lyrics.Lines))
	for _, ln := range lyrics.Lines {
		words := make([]MusicLyricWord, 0, len(ln.Words))
		for _, w := range ln.Words {
			words = append(words, MusicLyricWord{Text: w.Text, StartMs: w.StartMs, EndMs: w.EndMs})
		}
		lines = append(lines, MusicLyricLine{
			StartMs: ln.StartMs,
			EndMs:   ln.EndMs,
			Text:    ln.Text,
			Words:   words,
		})
	}
	return MusicLyrics{
		TrackID: trackID,
		Lines:   lines,
		Reason:  musicReasonOK,
		Message: fmt.Sprintf("已加载 %d 行歌词", len(lines)),
	}
}
