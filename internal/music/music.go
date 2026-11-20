// Package music 定义音乐模块的领域结构与曲库服务边界。
//
// 本包只承载领域口径（见 GLOSSARY.md）：音乐模块以曲库服务为外部数据源，
// 通过音乐凭证取得访问用户账号的资格。曲库服务的第三方实现（含其类型）
// 被隔离在 internal/music 的适配器内，App 层只依赖本包的领域结构与 Catalog
// 接口，不得把第三方库的类型泄漏到 Wails 绑定边界。
package music

import (
	"context"
	"errors"
)

// 扫码登录状态码，与曲库服务协议保持一致。
const (
	QRStatusExpired        = 800 // 二维码已过期，前端应引导重新生成
	QRStatusWaitingScan    = 801 // 等待扫码
	QRStatusWaitingConfirm = 802 // 待确认
	QRStatusSuccess        = 803 // 扫码成功
)

// QRCode 是一次扫码登录会话的二维码，供前端展示与轮询。
type QRCode struct {
	Key          string // 会话标识，供后续轮询
	URL          string // 二维码内容（扫码后跳转的地址）
	ImageDataURL string // 可直接显示的 PNG data URL，免去前端引入二维码库
	ExpiresIn    int    // 有效期，单位秒
	Status       int    // 初始状态码，一般为 QRStatusWaitingScan
}

// QRProgress 是一次扫码轮询的结果。
type QRProgress struct {
	Key    string // 会话标识
	Status int    // 状态码：800 / 801 / 802 / 803
	// Credential 仅在 QRStatusSuccess 时非空，由 App 层负责落库，
	// 绝不作为绑定返回值下发前端。
	Credential *Credential
}

// Credential 是音乐凭证：用户扫码登录后在曲库服务侧获得的账号凭据。
//
// 它是领域结构，不是第三方库类型。Cookie 等敏感字段只在加密后落入
// 工作台库 secrets，明文不出现在 settings 表或绑定返回值中。
type Credential struct {
	UserID   string `json:"user_id"`  // 曲库服务侧账号标识
	Nickname string `json:"nickname"` // 账号昵称，供登录状态展示
	Cookie   string `json:"cookie"`   // 访问曲库服务的凭据原文
}

// Track 曲目：一首可播放的音乐，携带标识、标题、歌手、专辑、封面与时长。
// 时长单位为毫秒，与前端播放器的进度口径一致（见 GLOSSARY.md「曲目」）。
type Track struct {
	ID       string `json:"id"`          // 曲库服务侧曲目标识
	Title    string `json:"title"`       // 曲名
	Artist   string `json:"artist"`      // 歌手
	Album    string `json:"album"`       // 专辑
	CoverURL string `json:"cover_url"`   // 封面地址
	Duration int    `json:"duration_ms"` // 时长，毫秒
}

// Artist 歌手：曲库服务侧的歌手身份与展示信息，仅用于搜索结果展示，
// 不落入工作台库（见 GLOSSARY.md「曲库服务」）。
type Artist struct {
	ID       string `json:"id"`        // 曲库服务侧歌手标识
	Name     string `json:"name"`      // 歌手名
	CoverURL string `json:"cover_url"` // 歌手头像
}

// SearchResult 关键词搜索的三类结果：曲目、歌单与歌手。
// 三类各自独立，任一类无结果返回空切片，由 App 层统一给出空状态。
type SearchResult struct {
	Tracks    []*Track    `json:"tracks"`
	Playlists []*Playlist `json:"playlists"`
	Artists   []*Artist   `json:"artists"`
}

// 歌单归属：账号下的歌单分「创建的」与「收藏的」两类（见 GLOSSARY.md）。
const (
	PlaylistKindCreated   = "created"   // 我创建的
	PlaylistKindCollected = "collected" // 我收藏的
)

// Playlist 歌单：曲库服务侧账号下曲目的有序集合，是账号云端数据，
// 不是工作台里的仓库收藏，也不是本地播放队列（见 GLOSSARY.md）。
type Playlist struct {
	ID         string `json:"id"`          // 曲库服务侧歌单标识
	Name       string `json:"name"`        // 歌单名称
	CoverURL   string `json:"cover_url"`   // 封面地址
	TrackCount int    `json:"track_count"` // 曲目数
	Ownership  string `json:"ownership"`   // created / collected
}

// PlaylistDetail 歌单详情：歌单元信息与其有序曲目列表。
// 曲目按歌单云端顺序排列，供「播放全部」一次性填入本地播放队列。
type PlaylistDetail struct {
	Playlist *Playlist `json:"playlist"`
	Tracks   []*Track  `json:"tracks"`
}

// DiscoveryPlaylist 发现页歌单卡片：在歌单基础上补充推荐位展示所需的
// 播放量、更新频率与简介；榜单卡片同样复用这一结构。
type DiscoveryPlaylist struct {
	Playlist        *Playlist `json:"playlist"`
	PlayCount       int64     `json:"play_count"`
	UpdateFrequency string    `json:"update_frequency"`
	Description     string    `json:"description"`
}

// Discovery 发现页数据：热门推荐、个性化推荐、每日推荐与榜单各自独立，
// 任一段落无数据返回空切片，由 App 层统一给出空状态。
type Discovery struct {
	HotPlaylists      []*DiscoveryPlaylist `json:"hot_playlists"`
	PersonalPlaylists []*DiscoveryPlaylist `json:"personal_playlists"`
	DailyTracks       []*Track             `json:"daily_tracks"`
	Charts            []*DiscoveryPlaylist `json:"charts"`
}

// PlayURL 曲目的临时播放地址。上游地址带时效与防盗链约束，
// 只存在于适配器与音频转发端点内部，绝不作为 App 绑定返回值下发前端。
type PlayURL struct {
	URL       string `json:"url"`
	Duration  int    `json:"duration_ms"` // 时长，毫秒
	ExpiresIn int    `json:"expires_in"`  // 有效期，秒
}

// LyricWord 一个字/词及其在时间轴上的区间，单位毫秒。
// 逐字歌词的最小展示单元，供前端高亮当前字。
type LyricWord struct {
	Text    string `json:"text"`
	StartMs int    `json:"start_ms"`
	EndMs   int    `json:"end_ms"`
}

// LyricLine 一行歌词，携带整行时间轴与行内字/词级时间轴。
//
// Text 是整行纯文本，供普通歌词视图降级展示；Words 在曲库服务只返回逐行
// 歌词时由适配器降级生成（整行作为一个词），因此逐字视图不会因为没有
// 字级数据而崩溃。
type LyricLine struct {
	StartMs int         `json:"start_ms"`
	EndMs   int         `json:"end_ms"`
	Text    string      `json:"text"`
	Words   []LyricWord `json:"words"`
}

// WordLyrics 逐字歌词：按需从曲库服务读取，不落入工作台库。
// 逐字歌词与普通歌词共用这一份领域数据，区别只在前端的展示精度。
type WordLyrics struct {
	TrackID string      `json:"track_id"`
	Lines   []LyricLine `json:"lines"`
}

// Catalog 是曲库服务的可注入边界。
//
// App 层持有此接口而非具体实现，使扫码登录、凭证校验、搜索与播放地址解析
// 等能力可用替身测试，第三方库升级或替换（见 ADR-0003 的许可证风险）
// 也不影响上层。ticket 01 的三个方法保持不变，此处只做扩展。
type Catalog interface {
	// CreateQRCode 发起扫码登录，返回二维码与会话标识。
	CreateQRCode(ctx context.Context) (*QRCode, error)
	// QueryQRCode 查询扫码状态；成功时附带音乐凭证。
	QueryQRCode(ctx context.Context, key string) (*QRProgress, error)
	// VerifyCredential 校验音乐凭证是否仍然有效。
	// 失效返回 ErrCredentialInvalid，其余失败返回 ErrCatalogUnavailable 或包装错误。
	VerifyCredential(ctx context.Context, credential *Credential) error
	// Search 按关键词检索曲目、歌单与歌手。无结果的三类各自返回空切片而非错误。
	// 凭证失效返回 ErrCredentialInvalid，接口失败返回 ErrCatalogUnavailable。
	Search(ctx context.Context, credential *Credential, keyword string, limit int) (*SearchResult, error)
	// GetPlayURL 解析曲目的临时播放地址。
	// 曲目下架或版权受限返回 ErrTrackUnavailable，接口失败返回 ErrCatalogUnavailable。
	GetPlayURL(ctx context.Context, credential *Credential, trackID string) (*PlayURL, error)
	// ListPlaylists 读取账号下指定归属的歌单列表（kind 取 PlaylistKindCreated / PlaylistKindCollected）。
	// 凭证失效返回 ErrCredentialInvalid，接口失败返回 ErrCatalogUnavailable。
	ListPlaylists(ctx context.Context, credential *Credential, kind string) ([]*Playlist, error)
	// GetPlaylistDetail 读取歌单详情与完整曲目列表。
	// 歌单不存在或无权限返回 ErrPlaylistUnavailable，接口失败返回 ErrCatalogUnavailable。
	GetPlaylistDetail(ctx context.Context, credential *Credential, playlistID string) (*PlaylistDetail, error)
	// GetWordLyrics 读取曲目的逐字歌词。上游只有逐行歌词时由适配器转换为领域结构；
	// 曲目无歌词返回空的 WordLyrics 而非错误，接口失败返回 ErrCatalogUnavailable。
	GetWordLyrics(ctx context.Context, credential *Credential, trackID string) (*WordLyrics, error)
	// GetDiscovery 读取发现页的热门推荐、个性化推荐、每日推荐与榜单。
	// 单个段落接口失败时降级为空切片，全部失败返回 ErrCatalogUnavailable；
	// 凭证失效返回 ErrCredentialInvalid。
	GetDiscovery(ctx context.Context, credential *Credential) (*Discovery, error)
	// SetTrackLike 把曲目红心（like=true）或取消红心（like=false）到曲库服务账号的
	// 「我喜欢的音乐」。凭证失效返回 ErrCredentialInvalid，接口失败返回 ErrCatalogUnavailable。
	// 本方法是本地已落库后的「尽力同步」，失败不影响本地红心状态。
	SetTrackLike(ctx context.Context, credential *Credential, trackID string, like bool) error
}

// 领域错误哨兵。App 层据此转换为前端可理解文案，不把第三方库的原始错误抛给用户。
var (
	// ErrCredentialInvalid 音乐凭证已失效，需重新扫码登录。
	ErrCredentialInvalid = errors.New("音乐凭证已失效，请重新扫码登录")
	// ErrCatalogUnavailable 曲库服务暂不可用，仅影响音乐模块。
	ErrCatalogUnavailable = errors.New("曲库服务暂不可用，请稍后重试")
	// ErrTrackUnavailable 曲目下架或版权受限，暂时无法播放，可换一首。
	ErrTrackUnavailable = errors.New("该曲目暂时无法播放，请换一首试试")
	// ErrPlaylistUnavailable 歌单不存在、已删除或无权限查看。
	ErrPlaylistUnavailable = errors.New("该歌单暂时无法查看，请回到列表重新选择")
)

// StatusMessage 把扫码状态码转成面向用户的中文文案（图标由前端补充）。
func StatusMessage(code int) string {
	switch code {
	case QRStatusExpired:
		return "二维码已过期，请重新生成"
	case QRStatusWaitingScan:
		return "请使用曲库服务的 App 扫码"
	case QRStatusWaitingConfirm:
		return "已扫码，请在 App 上确认登录"
	case QRStatusSuccess:
		return "登录成功"
	default:
		return "未知状态，请重新生成二维码"
	}
}
