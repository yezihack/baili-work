package note

import (
	"encoding/json"
	"fmt"
	"strings"
)

// jsonTags 解析 tags 列的 JSON 字符串数组。空串 / NULL / 非 JSON 一律按空标签处理。
func jsonTags(raw string, dst *[]string) error {
	raw = strings.TrimSpace(raw)
	out := make([]string, 0)
	if raw == "" || raw == "null" {
		*dst = out
		return nil
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return err
	}
	if out == nil {
		out = make([]string, 0)
	}
	*dst = out
	return nil
}

// parseTags 解析前端传来的 JSON 数组字符串，并做去空白、去重（大小写敏感）。
func parseTags(raw string) ([]string, error) {
	var in []string
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return []string{}, nil
	}
	if err := json.Unmarshal([]byte(trimmed), &in); err != nil {
		return nil, fmt.Errorf("标签必须是 JSON 字符串数组: %w", err)
	}
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, t := range in {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out, nil
}

// mustJSONTags 把标签序列化为 JSON 字符串；parseTags 已保证合法，失败仅返回 []。
func mustJSONTags(tags []string) []byte {
	b, err := json.Marshal(tags)
	if err != nil {
		return []byte("[]")
	}
	return b
}
