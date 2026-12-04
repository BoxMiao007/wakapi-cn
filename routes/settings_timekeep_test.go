package routes

import (
	"bytes"
	"testing"

	conf "github.com/muety/wakapi/config"
	"github.com/muety/wakapi/internal/i18n"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/models/view"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func renderSettingsPage(t *testing.T, user *models.User, subUsers []*models.User) string {
	t.Helper()

	cfg := conf.Empty()
	cfg.Server.PublicUrl = "https://wakapi.example.com"
	conf.Set(cfg)
	Init()

	vm := &view.SettingsViewModel{
		SharedLoggedInViewModel: view.SharedLoggedInViewModel{
			SharedViewModel: view.NewSharedViewModel(cfg, nil),
			User:            user,
		},
		SubUsers: subUsers,
	}

	var buf bytes.Buffer
	require.NotNil(t, templates[conf.SettingsTemplate])
	require.NoError(t, templates[conf.SettingsTemplate].Execute(&buf, vm))
	return buf.String()
}

func TestSettingsPage_ShowsTimekeepIntegrationForConfiguredSubUser(t *testing.T) {
	user := &models.User{ID: "main-user", ApiKey: "main-key"}
	subUser := &models.User{
		ID:              "timekeep-sub-user",
		ParentID:        user.ID,
		Nickname:        "Timekeep",
		ApiKey:          "timekeep-sub-key",
		IntegrationMode: true,
	}

	html := renderSettingsPage(t, user, []*models.User{subUser})

	assert.Contains(t, html, `id="timekeep-integration"`)
	assert.Contains(t, html, "POST https://wakapi.example.com/api/integrations/timekeep/heartbeat")
	assert.Contains(t, html, "one dedicated sub-user for Timekeep, not one sub-user per program")
	assert.Contains(t, html, `id="timekeep-subuser-key-timekeep-sub-user"`)
	assert.Contains(t, html, "timekeep-sub-key")
	assert.Contains(t, html, "Active")
	assert.NotContains(t, html, "Not configured")

	translated := i18n.TranslateHTMLString(html)
	assert.Contains(t, translated, "Timekeep 是用于应用使用时长统计的专用集成数据空间")
	assert.Contains(t, translated, "上报端点：")
	assert.Contains(t, translated, "状态：")
	assert.Contains(t, translated, "已生效")
}

func TestSettingsPage_ShowsTimekeepIntegrationGuidanceWithoutDataSpace(t *testing.T) {
	user := &models.User{ID: "main-user", ApiKey: "main-key"}
	otherSub := &models.User{ID: "other-sub-user", ParentID: user.ID, Nickname: "Other", ApiKey: "other-sub-key"}

	html := renderSettingsPage(t, user, []*models.User{otherSub})

	assert.Contains(t, html, `id="timekeep-integration"`)
	assert.Contains(t, html, "POST https://wakapi.example.com/api/integrations/timekeep/heartbeat")
	assert.Contains(t, html, "Not configured")
	assert.Contains(t, html, `href="settings#subusers"`)
	assert.NotContains(t, html, `id="timekeep-subuser-key-other-sub-user"`)

	translated := i18n.TranslateHTMLString(html)
	assert.Contains(t, translated, "尚无 Timekeep 数据空间")
	assert.Contains(t, translated, "未配置")
}
