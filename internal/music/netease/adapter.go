// Package netease 把第三方曲库库封装成 music.Catalog 适配器。
//
// 第三方库的类型只出现在本文件内（见 ADR-0003 的许可证风险记录）；App 层
// 通过 music.Catalog 接口使用它，因此上层既看不到库的任何类型，将来替换
// 实现也无需改动绑定边界。
package netease

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chaunsin/netease-cloud-music/api"
	"github.com/chaunsin/netease-cloud-music/api/types"
	"github.com/chaunsin/netease-cloud-music/api/weapi"
	"github.com/chaunsin/netease-cloud-music/pkg/cookie"

	"github.com/yezihack/baili-work/internal/music"
	"github.com/yezihack/baili-work/internal/store"
)

const (
	musicDomain = "https://music.163.com"
	// cookieSyncDisabled 用超长周期让第三方库的 cookie.Cookie 处于 async 模式且运行期永不自动落盘，
	// 避免 SetCookies 与 3 秒定时任务在磁盘写出明文 cookie.json；仅在 Close 时借临时目录导出并加密入库。
	cookieSyncDisabled = 365 * 24 * time.Hour
)

// SecretStore 抽象加密密钥持久化（由 internal/store.Store 满足）。
// 仅在用户已登录音乐模块时加密保存会话 Cookie 快照；未登录或退出登录时绝不落盘。
type SecretStore interface {
	GetSecret(name string) (string, bool, error)
	PutSecret(name, plaintext string) error
	DeleteSecret(name string) error
}

// Adapter 是第三方曲库服务的适配器，实现 music.Catalog。
type Adapter struct {
	client         *api.Client
	weapi          *weapi.Api
	secrets        SecretStore
	tempDir        string
	tempCookiePath string
	closeOnce      sync.Once
	closeErr       error
}

var _ music.Catalog = (*Adapter)(nil)

// New 创建适配器。homeDir 供第三方库存放协议身份文件；secrets 用于以 AES-GCM 密文
// 持久化已登录会话 Cookie（不再在工作目录或用户目录留下明文 cookie.json）。
func New(homeDir string, secrets SecretStore) (*Adapter, error) {
	// 清理历史版本遗留的明文 cookie.json（凭证本身已加密存在工作台库 secrets 表中）。
	if homeDir != "" {
		_ = os.Remove(filepath.Join(homeDir, ".ncmctl", "cookie.json"))
	}

	tempDir, err := os.MkdirTemp("", "bailiwork-ncm-*")
	if err != nil {
		return nil, fmt.Errorf("初始化曲库临时会话目录失败：%w", err)
	}
	tempCookiePath := filepath.Join(tempDir, "cookie.json")
	// 无论初始化成功与否，启动完成后立即删除临时目录，确保运行期间磁盘上不存在明文 cookie.json。
	defer func() { _ = os.RemoveAll(tempDir) }()

	// 仅在用户已登录（music.credential 存在）且存在加密会话快照时，短暂解密喂给客户端初始化内存罐。
	if secrets != nil {
		if _, loggedIn, credErr := secrets.GetSecret(store.SecretMusicCredential); credErr == nil && loggedIn {
			if rawJar, ok, jarErr := secrets.GetSecret(store.SecretMusicSessionJar); jarErr == nil && ok && strings.TrimSpace(rawJar) != "" {
				_ = os.WriteFile(tempCookiePath, []byte(rawJar), 0o600)
			}
		}
	}

	cfg := &api.Config{
		Timeout: 15 * time.Second,
		Retry:   0,
		HomeDir: homeDir,
		Cookie: cookie.Config{
			Filepath: tempCookiePath,
			Interval: cookieSyncDisabled,
		},
	}
	client, err := api.NewClient(cfg, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化曲库服务客户端失败：%w", err)
	}
	return &Adapter{
		client:         client,
		weapi:          weapi.New(client),
		secrets:        secrets,
		tempDir:        tempDir,
		tempCookiePath: tempCookiePath,
	}, nil
}

// ClearSession 清除内存中的网易云登录 Cookie（用户主动退出音乐账号时调用）。
func (a *Adapter) ClearSession() {
	if a == nil || a.client == nil {
		return
	}
	u, err := url.Parse(musicDomain)
	if err != nil {
		return
	}
	a.client.SetCookies(u, []*http.Cookie{
		{Name: "MUSIC_U", Value: "", MaxAge: -1},
		{Name: "MUSIC_R_U", Value: "", MaxAge: -1},
	})
}

// Close 释放第三方客户端的后台资源；仅在已登录音乐账号时将内存会话加密存入工作台库，
// 并立即删除临时文件，保证磁盘上永不残留明文 cookie.json。幂等可重复调用。
func (a *Adapter) Close(ctx context.Context) error {
	if a == nil || a.client == nil {
		return nil
	}
	a.closeOnce.Do(func() {
		defer func() {
			if a.tempDir != "" {
				_ = os.RemoveAll(a.tempDir)
			}
		}()

		a.closeErr = a.client.Close(ctx)
		if a.secrets == nil {
			return
		}

		// 仅当用户当前仍处于音乐登录态时，才把本次会话快照加密写入工作台库 secrets 表；
		// 未登录或已登出时彻底清空该加密键位。
		_, loggedIn, err := a.secrets.GetSecret(store.SecretMusicCredential)
		if err != nil || !loggedIn {
			_ = a.secrets.DeleteSecret(store.SecretMusicSessionJar)
			return
		}
		raw, readErr := os.ReadFile(a.tempCookiePath)
		if readErr != nil || len(strings.TrimSpace(string(raw))) == 0 {
			return
		}
		if err := a.secrets.PutSecret(store.SecretMusicSessionJar, string(raw)); err != nil && a.closeErr == nil {
			a.closeErr = fmt.Errorf("加密保存曲库会话失败：%w", err)
		}
	})
	return a.closeErr
}

// CreateQRCode 发起扫码登录会话，生成二维码 PNG 的 data URL 供前端直接显示。
func (a *Adapter) CreateQRCode(ctx context.Context) (*music.QRCode, error) {
	key, err := a.weapi.QrcodeCreateKey(ctx, &weapi.QrcodeCreateKeyReq{Type: 1})
	if err != nil {
		return nil, fmt.Errorf("%w：获取二维码会话失败：%v", music.ErrCatalogUnavailable, err)
	}
	if key.UniKey == "" {
		return nil, fmt.Errorf("%w：曲库服务未返回二维码会话", music.ErrCatalogUnavailable)
	}
	qr, err := a.weapi.QrcodeGenerate(ctx, &weapi.QrcodeGenerateReq{
		CodeKey:  key.UniKey,
		Level:    1, // qrcode.Medium；用字面量避免把第三方类型带进领域层
		Platform: "web",
	})
	if err != nil {
		return nil, fmt.Errorf("%w：生成二维码图片失败：%v", music.ErrCatalogUnavailable, err)
	}
	return &music.QRCode{
		Key:          key.UniKey,
		URL:          musicDomain + "/login?codekey=" + key.UniKey,
		ImageDataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(qr.Qrcode),
		ExpiresIn:    180,
		Status:       music.QRStatusWaitingScan,
	}, nil
}

// QueryQRCode 查询扫码状态；803 成功时读取账号信息与访问凭据，组装领域凭证。
func (a *Adapter) QueryQRCode(ctx context.Context, key string) (*music.QRProgress, error) {
	resp, err := a.weapi.QrcodeCheck(ctx, &weapi.QrcodeCheckReq{Type: 1, Key: key})
	if err != nil {
		return nil, fmt.Errorf("%w：查询扫码状态失败：%v", music.ErrCatalogUnavailable, err)
	}
	p := &music.QRProgress{Key: key, Status: int(resp.Code)}
	if resp.Code != music.QRStatusSuccess {
		return p, nil
	}

	token := a.client.GetCookieValue("MUSIC_U", "MUSIC_R_U")
	if token == "" {
		return nil, fmt.Errorf("%w：登录成功但未取得访问凭据", music.ErrCatalogUnavailable)
	}
	user, err := a.weapi.GetUserInfo(ctx, &weapi.GetUserInfoReq{})
	if err != nil {
		return nil, fmt.Errorf("%w：读取账号信息失败：%v", music.ErrCatalogUnavailable, err)
	}
	credential := &music.Credential{Cookie: "MUSIC_U=" + token}
	if user != nil {
		if user.Account != nil {
			credential.UserID = fmt.Sprintf("%d", user.Account.Id)
		}
		if user.Profile != nil {
			credential.Nickname = user.Profile.Nickname
		}
	}
	p.Credential = credential
	return p, nil
}

// VerifyCredential 把已保存的音乐凭证注入客户端并读取账号信息，
// 账号不存在时返回领域错误 ErrCredentialInvalid，避免把库原始错误上抛。
func (a *Adapter) VerifyCredential(ctx context.Context, c *music.Credential) error {
	if err := a.applyCredential(c); err != nil {
		return err
	}
	resp, err := a.weapi.GetUserInfo(ctx, &weapi.GetUserInfoReq{})
	if err != nil {
		return fmt.Errorf("%w：校验账号信息失败：%v", music.ErrCatalogUnavailable, err)
	}
	if resp == nil || resp.Account == nil || resp.Account.Id == 0 {
		return music.ErrCredentialInvalid
	}
	return nil
}

// applyCredential 把领域凭证的凭据注入客户端会话，供搜索、播放地址等后续请求复用。
// 凭证无效（缺少 MUSIC_U）时直接返回领域错误，不向第三方库发出无凭据请求。
func (a *Adapter) applyCredential(c *music.Credential) error {
	if c == nil {
		return music.ErrCredentialInvalid
	}
	token := tokenFromCookie(c.Cookie)
	if token == "" {
		return music.ErrCredentialInvalid
	}
	u, err := url.Parse(musicDomain)
	if err != nil {
		return fmt.Errorf("%w：解析曲库服务地址失败", music.ErrCatalogUnavailable)
	}
	a.client.SetCookies(u, []*http.Cookie{
		{Name: "MUSIC_U", Value: token},
		{Name: "os", Value: "pc"}, // 保证播放地址返回正常码率（见 SongPlayerV1 注释）
	})
	return nil
}

// 以下搜索请求/响应结构是本适配器私有的第三方协议细节，绝不离开本文件。
// 曲库库 v0.8.1 未提供通用搜索方法，但底层 client.Request 复用 weapi 加解密，
// 因此直接以 weapi 协议请求搜索端点，避免引入第二套加密实现。
type searchReq struct {
	types.ReqCommon
	Keyword string `json:"s"`
	Type    int    `json:"type"` // 1 = 曲目，10 = 歌单，100 = 歌手
	Offset  int    `json:"offset"`
	Limit   int    `json:"limit"`
}

// 搜索类型取曲库协议的字面量，避免把第三方枚举带进领域层。
const (
	searchTypeTrack    = 1
	searchTypePlaylist = 10
	searchTypeArtist   = 100
)

type searchResp struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Result  searchRespData `json:"result"`
}

type searchRespData struct {
	Songs     []searchSong      `json:"songs"`
	Playlists []searchPlaylist  `json:"playlists"`
	Artists   []searchArtistHit `json:"artists"`
}

type searchSong struct {
	ID      int64          `json:"id"`
	Name    string         `json:"name"`
	Artists []searchArtist `json:"artists"`
	Ar      []searchArtist `json:"ar"`
	Album   searchAlbum    `json:"album"`
	Al      searchAlbum    `json:"al"`
	DT      int64          `json:"dt"` // 时长，毫秒
}

type searchArtist struct {
	Name string `json:"name"`
}

type searchAlbum struct {
	Name   string `json:"name"`
	PicURL string `json:"picUrl"`
}

// searchPlaylist 是搜索结果里的歌单卡片：曲库搜索端点不返回归属标记，
// 因此领域 Playlist 的 Ownership 留空（归属只在账号歌单列表里有意义）。
type searchPlaylist struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	CoverURL   string `json:"coverImgUrl"`
	TrackCount int64  `json:"trackCount"`
}

type searchArtistHit struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	PicURL string `json:"picUrl"`
}

// Search 按关键词分别检索曲目、歌单与歌手，把 weapi 的三类结果映射为领域结构。
// 协议细节与第三方类型都留在本适配器内，上层只看到 music.SearchResult。
func (a *Adapter) Search(ctx context.Context, credential *music.Credential, keyword string, limit int) (*music.SearchResult, error) {
	if err := a.applyCredential(credential); err != nil {
		return nil, err
	}
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return emptySearchResult(), nil
	}
	if limit <= 0 {
		limit = 30
	}

	var trackResp searchResp
	if err := a.search(ctx, keyword, limit, searchTypeTrack, &trackResp); err != nil {
		return nil, fmt.Errorf("检索曲目失败：%w", err)
	}
	tracks := make([]*music.Track, 0, len(trackResp.Result.Songs))
	for _, s := range trackResp.Result.Songs {
		if tr := searchTrackToDomain(s); tr != nil {
			tracks = append(tracks, tr)
		}
	}

	var playlistResp searchResp
	if err := a.search(ctx, keyword, limit, searchTypePlaylist, &playlistResp); err != nil {
		return nil, fmt.Errorf("检索歌单失败：%w", err)
	}
	playlists := make([]*music.Playlist, 0, len(playlistResp.Result.Playlists))
	for _, p := range playlistResp.Result.Playlists {
		if p.ID == 0 {
			continue
		}
		playlists = append(playlists, &music.Playlist{
			ID:         strconv.FormatInt(p.ID, 10),
			Name:       p.Name,
			CoverURL:   p.CoverURL,
			TrackCount: int(p.TrackCount),
		})
	}

	var artistResp searchResp
	if err := a.search(ctx, keyword, limit, searchTypeArtist, &artistResp); err != nil {
		return nil, fmt.Errorf("检索歌手失败：%w", err)
	}
	artists := make([]*music.Artist, 0, len(artistResp.Result.Artists))
	for _, hit := range artistResp.Result.Artists {
		if hit.ID == 0 {
			continue
		}
		artists = append(artists, &music.Artist{
			ID:       strconv.FormatInt(hit.ID, 10),
			Name:     hit.Name,
			CoverURL: hit.PicURL,
		})
	}

	return &music.SearchResult{Tracks: tracks, Playlists: playlists, Artists: artists}, nil
}

// search 发起一次 weapi 搜索请求，结果写入调用方提供的 reply。
func (a *Adapter) search(ctx context.Context, keyword string, limit, searchType int, reply *searchResp) error {
	req := &searchReq{Keyword: keyword, Type: searchType, Offset: 0, Limit: limit}
	if _, err := a.client.Request(ctx, "https://music.163.com/weapi/search/get", req, reply, api.NewOptions("weapi.Search")); err != nil {
		return fmt.Errorf("%w：搜索请求失败：%v", music.ErrCatalogUnavailable, err)
	}
	if reply.Code != 200 {
		return fmt.Errorf("%w：曲库服务搜索返回异常（%d）", music.ErrCatalogUnavailable, reply.Code)
	}
	return nil
}

// emptySearchResult 返回三类都为空的结果，保证绑定边界拿到空数组而非 nil。
func emptySearchResult() *music.SearchResult {
	return &music.SearchResult{
		Tracks:    []*music.Track{},
		Playlists: []*music.Playlist{},
		Artists:   []*music.Artist{},
	}
}

// searchTrackToDomain 把 weapi 的歌曲结构映射为领域曲目，无有效标识时返回 nil。
func searchTrackToDomain(s searchSong) *music.Track {
	if s.ID == 0 {
		return nil
	}
	artist := joinArtists(s.Artists)
	if artist == "" {
		artist = joinArtists(s.Ar)
	}
	album, cover := s.Album.Name, s.Album.PicURL
	if album == "" {
		album = s.Al.Name
	}
	if cover == "" {
		cover = s.Al.PicURL
	}
	return &music.Track{
		ID:       strconv.FormatInt(s.ID, 10),
		Title:    s.Name,
		Artist:   artist,
		Album:    album,
		CoverURL: cover,
		Duration: int(s.DT),
	}
}

// joinArtists 把歌手列表拼接为单个展示名。
func joinArtists(artists []searchArtist) string {
	names := make([]string, 0, len(artists))
	for _, a := range artists {
		if name := strings.TrimSpace(a.Name); name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(names, " / ")
}

// GetPlayURL 解析曲目的临时播放地址与时长。下架 / 版权受限曲目映射为
// ErrTrackUnavailable，接口或网络失败映射为 ErrCatalogUnavailable。
func (a *Adapter) GetPlayURL(ctx context.Context, credential *music.Credential, trackID string) (*music.PlayURL, error) {
	if err := a.applyCredential(credential); err != nil {
		return nil, err
	}
	id, err := strconv.ParseInt(strings.TrimSpace(trackID), 10, 64)
	if err != nil || id <= 0 {
		return nil, fmt.Errorf("%w：曲目标识无效", music.ErrTrackUnavailable)
	}
	resp, err := a.weapi.SongPlayerV1(ctx, &weapi.SongPlayerV1Req{
		Ids:   types.IntsString{id},
		Level: types.LevelStandard,
	})
	if err != nil {
		return nil, fmt.Errorf("%w：解析播放地址失败：%v", music.ErrCatalogUnavailable, err)
	}
	if resp == nil || resp.Code != 200 {
		return nil, fmt.Errorf("%w：曲库服务未返回播放地址", music.ErrCatalogUnavailable)
	}
	if len(resp.Data) == 0 {
		return nil, music.ErrTrackUnavailable
	}
	data := resp.Data[0]
	if data.Code != 200 || strings.TrimSpace(data.Url) == "" {
		return nil, music.ErrTrackUnavailable
	}
	return &music.PlayURL{
		URL:       data.Url,
		Duration:  int(data.Time),
		ExpiresIn: int(data.Expi),
	}, nil
}

// 歌词协议细节只留在适配器内。YRC / KRC 的时间轴形如
// [00:12.345]想(0,500)说(500,250)，括号内为「相对本行起点的毫秒偏移, 持续毫秒」；
// LRC 只有行时间戳，适配器把它降级成一个覆盖整行的词，供逐字视图沿用同一结构。
var (
	lyricLinePattern = regexp.MustCompile(`^\[(\d+):(\d+(?:\.\d+)?)\](.*)$`)
	lyricWordPattern = regexp.MustCompile(`([^()]+)\((\d+),(\d+)\)`)
)

// GetWordLyrics 读取曲目逐字歌词。优先用逐字（YRC），其次 KRC，
// 最后降级到逐行 LRC；任何一级有内容即转换为领域结构返回。
func (a *Adapter) GetWordLyrics(ctx context.Context, credential *music.Credential, trackID string) (*music.WordLyrics, error) {
	if err := a.applyCredential(credential); err != nil {
		return nil, err
	}
	id, err := strconv.ParseInt(strings.TrimSpace(trackID), 10, 64)
	if err != nil || id <= 0 {
		return nil, fmt.Errorf("%w：曲目标识无效", music.ErrTrackUnavailable)
	}
	resp, err := a.weapi.LyricV1(ctx, &weapi.LyricV1Req{Id: id})
	if err != nil {
		return nil, fmt.Errorf("%w：读取逐字歌词失败：%v", music.ErrCatalogUnavailable, err)
	}
	if resp == nil || resp.Code != 200 {
		return nil, fmt.Errorf("%w：曲库服务未返回歌词", music.ErrCatalogUnavailable)
	}
	source := resp.Yrc.Lyric
	if strings.TrimSpace(source) == "" {
		source = resp.KLyric.Lyric
	}
	if strings.TrimSpace(source) == "" {
		source = resp.Lrc.Lyric
	}
	lines := parseLyricSource(source)
	return &music.WordLyrics{TrackID: trackID, Lines: lines}, nil
}

// parseLyricSource 把上游歌词文本转换为领域行序列。空串返回空切片，
// 交给 App 层给出「暂无歌词」的空状态，不阻断播放。
func parseLyricSource(source string) []music.LyricLine {
	raw := make([]music.LyricLine, 0)
	for _, text := range strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n") {
		m := lyricLinePattern.FindStringSubmatch(strings.TrimSpace(text))
		if m == nil {
			continue
		}
		minutes, errMin := strconv.Atoi(m[1])
		seconds, errSec := strconv.ParseFloat(m[2], 64)
		if errMin != nil || errSec != nil {
			continue
		}
		content := strings.TrimSpace(m[3])
		if content == "" {
			continue
		}
		start := minutes*60_000 + int(seconds*1000)
		if start < 0 {
			start = 0
		}
		raw = append(raw, lineFromContent(start, content))
	}
	if len(raw) == 0 {
		return []music.LyricLine{}
	}
	sort.SliceStable(raw, func(i, j int) bool { return raw[i].StartMs < raw[j].StartMs })
	// 行末时间缺省取下一行起点，最后一行给一个合理的展示时长。
	const defaultLineMs = 4000
	for i := range raw {
		if raw[i].EndMs > raw[i].StartMs {
			continue
		}
		end := raw[i].StartMs + defaultLineMs
		if i+1 < len(raw) && raw[i+1].StartMs > raw[i].StartMs {
			end = raw[i+1].StartMs
		}
		raw[i].EndMs = end
		for j := range raw[i].Words {
			if raw[i].Words[j].EndMs <= raw[i].Words[j].StartMs {
				raw[i].Words[j].EndMs = end
			}
		}
	}
	return raw
}

// lineFromContent 解析一行内容：含 (start,duration) 时间轴则按字/词映射，
// 否则整行作为一个词，实现逐行歌词到领域结构的降级。
func lineFromContent(start int, content string) music.LyricLine {
	matches := lyricWordPattern.FindAllStringSubmatch(content, -1)
	line := music.LyricLine{StartMs: start}
	if len(matches) == 0 {
		line.Text = content
		line.Words = []music.LyricWord{{Text: content, StartMs: start}}
		return line
	}
	words := make([]music.LyricWord, 0, len(matches))
	texts := make([]string, 0, len(matches))
	end := start
	for _, m := range matches {
		offset, errOffset := strconv.Atoi(m[2])
		duration, errDuration := strconv.Atoi(m[3])
		if errOffset != nil || errDuration != nil || duration <= 0 {
			continue
		}
		wordStart := start + offset
		wordEnd := wordStart + duration
		words = append(words, music.LyricWord{Text: strings.TrimSpace(m[1]), StartMs: wordStart, EndMs: wordEnd})
		texts = append(texts, m[1])
		if wordEnd > end {
			end = wordEnd
		}
	}
	if len(words) == 0 {
		line.Text = content
		line.Words = []music.LyricWord{{Text: content, StartMs: start}}
		return line
	}
	line.Text = strings.Join(texts, "")
	line.Words = words
	line.EndMs = end
	return line
}

// tokenFromCookie 从领域凭证的 Cookie 串里提取 MUSIC_U 值。
func tokenFromCookie(cookie string) string {
	for _, part := range strings.Split(cookie, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 && kv[0] == "MUSIC_U" {
			return strings.TrimSpace(kv[1])
		}
	}
	return ""
}

// ListPlaylists 读取账号下指定归属的歌单列表（ticket 03）。
// 第三方协议结构只在本适配器内使用，向上只返回 music.Playlist。
func (a *Adapter) ListPlaylists(ctx context.Context, credential *music.Credential, kind string) ([]*music.Playlist, error) {
	if err := a.applyCredential(credential); err != nil {
		return nil, err
	}
	resp, err := a.weapi.Playlist(ctx, &weapi.PlaylistReq{Uid: credential.UserID, Limit: "1000"})
	if err != nil {
		return nil, fmt.Errorf("%w：读取歌单列表失败：%v", music.ErrCatalogUnavailable, err)
	}
	if resp == nil || resp.Code != 200 {
		return nil, fmt.Errorf("%w：曲库服务歌单列表返回异常", music.ErrCatalogUnavailable)
	}
	out := make([]*music.Playlist, 0, len(resp.Playlist))
	for _, p := range resp.Playlist {
		if p.Id == 0 {
			continue
		}
		// 曲库协议里「收藏的歌单」带 subscribed 标记；创建的歌单（含「我喜欢的音乐」）不带。
		ownership := music.PlaylistKindCreated
		if p.Subscribed {
			ownership = music.PlaylistKindCollected
		}
		if kind != ownership {
			continue
		}
		out = append(out, &music.Playlist{
			ID:         strconv.FormatInt(p.Id, 10),
			Name:       p.Name,
			CoverURL:   p.CoverImgUrl,
			TrackCount: int(p.TrackCount),
			Ownership:  ownership,
		})
	}
	return out, nil
}

// GetPlaylistDetail 读取歌单详情与完整曲目列表（ticket 03）。
//
// 曲库详情接口只随附少量曲目详情，完整顺序由 TrackIds 给出；因此先收集详情接口
// 已带的曲目，再分批用 SongDetail 补全，最后严格按 TrackIds 顺序输出。
// 第三方协议结构只在本适配器内使用，向上只返回 music.PlaylistDetail。
func (a *Adapter) GetPlaylistDetail(ctx context.Context, credential *music.Credential, playlistID string) (*music.PlaylistDetail, error) {
	if err := a.applyCredential(credential); err != nil {
		return nil, err
	}
	id := strings.TrimSpace(playlistID)
	numericID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || numericID <= 0 {
		return nil, fmt.Errorf("%w：歌单标识无效", music.ErrPlaylistUnavailable)
	}
	resp, err := a.weapi.PlaylistDetail(ctx, &weapi.PlaylistDetailReq{Id: id, N: "100000", S: "8"})
	if err != nil {
		return nil, fmt.Errorf("%w：读取歌单详情失败：%v", music.ErrCatalogUnavailable, err)
	}
	if resp == nil || resp.Code != 200 || resp.Playlist.Id == 0 {
		return nil, fmt.Errorf("%w：曲库服务未返回该歌单", music.ErrPlaylistUnavailable)
	}
	pl := resp.Playlist
	ownership := music.PlaylistKindCreated
	if strconv.FormatInt(pl.UserId, 10) != credential.UserID {
		ownership = music.PlaylistKindCollected
	}
	base := &music.Playlist{
		ID:         strconv.FormatInt(pl.Id, 10),
		Name:       pl.Name,
		CoverURL:   pl.CoverImgUrl,
		TrackCount: int(pl.TrackCount),
		Ownership:  ownership,
	}

	// 详情接口自带的曲目（通常不超过 10 首）先入表，避免只靠批量接口。
	byID := make(map[int64]*music.Track, len(pl.Tracks))
	for _, tr := range pl.Tracks {
		if tr.Id == 0 {
			continue
		}
		byID[tr.Id] = &music.Track{
			ID:       strconv.FormatInt(tr.Id, 10),
			Title:    tr.Name,
			Artist:   joinCatalogArtists(tr.Ar),
			Album:    tr.Al.Name,
			CoverURL: tr.Al.PicUrl,
			Duration: int(tr.Dt),
		}
	}

	ids := make([]int64, 0, len(pl.TrackIds))
	for _, ti := range pl.TrackIds {
		if ti.Id != 0 {
			ids = append(ids, ti.Id)
		}
	}
	// 批量补全曲目详情；某一批失败时降级为已有信息，不让整张歌单打不开。
	const batchSize = 100
	for start := 0; start < len(ids); start += batchSize {
		end := start + batchSize
		if end > len(ids) {
			end = len(ids)
		}
		req := &weapi.SongDetailReq{C: make([]weapi.SongDetailReqList, 0, end-start)}
		for _, id := range ids[start:end] {
			req.C = append(req.C, weapi.SongDetailReqList{Id: strconv.FormatInt(id, 10)})
		}
		songs, songErr := a.weapi.SongDetail(ctx, req)
		if songErr != nil || songs == nil || songs.Code != 200 {
			continue
		}
		for _, s := range songs.Songs {
			if s.Id == 0 {
				continue
			}
			byID[s.Id] = &music.Track{
				ID:       strconv.FormatInt(s.Id, 10),
				Title:    s.Name,
				Artist:   joinCatalogArtists(s.Ar),
				Album:    s.Al.Name,
				CoverURL: s.Al.PicUrl,
				Duration: int(s.Dt),
			}
		}
	}

	tracks := make([]*music.Track, 0, len(ids))
	for _, id := range ids {
		if tr, ok := byID[id]; ok {
			tracks = append(tracks, tr)
			continue
		}
		// 补全失败时保留曲目标识：播放器按 ID 解析播放地址仍可工作。
		tracks = append(tracks, &music.Track{ID: strconv.FormatInt(id, 10)})
	}
	return &music.PlaylistDetail{Playlist: base, Tracks: tracks}, nil
}

// joinCatalogArtists 把曲库歌单/歌曲详情里的歌手列表拼成单个展示名。
func joinCatalogArtists(artists []types.Artist) string {
	names := make([]string, 0, len(artists))
	for _, a := range artists {
		if name := strings.TrimSpace(a.Name); name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(names, " / ")
}

// 发现页的歌单列表端点。第三方库未封装这两个协议，沿用搜索端点的做法：
// 复用客户端的 weapi 加解密，协议结构只留在本适配器内。
const (
	hotPlaylistsEndpoint      = musicDomain + "/weapi/personalized/playlist"
	personalPlaylistsEndpoint = musicDomain + "/weapi/discovery/recommend/resource"
)

type discoveryPlaylistReq struct {
	Limit  int  `json:"limit"`
	Offset int  `json:"offset"`
	Total  bool `json:"total"`
}

type discoveryPlaylistResp struct {
	Code      int64                  `json:"code"`
	Result    []discoveryPlaylistHit `json:"result"`
	Recommend []discoveryPlaylistHit `json:"recommend"`
}

type discoveryPlaylistHit struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	CoverURL        string  `json:"picUrl"`
	PlayCount       float64 `json:"playCount"`
	PlayCountLegacy float64 `json:"playcount"` // 推荐资源端点用小写 c
	TrackCount      float64 `json:"trackCount"`
	Description     string  `json:"description"`
	UpdateFrequency string  `json:"updateFrequency"`
}

// playCount 兼容「热门推荐」与「推荐资源」两个端点的字段大小写差异。
// 上游部分响应用科学计数法返回播放量，因此用浮点字段接收后转整数展示。
func (h discoveryPlaylistHit) playCount() int64 {
	if h.PlayCount != 0 {
		return int64(h.PlayCount)
	}
	return int64(h.PlayCountLegacy)
}

// GetDiscovery 读取发现页数据。单个段落失败时降级为空切片，避免一个非关键
// 接口失效就整页不可用；凭证失效与全部段落失败才会返回领域错误。
func (a *Adapter) GetDiscovery(ctx context.Context, credential *music.Credential) (*music.Discovery, error) {
	if err := a.applyCredential(credential); err != nil {
		return nil, err
	}
	out := &music.Discovery{
		HotPlaylists:      []*music.DiscoveryPlaylist{},
		PersonalPlaylists: []*music.DiscoveryPlaylist{},
		DailyTracks:       []*music.Track{},
		Charts:            []*music.DiscoveryPlaylist{},
	}

	hot, hotErr := a.fetchDiscoveryPlaylists(ctx, hotPlaylistsEndpoint, func(resp *discoveryPlaylistResp) []discoveryPlaylistHit {
		return resp.Result
	})
	if hotErr == nil {
		out.HotPlaylists = hot
	}

	personal, personalErr := a.fetchDiscoveryPlaylists(ctx, personalPlaylistsEndpoint, func(resp *discoveryPlaylistResp) []discoveryPlaylistHit {
		return resp.Recommend
	})
	if personalErr == nil {
		out.PersonalPlaylists = personal
	}

	daily, dailyErr := a.fetchDailyTracks(ctx)
	if dailyErr == nil {
		out.DailyTracks = daily
	} else if errors.Is(dailyErr, music.ErrCredentialInvalid) {
		return nil, dailyErr
	}

	charts, chartErr := a.fetchCharts(ctx)
	if chartErr == nil {
		out.Charts = charts
	}

	loaded := len(out.HotPlaylists) + len(out.PersonalPlaylists) + len(out.DailyTracks) + len(out.Charts)
	if loaded == 0 {
		return nil, fmt.Errorf("%w：发现页数据暂不可用", music.ErrCatalogUnavailable)
	}
	return out, nil
}

// fetchDiscoveryPlaylists 发起一次歌单列表请求，selectItems 从响应中取对应段落。
func (a *Adapter) fetchDiscoveryPlaylists(ctx context.Context, endpoint string, selectItems func(*discoveryPlaylistResp) []discoveryPlaylistHit) ([]*music.DiscoveryPlaylist, error) {
	req := &discoveryPlaylistReq{Limit: 12, Offset: 0, Total: true}
	var resp discoveryPlaylistResp
	if _, err := a.client.Request(ctx, endpoint, req, &resp, api.NewOptions("weapi.Discovery")); err != nil {
		return nil, fmt.Errorf("%w：读取发现页歌单失败：%v", music.ErrCatalogUnavailable, err)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("%w：发现页歌单返回异常（%d）", music.ErrCatalogUnavailable, resp.Code)
	}
	if selectItems == nil {
		return []*music.DiscoveryPlaylist{}, nil
	}
	items := selectItems(&resp)
	out := make([]*music.DiscoveryPlaylist, 0, len(items))
	for _, hit := range items {
		if hit.ID == 0 {
			continue
		}
		out = append(out, &music.DiscoveryPlaylist{
			Playlist: &music.Playlist{
				ID:         strconv.FormatInt(hit.ID, 10),
				Name:       hit.Name,
				CoverURL:   hit.CoverURL,
				TrackCount: int(hit.TrackCount),
			},
			PlayCount:       hit.playCount(),
			UpdateFrequency: hit.UpdateFrequency,
			Description:     hit.Description,
		})
	}
	return out, nil
}

// fetchDailyTracks 读取每日推荐曲目；301/400 表示音乐凭证失效。
func (a *Adapter) fetchDailyTracks(ctx context.Context) ([]*music.Track, error) {
	resp, err := a.weapi.RecommendSongs(ctx, &weapi.RecommendSongsReq{})
	if err != nil {
		return nil, fmt.Errorf("%w：读取每日推荐失败：%v", music.ErrCatalogUnavailable, err)
	}
	if resp == nil {
		return nil, fmt.Errorf("%w：曲库服务未返回每日推荐", music.ErrCatalogUnavailable)
	}
	if resp.Code == 301 || resp.Code == 400 {
		return nil, fmt.Errorf("%w：曲库服务要求重新登录", music.ErrCredentialInvalid)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("%w：每日推荐返回异常（%d）", music.ErrCatalogUnavailable, resp.Code)
	}
	out := make([]*music.Track, 0, len(resp.Data.DailySongs))
	for _, s := range resp.Data.DailySongs {
		if s.Id == 0 {
			continue
		}
		artists := make([]string, 0, len(s.Ar))
		for _, ar := range s.Ar {
			if name := strings.TrimSpace(ar.Name); name != "" {
				artists = append(artists, name)
			}
		}
		out = append(out, &music.Track{
			ID:       strconv.FormatInt(s.Id, 10),
			Title:    s.Name,
			Artist:   strings.Join(artists, " / "),
			Album:    s.Al.Name,
			CoverURL: s.Al.PicUrl,
			Duration: int(s.Dt),
		})
	}
	return out, nil
}

// fetchCharts 读取榜单列表并映射为发现页卡片；榜单详情复用歌单详情接口。
func (a *Adapter) fetchCharts(ctx context.Context) ([]*music.DiscoveryPlaylist, error) {
	resp, err := a.weapi.TopList(ctx, &weapi.TopListReq{})
	if err != nil {
		return nil, fmt.Errorf("%w：读取榜单列表失败：%v", music.ErrCatalogUnavailable, err)
	}
	if resp == nil || resp.Code != 200 {
		return nil, fmt.Errorf("%w：曲库服务未返回榜单列表", music.ErrCatalogUnavailable)
	}
	const maxCharts = 8
	out := make([]*music.DiscoveryPlaylist, 0, len(resp.List))
	for _, item := range resp.List {
		if item.Id == 0 {
			continue
		}
		out = append(out, &music.DiscoveryPlaylist{
			Playlist: &music.Playlist{
				ID:         strconv.FormatInt(item.Id, 10),
				Name:       item.Name,
				CoverURL:   item.CoverImgUrl,
				TrackCount: item.TrackCount,
			},
			PlayCount:       item.PlayCount,
			UpdateFrequency: item.UpdateFrequency,
			Description:     descriptionFromTopList(item.Description),
		})
		if len(out) >= maxCharts {
			break
		}
	}
	return out, nil
}

// descriptionFromTopList 把榜单接口的指针简介安全地映射为字符串。
func descriptionFromTopList(desc *string) string {
	if desc == nil {
		return ""
	}
	return *desc
}

// 红心端点的协议结构只留在本适配器内。weapi 的 /weapi/song/like 是社区广泛
// 使用的非官方端点（第三方库 v0.8.1 只封装了 eapi 版本），因此复用底层
// client.Request 的 weapi 加解密，与搜索 / 发现页保持同一套会话与登录态。
const trackLikeEndpoint = musicDomain + "/weapi/song/like"

type trackLikeReq struct {
	types.ReqCommon
	TrackID string `json:"trackId"`
	Like    string `json:"like"` // "true" / "false"
}

type trackLikeResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// SetTrackLike 把曲目红心或取消红心到曲库服务账号的「我喜欢的音乐」。
// csrf_token 同时放进 body（weapi 写接口要求）与 query（底层会自动注入，双保险）。
// 未登录 / 凭证失效返回 ErrCredentialInvalid，接口异常返回 ErrCatalogUnavailable。
func (a *Adapter) SetTrackLike(ctx context.Context, credential *music.Credential, trackID string, like bool) error {
	if err := a.applyCredential(credential); err != nil {
		return err
	}
	id := strings.TrimSpace(trackID)
	if id == "" {
		return fmt.Errorf("%w：曲目标识无效，无法同步红心", music.ErrTrackUnavailable)
	}
	csrf, _ := a.client.GetCSRF(trackLikeEndpoint)
	req := &trackLikeReq{
		ReqCommon: types.ReqCommon{CSRFToken: csrf},
		TrackID:   id,
		Like:      strconv.FormatBool(like),
	}
	var resp trackLikeResp
	if _, err := a.client.Request(ctx, trackLikeEndpoint, req, &resp, api.NewOptions("weapi.SongLike")); err != nil {
		return fmt.Errorf("%w：同步红心失败：%v", music.ErrCatalogUnavailable, err)
	}
	// 301 / 400 表示登录态失效，须让上层提示重新登录。
	if resp.Code == 301 || resp.Code == 400 {
		return fmt.Errorf("%w：曲库服务要求重新登录", music.ErrCredentialInvalid)
	}
	if resp.Code != 200 {
		return fmt.Errorf("%w：红心接口返回异常（%d）", music.ErrCatalogUnavailable, resp.Code)
	}
	return nil
}
