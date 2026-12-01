package app

// 按仓库地址添加收藏的聚合入口。
//
// 与「从榜单点星标收藏」不同，手动输入的仓库可能从未上过任何榜单，
// 本地 snapshots 表查不到。本文件串起解析 → 本地命中 → GitHub 兜底 →
// 落库 → AI 解读的完整链路，并把每一步的结果回给前端做提示。

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/yezihack/baili-work/internal/favorites"
)

// AddFavoriteByRefResult 按地址添加收藏的结果。
type AddFavoriteByRefResult struct {
	// Repo 解析出的规范仓库名 owner/name。
	Repo string `json:"repo"`
	// RepoURL 仓库网页地址。
	RepoURL string `json:"repo_url"`
	// Source 命中榜单时为榜单标识，否则为 manual。
	Source string `json:"source"`
	// FromCache 元数据是否来自本地榜单快照。
	FromCache bool `json:"from_cache"`
	// MetaOK 是否拿到了描述/语言/星标等展示元数据（本地或 GitHub）。
	MetaOK bool `json:"meta_ok"`
	// InterpretOK 中文解读是否就绪（本地已有或本次生成成功）。
	InterpretOK bool `json:"interpret_ok"`
	// MetaNote 元数据抓取失败原因（不影响收藏成功，供前端提示）。
	MetaNote string `json:"meta_note"`
	// InterpretNote 解读生成失败原因（不影响收藏成功，供前端提示可稍后手动重试）。
	InterpretNote string `json:"interpret_note"`
	// Message 面向用户的一句话结果摘要。
	Message string `json:"message"`
}

// githubFetchTimeout 单次 GitHub API 抓取的超时。
const githubFetchTimeout = 8 * time.Second

// AddFavoriteByRef 按用户输入的仓库地址（URL 或 owner/name）添加收藏。
//
// 编排顺序：
//  1. 解析成规范 owner/name，非法输入直接报错；
//  2. 本地 trendshift 快照命中时复用描述/语言/星标/标签/解读（零网络）；
//  3. 本地未命中则抓 GitHub API 补展示字段；抓取失败不阻断收藏，仅记提示；
//  4. 写入收藏表（幂等）；
//  5. 本地无中文解读且已配置 AI 时自动生成——AI 失败同样不阻断收藏，
//     仅记提示，用户可稍后在收藏页手动点「AI 解读」重试。
//
// 返回值始终描述「每一步是否成功」，错误只在无法完成核心收藏（解析失败、
// 收藏库未就绪、写库失败）时返回。
func (a *App) AddFavoriteByRef(raw string) (AddFavoriteByRefResult, error) {
	repo, err := favorites.ParseRepoRef(raw)
	if err != nil {
		return AddFavoriteByRefResult{}, err
	}
	if a.fav == nil {
		return AddFavoriteByRefResult{}, fmt.Errorf("收藏库未就绪，收藏功能不可用（请检查 SQLite 库路径权限）")
	}

	input := favorites.Input{
		Repo:    repo,
		RepoURL: favorites.RepoWebURL(repo),
		Source:  "manual",
		Tags:    []string{},
	}
	res := AddFavoriteByRefResult{
		Repo:    repo,
		RepoURL: input.RepoURL,
		Source:  "manual",
	}

	// 2) 本地榜单快照优先。
	if a.ts != nil {
		if detail, e := a.ts.Detail(repo); e == nil && detail != nil {
			input.Description = detail.Description
			input.Language = detail.Language
			if len(detail.Tags) > 0 {
				input.Tags = detail.Tags
			}
			for _, rec := range detail.Records {
				if rec.Stars > input.Stars {
					input.Stars = rec.Stars
				}
			}
			if input.Stars > 0 || detail.Description != "" {
				if len(detail.Records) > 0 && detail.Records[0].Source != "" {
					input.Source = detail.Records[0].Source
				}
				res.Source = input.Source
				res.FromCache = true
				res.MetaOK = true
			}
			if detail.DescriptionZh != "" || detail.ProblemSolvedZh != "" {
				input.DescriptionZh = detail.DescriptionZh
				input.ProblemSolvedZh = detail.ProblemSolvedZh
			}
		}
		// 解读是独立真相源：快照没带时再直查 repo_profiles。
		if input.DescriptionZh == "" && input.ProblemSolvedZh == "" {
			if zh, ok := a.ts.Interpretation(repo); ok {
				input.DescriptionZh = zh.DescriptionZh
				input.ProblemSolvedZh = zh.ProblemSolvedZh
			}
		}
	}

	// 3) GitHub API 兜底元数据。
	if !res.MetaOK {
		ctx, cancel := context.WithTimeout(context.Background(), githubFetchTimeout)
		meta, e := favorites.FetchRepoMeta(ctx, nil, repo)
		cancel()
		if e == nil {
			input.Description = meta.Description
			input.Language = meta.Language
			input.Stars = meta.Stars
			input.Forks = meta.Forks
			if len(meta.Topics) > 0 {
				input.Tags = meta.Topics
			}
			if meta.HTMLURL != "" {
				input.RepoURL = meta.HTMLURL
				res.RepoURL = meta.HTMLURL
			}
			res.MetaOK = true
		} else {
			res.MetaNote = e.Error()
			a.log.Warn().Str("repo", repo).Err(e).Msg("按地址收藏时抓取 GitHub 元数据失败")
		}
	}

	// 4) 落库（幂等；重加同一仓库会更新快照但保留首次收藏时间）。
	if err := a.fav.Add(input); err != nil {
		a.log.Warn().Str("repo", repo).Err(err).Msg("按地址添加收藏失败")
		return res, fmt.Errorf("写入收藏失败：%w", err)
	}

	// 5) 中文解读：本地已有则直接标记；否则复用 AIInterpretRepo 自动生成（best-effort）。
	//    AIInterpretRepo 内部已完成 AI 可用性检查、写 repo_profiles、回填收藏空列，
	//    失败也不回滚收藏，正好符合这里「解读是增值、收藏是核心」的语义。
	if input.DescriptionZh != "" || input.ProblemSolvedZh != "" {
		res.InterpretOK = true
	} else if _, genErr := a.AIInterpretRepo(repo, input.Language, input.Description, input.Stars); genErr == nil {
		res.InterpretOK = true
	} else {
		res.InterpretNote = genErr.Error()
		a.log.Warn().Str("repo", repo).Err(genErr).Msg("按地址收藏时自动生成解读失败")
	}

	res.Message = buildAddFavoriteMessage(res)
	a.log.Info().Str("repo", res.Repo).Bool("cache", res.FromCache).
		Bool("meta", res.MetaOK).Bool("interpret", res.InterpretOK).Msg("已按地址收藏仓库")
	return res, nil
}

// buildAddFavoriteMessage 汇总各步骤结果，生成一句面向用户的提示。
func buildAddFavoriteMessage(res AddFavoriteByRefResult) string {
	var parts []string
	switch {
	case res.FromCache:
		parts = append(parts, "已从本地榜单补全信息")
	case res.MetaOK:
		parts = append(parts, "已从 GitHub 补全信息")
	case strings.TrimSpace(res.MetaNote) != "":
		parts = append(parts, "已保存地址（元数据获取失败，可稍后编辑备注补充）")
	default:
		parts = append(parts, "已保存地址")
	}
	switch {
	case res.InterpretOK:
		parts = append(parts, "中文解读已就绪")
	case strings.TrimSpace(res.InterpretNote) != "":
		parts = append(parts, "中文解读生成失败，可在卡片上手动重试")
	}
	return strings.Join(parts, "；")
}
