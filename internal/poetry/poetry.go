// Package poetry 提供随机诗词的只读抓取。
//
// 设计取舍：
//   - 纯标准库，无数据库、无持久化：一次调用换一首，调用频率由前端控制。
//   - HTTP 客户端自带超时，前端「换一首」不会长时间挂起；
//     失败原因以 error 返回，由 App 层降级为可展示文案。
//   - 上游返回 data 包裹层与 author/dynasty/type 引用对象，这里在包内
//     展平成展示层需要的 Poem，避免把上游协议泄漏到绑定层。
package poetry

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	// defaultEndpoint 简体中文随机诗词接口。
	defaultEndpoint = "https://poetry.palemoky.com/api/poems/random?lang=zh-Hans"
	// defaultTimeout 单次请求上限；仪表盘进页加载与「换一首」均为低频操作。
	defaultTimeout = 8 * time.Second
	// maxBody 响应体上限，防止异常上游返回超大内容拖垮 WebView。
	maxBody = 1 << 20
)

// Poem 展平后的诗词，字段直接供仪表盘卡片使用。
type Poem struct {
	ID      int64    `json:"id"`
	Title   string   `json:"title"`
	Author  string   `json:"author"`
	Dynasty string   `json:"dynasty"`
	Type    string   `json:"type"`
	Content []string `json:"content"`
}

// nameRef 上游 author / dynasty / type 的引用结构。
type nameRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// rawPoem 上游 data 节点的原始结构。
type rawPoem struct {
	ID      int64    `json:"id"`
	Title   string   `json:"title"`
	Content []string `json:"content"`
	Author  nameRef  `json:"author"`
	Dynasty nameRef  `json:"dynasty"`
	Type    nameRef  `json:"type"`
}

// response 上游响应包裹层。
type response struct {
	Data rawPoem `json:"data"`
	Lang string `json:"lang"`
}

// Client 诗词接口客户端。
type Client struct {
	endpoint string
	http     *http.Client
}

// New 使用默认端点与超时创建客户端。
func New() *Client {
	return &Client{
		endpoint: defaultEndpoint,
		http:     &http.Client{Timeout: defaultTimeout},
	}
}

// Random 取一首随机诗词。
//
// ctx 用于让调用方在退出或取消时中断请求；客户端自身的超时作为兜底。
func (c *Client) Random(ctx context.Context) (Poem, error) {
	if c == nil {
		return Poem{}, fmt.Errorf("诗词客户端未初始化")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint, nil)
	if err != nil {
		return Poem{}, fmt.Errorf("构造诗词请求失败: %w", err)
	}
	req.Header.Set("accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return Poem{}, fmt.Errorf("请求诗词服务失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Poem{}, fmt.Errorf("诗词服务返回 HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return Poem{}, fmt.Errorf("读取诗词响应失败: %w", err)
	}

	var r response
	if err := json.Unmarshal(body, &r); err != nil {
		return Poem{}, fmt.Errorf("解析诗词响应失败: %w", err)
	}

	p := Poem{
		ID:      r.Data.ID,
		Title:   strings.TrimSpace(r.Data.Title),
		Author:  strings.TrimSpace(r.Data.Author.Name),
		Dynasty: strings.TrimSpace(r.Data.Dynasty.Name),
		Type:    strings.TrimSpace(r.Data.Type.Name),
		Content: make([]string, 0, len(r.Data.Content)),
	}
	for _, line := range r.Data.Content {
		if line = strings.TrimSpace(line); line != "" {
			p.Content = append(p.Content, line)
		}
	}
	if p.Title == "" && len(p.Content) == 0 {
		return Poem{}, fmt.Errorf("诗词服务返回空内容")
	}
	return p, nil
}
