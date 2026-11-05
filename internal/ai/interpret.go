package ai

import (
	"context"
	"fmt"
	"strings"
)

// Interpretation 单个仓库的中文解读。
type Interpretation struct {
	// Text 模型原始输出（前端弹窗展示全文）。
	Text string
	// DescriptionZh 一两句话说明它是什么、主要用途。
	DescriptionZh string
	// ProblemSolvedZh 一句话说明它解决了什么实际问题。
	ProblemSolvedZh string
}

// InterpretRepo 为单个仓库生成中文解读。
//
// 提示词、system 角色与输出解析规则都封装在这里，单条解读（前端「AI 解读」按钮）
// 与批量补全（app.FillPendingInterpretations）共用同一套实现，
// 保证两条路径产出的内容风格一致。
//
// stars 为 0 时不写入提示词（避免出现「Star 数：0」这种无意义信息）。
func InterpretRepo(ctx context.Context, client Client, repo, language, description string, stars int64) (Interpretation, error) {
	prompt := BuildInterpretPrompt(repo, language, description, stars)
	text, err := client.Chat(ctx, []Message{
		{
			Role:    "system",
			Content: interpretSystemPrompt,
		},
		{
			Role:    "user",
			Content: prompt,
		},
	})
	if err != nil {
		return Interpretation{}, fmt.Errorf("生成 %s 的解读失败: %w", repo, err)
	}
	// 双保险：即使换了自定义 Client 实现，也不能把空解读当成成功写入缓存。
	if strings.TrimSpace(text) == "" {
		return Interpretation{}, fmt.Errorf("生成 %s 的解读失败: 模型返回内容为空", repo)
	}
	descZh, problemZh := ParseInterpretText(text)
	return Interpretation{
		Text:            text,
		DescriptionZh:   descZh,
		ProblemSolvedZh: problemZh,
	}, nil
}

// interpretSystemPrompt 解读任务使用的 system 角色提示词。
const interpretSystemPrompt = "你是一个简洁专业的开源项目解说员，擅长用通俗中文解释技术项目。"

// BuildInterpretPrompt 构造「AI 解读」仓库的提示词。
//
// 要求模型严格按两行输出（介绍/解决了），便于程序解析。
func BuildInterpretPrompt(repo, language, description string, stars int64) string {
	var sb strings.Builder
	sb.WriteString("你是一个经验丰富的开发者，请用简体中文介绍下面这个 GitHub 开源仓库。\n\n")
	sb.WriteString("要求：\n")
	sb.WriteString("严格按以下两行格式输出，不要 Markdown 标题、不要多余内容，总长度控制在 120 字以内：\n")
	sb.WriteString("介绍：<一两句话说明它是什么、主要用途>\n")
	sb.WriteString("解决了：<一句话说明它解决了什么实际问题，比官方描述更接地气>\n\n")
	sb.WriteString("仓库信息：\n")
	fmt.Fprintf(&sb, "- 仓库：%s\n", repo)
	if language != "" {
		fmt.Fprintf(&sb, "- 主要语言：%s\n", language)
	}
	if stars > 0 {
		fmt.Fprintf(&sb, "- Star 数：%d\n", stars)
	}
	if description != "" {
		fmt.Fprintf(&sb, "- 官方描述：%s\n", description)
	}
	return sb.String()
}

// ParseInterpretText 从模型输出里解析「介绍：…」「解决了：…」两行。
//
// 解析失败时整体作为 DescriptionZh 返回，保证信息不丢。
func ParseInterpretText(text string) (descZh, problemZh string) {
	normalize := func(v, prefix string) string {
		v = strings.TrimSpace(strings.TrimPrefix(v, prefix))
		v = strings.TrimLeft(v, "：:")
		return strings.TrimSpace(v)
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "-*• ")
		switch {
		case strings.HasPrefix(line, "介绍"):
			if v := normalize(line, "介绍"); v != "" {
				descZh = v
			}
		case strings.HasPrefix(line, "解决了"):
			if v := normalize(line, "解决了"); v != "" {
				problemZh = v
			}
		}
	}
	if descZh == "" {
		descZh = strings.TrimSpace(text)
	}
	return descZh, problemZh
}
