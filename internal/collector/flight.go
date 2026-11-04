package collector

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// flightPushRe 匹配 Next.js Flight 载荷片段 self.__next_f.push([1,"..."])。
//
// 载荷内容是 JS 字符串字面量，内部含转义引号，故用非贪婪匹配到 `"])` 为止；
// 这与 Python 版 re.findall(r'self\.__next_f\.push\(\[1,"(.*?)"\]\)', html, re.S) 一致。
var flightPushRe = regexp.MustCompile(`(?s)self\.__next_f\.push\(\[1,"(.*?)"\]\)`)

// DecodeFlight 拼接页面中的所有 Flight 载荷片段并还原转义。
//
// Next.js 把数据以 `self.__next_f.push([1,"<转义后的字符串>"])` 的形式分片下发，
// 需要按出现顺序拼接后再按 JS 字符串字面量规则反转义。
//
// Python 版的做法是 unicode_escape + latin-1/utf-8 往返，那套技巧在 Go 里
// 没有直接对应物（Go 的 strconv.Unquote 不接受 JS 的 \x/\u 变体组合），
// 故这里显式实现 JS 字符串字面量的反转义规则。
func DecodeFlight(html string) string {
	matches := flightPushRe.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, m := range matches {
		sb.WriteString(unescapeJSLiteral(m[1]))
	}
	return sb.String()
}

// unescapeJSLiteral 还原 JS 字符串字面量中的转义序列。
//
// 支持：\\ \" \' \n \r \t \b \f \v \0 \xHH \uHHHH \u{...}，
// 以及行尾续行（反斜杠紧跟换行）。其余转义（如 \/ \.）按 JS 规范
// 视为「转义该字符本身」，即去掉反斜杠保留字符。
func unescapeJSLiteral(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\\' {
			sb.WriteByte(c)
			continue
		}
		// 末尾的孤立反斜杠，原样保留。
		if i+1 >= len(s) {
			sb.WriteByte(c)
			break
		}
		i++
		switch e := s[i]; e {
		case 'n':
			sb.WriteByte('\n')
		case 'r':
			sb.WriteByte('\r')
		case 't':
			sb.WriteByte('\t')
		case 'b':
			sb.WriteByte('\b')
		case 'f':
			sb.WriteByte('\f')
		case 'v':
			sb.WriteByte('\v')
		case '0':
			sb.WriteByte(0)
		case '\n':
			// 行尾续行：整个「反斜杠+换行」被移除。
		case 'x':
			if v, ok := parseHex(s[i+1:], 2); ok {
				sb.WriteByte(byte(v))
				i += 2
			} else {
				sb.WriteByte('x')
			}
		case 'u':
			if i+1 < len(s) && s[i+1] == '{' {
				// \u{1F600} 形式：花括号内是 1~6 位十六进制。
				if end := strings.IndexByte(s[i+2:], '}'); end > 0 {
					if v, ok := parseHexUpTo(s[i+2:i+2+end], 6); ok {
						sb.WriteRune(rune(v))
						i += 2 + end
						break
					}
				}
				sb.WriteByte('u')
				break
			}
			// \uHHHH 形式（含代理对）
			if v, ok := parseHex(s[i+1:], 4); ok {
				r := rune(v)
				i += 4
				// 高代理项：尝试拼接紧随其后的低代理项
				if r >= 0xD800 && r <= 0xDBFF && i+6 < len(s) && s[i+1] == '\\' && s[i+2] == 'u' {
					if lo, ok2 := parseHex(s[i+3:], 4); ok2 && lo >= 0xDC00 && lo <= 0xDFFF {
						sb.WriteRune(((r - 0xD800) << 10) + (rune(lo) - 0xDC00) + 0x10000)
						i += 6
						break
					}
				}
				sb.WriteRune(r)
				break
			}
			sb.WriteByte('u')
		default:
			// \" \' \\ \/ 等：转义该字符本身。
			sb.WriteByte(e)
		}
	}
	return sb.String()
}

// parseHex 解析恰好 maxDigits 个十六进制字符，返回数值与是否成功。
func parseHex(s string, maxDigits int) (int, bool) {
	if len(s) < maxDigits {
		return 0, false
	}
	return parseHexUpTo(s[:maxDigits], maxDigits)
}

// parseHexUpTo 解析最多 maxDigits 个十六进制字符（至少 1 位），返回数值与是否成功。
//
// 用于 \u{...} 形式——其位数不固定（1~6 位）。
func parseHexUpTo(s string, maxDigits int) (int, bool) {
	if len(s) == 0 || len(s) > maxDigits {
		return 0, false
	}
	v := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			v = v*16 + int(c-'0')
		case c >= 'a' && c <= 'f':
			v = v*16 + int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v = v*16 + int(c-'A') + 10
		default:
			return 0, false
		}
	}
	return v, true
}

// ExtractJSONArray 从 Flight 载荷中提取 `"key": [ ... ]` 数组。
//
// 定位到 key 后按括号深度扫描，字符串内的括号不计入深度，
// 因此数组元素里含嵌套数组/对象也能正确截断。移植自
// Python 的 _extract_json_array（其字符串/转义状态机逐字对应）。
func ExtractJSONArray(blob, key string) ([]map[string]any, error) {
	marker := `"` + key + `":[`
	idx := strings.Index(blob, marker)
	if idx < 0 {
		return nil, fmt.Errorf("载荷中未找到 key %q", key)
	}
	start := idx + len(marker) - 1 // 指向 '['

	depth := 0
	inStr := false
	esc := false
	for i := start; i < len(blob); i++ {
		c := blob[i]
		if inStr {
			switch {
			case esc:
				esc = false
			case c == '\\':
				esc = true
			case c == '"':
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				var out []map[string]any
				if err := json.Unmarshal([]byte(blob[start:i+1]), &out); err != nil {
					return nil, fmt.Errorf("解析 key %q 的数组失败: %w", key, err)
				}
				return out, nil
			}
		}
	}
	return nil, fmt.Errorf("key %q 的数组未闭合", key)
}
