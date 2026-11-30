package i18n

import (
	"strings"
	"testing"
)

func TestTranslateHTMLTextAttributesAndScripts(t *testing.T) {
	in := `<html lang="en"><head><title>Settings</title></head><body>` +
		`<input placeholder="Settings">` +
		`<p>Missing parameters</p>` +
		`<script>const x = "Settings";</script>` +
		`</body></html>`
	out := TranslateHTMLString(in)
	for _, want := range []string{`lang="zh-CN"`, `placeholder="设置"`, `>设置<`, `>缺少参数<`} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in output: %s", want, out)
		}
	}
	if !strings.Contains(out, `const x = "Settings";`) {
		t.Fatalf("script contents must not be translated: %s", out)
	}
}

func TestTranslateHTMLDynamicMessagePattern(t *testing.T) {
	out := TranslateHTMLString(`<div>Successfully changed your username to tester, please log back in.</div>`)
	if !strings.Contains(out, "已成功将您的用户名更改为 tester，请重新登录。") {
		t.Fatalf("dynamic message not translated: %s", out)
	}
}

func TestTranslateCapitalizedMessage(t *testing.T) {
	out := TranslateHTMLString(`<div>Password was updated successfully</div>`)
	if !strings.Contains(out, "密码已成功更新") {
		t.Fatalf("capitalized message not translated: %s", out)
	}
}

func TestTranslateCapitalizedProperNounMessage(t *testing.T) {
	out := TranslateHTMLString(`<div>Failed to connect to WakaTime, API key or endpoint URL invalid?</div>`)
	if !strings.Contains(out, "连接 WakaTime 失败，API 密钥或端点 URL 无效？") {
		t.Fatalf("proper-noun message not translated: %s", out)
	}
}

func TestTranslateString(t *testing.T) {
	if got := TranslateString("Missing parameters"); got != "缺少参数" {
		t.Fatalf("TranslateString = %q", got)
	}
}
