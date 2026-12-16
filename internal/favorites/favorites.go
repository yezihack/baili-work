// Package favorites 提供「收藏」仓库的本地持久化能力。
//
// 设计要点（与 internal/todo 同构，共用工作台库）：
//   - 身份 = repo 名（owner/name），与来自哪个榜单无关（同仓只存一条）；
//   - 纯快照语义：收藏时抓拍一份展示字段（repo_url / 语言 / 描述 / 解决了什么 / 标签 / 星标），
//     即使该仓库日后跌出所有榜单，收藏卡片仍可完整渲染，不回查榜单实时数据；
//     唯一例外是中文解读两列，允许在解读生成后由 FillInterpretation 补空（不覆盖、不回查榜单）；
//   - 可附加用户自由备注 note，单独提供 SetNote 编辑，避免改备注时覆盖展示快照。
//
// 工作台库模式下由 cli 通过 NewWithDB 传入 store 的共享 *sql.DB（~/.bailiwork/baili-work.db），
// 本包只建 favorites 表，不再单独打开 baili-work-favorites.db。
package favorites

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// schema 建表语句。tags 以 JSON 数组文本存储；时间戳均为 unix 秒。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS favorites (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    repo             TEXT    NOT NULL UNIQUE,
    source           TEXT    NOT NULL DEFAULT '',
    repo_url         TEXT    NOT NULL DEFAULT '',
    language         TEXT    NOT NULL DEFAULT '',
    description      TEXT    NOT NULL DEFAULT '',
    description_zh   TEXT    NOT NULL DEFAULT '',
    problem_solved_zh TEXT   NOT NULL DEFAULT '',
    tags             TEXT    NOT NULL DEFAULT '[]',
    stars            INTEGER NOT NULL DEFAULT 0,
    forks            INTEGER NOT NULL DEFAULT 0,
    score            INTEGER NOT NULL DEFAULT 0,
    note             TEXT    NOT NULL DEFAULT '',
    created_at       INTEGER NOT NULL
);
`

// Favorite 一条收藏记录（与前端 types/favorites.ts 对应）。
type Favorite struct {
	Repo            string   `json:"repo"`
	Source          string   `json:"source"`
	RepoURL         string   `json:"repo_url"`
	Language        string   `json:"language"`
	Description     string   `json:"description"`
	DescriptionZh   string   `json:"description_zh"`
	ProblemSolvedZh string   `json:"problem_solved_zh"`
	Tags            []string `json:"tags"`
	Stars           int64    `json:"stars"`
	Forks           int64    `json:"forks"`
	Score           int64    `json:"score"`
	Note            string   `json:"note"`
	CreatedAt       int64    `json:"created_at"`
}

// Input 收藏新增/更新的入参（来自榜单条目的抓拍，不含 note 与 created_at）。
//
// json tag 必须显式写成 snake_case：Wails 的绑定生成器按 tag 生成 TS 模型，
// 没有 tag 时会退化成 Go 字段名（RepoURL / DescriptionZh / ProblemSolvedZh），
// 前端按下划线命名传参时 Go 侧 json.Unmarshal 无法匹配这三个多词字段，
// 结果就是收藏记录里 repo_url、description_zh、problem_solved_zh 恒为空。
type Input struct {
	Repo            string   `json:"repo"`
	Source          string   `json:"source"`
	RepoURL         string   `json:"repo_url"`
	Language        string   `json:"language"`
	Description     string   `json:"description"`
	DescriptionZh   string   `json:"description_zh"`
	ProblemSolvedZh string   `json:"problem_solved_zh"`
	Tags            []string `json:"tags"`
	Stars           int64    `json:"stars"`
	Forks           int64    `json:"forks"`
	Score           int64    `json:"score"`
}

// Service 封装收藏的 SQLite 存储与全部读写逻辑。
//
// 工作台库模式下通过 NewWithDB 复用 store 的共享连接（ownsDB=false，不负责关闭）；
// New(path) 仅供单测 / 独立使用，此时 Service 拥有并关闭自己的连接。
type Service struct {
	db     *sql.DB
	ownsDB bool
}

// New 打开（必要时创建）位于 path 的 SQLite 库并初始化表结构。
// 仅用于单测或独立运行；应用装配请用 NewWithDB 复用工作台库连接。
func New(path string) (*Service, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("打开收藏库 %s 失败: %w", path, err)
	}
	s, err := newWithDB(db, true)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// NewWithDB 复用已有的共享连接（工作台库 ~/.bailiwork/baili-work.db），只初始化收藏表结构，
// 不接管连接生命周期；关闭由 store.Store.Close 统一负责。
func NewWithDB(db *sql.DB) (*Service, error) {
	if db == nil {
		return nil, errors.New("共享数据库连接不能为空")
	}
	return newWithDB(db, false)
}

func newWithDB(db *sql.DB, owns bool) (*Service, error) {
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接收藏库失败: %w", err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, fmt.Errorf("初始化收藏表失败: %w", err)
	}
	return &Service{db: db, ownsDB: owns}, nil
}

// Close 关闭数据库连接。共享连接（NewWithDB）由 store 统一关闭，这里是空操作。
func (s *Service) Close() error {
	if s.db == nil || !s.ownsDB {
		return nil
	}
	return s.db.Close()
}

// Add 新增或更新一条收藏（幂等）。
//
// 同一 repo 重复收藏时只更新展示快照与来源榜单，保留首次收藏时间 created_at，
// 因此「重加」不会改变它在列表里的默认排序位置。
//
// 例外是中文解读两列：它们与榜单快照无关，是「生成一次就长期有效」的资产。
// 若新快照没带解读（查历史日期、缓存尚未加载、旧版本抓拍丢字段等），
// 用旧值兜底，避免一次重加把已生成的解读抹成空串。
func (s *Service) Add(in Input) error {
	in.Repo = strings.TrimSpace(in.Repo)
	if in.Repo == "" {
		return errors.New("收藏的仓库名不能为空")
	}
	tags := in.Tags
	if tags == nil {
		tags = []string{}
	}
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return fmt.Errorf("序列化标签失败: %w", err)
	}
	now := time.Now().Unix()
	_, err = s.db.Exec(`
		INSERT INTO favorites(
			repo, source, repo_url, language, description, description_zh,
			problem_solved_zh, tags, stars, forks, score, note, created_at
		) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', ?)
		ON CONFLICT(repo) DO UPDATE SET
			source=excluded.source,
			repo_url=excluded.repo_url,
			language=excluded.language,
			description=excluded.description,
			description_zh=CASE WHEN excluded.description_zh <> ''
				THEN excluded.description_zh ELSE favorites.description_zh END,
			problem_solved_zh=CASE WHEN excluded.problem_solved_zh <> ''
				THEN excluded.problem_solved_zh ELSE favorites.problem_solved_zh END,
			tags=excluded.tags,
			stars=excluded.stars,
			forks=excluded.forks,
			score=excluded.score,
			created_at=favorites.created_at`,
		in.Repo, in.Source, in.RepoURL, in.Language, in.Description, in.DescriptionZh,
		in.ProblemSolvedZh, string(tagsJSON), in.Stars, in.Forks, in.Score, now,
	)
	if err != nil {
		return fmt.Errorf("写入收藏失败: %w", err)
	}
	return nil
}

// Remove 移除一条收藏；repo 不存在时视为成功（幂等）。
func (s *Service) Remove(repo string) error {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return errors.New("仓库名不能为空")
	}
	if _, err := s.db.Exec("DELETE FROM favorites WHERE repo = ?", repo); err != nil {
		return fmt.Errorf("删除收藏失败: %w", err)
	}
	return nil
}

// List 返回全部收藏，按收藏时间倒序（最近收藏的在最前）。
func (s *Service) List() ([]Favorite, error) {
	rows, err := s.db.Query(`
		SELECT repo, source, repo_url, language, description, description_zh,
		       problem_solved_zh, tags, stars, forks, score, note, created_at
		FROM favorites ORDER BY id DESC`)
	if err != nil {
		return nil, fmt.Errorf("查询收藏列表失败: %w", err)
	}
	defer rows.Close()

	out := make([]Favorite, 0, 16)
	for rows.Next() {
		var f Favorite
		var tagsJSON string
		if err := rows.Scan(
			&f.Repo, &f.Source, &f.RepoURL, &f.Language, &f.Description, &f.DescriptionZh,
			&f.ProblemSolvedZh, &tagsJSON, &f.Stars, &f.Forks, &f.Score, &f.Note, &f.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("读取收藏行失败: %w", err)
		}
		f.Tags = parseTags(tagsJSON)
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历收藏失败: %w", err)
	}
	return out, nil
}

// Exists 判断某仓库是否已被收藏。
func (s *Service) Exists(repo string) (bool, error) {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return false, nil
	}
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM favorites WHERE repo = ?", repo).Scan(&n); err != nil {
		return false, fmt.Errorf("查询收藏状态失败: %w", err)
	}
	return n > 0, nil
}

// SetNote 更新某收藏的用户备注（不影响展示快照）。repo 不存在时返回错误。
func (s *Service) SetNote(repo, note string) error {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return errors.New("仓库名不能为空")
	}
	res, err := s.db.Exec("UPDATE favorites SET note = ? WHERE repo = ?", note, repo)
	if err != nil {
		return fmt.Errorf("更新备注失败: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("收藏 %q 不存在", repo)
	}
	return nil
}

// FillInterpretation 把已生成的中文解读补进收藏记录。
//
// 只填「当前为空且新值非空」的列，不覆盖用户已有的解读，也不碰 note / created_at
// 与其它快照字段。用于两个场景：AI 解读生成后同步给已收藏的仓库；读取收藏列表时
// 修复早期版本因字段映射丢失而存成空串的历史记录。
// repo 不存在时不是错误（该仓库可能压根没被收藏），静默返回即可。
func (s *Service) FillInterpretation(repo, descriptionZh, problemSolvedZh string) error {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return errors.New("仓库名不能为空")
	}
	if strings.TrimSpace(descriptionZh) == "" && strings.TrimSpace(problemSolvedZh) == "" {
		return nil
	}
	_, err := s.db.Exec(`
		UPDATE favorites SET
			description_zh = CASE
				WHEN description_zh = '' AND ? <> '' THEN ? ELSE description_zh END,
			problem_solved_zh = CASE
				WHEN problem_solved_zh = '' AND ? <> '' THEN ? ELSE problem_solved_zh END
		WHERE repo = ?`,
		descriptionZh, descriptionZh, problemSolvedZh, problemSolvedZh, repo,
	)
	if err != nil {
		return fmt.Errorf("回填收藏 %q 的中文解读失败: %w", repo, err)
	}
	return nil
}

// parseTags 把 JSON 文本还原为字符串切片；任何异常都安全降级为空切片。
func parseTags(s string) []string {
	if s == "" {
		return []string{}
	}
	var tags []string
	if err := json.Unmarshal([]byte(s), &tags); err != nil || tags == nil {
		return []string{}
	}
	return tags
}
