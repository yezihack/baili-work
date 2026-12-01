package app

// 进程名称中文标注：三层解析（内置字典 → 本地缓存 → AI 批量补全）。
//
// 设计取舍：
//   - 内置字典命中即返回，覆盖绝大多数系统进程与常用软件，零延迟、不消耗 AI 额度；
//   - 查不到的交给后台 goroutine 串行批量问 AI，一次最多 10 个文件名，
//     避免 100+ 个未知进程各发一次请求把本地模型 / 云端额度打爆；
//   - 结果落 ~/.bailiwork/process-names.zh.json，重启后直接复用；
//   - AI 未启用 / 没配 Key：完全不发请求、名称留空（用户明确要求「没有则空白」）；
//   - AI 请求失败（含本地推理模型正文为空）给这批 key 记 15 分钟冷却，
//     防止 2 秒一次的快照轮询反复触发超时请求；用户改完配置可点「补全名称」立即重试。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/ai"
	"github.com/yezihack/baili-work/internal/processes"
	"github.com/yezihack/baili-work/internal/userdir"
)

// DefaultProcessNamesCachePath 进程名缓存路径，落在用户数据目录 ~/.bailiwork。
// 用变量而非常量：路径依赖运行时用户主目录，安装版不能写 cwd。
var DefaultProcessNamesCachePath = func() string { return userdir.ProcessNamesPath() }

const (
	// processNameBatchSize 单次 AI 请求携带的最大文件名数量。
	processNameBatchSize = 10
	// processNameQueueLimit 待补队列上限，防止异常情况下无限堆积。
	processNameQueueLimit = 300
	// processNameCooldown 单批失败后的重试冷却。
	processNameCooldown = 15 * time.Minute
	// processNameDisabledCooldown AI 不可用时的探测冷却。
	processNameDisabledCooldown = 5 * time.Minute
)

// ProcessNameStatus 供前端状态条展示。
type ProcessNameStatus struct {
	AIEnabled    bool   `json:"aiEnabled"`
	BuiltinCount int    `json:"builtinCount"`
	CachedCount  int    `json:"cachedCount"`
	PendingCount int    `json:"pendingCount"`
	Message      string `json:"message"`
}

// processNameCacheFile 磁盘缓存格式。只存 AI 生成的条目；内置字典随程序升级自动生效。
type processNameCacheFile struct {
	Version   int                           `json:"version"`
	UpdatedAt string                        `json:"updatedAt"`
	Names     map[string]processes.NameInfo `json:"names"`
}

// processNameResolver 维护名称缓存与后台补全队列。
//
// 所有可变状态都在 mu 下；worker 只通过 takeBatch / applyResults / markFailed
// 访问，不在持锁期间发起网络请求。
type processNameResolver struct {
	mu  sync.Mutex
	log zerolog.Logger

	path      string
	aiFactory func() (ai.Client, error)
	aiTimeout func() time.Duration

	cache  map[string]processes.NameInfo // key = 规范化后的映像名
	failed map[string]time.Time          // 失败冷却
	queue  []string
	queued map[string]bool
	// lastKeys 最近一次快照里缺中文名的软件，供手动「补全名称」重试。
	lastKeys []string
	// disabledUntil AI 不可用时的静默期；手动重试会清空。
	disabledUntil time.Time
	statusMsg     string

	notify chan struct{}
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func newProcessNameResolver(
	log zerolog.Logger,
	path string,
	aiFactory func() (ai.Client, error),
	aiTimeout func() time.Duration,
) *processNameResolver {
	ctx, cancel := context.WithCancel(context.Background())
	r := &processNameResolver{
		log:       log,
		path:      path,
		aiFactory: aiFactory,
		aiTimeout: aiTimeout,
		cache:     map[string]processes.NameInfo{},
		failed:    map[string]time.Time{},
		queued:    map[string]bool{},
		notify:    make(chan struct{}, 1),
		ctx:       ctx,
		cancel:    cancel,
	}
	r.load()
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		r.run()
	}()
	return r
}

// knownProcessName 不需要 AI 就能确定的标注：内置字典 + 中文 exe 名推断。
func knownProcessName(exe string) (processes.NameInfo, bool) {
	if info, ok := processes.BuiltinName(exe); ok {
		return info, true
	}
	return processes.InferFromChineseExe(exe)
}

// Resolve 查一个映像名的标注：内置 / 推断优先，其次 AI / 磁盘缓存。
func (r *processNameResolver) Resolve(exe string) processes.NameInfo {
	if info, ok := knownProcessName(exe); ok {
		return info
	}
	key := processes.NormalizeExeKey(exe)
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cache[key]
}

// Enqueue 把缺中文名的映像名放进待补队列。
//
// force=true 时清掉失败冷却与 AI 静默期（用户手动点「补全名称」），
// 否则遵守冷却，避免快照轮询反复触发同一个失败请求。
func (r *processNameResolver) Enqueue(keys []string, force bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	if force {
		r.failed = map[string]time.Time{}
		r.disabledUntil = time.Time{}
		r.statusMsg = ""
	}
	disabled := now.Before(r.disabledUntil)

	// missing 记录「所有仍无中文名」的映像名，即使处于冷却 / 静默期也要记：
	// 用户在设置页配好 AI 后点「补全名称」，Retry 才拿得到完整名单。
	missing := make([]string, 0, len(keys))
	eligible := make([]string, 0, len(keys))
	seen := make(map[string]bool, len(keys))
	for _, k := range keys {
		key := processes.NormalizeExeKey(k)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		if _, ok := knownProcessName(key); ok {
			continue
		}
		if _, ok := r.cache[key]; ok {
			continue
		}
		missing = append(missing, key)
		if disabled || r.queued[key] {
			continue
		}
		if !force {
			if until, ok := r.failed[key]; ok && now.Before(until) {
				continue
			}
		}
		eligible = append(eligible, key)
	}
	r.lastKeys = missing

	for _, key := range eligible {
		if len(r.queue) >= processNameQueueLimit {
			break
		}
		r.queue = append(r.queue, key)
		r.queued[key] = true
	}
	if len(r.queue) > 0 {
		r.signalLocked()
	}
}

// Retry 用最近一次快照的缺失项重新补全，清掉冷却与 AI 静默期。
func (r *processNameResolver) Retry() {
	r.mu.Lock()
	keys := append([]string(nil), r.lastKeys...)
	r.mu.Unlock()
	if len(keys) == 0 {
		return
	}
	r.Enqueue(keys, true)
}

// Status 返回前端状态条需要的计数。
func (r *processNameResolver) Status(aiEnabled bool) ProcessNameStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	msg := r.statusMsg
	if msg == "" {
		if !aiEnabled {
			msg = "未配置或未启用 AI，未内置的名称留空"
		} else {
			msg = "AI 已启用，自动补全未内置的名称"
		}
	}
	return ProcessNameStatus{
		AIEnabled:    aiEnabled,
		BuiltinCount: processes.BuiltinNameCount(),
		CachedCount:  len(r.cache),
		PendingCount: len(r.queue),
		Message:      msg,
	}
}

// Close 停止后台补全；取消会中断正在进行的 AI 请求。
func (r *processNameResolver) Close() {
	r.cancel()
	r.wg.Wait()
}

func (r *processNameResolver) signalLocked() {
	select {
	case r.notify <- struct{}{}:
	default:
	}
}

func (r *processNameResolver) takeBatch() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := processNameBatchSize
	if len(r.queue) < n {
		n = len(r.queue)
	}
	if n == 0 {
		return nil
	}
	batch := append([]string(nil), r.queue[:n]...)
	r.queue = r.queue[n:]
	for _, k := range batch {
		delete(r.queued, k)
	}
	return batch
}

func (r *processNameResolver) hasMore() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.queue) > 0
}

func (r *processNameResolver) run() {
	for {
		select {
		case <-r.ctx.Done():
			return
		case <-r.notify:
		}
		for {
			if r.ctx.Err() != nil {
				return
			}
			batch := r.takeBatch()
			if len(batch) == 0 {
				break
			}
			r.resolveBatch(batch)
			if !r.hasMore() {
				break
			}
		}
	}
}

func (r *processNameResolver) resolveBatch(batch []string) {
	client, err := r.aiFactory()
	if err != nil {
		r.markDisabled(batch, friendlyAIError(err))
		return
	}
	timeout := 60 * time.Second
	if r.aiTimeout != nil {
		timeout = r.aiTimeout()
	}
	ctx, cancel := context.WithTimeout(r.ctx, timeout)
	defer cancel()

	reply, err := askProcessNames(ctx, client, batch)
	if err != nil {
		r.log.Warn().Err(err).Int("count", len(batch)).Msg("AI 补全进程中文名失败")
		r.markFailed(batch, fmt.Sprintf("AI 补全失败：%v", err))
		return
	}
	got := parseProcessNameReply(reply, batch)
	if len(got) == 0 {
		r.markFailed(batch, "AI 未返回可识别的中文名称")
		return
	}
	r.applyResults(batch, got)
}

func (r *processNameResolver) applyResults(batch []string, got map[string]processes.NameInfo) {
	r.mu.Lock()
	for key, info := range got {
		r.cache[key] = info
		delete(r.failed, key)
	}
	for _, key := range batch {
		delete(r.failed, key)
	}
	r.statusMsg = ""
	snapshot := make(map[string]processes.NameInfo, len(r.cache))
	for k, v := range r.cache {
		snapshot[k] = v
	}
	r.mu.Unlock()

	if err := saveProcessNameCache(r.path, snapshot); err != nil {
		r.log.Warn().Err(err).Msg("写入进程名称缓存失败（本次结果仅在内存中有效）")
	}
}

// friendlyAIError 把「没配 AI / 没填 Key」这类配置问题翻译成用户能懂的留白说明，
// 而不是把内部错误串直接甩到状态条上；其它错误保留原文方便排障。
func friendlyAIError(err error) string {
	msg := err.Error()
	if strings.Contains(msg, "未配置") || strings.Contains(msg, "API Key") {
		return "未配置或未启用 AI，未内置的名称留空"
	}
	return "AI 暂不可用：" + msg
}

func (r *processNameResolver) markFailed(batch []string, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	until := time.Now().Add(processNameCooldown)
	for _, key := range batch {
		r.failed[key] = until
	}
	r.statusMsg = reason
}

func (r *processNameResolver) markDisabled(batch []string, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.disabledUntil = time.Now().Add(processNameDisabledCooldown)
	until := r.disabledUntil
	for _, key := range batch {
		r.failed[key] = until
	}
	// 队列里剩下的这轮也清空队列，避免 2 秒一次的快照反复唤醒 worker：
	r.queue = r.queue[:0]
	r.queued = map[string]bool{}
	// 记录最近缺失项，供用户在设置页配好 AI 后手动重试。
	if len(r.lastKeys) == 0 {
		r.lastKeys = append([]string(nil), batch...)
	}
	r.statusMsg = reason
}

// ---------------------------------------------------------------------------
// AI 请求与响应解析（纯函数部分可单测）
// ---------------------------------------------------------------------------

const processNameSystemPrompt = `你是 Windows 进程名称翻译助手。用户会给出一批可执行文件名（.exe），你需要给出每个进程通用的简体中文名称。
严格只输出一个 JSON 对象：键为用户原样输入的文件名，值为简短的简体中文名称（1~14 个汉字，不要加书名号、括号或解释）。
不认识或不确定的文件名，值设为空字符串 ""。
禁止输出 Markdown 代码块、注释、说明文字或 JSON 之外的任何内容。`

func askProcessNames(ctx context.Context, client ai.Client, keys []string) (string, error) {
	var b strings.Builder
	b.WriteString("请翻译以下可执行文件名，只输出 JSON 对象：\n")
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString("\n")
	}
	return client.Chat(ctx, []ai.Message{
		{Role: "system", Content: processNameSystemPrompt},
		{Role: "user", Content: strings.TrimSpace(b.String())},
	})
}

// parseProcessNameReply 从模型输出中抽出名称表。
//
// 容错：模型常会包 ```json 代码块、加前后解释文字，或把值写成对象；
// 同时要挡住幻觉 key、纯英文值、超长值与「不知道」这类占位答案，
// 绝不把不可信文本直接显示到界面上。
func parseProcessNameReply(raw string, keys []string) map[string]processes.NameInfo {
	allowed := make(map[string]string, len(keys))
	for _, k := range keys {
		allowed[processes.NormalizeExeKey(k)] = k
	}
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end <= start {
		return nil
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw[start:end+1]), &obj); err != nil {
		return nil
	}
	out := make(map[string]processes.NameInfo)
	for k, v := range obj {
		orig, ok := allowed[processes.NormalizeExeKey(k)]
		if !ok {
			continue // 幻觉 key，丢弃
		}
		zh := cleanProcessName(extractProcessName(v))
		if zh == "" {
			continue
		}
		out[orig] = processes.NameInfo{Zh: zh}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func extractProcessName(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case map[string]any:
		for _, f := range []string{"zh", "name", "cn", "中文", "中文名"} {
			if s, ok := t[f].(string); ok {
				return s
			}
		}
	}
	return ""
}

func cleanProcessName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "\"'` ")
	s = strings.TrimSpace(strings.Trim(s, "【】[]()（）《》"))
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || utf8.RuneCountInString(s) > 20 {
		return ""
	}
	han := false
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			han = true
			break
		}
	}
	if !han {
		return ""
	}
	for _, bad := range []string{"不知道", "未知", "无法识别", "不确定", "无法", "无中文", "没有中文"} {
		if strings.Contains(s, bad) {
			return ""
		}
	}
	return s
}

// ---------------------------------------------------------------------------
// 磁盘缓存
// ---------------------------------------------------------------------------

func (r *processNameResolver) load() {
	data, err := os.ReadFile(r.path)
	if err != nil {
		if !os.IsNotExist(err) {
			r.log.Warn().Err(err).Msg("读取进程名称缓存失败")
		}
		return
	}
	var f processNameCacheFile
	if err := json.Unmarshal(data, &f); err != nil || f.Version != 1 {
		r.log.Warn().Err(err).Msg("进程名称缓存格式不兼容，已忽略")
		return
	}
	for k, v := range f.Names {
		key := processes.NormalizeExeKey(k)
		zh := cleanProcessName(v.Zh)
		if key == "" || zh == "" {
			continue
		}
		v.Zh = zh
		r.cache[key] = v
	}
}

func saveProcessNameCache(path string, names map[string]processes.NameInfo) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f := processNameCacheFile{
		Version:   1,
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
		Names:     names,
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// ---------------------------------------------------------------------------
// 暴露给前端的 API
// ---------------------------------------------------------------------------

// decorateProcessNames 给快照每行补中文标注，并把仍缺标注的映像名交给后台补全。
//
// 每 2 秒随快照调用一次；Enqueue 内部去重 + 冷却，不会导致重复 AI 请求。
func (a *App) decorateProcessNames(snap *processes.Snapshot) {
	if a.names == nil || snap == nil {
		return
	}
	missing := make([]string, 0, 8)
	for i := range snap.Apps {
		exe := snap.Apps[i].Executable
		info := a.names.Resolve(exe)
		snap.Apps[i].NameZh = info.Zh
		snap.Apps[i].NameEn = info.En
		if info.Zh == "" {
			missing = append(missing, exe)
		}
	}
	if len(missing) > 0 {
		a.names.Enqueue(missing, false)
	}
}

// aiConfigured 判断当前是否具备发起 AI 请求的条件（启用 + 至少一个 Key）。
// 每次都重读 SQLite，保证设置页保存后其它窗口也能立刻生效。
func (a *App) aiConfigured() bool {
	s := a.getAISettings()
	if !s.Enabled {
		return false
	}
	for _, c := range s.Candidates {
		if strings.TrimSpace(c.APIKey) != "" {
			return true
		}
	}
	return false
}

// GetProcessNameStatus 返回中文标注的解析状态，供页面顶部状态条展示。
func (a *App) GetProcessNameStatus() ProcessNameStatus {
	if a.names == nil {
		return ProcessNameStatus{
			BuiltinCount: processes.BuiltinNameCount(),
			Message:      "名称解析服务未初始化",
		}
	}
	return a.names.Status(a.aiConfigured())
}

// FillProcessNamesZh 手动重试用 AI 补全未内置的名称。
//
// 用户在设置页刚配好 AI、或上一次请求失败想立刻重试时调用；会清掉失败冷却
// 与「AI 不可用」静默期。未配置 AI 时直接返回原因，不发任何请求。
func (a *App) FillProcessNamesZh() ProcessNameStatus {
	if a.names == nil {
		return ProcessNameStatus{
			BuiltinCount: processes.BuiltinNameCount(),
			Message:      "名称解析服务未初始化",
		}
	}
	enabled := a.aiConfigured()
	if !enabled {
		return ProcessNameStatus{
			AIEnabled:    false,
			BuiltinCount: processes.BuiltinNameCount(),
			CachedCount:  a.names.Status(false).CachedCount,
			Message:      "未配置或未启用 AI，未内置的名称留空",
		}
	}
	a.names.Retry()
	return a.names.Status(true)
}
