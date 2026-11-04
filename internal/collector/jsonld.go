package collector

import (
	"encoding/json"
	"regexp"
	"strings"
)

// jsonldRe 匹配页面中的 JSON-LD 脚本块。
var jsonldRe = regexp.MustCompile(`(?s)<script[^>]*type="application/ld\+json"[^>]*>(.*?)</script>`)

// JSONLDItem JSON-LD ItemList 中的一个条目（字段有缺失，是兜底数据源）。
type JSONLDItem struct {
	// Position 名次（从 1 开始）。
	Position int
	// Name 仓库全名（owner/name）。
	Name string
	// URL 仓库地址。
	URL string
	// Description 英文描述。
	Description string
	// Language 主要语言。
	Language string
	// CreatedAt 仓库创建时间。
	CreatedAt string
	// Keywords 标签列表。
	Keywords []string
}

// ExtractJSONLD 提取页面中的 JSON-LD ItemList 作为兜底数据源。
//
// 解析失败或类型不是 ItemList 时返回空切片（调用方据此走「无数据」错误路径）。
func ExtractJSONLD(html string) []JSONLDItem {
	m := jsonldRe.FindStringSubmatch(html)
	if len(m) < 2 {
		return nil
	}
	var ld struct {
		Type         string `json:"@type"`
		ItemListElem []struct {
			Position any `json:"position"`
			Item     struct {
				Name            string          `json:"name"`
				CodeRepository  string          `json:"codeRepository"`
				URL             string          `json:"url"`
				Description     string          `json:"description"`
				ProgrammingLang string          `json:"programmingLanguage"`
				DateCreated     string          `json:"dateCreated"`
				Keywords        json.RawMessage `json:"keywords"`
			} `json:"item"`
		} `json:"itemListElement"`
	}
	if err := json.Unmarshal([]byte(m[1]), &ld); err != nil {
		return nil
	}
	if !strings.EqualFold(ld.Type, "ItemList") {
		return nil
	}
	out := make([]JSONLDItem, 0, len(ld.ItemListElem))
	for _, el := range ld.ItemListElem {
		it := el.Item
		url := it.CodeRepository
		if url == "" {
			url = it.URL
		}
		out = append(out, JSONLDItem{
			Position:    toInt(el.Position),
			Name:        it.Name,
			URL:         url,
			Description: it.Description,
			Language:    it.ProgrammingLang,
			CreatedAt:   it.DateCreated,
			Keywords:    parseKeywords(it.Keywords),
		})
	}
	return out
}

// parseKeywords 解析 JSON-LD 的 keywords 字段：可能是数组，也可能是逗号分隔字符串。
func parseKeywords(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var arr []string
	if err := json.Unmarshal(raw, &arr); err == nil {
		return arr
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		if s == "" {
			return nil
		}
		parts := strings.Split(s, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	}
	return nil
}
