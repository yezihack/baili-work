package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"workbench/internal/music"
	"workbench/internal/store"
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

// MusicClearCredential 清除本机音乐凭证（重新登录入口），幂等。
// 只删除音乐凭证的独立键位，不动 AI 密钥或其它模块数据。
func (a *App) MusicClearCredential() error {
	if a.store == nil {
		return nil
	}
	if err := a.store.DeleteSecret(store.SecretMusicCredential); err != nil {
		return fmt.Errorf("清除音乐凭证失败：%w", err)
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

// MusicSearchResult 搜索结果。Reason: ok / empty / logged_out /
// credential_invalid / unavailable。
type MusicSearchResult struct {
	Tracks  []MusicTrack `json:"tracks"`
	Reason  string       `json:"reason"`
	Message string       `json:"message"`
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
	musicReasonOK                = "ok"
	musicReasonEmpty             = "empty"
	musicReasonLoggedOut         = "logged_out"
	musicReasonCredentialInvalid = "credential_invalid"
	musicReasonUnavailable       = "unavailable"
	musicReasonTrackUnavailable  = "track_unavailable"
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
	case musicReasonEmpty:
		return "未找到相关曲目，换个关键词试试"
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

// MusicSearch 关键词搜索曲目，返回可直接渲染的曲目视图。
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
	tracks, err := a.musicCatalog.SearchTracks(ctx, credential, keyword, musicSearchLimit)
	if err != nil {
		reason := musicReasonFromErr(err)
		a.log.Warn().Err(err).Str("keyword", keyword).Msg("搜索曲目失败")
		return MusicSearchResult{Reason: reason, Message: musicMessageFromReason(reason)}
	}
	out := make([]MusicTrack, 0, len(tracks))
	for _, tr := range tracks {
		if tr == nil {
			continue
		}
		out = append(out, MusicTrack{
			ID:       tr.ID,
			Title:    tr.Title,
			Artist:   tr.Artist,
			Album:    tr.Album,
			CoverURL: tr.CoverURL,
			Duration: tr.Duration,
		})
	}
	if len(out) == 0 {
		return MusicSearchResult{Reason: musicReasonEmpty, Message: musicMessageFromReason(musicReasonEmpty)}
	}
	return MusicSearchResult{
		Tracks:  out,
		Reason:  musicReasonOK,
		Message: fmt.Sprintf("找到 %d 首曲目", len(out)),
	}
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
