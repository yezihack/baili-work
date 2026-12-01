package userdir

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// migrationMarkerName 迁移标记文件（位于用户数据目录内）。
//
// 标记记录「哪些目标文件由本次迁移创建」，便于排障与幂等判断。
// 真正的幂等保障来自「目标已存在即跳过，绝不覆盖」——即使标记丢失，
// 重复启动也不会覆盖用户在新目录里已有的数据。
const migrationMarkerName = ".migration.json"

// MigrationEntry 记录单个文件的迁移结果。
type MigrationEntry struct {
	Source     string    `json:"source"`
	Size       int64     `json:"size"`
	MigratedAt time.Time `json:"migratedAt"`
}

// MigrationReport 一次迁移的汇总，供启动日志记录。
type MigrationReport struct {
	Copied  []string // 本次成功复制的目标路径
	Skipped []string // 因目标已存在 / 源缺失而跳过的目标路径
	Errors  []string // 非致命错误（单文件失败不影响其余项与启动）
}

// migrationState 序列化到 .migration.json 的内容。
type migrationState struct {
	Entries map[string]MigrationEntry `json:"entries"`
}

// migrateCandidate 描述一个待迁移文件：源（相对 cwd 或绝对）→ 目标（用户目录）。
type migrateCandidate struct {
	source string
	target string
}

// candidateSources 返回某类数据文件在旧 cwd 下可能的多个来源，按优先级排列。
// 只返回第一个实际存在的源，避免把 config.yaml 与 configs/config.yaml 同时搬过去。
type candidateGroup struct {
	target  string
	sources []string
}

// collectCandidates 收集所有待迁移项。
//
// 旧布局（相对 cwd，即旧版安装目录或源码根目录）：
//   - ./data/baili-work.db              统一工作台库
//   - ./config.yaml / ./configs/config.yaml  本地配置
//   - ./data/process-names.zh.json     进程名缓存
//   - %LOCALAPPDATA%/baili-work/logs/*  旧日志（若存在）
//
// 新布局全部位于 ~/.bailiwork 下。日志按文件名逐个迁移，不整体搬目录，
// 以免把无关文件带进来。
func collectCandidates(cwd string, legacyLogDir string) []candidateGroup {
	groups := []candidateGroup{
		{target: DBPath(), sources: []string{filepath.Join(cwd, "data", "baili-work.db")}},
		{target: ConfigPath(), sources: []string{
			filepath.Join(cwd, "config.yaml"),
			filepath.Join(cwd, "configs", "config.yaml"),
		}},
		{target: ProcessNamesPath(), sources: []string{filepath.Join(cwd, "data", "process-names.zh.json")}},
	}

	if legacyLogDir != "" {
		for _, name := range []string{"baili-work.log", "crash.log", "startup.log"} {
			groups = append(groups, candidateGroup{
				target:  filepath.Join(LogDir(), name),
				sources: []string{filepath.Join(legacyLogDir, name)},
			})
		}
	}
	return groups
}

// MigrateLegacy 把旧 cwd / 旧日志目录下的数据文件一次性搬到用户数据目录。
//
// 行为约定：
//   - 目标已存在（无论是否本程序创建）一律跳过，绝不覆盖用户数据；
//   - 源不存在跳过，单文件复制失败记入 Errors 但不中断其余项；
//   - 复制成功后写 .migration.json 标记，重复启动不再处理同一目标；
//   - 旧文件原地保留（用户要求不删，作为回滚备份）。
//
// 该函数在 config.Load 之前调用：这样新库路径已是 ~/.bailiwork/baili-work.db，
// 迁移完成后 config / store 直接读到搬过去的数据，无需二次修正路径。
func MigrateLegacy() MigrationReport {
	var rep MigrationReport

	if err := Ensure(); err != nil {
		rep.Errors = append(rep.Errors, fmt.Sprintf("创建用户数据目录失败: %v", err))
		return rep
	}

	cwd, err := os.Getwd()
	if err != nil {
		rep.Errors = append(rep.Errors, fmt.Sprintf("读取工作目录失败: %v", err))
		return rep
	}

	legacyLogDir := legacyLogDirFromEnv()
	state := readMigrationState()
	if state.Entries == nil {
		state.Entries = map[string]MigrationEntry{}
	}
	changed := false

	for _, group := range collectCandidates(cwd, legacyLogDir) {
		targetAbs, err := filepath.Abs(group.target)
		if err != nil {
			targetAbs = filepath.Clean(group.target)
		}
		source := firstExisting(group.sources)
		if source == "" {
			continue
		}
		sourceAbs, err := filepath.Abs(source)
		if err == nil && sourceAbs == targetAbs {
			// 源与目标相同（cwd 恰好是用户目录），无需迁移
			continue
		}
		if _, done := state.Entries[targetAbs]; done {
			continue
		}
		if _, statErr := os.Stat(targetAbs); statErr == nil {
			// 目标已存在：记录为已处理，避免每次启动都 stat 源目录
			state.Entries[targetAbs] = MigrationEntry{Source: sourceAbs, MigratedAt: time.Now()}
			changed = true
			rep.Skipped = append(rep.Skipped, targetAbs)
			continue
		}

		size, copyErr := copyFile(sourceAbs, targetAbs)
		if copyErr != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("%s → %s: %v", sourceAbs, targetAbs, copyErr))
			continue
		}
		state.Entries[targetAbs] = MigrationEntry{Source: sourceAbs, Size: size, MigratedAt: time.Now()}
		changed = true
		rep.Copied = append(rep.Copied, targetAbs)
	}

	if changed {
		if err := writeMigrationState(state); err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("写入迁移标记失败: %v", err))
		}
	}
	return rep
}

// firstExisting 返回第一个存在且为普通文件的源路径。
func firstExisting(paths []string) string {
	for _, p := range paths {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

// copyFile 流式复制单个文件，目标不存在时创建，父目录按需创建。
// 返回源文件字节数。
func copyFile(src, dst string) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()

	if dir := filepath.Dir(dst); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	n, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(dst) // 半截文件不保留，下次启动可重试
		return 0, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(dst)
		return 0, closeErr
	}
	return n, nil
}

// legacyLogDirFromEnv 返回旧日志目录（Windows 下 %LOCALAPPDATA%\baili-work\logs）。
func legacyLogDirFromEnv() string {
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "baili-work", "logs")
	}
	return ""
}

func migrationMarkerPath() string {
	return filepath.Join(Dir(), migrationMarkerName)
}

func readMigrationState() migrationState {
	var state migrationState
	raw, err := os.ReadFile(migrationMarkerPath())
	if err != nil || len(raw) == 0 {
		return state
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return migrationState{}
	}
	return state
}

func writeMigrationState(state migrationState) error {
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(migrationMarkerPath(), raw, 0o644)
}
