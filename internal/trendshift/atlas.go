package trendshift

// 仓库星图（Atlas）：把工作台库里出现过的全部仓库按仓库名去重后，
// 归到若干主题，供前端以力导向/星系图的方式一览「库里到底有什么」。
//
// 与 List 的区别：List 只看某个榜的最新一天；Atlas 直查 snapshots 全表，
// 因此历史榜单里出现过、当前不在榜的仓库也会保留。

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// AtlasTopic 一个主题分组。
type AtlasTopic struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Count       int    `json:"count"`
}

// AtlasRepo 星图里的一个仓库节点（跨全部榜单、全部快照去重后的最新状态）。
type AtlasRepo struct {
	Repo          string   `json:"repo"`
	RepoURL       string   `json:"repo_url"`
	Stars         int64    `json:"stars"`
	Language      string   `json:"language"`
	Topic         string   `json:"topic"`
	Description   string   `json:"description"`
	DescriptionZh string   `json:"description_zh"`
	Tags          []string `json:"tags"`
	Sources       []string `json:"sources"`
	BestRank      int      `json:"best_rank"`
	TimesListed   int      `json:"times_listed"`
	FirstSeenAt   string   `json:"first_seen_at"`
	LastSeenAt    string   `json:"last_seen_at"`
}

// Atlas 星图完整数据。
type Atlas struct {
	GeneratedAt string       `json:"generated_at"`
	LatestDate  string       `json:"latest_date"`
	Total       int          `json:"total"`
	Topics      []AtlasTopic `json:"topics"`
	Repos       []AtlasRepo  `json:"repos"`
}

// atlasTopicDef 主题定义。Tags 精确匹配（大小写无关），Keywords 在描述/仓库名中做包含匹配。
// 顺序即优先级：先按标签逐主题判定，全部未命中再按关键词逐主题判定。
type atlasTopicDef struct {
	Key         string
	Label       string
	Description string
	Tags        []string
	Keywords    []string
}

// atlasTopics 主题按「最具体 → 最通用」排序，避免一个仓库同时命中多类时被泛化主题吞掉。
var atlasTopics = []atlasTopicDef{
	{
		Key: "multimodal", Label: "多模态创作",
		Description: "图像、视频、语音、音乐与视觉生成相关项目",
		Tags: []string{
			"ai video generation", "text to speech", "speech to text", "ai image generation",
			"ai voice", "image recognition", "image editing", "computer vision",
			"audio processing", "music player", "audio production", "video editing",
			"ai translation", "voice agent",
		},
		Keywords: []string{
			"video", "image generation", "text to image", "image editing", "diffusion",
			"speech", "text to speech", "voice", "tts", "audio", "music", "podcast",
			"图像", "视频", "语音", "音频", "音乐",
		},
	},
	{
		Key: "llm", Label: "模型与基建",
		Description: "大模型推理、RAG、评测、向量库与本地部署",
		Tags: []string{
			"llm gateway", "llm inference", "llm evaluation", "rag", "local llm",
			"vector database", "llm training", "language model", "nlp",
		},
		Keywords: []string{
			"llm", "rag", "retrieval augmented", "vector database", "embedding",
			"inference", "ollama", "transformer", "token", "language model", "大模型", "向量库",
		},
	},
	{
		Key: "skills", Label: "技能与资源",
		Description: "Agent Skill、精选清单、教程与学习资料",
		Tags:        []string{"ai skills", "curated list", "learning resources", "programming examples"},
		Keywords: []string{
			"skill", "awesome", "curated", "resource", "tutorial", "course",
			"cheatsheet", "roadmap", "learning", "curriculum", "prompt library", "技能", "教程", "精选",
		},
	},
	{
		Key: "coding", Label: "AI 编程",
		Description: "编码助手、代码审查与开发工作流工具",
		Tags:        []string{"ai coding assistant", "static analysis"},
		Keywords: []string{
			"coding assistant", "code assistant", "copilot", "claude code", "code review",
			"coding agent", "static analysis", "developer tool", "代码助手", "编程助手",
		},
	},
	{
		Key: "agent", Label: "AI 智能体",
		Description: "Agent 框架、MCP、记忆与自动化编排",
		Tags:        []string{"ai agent", "agent sandbox", "ai memory", "ai workflow", "mcp", "chatbot"},
		Keywords: []string{
			"agent", "mcp", "model context protocol", "workflow", "assistant",
			"智能体", "助手", "编排",
		},
	},
	{
		Key: "automation", Label: "爬虫与自动化",
		Description: "网页抓取、浏览器自动化、下载与代理",
		Tags: []string{
			"web scraping", "browser automation", "headless browser", "workflow automation",
			"home automation", "proxy", "file management", "file sharing",
		},
		Keywords: []string{
			"scrap", "crawl", "headless", "playwright", "selenium", "browser",
			"downloader", "proxy", "spider", "爬虫", "抓取", "自动化",
		},
	},
	{
		Key: "engineering", Label: "工程与 Web",
		Description: "UI 组件、自托管服务、运维与基础设施",
		Tags: []string{
			"ui components", "ui framework", "design system", "data visualization",
			"kubernetes", "cloud native", "self-hosted", "observability",
			"authentication", "fintech", "crypto trading", "document processing",
			"embedded", "pentesting",
		},
		Keywords: []string{
			"self-hosted", "kubernetes", "docker", "monitoring", "observability",
			"component library", "user interface", "dashboard", "framework", "database",
			"自托管", "监控", "组件库", "仪表盘",
		},
	},
	{
		Key: "game", Label: "游戏与模拟",
		Description: "游戏引擎、模拟器与机器人项目",
		Tags:        []string{"game engine", "game", "emulator", "robotics"},
		Keywords:    []string{"game engine", "emulator", "simulator", "minecraft", "robot", "游戏", "模拟器", "机器人"},
	},
}

// atlasOtherKey 未命中任何主题时的兜底分组。
const atlasOtherKey = "other"

// atlasTopicDefs 返回主题定义（含兜底的「其他」），顺序与前端切换栏一致。
func atlasTopicDefs() []atlasTopicDef {
	defs := make([]atlasTopicDef, 0, len(atlasTopics)+1)
	defs = append(defs, atlasTopics...)
	defs = append(defs, atlasTopicDef{
		Key: atlasOtherKey, Label: "其他",
		Description: "暂未归入上述主题的项目，多为工具、库与专业领域应用",
	})
	return defs
}

// classifyAtlasTopic 给单个仓库归主题。标签优先，描述关键词兜底。
func classifyAtlasTopic(repo string, tags []string, descriptionZh string, description string) string {
	lowerTags := make(map[string]bool, len(tags))
	for _, tag := range tags {
		lowerTags[strings.ToLower(strings.TrimSpace(tag))] = true
	}
	for _, def := range atlasTopics {
		for _, tag := range def.Tags {
			if lowerTags[tag] {
				return def.Key
			}
		}
	}

	text := strings.ToLower(strings.Join([]string{repo, description, descriptionZh}, " "))
	for _, def := range atlasTopics {
		for _, kw := range def.Keywords {
			if strings.Contains(text, kw) {
				return def.Key
			}
		}
	}
	return atlasOtherKey
}

// atlasDateKey 把 SQLite DATE 列扫出的字符串统一成 YYYY-MM-DD。
// modernc 驱动在直接扫列时可能给出 RFC3339，而 MAX/MIN 聚合又给纯日期，
// 不归一化会让前端 tooltip 冒出 "2026-09-23T00:00:00Z"。
func atlasDateKey(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if t := parseDateValue(raw); !t.IsZero() {
		return t.Format("2006-01-02")
	}
	return raw
}

// atlasAccumulator 聚合同一个仓库在全部榜单/快照中的记录。
type atlasAccumulator struct {
	repo        AtlasRepo
	seenSources map[string]bool
	seenTags    map[string]bool
	latestDate  string
	firstDate   string
	maxStars    int64
	hasDesc     bool
	hasLang     bool
	hasURL      bool
}

// Atlas 返回跨全部榜单、全部快照去重后的仓库全集与主题分组。
//
// 每个仓库取最近一次快照的星数/语言/描述作为展示值；标签与来源榜单取全部快照的并集；
// 中文解读来自 repo_profiles（唯一真相源）。
func (s *Service) Atlas() (*Atlas, error) {
	conn := s.trendDBConn()
	if conn == nil {
		return nil, fmt.Errorf("工作台库连接不可用（未注入或未打开）")
	}

	rows, err := conn.Query(`
		SELECT source, snapshot_date, rank, repo, repo_url, stars, language, description, tags
		FROM snapshots`)
	if err != nil {
		return nil, fmt.Errorf("查询全部仓库失败: %w", err)
	}
	defer rows.Close()

	accs := make(map[string]*atlasAccumulator)
	for rows.Next() {
		var source, date, repo, repoURL string
		var rank int
		var stars sql.NullInt64
		var language, description, tagsRaw sql.NullString
		if err := rows.Scan(&source, &date, &rank, &repo, &repoURL, &stars, &language, &description, &tagsRaw); err != nil {
			return nil, fmt.Errorf("读取仓库快照失败: %w", err)
		}
		date = atlasDateKey(date)
		key := strings.ToLower(strings.TrimSpace(repo))
		if key == "" {
			continue
		}
		acc := accs[key]
		if acc == nil {
			acc = &atlasAccumulator{
				repo: AtlasRepo{
					Repo:        repo,
					Tags:        []string{},
					Sources:     []string{},
					BestRank:    rank,
					TimesListed: 0,
				},
				seenSources: make(map[string]bool),
				seenTags:    make(map[string]bool),
				firstDate:   date,
			}
			accs[key] = acc
		}

		acc.repo.TimesListed++
		acc.seenSources[source] = true
		if rank > 0 && (acc.repo.BestRank == 0 || rank < acc.repo.BestRank) {
			acc.repo.BestRank = rank
		}
		if stars.Valid && stars.Int64 > acc.maxStars {
			acc.maxStars = stars.Int64
		}
		if date < acc.firstDate || acc.firstDate == "" {
			acc.firstDate = date
		}
		// 最近一次快照作为展示值；同日多榜时按 stars 取更大的一条，信息更完整。
		if date > acc.latestDate || (date == acc.latestDate && stars.Valid && stars.Int64 > acc.repo.Stars) {
			acc.latestDate = date
			acc.repo.LastSeenAt = date
			if stars.Valid {
				acc.repo.Stars = stars.Int64
			}
			if language.Valid && strings.TrimSpace(language.String) != "" {
				acc.repo.Language = strings.TrimSpace(language.String)
				acc.hasLang = true
			}
			if description.Valid && strings.TrimSpace(description.String) != "" {
				acc.repo.Description = strings.TrimSpace(description.String)
				acc.hasDesc = true
			}
			if strings.TrimSpace(repoURL) != "" {
				acc.repo.RepoURL = strings.TrimSpace(repoURL)
				acc.hasURL = true
			}
		} else {
			// 最近一条为空时，用历史上有值的字段补齐。
			if !acc.hasDesc && description.Valid && strings.TrimSpace(description.String) != "" {
				acc.repo.Description = strings.TrimSpace(description.String)
				acc.hasDesc = true
			}
			if !acc.hasLang && language.Valid && strings.TrimSpace(language.String) != "" {
				acc.repo.Language = strings.TrimSpace(language.String)
				acc.hasLang = true
			}
			if !acc.hasURL && strings.TrimSpace(repoURL) != "" {
				acc.repo.RepoURL = strings.TrimSpace(repoURL)
				acc.hasURL = true
			}
		}

		if tagsRaw.Valid && strings.TrimSpace(tagsRaw.String) != "" {
			var tags []string
			if err := json.Unmarshal([]byte(tagsRaw.String), &tags); err == nil {
				for _, tag := range tags {
					tag = strings.TrimSpace(tag)
					if tag != "" && !acc.seenTags[strings.ToLower(tag)] {
						acc.seenTags[strings.ToLower(tag)] = true
						acc.repo.Tags = append(acc.repo.Tags, tag)
					}
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历仓库快照失败: %w", err)
	}

	// 中文解读从 repo_profiles 补齐（唯一真相源）。
	profileRows, err := conn.Query(`SELECT repo, COALESCE(description_zh, ''), COALESCE(problem_solved_zh, '') FROM repo_profiles`)
	if err != nil {
		return nil, fmt.Errorf("查询仓库中文解读失败: %w", err)
	}
	defer profileRows.Close()
	for profileRows.Next() {
		var repo, descZh, problemZh string
		if err := profileRows.Scan(&repo, &descZh, &problemZh); err != nil {
			return nil, fmt.Errorf("读取仓库中文解读失败: %w", err)
		}
		acc := accs[strings.ToLower(strings.TrimSpace(repo))]
		if acc == nil {
			continue
		}
		acc.repo.DescriptionZh = descZh
		// 「解决了什么」并入解读文本，用 '；' 分隔，前端可直接展示整段。
		if problemZh != "" && descZh != "" {
			acc.repo.DescriptionZh += "；" + problemZh
		} else if problemZh != "" {
			acc.repo.DescriptionZh = problemZh
		}
	}
	if err := profileRows.Err(); err != nil {
		return nil, fmt.Errorf("遍历仓库中文解读失败: %w", err)
	}

	topics := atlasTopicDefs()
	counts := make(map[string]int, len(topics))
	atlas := &Atlas{
		GeneratedAt: timeNowText(),
		Topics:      make([]AtlasTopic, 0, len(topics)),
		Repos:       make([]AtlasRepo, 0, len(accs)),
	}
	for _, def := range topics {
		atlas.Topics = append(atlas.Topics, AtlasTopic{
			Key: def.Key, Label: def.Label, Description: def.Description,
		})
		counts[def.Key] = 0
	}

	for _, acc := range accs {
		if acc.repo.Stars == 0 && acc.maxStars > 0 {
			acc.repo.Stars = acc.maxStars
		}
		acc.repo.FirstSeenAt = acc.firstDate
		acc.repo.Topic = classifyAtlasTopic(acc.repo.Repo, acc.repo.Tags, acc.repo.DescriptionZh, acc.repo.Description)
		counts[acc.repo.Topic]++
		acc.repo.Sources = sortAtlasSources(acc.seenSources)
		sort.Strings(acc.repo.Tags)
		atlas.Repos = append(atlas.Repos, acc.repo)
	}
	for i := range atlas.Topics {
		atlas.Topics[i].Count = counts[atlas.Topics[i].Key]
	}
	atlas.Total = len(atlas.Repos)
	sort.Slice(atlas.Repos, func(i, j int) bool {
		if atlas.Repos[i].Stars != atlas.Repos[j].Stars {
			return atlas.Repos[i].Stars > atlas.Repos[j].Stars
		}
		return strings.ToLower(atlas.Repos[i].Repo) < strings.ToLower(atlas.Repos[j].Repo)
	})

	var latest sql.NullString
	if err := conn.QueryRow(`SELECT MAX(snapshot_date) FROM snapshots`).Scan(&latest); err == nil && latest.Valid {
		atlas.LatestDate = atlasDateKey(latest.String)
	}
	return atlas, nil
}

// sortAtlasSources 按固定榜单顺序排列来源标签，未登记的排在最后。
func sortAtlasSources(seen map[string]bool) []string {
	sources := make([]string, 0, len(seen))
	for src := range seen {
		sources = append(sources, src)
	}
	order := make(map[string]int, len(sourceOrder))
	for i, src := range sourceOrder {
		order[src] = i
	}
	sort.Slice(sources, func(i, j int) bool {
		oi, oki := order[sources[i]]
		oj, okj := order[sources[j]]
		if !oki && !okj {
			return sources[i] < sources[j]
		}
		if !oki {
			return false
		}
		if !okj {
			return true
		}
		return oi < oj
	})
	return sources
}

// detailFromDB 从工作台库全表重建某个仓库的跨榜详情。
//
// Detail() 默认只查内存快照（各榜最新一天），历史快照里出现过、当前不在榜的
// 仓库会漏掉；仓库星图展示的正是这类仓库，所以必须有这条全表兜底路径。
func (s *Service) detailFromDB(repo string) (*RepoDetail, error) {
	conn := s.trendDBConn()
	if conn == nil {
		return nil, fmt.Errorf("工作台库连接不可用（未注入或未打开）")
	}
	rows, err := conn.Query(`
		SELECT source, snapshot_date, rank, repo, repo_url, stars, stars_gained, language, description, tags
		FROM snapshots WHERE LOWER(repo) = LOWER(?) ORDER BY snapshot_date DESC`, repo)
	if err != nil {
		return nil, fmt.Errorf("查询仓库跨榜详情失败: %w", err)
	}
	defer rows.Close()

	type recordAgg struct {
		date  string
		rank  int
		stars int64
		gain  int64
		count int
	}
	records := make(map[string]*recordAgg)
	var detail *RepoDetail
	seenTags := make(map[string]bool)

	for rows.Next() {
		var source, date, canonicalRepo, repoURL string
		var rank int
		var stars, gained sql.NullInt64
		var language, description, tagsRaw sql.NullString
		if err := rows.Scan(&source, &date, &rank, &canonicalRepo, &repoURL, &stars, &gained, &language, &description, &tagsRaw); err != nil {
			return nil, fmt.Errorf("读取仓库跨榜详情失败: %w", err)
		}
		date = atlasDateKey(date)
		if detail == nil {
			detail = &RepoDetail{
				Repo:    canonicalRepo,
				RepoURL: repoURL,
				Tags:    []string{},
				Records: []RepoRecord{},
			}
		}
		rec := records[source]
		if rec == nil {
			rec = &recordAgg{}
			records[source] = rec
		}
		rec.count++
		// 每个榜单取该仓库最近一条快照作为该榜的代表记录。
		if date >= rec.date {
			rec.date = date
			rec.rank = rank
			if stars.Valid {
				rec.stars = stars.Int64
			}
			if gained.Valid {
				rec.gain = gained.Int64
			}
		}
		if detail.RepoURL == "" && repoURL != "" {
			detail.RepoURL = repoURL
		}
		if detail.Language == "" && language.Valid {
			detail.Language = strings.TrimSpace(language.String)
		}
		if detail.Description == "" && description.Valid {
			detail.Description = strings.TrimSpace(description.String)
		}
		if tagsRaw.Valid && tagsRaw.String != "" {
			var tags []string
			if err := json.Unmarshal([]byte(tagsRaw.String), &tags); err == nil {
				for _, tag := range tags {
					key := strings.ToLower(strings.TrimSpace(tag))
					if key != "" && !seenTags[key] {
						seenTags[key] = true
						detail.Tags = append(detail.Tags, strings.TrimSpace(tag))
					}
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历仓库跨榜详情失败: %w", err)
	}
	if detail == nil {
		return nil, nil
	}

	order := make(map[string]int, len(sourceOrder))
	for i, src := range sourceOrder {
		order[src] = i
	}
	sources := make([]string, 0, len(records))
	for src := range records {
		sources = append(sources, src)
	}
	sort.Slice(sources, func(i, j int) bool {
		oi, oki := order[sources[i]]
		oj, okj := order[sources[j]]
		if !oki && !okj {
			return sources[i] < sources[j]
		}
		if !oki {
			return false
		}
		if !okj {
			return true
		}
		return oi < oj
	})
	for _, src := range sources {
		rec := records[src]
		label := src
		if meta, ok := sourceMeta[src]; ok {
			label = meta.Label
		}
		detail.Records = append(detail.Records, RepoRecord{
			Source:      src,
			Label:       label,
			Rank:        rec.rank,
			Stars:       rec.stars,
			StarsGained: rec.gain,
			TimesListed: rec.count,
			LastSeenAt:  rec.date,
		})
	}
	sort.Strings(detail.Tags)

	if zh, ok := s.profileZH(detail.Repo); ok {
		detail.DescriptionZh = zh.DescriptionZh
		detail.ProblemSolvedZh = zh.ProblemSolvedZh
	}
	return detail, nil
}

// timeNowText 返回与 Meta.RefreshAt 一致的本地时间文本。
func timeNowText() string {
	return time.Now().Format("2006-01-02 15:04:05")
}
