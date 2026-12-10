package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/yezihack/baili-work/internal/config"
)

// Endpoint 一个模型候选项：一档完整的接入配置（协议 / 地址 / 密钥 / 模型）。
//
// Index 是它在设置页候选列表里的原始下标，用于把冷却状态准确对回 UI 行；
// aiEndpoints 会跳过全空行，因此不能靠数组位置推断。
type Endpoint struct {
	Name   string
	Index  int
	Config config.AI
}

// CandidateStatus 设置页展示的单个候选状态。
type CandidateStatus struct {
	Index         int    `json:"index"`
	Name          string `json:"name"`
	Model         string `json:"model"`
	Available     bool   `json:"available"`
	CooldownUntil string `json:"cooldownUntil"`
	Reason        string `json:"reason"`
}

type cooldownState struct {
	until       time.Time
	reason      string
	accountWide bool
}

type routerCandidate struct {
	name   string
	model  string
	index  int
	client Client
	info   endpointInfo
}

// Router 是带限速冷却的多模型轮询客户端，实现 Client 接口。
//
// 策略为「失败转移」：固定优先第一个候选，只有遇到可识别的限速错误才在
// 本次请求内依次尝试下一个；超时、鉴权失败、空正文等照常报错，不掩盖配置问题。
// 冷却表是进程内存状态，跨请求保留——批量补全时第一个仓库撞限后，后续仓库
// 会直接跳过被冷却的候选，不会重复撞墙。
type Router struct {
	mu        sync.Mutex
	entries   []routerCandidate
	cooldowns map[string]cooldownState
	// now 可注入，供单测精确控制时间，无需真的等待冷却结束。
	now func() time.Time
}

// NewRouter 按给定顺序构造候选客户端。
func NewRouter(endpoints []Endpoint) (*Router, error) {
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("没有配置任何 AI 模型候选")
	}
	r := &Router{cooldowns: map[string]cooldownState{}}
	for _, ep := range endpoints {
		client, err := New(ep.Config)
		if err != nil {
			return nil, fmt.Errorf("候选 %d 配置无效: %w", ep.Index+1, err)
		}
		info := newEndpointInfo(ep.Config)
		name := strings.TrimSpace(ep.Name)
		if name == "" {
			name = info.Model
		}
		r.entries = append(r.entries, routerCandidate{
			name:   name,
			model:  info.Model,
			index:  ep.Index,
			client: client,
			info:   info,
		})
	}
	return r, nil
}

// Chat 实现 Client 接口。
func (r *Router) Chat(ctx context.Context, messages []Message) (string, error) {
	text, _, err := r.ChatWithMeta(ctx, messages)
	return text, err
}

// ChatWithMeta 与 Chat 相同，但额外返回本次实际使用的候选名称，
// 供「测试连接」把切换结果反馈给用户。
func (r *Router) ChatWithMeta(ctx context.Context, messages []Message) (string, string, error) {
	// 最多 N+1 轮：前 N 轮逐个尝试候选，最后一轮用于在所有候选都已冷却时
	// 给出「最早何时自动恢复」的可操作提示，而不是笼统的「均触发限速」。
	var lastErr error
	for attempt := 0; attempt <= len(r.entries); attempt++ {
		r.mu.Lock()
		r.sweepExpired()
		e, earliest := r.pick(r.timeNow())
		r.mu.Unlock()
		if e == nil {
			until := earliest.Local().Format("01-02 15:04")
			if lastErr != nil {
				return "", "", fmt.Errorf(
					"所有 %d 个 AI 模型都暂时不可用（限速或模型下线），最早 %s 自动恢复；可在「系统管理 → 设置」手动清除冷却。最后一次错误：%v",
					len(r.entries), until, lastErr)
			}
			return "", "", fmt.Errorf(
				"所有 %d 个 AI 模型都暂时不可用（限速或模型下线），最早 %s 自动恢复；可在「系统管理 → 设置」手动清除冷却",
				len(r.entries), until)
		}

		text, err := e.client.Chat(ctx, messages)
		if err == nil {
			return text, e.name, nil
		}
		var rl *RateLimitError
		var mu *ModelUnavailableError
		switch {
		case errors.As(err, &rl):
			lastErr = err
			r.mark(e, rl.ResetAt, rl.Reason, rl.AccountWide)
		case errors.As(err, &mu):
			// 模型下线只影响当前候选：冷却它并继续尝试下一个可用候选，
			// 否则列表里第一个失效模型会永久挡住后面所有正常模型。
			lastErr = err
			r.mark(e, mu.ResetAt, "模型已下线", false)
		default:
			// 鉴权失败、超时、服务端错误等原样返回，不掩盖配置问题。
			return "", "", err
		}
		if ctx.Err() != nil {
			return "", "", fmt.Errorf("切换 AI 模型时请求已超时：%w", ctx.Err())
		}
	}
	return "", "", fmt.Errorf("所有 %d 个 AI 模型均触发限速：%v", len(r.entries), lastErr)
}

// pick 返回第一个未冷却的候选；全部冷却时返回最早恢复时间。调用方需持锁。
func (r *Router) pick(now time.Time) (*routerCandidate, time.Time) {
	var earliest time.Time
	for i := range r.entries {
		e := &r.entries[i]
		blocked, until, _ := r.blockInfo(e, now)
		if !blocked {
			return e, time.Time{}
		}
		if earliest.IsZero() || until.Before(earliest) {
			earliest = until
		}
	}
	return nil, earliest
}

// blockInfo 判断候选是否被冷却。账号级冷却按 Scope 生效，
// 模型级冷却按 Key 生效，两者取较晚的恢复时间。调用方需持锁。
func (r *Router) blockInfo(e *routerCandidate, now time.Time) (bool, time.Time, string) {
	var until time.Time
	var reason string
	if c, ok := r.cooldowns[e.info.Scope]; ok && c.until.After(now) {
		until, reason = c.until, c.reason
	}
	if c, ok := r.cooldowns[e.info.Key]; ok && c.until.After(now) && c.until.After(until) {
		until, reason = c.until, c.reason
	}
	return !until.IsZero(), until, reason
}

// mark 登记一次候选级故障。账号级限速冷却整个 Scope，否则只冷却该候选。
func (r *Router) mark(e *routerCandidate, until time.Time, reason string, accountWide bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := e.info.Key
	if accountWide {
		key = e.info.Scope
	}
	state := cooldownState{until: until, reason: reason, accountWide: accountWide}
	if old, ok := r.cooldowns[key]; ok && old.until.After(state.until) {
		state.until = old.until
	}
	r.cooldowns[key] = state
}

// sweepExpired 清掉已过期的冷却记录，避免 map 无限增长。调用方需持锁。
func (r *Router) sweepExpired() {
	now := r.timeNow()
	for k, c := range r.cooldowns {
		if !c.until.After(now) {
			delete(r.cooldowns, k)
		}
	}
}

// Status 返回每个候选当前的可用状态（供设置页标注「暂时不使用」）。
func (r *Router) Status() []CandidateStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sweepExpired()
	now := r.timeNow()
	out := make([]CandidateStatus, 0, len(r.entries))
	for i := range r.entries {
		e := &r.entries[i]
		blocked, until, reason := r.blockInfo(e, now)
		s := CandidateStatus{
			Index:     e.index,
			Name:      e.name,
			Model:     e.model,
			Available: !blocked,
		}
		if blocked {
			s.CooldownUntil = until.Format(time.RFC3339)
			s.Reason = reason
		}
		out = append(out, s)
	}
	return out
}

// Clear 手动解除全部冷却（设置页「清除冷却」按钮）。
func (r *Router) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cooldowns = map[string]cooldownState{}
}

// Freeze 按设置页候选下标把某个端点冻结至 until。
//
// 设置页「测试连接」失败时调用：冻结写入与限速相同的冷却表，因此 pick 会
// 自动跳过它、Status 会如实反映。只冻结该候选自身（不牵连同 Key 的其它模型）。
// 返回是否找到对应候选。
func (r *Router) Freeze(index int, until time.Time, reason string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.entries {
		if r.entries[i].index != index {
			continue
		}
		key := r.entries[i].info.Key
		if old, ok := r.cooldowns[key]; ok && old.until.After(until) {
			until, reason = old.until, old.reason
		}
		r.cooldowns[key] = cooldownState{until: until, reason: reason}
		return true
	}
	return false
}

// Unfreeze 解除指定候选的测试冻结（测试成功后调用）。
func (r *Router) Unfreeze(index int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.entries {
		if r.entries[i].index == index {
			delete(r.cooldowns, r.entries[i].info.Key)
			return
		}
	}
}

func (r *Router) timeNow() time.Time {
	if r.now != nil {
		return r.now()
	}
	return time.Now()
}
