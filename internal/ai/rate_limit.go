package ai

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/yezihack/baili-work/internal/config"
)

// defaultCooldown 是服务端未给出任何重置提示时的保守冷却时长。
const defaultCooldown = 5 * time.Minute

// maxCooldown 防止异常/错误解析出的时间戳把某个模型永久拉黑。
// OpenRouter 免费额度按 UTC 日重置，最长不会超过 24 小时，这里留 1 小时余量。
const maxCooldown = 25 * time.Hour

// HTTPError 保留一次失败响应的状态码、响应头与响应体。
//
// 旧实现把非 2xx 压成一句字符串，X-RateLimit-Reset / Retry-After 全部丢失，
// 客户端无法按服务端给出的时间把模型临时下线。Error() 仍输出与旧版一致的
// 可读文案，非限速错误对上层完全兼容。
type HTTPError struct {
	StatusCode int
	Header     http.Header
	Body       string
}

func (e *HTTPError) Error() string {
	snippet := e.Body
	if len(snippet) > 400 {
		snippet = snippet[:400] + "…"
	}
	return fmt.Sprintf("AI 服务返回错误（HTTP %d）：%s", e.StatusCode, snippet)
}

// RateLimitError 是一次可识别的限速响应。
//
// Scope 与 Key 由具体端点计算：Scope 代表「同一个 BaseURL + 同一个 API Key」
// 的账号组，Key 代表单个候选模型。AccountWide 为 true 时（如 OpenRouter 的
// free-models-per-day 日配额）整组一起冷却——因为换同 Key 下的其它免费模型
// 并不会重置计数器，逐个重试只会白白浪费请求。
type RateLimitError struct {
	Status      int
	Summary     string
	ResetAt     time.Time
	AccountWide bool
	Reason      string
	Scope       string
	Key         string
	Model       string
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("模型 %s 触发限速（%s，HTTP %d）：%s；冷却至 %s",
		e.Model, e.Reason, e.Status, e.Summary,
		e.ResetAt.Local().Format("2006-01-02 15:04:05"))
}

// modelUnavailableCooldown 是模型下线 / 不再提供服务时的冷却时长。
//
// 这类故障不会自行恢复（除非服务商重新上架），但仍设一个较长的冷却，
// 避免批量补全时每一条都在失效模型上浪费一次请求；用户可在设置页
// 「清除冷却」后立即重试。
const modelUnavailableCooldown = 24 * time.Hour

// ModelUnavailableError 表示候选模型已下线或服务商不再提供（HTTP 404）。
//
// 它只说明「这个候选不能用」，并不代表整份配置失效，因此 Router 应把它
// 当作候选级故障转移，而不是像 401 / 超时那样直接中断整批补全。
type ModelUnavailableError struct {
	Model   string
	Summary string
	ResetAt time.Time
	Scope   string
	Key     string
}

func (e *ModelUnavailableError) Error() string {
	return fmt.Sprintf("模型 %s 已下线或不可用（HTTP 404）：%s；冷却至 %s",
		e.Model, e.Summary,
		e.ResetAt.Local().Format("2006-01-02 15:04:05"))
}

// endpointInfo 是某个候选端点的身份信息，供错误分类与冷却分组使用。
//
// Scope 用 BaseURL + APIKey 的哈希，不把密钥明文放进 map 键或日志；
// 同一账号下的多个模型共享 Scope，账号级限速时一起下线。
type endpointInfo struct {
	Model    string
	Protocol string
	BaseURL  string
	Scope    string
	Key      string
}

func newEndpointInfo(cfg config.AI) endpointInfo {
	protocol := strings.ToLower(strings.TrimSpace(cfg.Protocol))
	if protocol == "" {
		protocol = config.ProtocolOpenAI
	}
	baseURL, model := resolveDefaults(cfg)
	sum := sha256.Sum256([]byte(baseURL + "\x00" + cfg.APIKey))
	scope := hex.EncodeToString(sum[:6])
	return endpointInfo{
		Model:    model,
		Protocol: protocol,
		BaseURL:  baseURL,
		Scope:    scope,
		Key:      scope + "|" + protocol + "|" + model,
	}
}

// classifyError 把 postJSON 返回的错误转换成 *RateLimitError（若可识别）。
// 超时、401、响应解析失败等错误原样返回，让轮询客户端直接报错而不切换模型，
// 避免把配置错误掩盖成「换一个模型重试」。
func classifyError(err error, info endpointInfo) error {
	var he *HTTPError
	if !errors.As(err, &he) {
		return err
	}
	if rl := parseRateLimit(he, info); rl != nil {
		return rl
	}
	if mu := parseModelUnavailable(he, info); mu != nil {
		return mu
	}
	return err
}

// parseModelUnavailable 识别「模型已下线 / 不再有服务商提供」这类 404。
//
// 与限速不同，重试同一个模型不会成功，但换一个候选往往可以，因此这里
// 的冷却只作用于当前候选。仅匹配带模型语义的 404，避免把普通 404
// （如 BaseURL 路径写错）误判为模型下线。
func parseModelUnavailable(he *HTTPError, info endpointInfo) *ModelUnavailableError {
	if he.StatusCode != http.StatusNotFound {
		return nil
	}
	body := strings.ToLower(he.Body)
	isModelGone := strings.Contains(body, "no longer available") ||
		strings.Contains(body, "no provider serves this model") ||
		strings.Contains(body, "model not found") ||
		(strings.Contains(body, `"code":404`) && strings.Contains(body, "model"))
	if !isModelGone {
		return nil
	}
	return &ModelUnavailableError{
		Model:   info.Model,
		Summary: errorSummary(he.Body),
		ResetAt: time.Now().Add(modelUnavailableCooldown),
		Scope:   info.Scope,
		Key:     info.Key,
	}
}

// parseRateLimit 判定是否限速，并算出冷却截止时间。
//
// 判定条件：HTTP 429，或响应体里出现明确的 rate limit / code 429 字样。
// 时间来源优先级：
//  1. X-RateLimit-Reset 响应头（OpenRouter 为毫秒 epoch，UTC 当日零点重置）
//  2. 错误体 error.metadata.headers.X-RateLimit-Reset（有些代理会丢响应头）
//  3. Retry-After 响应头（秒数或 HTTP 日期）
//  4. 默认 5 分钟
func parseRateLimit(he *HTTPError, info endpointInfo) *RateLimitError {
	body := strings.ToLower(he.Body)
	if he.StatusCode != http.StatusTooManyRequests &&
		!strings.Contains(body, "rate limit") &&
		!strings.Contains(body, `"code":429`) &&
		!strings.Contains(body, `"code": 429`) {
		return nil
	}

	now := time.Now()
	resetAt := readReset(he, now)
	if d := resetAt.Sub(now); d > maxCooldown {
		resetAt = now.Add(maxCooldown)
	}
	// 时间戳已过期（例如错误体是缓存的旧响应）时不能立即恢复，
	// 否则每次请求都会重新撞墙；退化为默认冷却。
	if !resetAt.After(now) {
		resetAt = now.Add(defaultCooldown)
	}

	accountWide := strings.Contains(body, "free-models-per-day") ||
		strings.Contains(body, "free-models-per-minute") ||
		strings.Contains(body, "openrouter_free_tier") ||
		(headerValue(he.Header, "X-RateLimit-Limit") != "" && headerValue(he.Header, "X-RateLimit-Remaining") == "0")
	reason := "模型 / 上游限流"
	if accountWide {
		reason = "账号级日/分钟配额"
	}

	return &RateLimitError{
		Status:      he.StatusCode,
		Summary:     errorSummary(he.Body),
		ResetAt:     resetAt,
		AccountWide: accountWide,
		Reason:      reason,
		Scope:       info.Scope,
		Key:         info.Key,
		Model:       info.Model,
	}
}

// readReset 依次尝试响应头、错误体里的 headers 兜底、Retry-After，最后给默认值。
func readReset(he *HTTPError, now time.Time) time.Time {
	for _, raw := range []string{
		headerValue(he.Header, "X-RateLimit-Reset"),
		bodyHeader(he.Body, "X-RateLimit-Reset"),
	} {
		if t, ok := parseEpochOrDuration(raw, now); ok {
			return t
		}
	}
	for _, raw := range []string{
		headerValue(he.Header, "Retry-After"),
		bodyHeader(he.Body, "Retry-After"),
	} {
		if t, ok := parseRetryAfter(raw, now); ok {
			return t
		}
	}
	return now.Add(defaultCooldown)
}

// headerValue 读取响应头，兼容非规范化的键名。
//
// http.Header.Get 只认 CanonicalMIMEHeaderKey 后的键（X-Ratelimit-Reset），
// 而代理转发或测试构造的 header 常写成 X-RateLimit-Reset，直接 Get 会漏掉。
func headerValue(h http.Header, name string) string {
	if v := h.Get(name); v != "" {
		return v
	}
	for k, vs := range h {
		if strings.EqualFold(k, name) && len(vs) > 0 {
			return vs[0]
		}
	}
	return ""
}

// parseEpochOrDuration 兼容三种常见写法：
// 毫秒 epoch（>= 1e12）、秒 epoch（>= 1e9）、以及「N 秒后重置」的小整数。
func parseEpochOrDuration(s string, now time.Time) (time.Time, bool) {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || v <= 0 {
		return time.Time{}, false
	}
	switch {
	case v >= 1_000_000_000_000:
		return time.UnixMilli(v).UTC(), true
	case v >= 1_000_000_000:
		return time.Unix(v, 0).UTC(), true
	default:
		return now.Add(time.Duration(v) * time.Second), true
	}
}

func parseRetryAfter(s string, now time.Time) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	if v, err := strconv.ParseInt(s, 10, 64); err == nil && v > 0 {
		return now.Add(time.Duration(v) * time.Second), true
	}
	if t, err := http.ParseTime(s); err == nil {
		return t, true
	}
	return time.Time{}, false
}

// bodyHeader 读取 OpenRouter 错误体里的 error.metadata.headers（或 metadata.headers）。
//
// 值一律按 json.RawMessage 取，避免大整数被反序列化成 float64 后变成
// 1.7940096e+12 这类科学计数法而无法解析成时间戳。
func bodyHeader(body, name string) string {
	var out struct {
		Error struct {
			Metadata struct {
				Headers map[string]json.RawMessage `json:"headers"`
			} `json:"metadata"`
		} `json:"error"`
		Metadata struct {
			Headers map[string]json.RawMessage `json:"headers"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		return ""
	}
	headers := out.Error.Metadata.Headers
	if len(headers) == 0 {
		headers = out.Metadata.Headers
	}
	for k, v := range headers {
		if strings.EqualFold(k, name) {
			return strings.Trim(strings.TrimSpace(string(v)), `"`)
		}
	}
	return ""
}

// errorSummary 提取错误体里的 message，避免把整段 JSON 塞进日志/界面。
func errorSummary(body string) string {
	var out struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal([]byte(body), &out); err == nil {
		if out.Error.Message != "" {
			return truncate(out.Error.Message, 160)
		}
		if out.Message != "" {
			return truncate(out.Message, 160)
		}
	}
	return truncate(body, 160)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
