// Package ai 提供多协议的大模型接入能力。
//
// 设计目标：用标准库 net/http 实现，不引入任何第三方 HTTP/SDK 依赖，
// 从而避免给 Wails 的跨平台编译带来负担（与 internal/trendshift 同样的考量）。
//
// 支持三种协议（protocol）：
//   - openai    OpenAI /v1/chat/completions 兼容协议，覆盖 OpenAI 以及
//     DeepSeek、通义千问、智谱 GLM、Kimi 等国内兼容厂商
//   - anthropic Anthropic /v1/messages 协议（Claude）
//   - gemini    Google Gemini generateContent 协议
//
// 统一接口：Chat(ctx, messages) -> (string, error)。
// 各协议在请求构造与响应解析上差异较大，因此分别实现。
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/yezihack/baili-work/internal/config"
)

// Client 统一的对话式大模型客户端接口。
type Client interface {
	// Chat 传入多轮消息，返回模型生成的文本。
	// messages 中可包含 system / user / assistant 三种角色；
	// 各协议内部会按自身规范做角色映射与字段拆分。
	Chat(ctx context.Context, messages []Message) (string, error)
}

// Message 单条对话消息。
//
// json tag 必须小写：Go 默认按字段名序列化（"Role"/"Content"），
// OpenAI 兼容/Anthropic/Gemini 服务端只认 "role"/"content"，
// 缺 tag 会导致服务端报「message must contain 'content'」之类的 400。
type Message struct {
	Role    string `json:"role"` // system | user | assistant
	Content string `json:"content"`
}

// New 根据配置构造对应协议的客户端。
//
// 不校验 Enabled（由调用方决定是否启用），但会校验协议合法并补全
// baseURL / model 的默认值。apiKey 缺失会在请求时由具体实现报错。
func New(cfg config.AI) (Client, error) {
	protocol := strings.ToLower(strings.TrimSpace(cfg.Protocol))
	if protocol == "" {
		protocol = config.ProtocolOpenAI
	}
	switch protocol {
	case config.ProtocolOpenAI:
		return newOpenAIClient(cfg), nil
	case config.ProtocolAnthropic:
		return newAnthropicClient(cfg), nil
	case config.ProtocolGemini:
		return newGeminiClient(cfg), nil
	default:
		return nil, fmt.Errorf("不支持的 AI 协议 %q（可选：openai / anthropic / gemini）", cfg.Protocol)
	}
}

// resolveDefaults 补全 baseURL 与 model 的协议默认值。
func resolveDefaults(cfg config.AI) (baseURL, model string) {
	protocol := strings.ToLower(strings.TrimSpace(cfg.Protocol))
	baseURL = strings.TrimRight(cfg.BaseURL, "/")
	model = strings.TrimSpace(cfg.Model)
	switch protocol {
	case config.ProtocolAnthropic:
		if baseURL == "" {
			baseURL = config.DefaultAnthropicBaseURL
		}
		if model == "" {
			model = config.DefaultAnthropicModel
		}
	case config.ProtocolGemini:
		if baseURL == "" {
			baseURL = config.DefaultGeminiBaseURL
		}
		if model == "" {
			model = config.DefaultGeminiModel
		}
	default: // openai
		if baseURL == "" {
			baseURL = config.DefaultOpenAIBaseURL
		}
		if model == "" {
			model = config.DefaultOpenAIModel
		}
	}
	return baseURL, model
}

func timeout(cfg config.AI) time.Duration {
	if cfg.TimeoutSec <= 0 {
		return 60 * time.Second
	}
	return time.Duration(cfg.TimeoutSec) * time.Second
}

// splitRoles 把消息拆成 system 文案（拼接）与对话消息（去掉 system）。
func splitRoles(messages []Message) (system string, conv []Message) {
	var sysParts []string
	for _, m := range messages {
		switch strings.ToLower(m.Role) {
		case "system":
			sysParts = append(sysParts, m.Content)
		default:
			conv = append(conv, m)
		}
	}
	return strings.Join(sysParts, "\n\n"), conv
}

// postJSON 发送 JSON POST 并读取响应体（或错误体片段）。
//
// 非 2xx 时返回 *HTTPError，保留状态码、响应头与响应体：X-RateLimit-Reset /
// Retry-After 这些限速信息只在响应头里，旧实现把它们压成一句字符串丢掉了，
// 导致客户端无法按服务端给出的时间把模型临时下线。
func postJSON(ctx context.Context, client *http.Client, url string, headers map[string]string, payload any) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("构造请求体失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			// context deadline exceeded 对普通用户几乎不可读；本地 9B 推理模型
			// 在 60s 内跑不完时最常见，直接给出可操作的下一步。
			return nil, fmt.Errorf("AI 请求超时：模型在设置的「超时（秒）」内没有生成完结果；请到「系统管理 → 设置」调大超时，或换用响应更快 / 关闭思考模式的模型")
		}
		return nil, fmt.Errorf("请求 AI 服务失败: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body := string(data)
		// 错误体可能很大（OpenRouter 会附带 remedy_hint 等长文本），
		// 但要保留足够内容以解析 error.metadata.headers 里的限速头兜底值。
		if len(body) > 8192 {
			body = body[:8192]
		}
		return nil, &HTTPError{StatusCode: resp.StatusCode, Header: resp.Header.Clone(), Body: body}
	}
	return data, nil
}

// ---------------------------------------------------------------------------
// OpenAI 兼容
// ---------------------------------------------------------------------------

type openAIClient struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
	info    endpointInfo
}

func newOpenAIClient(cfg config.AI) *openAIClient {
	baseURL, model := resolveDefaults(cfg)
	return &openAIClient{
		baseURL: baseURL,
		apiKey:  cfg.APIKey,
		model:   model,
		client:  &http.Client{Timeout: timeout(cfg)},
		info:    newEndpointInfo(cfg),
	}
}

func (c *openAIClient) Chat(ctx context.Context, messages []Message) (string, error) {
	if c.apiKey == "" {
		return "", fmt.Errorf("缺少 API Key（OpenAI 兼容协议需要 apiKey）")
	}
	payload := map[string]any{
		"model":    c.model,
		"messages": messages,
	}
	data, err := postJSON(ctx, c.client, c.baseURL+"/chat/completions", map[string]string{
		"Authorization": "Bearer " + c.apiKey,
	}, payload)
	if err != nil {
		return "", classifyError(err, c.info)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content          string `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("解析 OpenAI 响应失败: %w", err)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("OpenAI 响应中没有候选结果")
	}
	choice := out.Choices[0]
	text := strings.TrimSpace(choice.Message.Content)
	if text == "" {
		// 推理模型（llama.cpp 加载的 Qwen / DeepSeek-R1 等）会把思考过程放在
		// reasoning_content、正文留空；生成被长度截断时（finish_reason=length）
		// 更是完全拿不到答案。这里必须明确报错，否则调用方会把空字符串当成
		// 「解读成功」写进榜单缓存，表现为点了补全但卡片始终没有中文解读。
		if strings.TrimSpace(choice.Message.ReasoningContent) != "" {
			return "", fmt.Errorf("AI 服务只返回了推理过程（reasoning_content），正文为空（finish_reason=%s）；请关闭模型的思考模式或延长超时后重试", choice.FinishReason)
		}
		return "", fmt.Errorf("AI 服务返回的正文为空（finish_reason=%s）；请检查模型配置与超时设置", choice.FinishReason)
	}
	return text, nil
}

// ---------------------------------------------------------------------------
// Anthropic
// ---------------------------------------------------------------------------

// anthropicMaxTokens 是 Anthropic /v1/messages 的必填字段。
// 配置中的「最大 Token」已移除，此处用固定值保证协议可用；它不是生成下限，
// 服务端仍会在模型自然结束时停止（finish_reason=stop）。
const anthropicMaxTokens = 1024

type anthropicClient struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
	info    endpointInfo
}

func newAnthropicClient(cfg config.AI) *anthropicClient {
	baseURL, model := resolveDefaults(cfg)
	return &anthropicClient{
		baseURL: baseURL,
		apiKey:  cfg.APIKey,
		model:   model,
		client:  &http.Client{Timeout: timeout(cfg)},
		info:    newEndpointInfo(cfg),
	}
}

func (c *anthropicClient) Chat(ctx context.Context, messages []Message) (string, error) {
	if c.apiKey == "" {
		return "", fmt.Errorf("缺少 API Key（Anthropic 协议需要 apiKey）")
	}
	system, conv := splitRoles(messages)
	msgs := make([]map[string]string, 0, len(conv))
	for _, m := range conv {
		role := m.Role
		if strings.ToLower(role) == "assistant" {
			role = "assistant"
		} else {
			role = "user"
		}
		msgs = append(msgs, map[string]string{"role": role, "content": m.Content})
	}
	payload := map[string]any{
		"model":      c.model,
		"max_tokens": anthropicMaxTokens,
		"messages":   msgs,
	}
	if system != "" {
		payload["system"] = system
	}
	data, err := postJSON(ctx, c.client, c.baseURL+"/v1/messages", map[string]string{
		"x-api-key":         c.apiKey,
		"anthropic-version": "2023-06-01",
	}, payload)
	if err != nil {
		return "", classifyError(err, c.info)
	}
	var out struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("解析 Anthropic 响应失败: %w", err)
	}
	var sb strings.Builder
	for _, block := range out.Content {
		if block.Type == "text" {
			sb.WriteString(block.Text)
		}
	}
	if sb.Len() == 0 {
		return "", fmt.Errorf("Anthropic 响应中没有文本内容")
	}
	return strings.TrimSpace(sb.String()), nil
}

// ---------------------------------------------------------------------------
// Gemini
// ---------------------------------------------------------------------------

type geminiClient struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
	info    endpointInfo
}

func newGeminiClient(cfg config.AI) *geminiClient {
	baseURL, model := resolveDefaults(cfg)
	return &geminiClient{
		baseURL: baseURL,
		apiKey:  cfg.APIKey,
		model:   model,
		client:  &http.Client{Timeout: timeout(cfg)},
		info:    newEndpointInfo(cfg),
	}
}

func (c *geminiClient) Chat(ctx context.Context, messages []Message) (string, error) {
	if c.apiKey == "" {
		return "", fmt.Errorf("缺少 API Key（Gemini 协议需要 apiKey）")
	}
	system, conv := splitRoles(messages)
	contents := make([]map[string]any, 0, len(conv))
	for _, m := range conv {
		role := "user"
		if strings.ToLower(m.Role) == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{
			"role":  role,
			"parts": []map[string]string{{"text": m.Content}},
		})
	}
	payload := map[string]any{
		"contents": contents,
	}
	if system != "" {
		payload["systemInstruction"] = map[string]any{
			"parts": []map[string]string{{"text": system}},
		}
	}
	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent?key=%s", c.baseURL, c.model, c.apiKey)
	data, err := postJSON(ctx, c.client, url, nil, payload)
	if err != nil {
		return "", classifyError(err, c.info)
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("解析 Gemini 响应失败: %w", err)
	}
	if len(out.Candidates) == 0 {
		return "", fmt.Errorf("Gemini 响应中没有候选结果")
	}
	var sb strings.Builder
	for _, p := range out.Candidates[0].Content.Parts {
		sb.WriteString(p.Text)
	}
	if sb.Len() == 0 {
		return "", fmt.Errorf("Gemini 响应中没有文本内容")
	}
	return strings.TrimSpace(sb.String()), nil
}
