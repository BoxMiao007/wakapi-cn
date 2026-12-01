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

func TestTranslateCapitalizeLowercasesRest(t *testing.T) {
	cases := map[string]string{
		`<div>Import started. this will take several minutes. please check back later.</div>`: "导入已开始。这需要几分钟，请稍后查看。",
		`<div>Wakatime api key updated successfully</div>`:                                    "Wakatime API 密钥更新成功",
	}
	for in, want := range cases {
		if out := TranslateHTMLString(in); !strings.Contains(out, want) {
			t.Fatalf("message not translated: input=%s output=%s", in, out)
		}
	}
}

func TestTranslateAfterDateTime(t *testing.T) {
	out := TranslateHTMLString(`<span>after 2026-11-30 15:57</span>`)
	if !strings.Contains(out, "自 2026-11-30 15:57 起") {
		t.Fatalf("after datetime not translated: %s", out)
	}
}

func TestTranslateString(t *testing.T) {
	if got := TranslateString("Missing parameters"); got != "缺少参数" {
		t.Fatalf("TranslateString = %q", got)
	}
}

func TestTranslateDefaultImprintPlaceholder(t *testing.T) {
	out := TranslateHTMLString(`<p>no content here</p>`)
	if !strings.Contains(out, "暂无内容") {
		t.Fatalf("default imprint placeholder not translated: %s", out)
	}
}

func TestTranslateProjectTooltip(t *testing.T) {
	out := TranslateHTMLString(`<a title="Project 'demo' (12 heartbeats)">demo</a>`)
	if !strings.Contains(out, "（12 个心跳）") {
		t.Fatalf("project tooltip not translated: %s", out)
	}
	if strings.Contains(out, "heartbeats") {
		t.Fatalf("project tooltip still contains English: %s", out)
	}
}
