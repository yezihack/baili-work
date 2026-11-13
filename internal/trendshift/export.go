package trendshift

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/bytedance/sonic"

	"workbench/internal/duckdb"
)

// ExportJSONSnapshot 把当前内存模型导出为 JSON 快照文件。
//
// 为什么需要这一步：App 有两种构建——
//   - 含 DuckDB（-tags duckdb）：读层直查 DuckDB，JSON 快照只是备份；
//   - 默认构建（无 CGO）：读层只能读 JSON 快照。
//
// 采集写入的是 DuckDB，若不导出 JSON，默认构建的用户就永远看不到新数据。
// 这里复用「内存模型 → JSON」的序列化，保证两条读路径看到的榜单数据一致。
//
// 中文解读是例外：它唯一持久化在 DuckDB 的 repo_profiles，导出前会清空两列，
// 配合 Item 上的 omitempty 让快照文件里彻底不出现中文解读，不再产生文件副本。
//
// 导出失败只返回错误，不影响已入库的数据（DuckDB 里已有新数据）。
func (s *Service) ExportJSONSnapshot() error {
	s.mu.RLock()
	snap := s.snap
	s.mu.RUnlock()

	if snap == nil {
		return fmt.Errorf("内存模型为空，无法导出快照")
	}

	// 深拷贝 Boards / Items，不能直接改 s.snap —— 运行中的界面正读着它，
	// 就地清空会让刚生成的解读在页面上凭空消失。
	public := *snap
	public.Boards = make([]Board, len(snap.Boards))
	for i := range snap.Boards {
		b := snap.Boards[i]
		b.Items = make([]Item, len(snap.Boards[i].Items))
		copy(b.Items, snap.Boards[i].Items)
		for j := range b.Items {
			b.Items[j].DescriptionZh = ""
			b.Items[j].ProblemSolvedZh = ""
		}
		public.Boards[i] = b
	}

	data, err := sonic.MarshalIndent(&public, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化快照失败: %w", err)
	}

	dir := filepath.Dir(s.jsonPath)
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("创建快照目录失败: %w", err)
		}
	}
	if err := os.WriteFile(s.jsonPath, data, 0o644); err != nil {
		return fmt.Errorf("写入快照文件失败: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// 历史解读副本的一次性迁移
// ---------------------------------------------------------------------------

// legacyInterpFileName 旧版 AI 解读缓存文件名（与快照同目录）。
// 该文件已不再读写，只在这里被识别、回填、删除。
const legacyInterpFileName = "trendshift.interpretations.json"

// legacyInterps 旧版缓存文件的结构：repo -> 中文解读。
type legacyInterps map[string]ZhInterp

// collectLegacyInterps 把两份历史 JSON 副本里的中文解读合并成待回填行。
//
// 快照先读、缓存文件后读并覆盖同名仓库——缓存文件由较新的 AI 解读写入，
// 快照里的中文往往是更早一次 JOIN 出来的副本。返回值第二项表示快照里
// 确实带着中文（需要重写清洗）。解析失败一律按「没有数据」处理，不阻断启动。
func collectLegacyInterps(interpData, snapData []byte) ([]duckdb.ProfileZH, bool) {
	merged := map[string]duckdb.ProfileZH{}
	snapHasZH := false

	if len(snapData) > 0 {
		var snap Snapshot
		if err := sonic.Unmarshal(snapData, &snap); err == nil {
			for _, b := range snap.Boards {
				for _, it := range b.Items {
					repo := strings.TrimSpace(it.Repo)
					if repo == "" {
						continue
					}
					if it.DescriptionZh == "" && it.ProblemSolvedZh == "" {
						continue
					}
					snapHasZH = true
					merged[repo] = duckdb.ProfileZH{
						Repo:            repo,
						DescriptionZH:   it.DescriptionZh,
						ProblemSolvedZH: it.ProblemSolvedZh,
					}
				}
			}
		}
	}

	if len(interpData) > 0 {
		var cache legacyInterps
		if err := sonic.Unmarshal(interpData, &cache); err == nil {
			for rawRepo, z := range cache {
				repo := strings.TrimSpace(rawRepo)
				if repo == "" || (z.DescriptionZh == "" && z.ProblemSolvedZh == "") {
					continue
				}
				merged[repo] = duckdb.ProfileZH{
					Repo:            repo,
					DescriptionZH:   z.DescriptionZh,
					ProblemSolvedZH: z.ProblemSolvedZh,
				}
			}
		}
	}

	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := make([]duckdb.ProfileZH, 0, len(keys))
	for _, k := range keys {
		rows = append(rows, merged[k])
	}
	return rows, snapHasZH
}

// migrateLegacyInterpretations 把历史 JSON 副本里的解读一次性迁回 repo_profiles。
// 结果记在 migration 字段里，由 cli 启动时打一行日志。
func (s *Service) migrateLegacyInterpretations() {
	s.migration, _ = migrateLegacyInterps(s.duckDBConn(), s.jsonPath, s.ExportJSONSnapshot)
}

// migrateLegacyInterps 执行一次迁移。conn 是 DuckDB 连接（nil 表示未启用，
// 默认构建 / 库打开失败），exportSnapshot 负责重写不含中文解读的公开快照。
//
// 触发条件：旧缓存文件存在，或快照文件里还带着中文解读。两者都没有即视为
// 已迁移完成（幂等，不额外写 marker 文件）。全程 best-effort：
//
//   - DuckDB 不可用：保留文件不动，等下次启动时重试，绝不丢数据；
//   - 回填失败 / 快照清洗失败：同样保留文件，下次重试；
//   - 只有回填与清洗都成功，才删除旧缓存文件。
//
// 单独抽成函数是为了能用 SQLite 内存库做端到端单测（默认构建里
// duckdb.DB.Conn() 恒为 nil，没法注入假连接）。
func migrateLegacyInterps(conn *sql.DB, jsonPath string, exportSnapshot func() error) (string, bool) {
	interpPath := filepath.Join(filepath.Dir(jsonPath), legacyInterpFileName)
	interpData, cacheErr := os.ReadFile(interpPath)
	snapData, _ := os.ReadFile(jsonPath)
	hasCache := cacheErr == nil

	rows, snapHasZH := collectLegacyInterps(interpData, snapData)
	if !hasCache && !snapHasZH {
		return "", true
	}
	if conn == nil {
		return "历史解读副本待迁移：未连接 DuckDB，文件已保留", false
	}

	note := ""
	if len(rows) > 0 {
		stats, err := duckdb.BackfillProfiles(conn, rows, time.Now())
		if err != nil {
			return "历史解读回填失败：" + err.Error() + "（文件已保留）", false
		}
		note = fmt.Sprintf(
			"历史解读已迁入 repo_profiles：回填 %d 条（新建 %d / 补空 %d / 已有 %d）",
			len(rows), stats.Inserted, stats.Filled, stats.Skipped)
	}
	if snapHasZH {
		if err := exportSnapshot(); err != nil {
			return "快照清洗失败：" + err.Error() + "（文件已保留）", false
		}
	}
	if hasCache {
		if err := os.Remove(interpPath); err != nil {
			return note + "；删除旧缓存文件失败：" + err.Error(), false
		}
	}
	return note, true
}

// InterpMigrationStatus 返回本次启动的历史解读迁移结果，空串表示无需迁移。
func (s *Service) InterpMigrationStatus() string { return s.migration }
