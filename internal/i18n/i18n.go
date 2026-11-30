package i18n

import (
	_ "embed"
	"encoding/json"
	"html"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

//go:embed locales/zh-CN.json
var localeBytes []byte

type localeFile struct {
	Template map[string]string `json:"template"`
	Dynamic  map[string]string `json:"dynamic"`
}

type compiledPattern struct {
	re   *regexp.Regexp
	repl string
}

var (
	textDict        map[string]string
	dynamicPatterns []compiledPattern
	tagNameRe       = regexp.MustCompile(`^</?\s*([a-zA-Z0-9]+)`)
	attrRe          = regexp.MustCompile(`(?i)(\s(?:placeholder|title|aria-label|alt)\s*=\s*")([^"]*)(")`)
	htmlLangRe      = regexp.MustCompile(`(?i)\slang\s*=\s*"[^"]*"`)
)

func init() {
	var f localeFile
	if err := json.Unmarshal(localeBytes, &f); err != nil {
		panic("i18n: invalid locale data: " + err.Error())
	}
	textDict = make(map[string]string, len(f.Template)+len(f.Dynamic))
	for k, v := range f.Template {
		textDict[k] = v
	}
	for k, v := range f.Dynamic {
		textDict[k] = v
	}
	dynamicPatterns = compilePatterns(f.Dynamic)
}

// compilePatterns turns format strings such as "changed to %s" into regex patterns,
// so messages composed with fmt.Sprintf can still be localized.
func compilePatterns(m map[string]string) []compiledPattern {
	out := make([]compiledPattern, 0)
	for old, newValue := range m {
		if !strings.Contains(old, "%") {
			continue
		}
		quoted := regexp.QuoteMeta(old)
		quoted = strings.ReplaceAll(quoted, "%s", "(.+?)")
		quoted = strings.ReplaceAll(quoted, "%d", `(\d+)`)
		quoted = strings.ReplaceAll(quoted, "%v", "(.+?)")
		re, err := regexp.Compile("^" + quoted + "$")
		if err != nil {
			continue
		}
		repl := newValue
		repl = strings.ReplaceAll(repl, "%s", "$1")
		repl = strings.ReplaceAll(repl, "%d", "$1")
		repl = strings.ReplaceAll(repl, "%v", "$1")
		out = append(out, compiledPattern{re: re, repl: repl})
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i].re.String()) > len(out[j].re.String()) })
	out = append(out,
		compiledPattern{regexp.MustCompile(`^(\d+) seconds$`), `$1 秒`},
		compiledPattern{regexp.MustCompile(`^0 hrs (\d+) mins$`), `$1 分钟`},
		compiledPattern{regexp.MustCompile(`^(\d+) hrs (\d+) mins$`), `$1 小时 $2 分钟`},
		compiledPattern{regexp.MustCompile(`^of (\d+)$`), `共 $1`},
		compiledPattern{regexp.MustCompile(`^(\d+) currently active users$`), `$1 名活跃用户`},
	)
	return out
}

func translateCore(core string) (string, bool) {
	if v, ok := textDict[core]; ok {
		return v, true
	}
	// The alerts template uses `capitalize`, so a dictionary entry written in
	// lower case can reach us with an upper-case first letter. Lower only the
	// first character, preserving proper nouns such as WakaTime/API/URL.
	if len(core) > 0 {
		firstLower := strings.ToLower(core[:1]) + core[1:]
		if v, ok := textDict[firstLower]; ok {
			return v, true
		}
	}
	if lower := strings.ToLower(core); lower != core {
		if v, ok := textDict[lower]; ok {
			return v, true
		}
	}
	for _, p := range dynamicPatterns {
		if p.re.MatchString(core) {
			return p.re.ReplaceAllString(core, p.repl), true
		}
	}
	return "", false
}

func preserveSpace(original, translated string) string {
	left := original[:len(original)-len(strings.TrimLeftFunc(original, unicode.IsSpace))]
	right := original[len(strings.TrimRightFunc(original, unicode.IsSpace)):]
	return left + translated + right
}

func normalizeSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func translateText(text string) string {
	core := normalizeSpace(html.UnescapeString(text))
	if core == "" {
		return text
	}
	if v, ok := translateCore(core); ok {
		return preserveSpace(text, v)
	}
	return text
}

func translateAttrValue(value string) string {
	core := normalizeSpace(html.UnescapeString(value))
	if core == "" {
		return value
	}
	if v, ok := translateCore(core); ok {
		return html.EscapeString(v)
	}
	return value
}

func rewriteTag(tag string) string {
	lower := strings.ToLower(tag)
	if strings.HasPrefix(lower, "<html") && htmlLangRe.MatchString(tag) {
		tag = htmlLangRe.ReplaceAllString(tag, ` lang="zh-CN"`)
	}
	return attrRe.ReplaceAllStringFunc(tag, func(m string) string {
		parts := attrRe.FindStringSubmatch(m)
		if len(parts) != 4 {
			return m
		}
		return parts[1] + translateAttrValue(parts[2]) + parts[3]
	})
}

func findTagEnd(s string, start int) int {
	var quote byte
	for i := start + 1; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == '>' {
			return i
		}
	}
	return -1
}

func indexFold(s, sub string) int {
	return strings.Index(strings.ToLower(s), strings.ToLower(sub))
}

// TranslateHTML localizes rendered HTML/SVG. Static template text is looked up by
// its English source string; user data is left alone unless it exactly matches a
// known UI string. The function is deliberately byte-preserving outside translated
// text nodes and selected attributes.
func TranslateHTML(src []byte) []byte {
	return []byte(TranslateHTMLString(string(src)))
}

func TranslateHTMLString(src string) string {
	var out strings.Builder
	i := 0
	rawTag := ""
	skipDepth := 0
	for i < len(src) {
		if rawTag != "" {
			idx := indexFold(src[i:], "</"+rawTag)
			if idx < 0 {
				out.WriteString(src[i:])
				break
			}
			out.WriteString(src[i : i+idx])
			i += idx
			rawTag = ""
			continue
		}
		if strings.HasPrefix(src[i:], "<!--") {
			idx := strings.Index(src[i+4:], "-->")
			if idx < 0 {
				out.WriteString(src[i:])
				break
			}
			end := i + 4 + idx + 3
			out.WriteString(src[i:end])
			i = end
			continue
		}
		if src[i] == '<' {
			end := findTagEnd(src, i)
			if end < 0 {
				out.WriteString(src[i:])
				break
			}
			tag := src[i : end+1]
			out.WriteString(rewriteTag(tag))
			lower := strings.ToLower(tag)
			name := ""
			if m := tagNameRe.FindStringSubmatch(lower); len(m) == 2 {
				name = m[1]
			}
			if name == "script" || name == "style" {
				if !strings.HasPrefix(lower, "</") {
					rawTag = name
				}
			} else if name == "pre" || name == "code" {
				if strings.HasPrefix(lower, "</") {
					if skipDepth > 0 {
						skipDepth--
					}
				} else if !strings.HasSuffix(lower, "/>") {
					skipDepth++
				}
			}
			i = end + 1
			continue
		}
		next := i
		for next < len(src) && src[next] != '<' {
			next++
		}
		text := src[i:next]
		if skipDepth > 0 {
			out.WriteString(text)
		} else {
			out.WriteString(translateText(text))
		}
		i = next
	}
	return out.String()
}

// TranslateString localizes an already-composed string, e.g. a mail subject.
func TranslateString(s string) string {
	core := normalizeSpace(html.UnescapeString(s))
	if v, ok := translateCore(core); ok {
		return preserveSpace(s, v)
	}
	return s
}
