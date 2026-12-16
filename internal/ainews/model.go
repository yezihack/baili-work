package ainews

// ---------------------------------------------------------------------------
// 通用元数据与缓存信息
// ---------------------------------------------------------------------------

// Attribution 是 AIHOT 返回的机器可读来源声明。
type Attribution struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Notice 是 AIHOT 随响应附带的可选提示（非新闻正文）。
type Notice struct {
	Type     string `json:"type"`
	Audience string `json:"audience"`
	Message  string `json:"message"`
	URL      string `json:"url"`
	Hint     string `json:"hint,omitempty"`
	Latest   string `json:"latest,omitempty"`
	Sunset   string `json:"sunset,omitempty"`
}

// SourceRef 描述单条新闻的来源信息。
type SourceRef struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

// ItemLinks 描述单条新闻的 AIHOT 阅读页与原文链接。
type ItemLinks struct {
	AIHOT    string `json:"aihot"`
	Original string `json:"original"`
}

// DailyContentLinks 描述简报条目的链接（aihot 在部分旧期可能为空）。
type DailyContentLinks struct {
	AIHOT    string `json:"aihot"`
	Original string `json:"original"`
}

// AIHOTLink 仅含 AIHOT 页面地址的链接结构。
type AIHOTLink struct {
	AIHOT string `json:"aihot"`
}

// CacheMeta 描述本次响应的本地缓存命中与降级状态，供界面展示时效提示。
type CacheMeta struct {
	FromCache bool   `json:"fromCache"`
	Stale     bool   `json:"stale"`
	FetchedAt string `json:"fetchedAt"`
	ExpiresAt string `json:"expiresAt"`
	Warning   string `json:"warning,omitempty"`
}

// Problem 是 AIHOT 接口失败时返回的 RFC 9457 问题详情。
type Problem struct {
	Type       string `json:"type"`
	Title      string `json:"title"`
	Status     int    `json:"status"`
	Detail     string `json:"detail"`
	Code       string `json:"code"`
	RequestID  string `json:"requestId"`
	RetryAfter int    `json:"retryAfter,omitempty"`
}

// ---------------------------------------------------------------------------
// 最新资讯 (/api/v1/items)
// ---------------------------------------------------------------------------

// ListItemsOptions 定义最新资讯列表查询条件。
type ListItemsOptions struct {
	Mode         string `json:"mode"`         // selected | all
	Category     string `json:"category"`     // ai-models | ai-products | industry | paper | tip | opinion | ""
	Window       string `json:"window"`       // 24h | 7d
	By           string `json:"by"`           // timeline | published
	Query        string `json:"query"`        // 2-200 字符关键词
	Limit        int    `json:"limit"`        // 1-100，默认 30
	Cursor       string `json:"cursor"`       // 上一页返回的 nextCursor
	Lang         string `json:"lang"`         // zh | en
	ForceRefresh bool   `json:"forceRefresh"` // 跳过未过期缓存，携带 ETag 向源站校验
}

// ItemsQuery 回显服务端生效的查询参数。
type ItemsQuery struct {
	Mode     string `json:"mode"`
	Category string `json:"category"`
	Window   string `json:"window"`
	Q        string `json:"q"`
	By       string `json:"by"`
	Ordering string `json:"ordering"`
}

// Item 是单条公开 AI 资讯。
type Item struct {
	ID            string       `json:"id"`
	Title         string       `json:"title"`
	OriginalTitle string       `json:"originalTitle"`
	Summary       string       `json:"summary"`
	Source        SourceRef    `json:"source"`
	Links         ItemLinks    `json:"links"`
	PublishedAt   string       `json:"publishedAt"`
	DiscoveredAt  string       `json:"discoveredAt"`
	Category      string       `json:"category"`
	Score         *float64     `json:"score"`
	Selected      bool         `json:"selected"`
	Reason        string       `json:"reason"`
	Attribution   *Attribution `json:"attribution,omitempty"`
}

// Page 是游标分页信息。
type Page struct {
	Count      int    `json:"count"`
	HasMore    bool   `json:"hasMore"`
	NextCursor string `json:"nextCursor"`
}

// ItemsResult 是最新资讯接口的完整返回。
type ItemsResult struct {
	SchemaVersion int        `json:"schemaVersion"`
	Query         ItemsQuery `json:"query"`
	Items         []Item     `json:"items"`
	Page          Page       `json:"page"`
	Notice        *Notice    `json:"notice,omitempty"`
	Cache         CacheMeta  `json:"cache"`
}

// ---------------------------------------------------------------------------
// 热点事件 (/api/v1/hot-topics) 与事件脉络 (/api/v1/stories/{publicId})
// ---------------------------------------------------------------------------

// HotTopicLinks 描述热点条目的相关链接。
type HotTopicLinks struct {
	AIHOT    string `json:"aihot"`
	Original string `json:"original"`
	Story    string `json:"story,omitempty"`
}

// HotTopic 是当前多信源热点 Top 10 的单个条目。
type HotTopic struct {
	Rank             int           `json:"rank"`
	ID               string        `json:"id"`
	StoryPublicID    string        `json:"storyPublicId"`
	Title            string        `json:"title"`
	Source           SourceRef     `json:"source"`
	Links            HotTopicLinks `json:"links"`
	SourceCount      int           `json:"sourceCount"`
	SignalCount      int           `json:"signalCount"`
	ParticipantCount int           `json:"participantCount"`
	SourceNames      []string      `json:"sourceNames"`
	LatestAt         string        `json:"latestAt"`
}

// HotTopicsResult 是热点事件接口的返回。
type HotTopicsResult struct {
	SchemaVersion int        `json:"schemaVersion"`
	Count         int        `json:"count"`
	Items         []HotTopic `json:"items"`
	Notice        *Notice    `json:"notice,omitempty"`
	Cache         CacheMeta  `json:"cache"`
}

// StoryReportSource 描述事件报道的信源及是否一手来源。
type StoryReportSource struct {
	ID         string `json:"id,omitempty"`
	Name       string `json:"name"`
	FirstParty bool   `json:"firstParty"`
}

// StoryReportLinks 描述事件报道的链接。
type StoryReportLinks struct {
	AIHOT    string `json:"aihot"`
	Original string `json:"original,omitempty"`
}

// StoryReport 是事件时间线中的单篇报道。
type StoryReport struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Summary     string            `json:"summary"`
	Source      StoryReportSource `json:"source"`
	PublishedAt string            `json:"publishedAt"`
	Links       StoryReportLinks  `json:"links"`
}

// StoryNeighborLinks 描述前情/后续或关联事件的链接。
type StoryNeighborLinks struct {
	AIHOT string `json:"aihot"`
	API   string `json:"api"`
}

// StoryNeighbor 是事件脉络中的关联事件节点。
type StoryNeighbor struct {
	PublicID string             `json:"publicId"`
	Title    string             `json:"title"`
	Relation string             `json:"relation"`
	Links    StoryNeighborLinks `json:"links"`
}

// Story 是热点事件的完整脉络与 AI 综述。
type Story struct {
	PublicID        string          `json:"publicId"`
	Title           string          `json:"title"`
	Status          string          `json:"status"` // active | settled
	SourceCount     int             `json:"sourceCount"`
	ReportCount     int             `json:"reportCount"`
	FirstReportAt   string          `json:"firstReportAt"`
	LatestAt        string          `json:"latestAt"`
	Latest          string          `json:"latest"`
	Digest          string          `json:"digest"`
	DigestUpdatedAt string          `json:"digestUpdatedAt"`
	Links           AIHOTLink       `json:"links"`
	Reports         []StoryReport   `json:"reports"`
	Storyline       []StoryNeighbor `json:"storyline"`
	Related         []StoryNeighbor `json:"related"`
}

// StoryResult 是单事件详情接口的返回。
type StoryResult struct {
	SchemaVersion int       `json:"schemaVersion"`
	Story         Story     `json:"story"`
	Notice        *Notice   `json:"notice,omitempty"`
	Cache         CacheMeta `json:"cache"`
}

// ---------------------------------------------------------------------------
// 日报 (/api/v1/dailies) 与周报/月报 (/api/v1/weeklies, /api/v1/monthlies)
// ---------------------------------------------------------------------------

// DailyEntry 是日报归档列表中的一期摘要。
type DailyEntry struct {
	Date          string       `json:"date"`
	GeneratedAt   string       `json:"generatedAt"`
	LeadTitle     string       `json:"leadTitle"`
	LeadParagraph string       `json:"leadParagraph"`
	Links         AIHOTLink    `json:"links"`
	Attribution   *Attribution `json:"attribution,omitempty"`
}

// DailiesResult 是日报归档列表返回。
type DailiesResult struct {
	SchemaVersion int          `json:"schemaVersion"`
	Count         int          `json:"count"`
	Items         []DailyEntry `json:"items"`
	Notice        *Notice      `json:"notice,omitempty"`
	Cache         CacheMeta    `json:"cache"`
}

// DailyLead 是日报头条。
type DailyLead struct {
	Title         string `json:"title"`
	LeadParagraph string `json:"leadParagraph"`
}

// DailySectionItem 是日报分区或今日看点中的单条资讯。
type DailySectionItem struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Summary     string            `json:"summary"`
	Source      SourceRef         `json:"source"`
	Links       DailyContentLinks `json:"links"`
	Attribution *Attribution      `json:"attribution,omitempty"`
}

// DailySection 是日报的分类分区。
type DailySection struct {
	Label string             `json:"label"`
	Items []DailySectionItem `json:"items"`
}

// DailyFlash 是日报底部的快讯条目。
type DailyFlash struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Source      SourceRef         `json:"source"`
	Links       DailyContentLinks `json:"links"`
	PublishedAt string            `json:"publishedAt"`
	Attribution *Attribution      `json:"attribution,omitempty"`
}

// DailyReport 是一期完整的 AIHOT 日报。
type DailyReport struct {
	Date        string             `json:"date"`
	GeneratedAt string             `json:"generatedAt"`
	WindowStart string             `json:"windowStart"`
	WindowEnd   string             `json:"windowEnd"`
	Links       AIHOTLink          `json:"links"`
	Attribution *Attribution       `json:"attribution,omitempty"`
	Lead        *DailyLead         `json:"lead,omitempty"`
	Sections    []DailySection     `json:"sections"`
	Flashes     []DailyFlash       `json:"flashes"`
	Highlights  []DailySectionItem `json:"highlights"`
}

// DailyResult 是单期日报接口返回。
type DailyResult struct {
	SchemaVersion int         `json:"schemaVersion"`
	Report        DailyReport `json:"report"`
	Notice        *Notice     `json:"notice,omitempty"`
	Cache         CacheMeta   `json:"cache"`
}

// PeriodEntry 统一承载周报（week）或月报（month）归档列表条目。
type PeriodEntry struct {
	ID          string       `json:"id"`
	Week        string       `json:"week,omitempty"`
	Month       string       `json:"month,omitempty"`
	PeriodStart string       `json:"periodStart"`
	PeriodEnd   string       `json:"periodEnd"`
	GeneratedAt string       `json:"generatedAt"`
	Headline    string       `json:"headline"`
	Links       AIHOTLink    `json:"links"`
	Attribution *Attribution `json:"attribution,omitempty"`
}

// PeriodListResult 是周报或月报归档列表返回。
type PeriodListResult struct {
	Kind          string        `json:"kind"` // weekly | monthly
	SchemaVersion int           `json:"schemaVersion"`
	Count         int           `json:"count"`
	Items         []PeriodEntry `json:"items"`
	Notice        *Notice       `json:"notice,omitempty"`
	Cache         CacheMeta     `json:"cache"`
}

// PeriodReportItem 是周报/月报分区中的单条资讯。
type PeriodReportItem struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Summary     string            `json:"summary"`
	Source      SourceRef         `json:"source"`
	Links       DailyContentLinks `json:"links"`
	PublishedAt string            `json:"publishedAt"`
	Attribution *Attribution      `json:"attribution,omitempty"`
}

// PeriodSection 是周报/月报的分类分区。
type PeriodSection struct {
	Label   string             `json:"label"`
	Summary string             `json:"summary"`
	Items   []PeriodReportItem `json:"items"`
}

// PeriodReport 是一期完整的周报或月报。
type PeriodReport struct {
	ID          string          `json:"id"`
	Week        string          `json:"week,omitempty"`
	Month       string          `json:"month,omitempty"`
	PeriodStart string          `json:"periodStart"`
	PeriodEnd   string          `json:"periodEnd"`
	GeneratedAt string          `json:"generatedAt"`
	WindowStart string          `json:"windowStart"`
	WindowEnd   string          `json:"windowEnd"`
	Links       AIHOTLink       `json:"links"`
	Attribution *Attribution    `json:"attribution,omitempty"`
	Headline    string          `json:"headline"`
	Overview    string          `json:"overview"`
	Sections    []PeriodSection `json:"sections"`
}

// PeriodReportResult 是单期周报或月报接口返回。
type PeriodReportResult struct {
	Kind          string       `json:"kind"` // weekly | monthly
	SchemaVersion int          `json:"schemaVersion"`
	Report        PeriodReport `json:"report"`
	Notice        *Notice      `json:"notice,omitempty"`
	Cache         CacheMeta    `json:"cache"`
}

// ---------------------------------------------------------------------------
// 额度重置监控 (/api/v1/{codex|antigravity|claude|grok-bot}-resets[/recent])
// ---------------------------------------------------------------------------

// ResetContextPost 是被回复或引用的上下文原帖。
type ResetContextPost struct {
	ID           string `json:"id"`
	Author       string `json:"author"`
	Relation     string `json:"relation"` // reply | quote
	Text         string `json:"text"`
	OriginalText string `json:"originalText"`
	URL          string `json:"url"`
}

// ResetActivity 是被监控官方账号的近期动态。
type ResetActivity struct {
	ID            string             `json:"id"`
	Author        string             `json:"author"`
	PublishedAt   string             `json:"publishedAt"`
	EventIDs      []string           `json:"eventIds"`
	Kind          string             `json:"kind"` // event_update | related
	Text          string             `json:"text"`
	OriginalText  string             `json:"originalText"`
	Context       []ResetContextPost `json:"context"`
	StatusChanged bool               `json:"statusChanged"`
	Action        string             `json:"action"` // announce | confirm | amend | withdraw | ""
	URL           string             `json:"url"`
}

// ResetPost 是某条额度重置事件的依据原帖。
type ResetPost struct {
	ID               string             `json:"id"`
	Author           string             `json:"author"`
	PublishedAt      string             `json:"publishedAt"`
	Stage            string             `json:"stage"`
	Text             string             `json:"text"`
	OriginalText     string             `json:"originalText"`
	FullText         string             `json:"fullText"`
	FullOriginalText string             `json:"fullOriginalText"`
	Context          []ResetContextPost `json:"context"`
	URL              string             `json:"url"`
}

// ResetPresentation 是 AIHOT 与官网共用的展示口径。
type ResetPresentation struct {
	ReportedAt   string `json:"reportedAt"`
	Status       string `json:"status"` // announced | in_progress | confirmed | expired_unconfirmed | likely_completed
	ScopeKnown   bool   `json:"scopeKnown"`
	ScopeLabel   string `json:"scopeLabel"`
	KindExplicit bool   `json:"kindExplicit"`
	TimeInferred bool   `json:"timeInferred"`
	AudienceZh   string `json:"audienceZh"`
	ProductsZh   string `json:"productsZh"`
}

// ResetEstimate 是未确认事件的预计落地窗口。
type ResetEstimate struct {
	From    string `json:"from"`
	Through string `json:"through"`
	Basis   string `json:"basis"`
	Label   string `json:"label"`
	Reason  string `json:"reason"`
}

// ResetSchedule 是依据原帖转化的公告时间窗口。
type ResetSchedule struct {
	Precision string `json:"precision"`
	From      string `json:"from"`
	Through   string `json:"through"`
	Label     string `json:"label"`
}

// ResetEvent 是单条额度重置或重置卡事件。
type ResetEvent struct {
	ID                string             `json:"id"`
	Type              string             `json:"type"`         // direct_reset | reset_credit
	Label             string             `json:"label"`        // 兼容旧标签
	DisplayLabel      string             `json:"displayLabel"` // 新客户端优先使用
	Presentation      *ResetPresentation `json:"presentation,omitempty"`
	Estimate          *ResetEstimate     `json:"estimate,omitempty"`
	Status            string             `json:"status"` // announced | confirmed
	Title             string             `json:"title"`
	Scope             string             `json:"scope"`
	CreatedAt         string             `json:"createdAt"`
	UpdatedAt         string             `json:"updatedAt"`
	ConfirmedAt       string             `json:"confirmedAt"`
	OccurredOn        string             `json:"occurredOn"`
	ConfirmationBasis string             `json:"confirmationBasis"`
	Schedule          *ResetSchedule     `json:"schedule,omitempty"`
	Posts             []ResetPost        `json:"posts"`
	URL               string             `json:"url"`
}

// ResetOutage 描述相关服务故障/中断公告。
type ResetOutage struct {
	ID           string `json:"id"`
	Author       string `json:"author"`
	PublishedAt  string `json:"publishedAt"`
	Text         string `json:"text"`
	OriginalText string `json:"originalText"`
	RecoveredAt  string `json:"recoveredAt"`
	ResetEventID string `json:"resetEventId"`
	URL          string `json:"url"`
}

// ResetMonitor 描述 AIHOT 对该产品的公开监控状态。
type ResetMonitor struct {
	Status          string `json:"status"` // healthy | delayed | attention | unknown
	LastAttemptAt   string `json:"lastAttemptAt"`
	LastCollectedAt string `json:"lastCollectedAt"`
	LastVerifiedAt  string `json:"lastVerifiedAt"`
	HeldWindowCount int    `json:"heldWindowCount"`
	PendingCount    int    `json:"pendingCount"`
	ReviewCount     int    `json:"reviewCount"`
}

// ResetsResult 是额度重置监控接口的完整返回。
type ResetsResult struct {
	Provider      string          `json:"provider"` // codex | antigravity | claude | grok-bot
	RecentOnly    bool            `json:"recentOnly"`
	SchemaVersion int             `json:"schemaVersion"`
	Timezone      string          `json:"timezone"`
	Today         string          `json:"today"`
	CheckedAt     string          `json:"checkedAt"`
	HistoryFrom   string          `json:"historyFrom"`
	Count         int             `json:"count"`
	Events        []ResetEvent    `json:"events"`
	Activities    []ResetActivity `json:"activities"`
	Outage        *ResetOutage    `json:"outage,omitempty"`
	Monitor       *ResetMonitor   `json:"monitor,omitempty"`
	Notice        *Notice         `json:"notice,omitempty"`
	Cache         CacheMeta       `json:"cache"`
}
