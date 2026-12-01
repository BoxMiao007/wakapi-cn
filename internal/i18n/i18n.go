package i18n

import (
	_ "embed"
	"encoding/json"
	"html"
	"regexp"
	"sort"
	"strconv"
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
	foldDict        map[string]string
	dynamicPatterns []compiledPattern
	tagNameRe       = regexp.MustCompile(`^</?\s*([a-zA-Z0-9]+)`)
	attrRe          = regexp.MustCompile(`(?i)(\s(?:placeholder|title|aria-label|alt)\s*=\s*")([^"]*)(")`)
	htmlLangRe      = regexp.MustCompile(`(?i)\slang\s*=\s*"[^"]*"`)
	placeholderRe   = regexp.MustCompile(`%[sdv]`)
)

func init() {
	var f localeFile
	if err := json.Unmarshal(localeBytes, &f); err != nil {
		panic("i18n: invalid locale data: " + err.Error())
	}
	textDict = make(map[string]string, len(f.Template)+len(f.Dynamic))
	foldDict = make(map[string]string, len(f.Template)+len(f.Dynamic))
	for k, v := range f.Template {
		textDict[k] = v
	}
	for k, v := range f.Dynamic {
		textDict[k] = v
	}
	for k, v := range textDict {
		foldDict[strings.ToLower(k)] = v
	}
	dynamicPatterns = compilePatterns(f.Dynamic)
}

// compilePatterns turns format strings such as "changed to %s" into regex patterns,
// so messages composed with fmt.Sprintf can still be localized.
func compilePatterns(m map[string]string) []compiledPattern {
	out := make([]compiledPattern, 0)
	for old, newValue := range m {
		oldMatches := placeholderRe.FindAllStringIndex(old, -1)
		if len(oldMatches) == 0 {
			continue
		}

		var pattern strings.Builder
		pattern.WriteString("^")
		groupsByKind := make(map[byte][]int)
		groupIndex := 0
		last := 0
		for _, match := range oldMatches {
			pattern.WriteString(regexp.QuoteMeta(old[last:match[0]]))
			groupIndex++
			kind := old[match[0]]
			if kind == 'd' {
				pattern.WriteString(`(\d+)`)
			} else {
				pattern.WriteString(`(.+?)`)
			}
			groupsByKind[kind] = append(groupsByKind[kind], groupIndex)
			last = match[1]
		}
		pattern.WriteString(regexp.QuoteMeta(old[last:]))
		pattern.WriteString("$")
		re, err := regexp.Compile(pattern.String())
		if err != nil {
			continue
		}

		// Map the nth %s/%d/%v in the translation to the nth occurrence of
		// the same placeholder type in the source, even if their order differs.
		var repl strings.Builder
		used := make(map[byte]int)
		last = 0
		for _, match := range placeholderRe.FindAllStringIndex(newValue, -1) {
			repl.WriteString(newValue[last:match[0]])
			kind := newValue[match[0]]
			groups := groupsByKind[kind]
			if len(groups) == 0 {
				repl.WriteString(newValue[match[0]:match[1]])
			} else {
				index := used[kind]
				used[kind]++
				if index >= len(groups) {
					index = len(groups) - 1
				}
				repl.WriteString("$" + strconv.Itoa(groups[index]))
			}
			last = match[1]
		}
		repl.WriteString(newValue[last:])
		out = append(out, compiledPattern{re: re, repl: repl.String()})
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i].re.String()) > len(out[j].re.String()) })
	out = append(out,
		compiledPattern{regexp.MustCompile(`^(\d+) seconds$`), `$1 秒`},
		compiledPattern{regexp.MustCompile(`^0 hrs (\d+) mins$`), `$1 分钟`},
		compiledPattern{regexp.MustCompile(`^(\d+) hrs (\d+) mins$`), `$1 小时 $2 分钟`},
		compiledPattern{regexp.MustCompile(`^of (\d+)$`), `共 $1`},
		compiledPattern{regexp.MustCompile(`^(\d+) currently active users$`), `$1 名活跃用户`},
		compiledPattern{regexp.MustCompile(`^after (\d{4}-\d{2}-\d{2}(?: \d{2}:\d{2})?)$`), `自 $1 起`},
	)
	return out
}

func translateCore(core string) (string, bool) {
	if v, ok := textDict[core]; ok {
		return v, true
	}
	// capitalize may change the first letter and lower-case the rest.
	if v, ok := foldDict[strings.ToLower(core)]; ok {
		return v, true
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
