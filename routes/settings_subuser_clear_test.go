package routes

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/internal/i18n"
	"github.com/muety/wakapi/middlewares"
	"github.com/muety/wakapi/mocks"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/models/view"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// newSubUserClearHandler builds a settings handler whose services are all mocks, so that
// data clearing can be asserted without touching a database. Data deletion is registered
// as a catch-all expectation because the actions under test may run it asynchronously.
func newSubUserClearHandler(t *testing.T) (*SettingsHandler, *mocks.UserServiceMock, *mocks.SummaryServiceMock, *mocks.DurationServiceMock, *mocks.HeartbeatServiceMock) {
	t.Helper()

	cfg := config.Empty()
	cfg.Env = "production"
	config.Set(cfg)

	userSrvc := new(mocks.UserServiceMock)
	heartbeatSrvc := new(mocks.HeartbeatServiceMock)
	durationSrvc := new(mocks.DurationServiceMock)
	summarySrvc := new(mocks.SummaryServiceMock)
	aliasSrvc := new(mocks.AliasServiceMock)
	aggregationSrvc := new(mocks.AggregationServiceMock)
	languageMappingSrvc := new(mocks.LanguageMappingServiceMock)
	projectLabelSrvc := new(mocks.ProjectLabelServiceMock)
	keyValueSrvc := new(mocks.KeyValueServiceMock)
	mailSrvc := new(mocks.MailServiceMock)
	apiKeySrvc := new(mocks.MockApiKeyService)
	webAuthnSrvc := new(mocks.WebAuthnServiceMock)

	aggregationSrvc.On("IsLocked", mock.Anything).Return(false).Maybe()
	summarySrvc.On("DeleteByUser", mock.Anything).Return(nil).Maybe()
	durationSrvc.On("DeleteByUser", mock.Anything).Return(nil).Maybe()
	heartbeatSrvc.On("DeleteByUser", mock.Anything).Return(nil).Maybe()

	sut := NewSettingsHandler(
		userSrvc,
		heartbeatSrvc,
		durationSrvc,
		summarySrvc,
		aliasSrvc,
		aggregationSrvc,
		languageMappingSrvc,
		projectLabelSrvc,
		keyValueSrvc,
		mailSrvc,
		apiKeySrvc,
		webAuthnSrvc,
	)

	return sut, userSrvc, summarySrvc, durationSrvc, heartbeatSrvc
}

// postForm builds a POST request that mimics a settings form submission. Shared data is
// injected because the principal helpers require it to be present in the context.
func postForm(t *testing.T, values url.Values) *http.Request {
	t.Helper()

	r := httptest.NewRequest(http.MethodPost, "/settings", nil)
	r = r.WithContext(context.WithValue(r.Context(), config.KeySharedData, config.NewSharedData()))
	require.NoError(t, r.ParseForm())
	r.PostForm = values
	return r
}

// renderSettingsPageWithActiveSubUser renders the settings page while a sub-user's data
// space is being viewed, so that the resulting warnings can be asserted.
func renderSettingsPageWithActiveSubUser(t *testing.T, user *models.User, subUsers []*models.User, active *models.User) string {
	t.Helper()

	cfg := config.Empty()
	cfg.Server.PublicUrl = "https://wakapi.example.com"
	config.Set(cfg)
	Init()

	vm := &view.SettingsViewModel{
		SharedLoggedInViewModel: view.SharedLoggedInViewModel{
			SharedViewModel: view.NewSharedViewModel(cfg, nil),
			User:            user,
		},
		SubUsers:      subUsers,
		ActiveSubUser: active,
	}

	var buf bytes.Buffer
	require.NotNil(t, templates[config.SettingsTemplate])
	require.NoError(t, templates[config.SettingsTemplate].Execute(&buf, vm))
	return buf.String()
}

func TestSettingsHandler_ClearUserData_RemovesAllTimeTrackingData(t *testing.T) {
	sut, _, summarySrvc, durationSrvc, heartbeatSrvc := newSubUserClearHandler(t)

	subUser := &models.User{ID: "sub-1", ParentID: "main-1", Nickname: "Work", ApiKey: "sub-key"}

	sut.clearUserData(subUser, postForm(t, url.Values{}))

	summarySrvc.AssertCalled(t, "DeleteByUser", subUser.ID)
	durationSrvc.AssertCalled(t, "DeleteByUser", subUser)
	heartbeatSrvc.AssertCalled(t, "DeleteByUser", subUser)
}

func TestSettingsHandler_ActionClearSubUserData_AcceptsOwnedSubUser(t *testing.T) {
	sut, userSrvc, summarySrvc, _, _ := newSubUserClearHandler(t)

	mainUser := &models.User{ID: "main-1"}
	subUser := &models.User{ID: "sub-1", ParentID: mainUser.ID, Nickname: "Work", ApiKey: "sub-key"}

	userSrvc.On("GetUserById", subUser.ID).Return(subUser, nil)

	r := postForm(t, url.Values{"subuser_id": {subUser.ID}})
	middlewares.SetPrincipal(r, mainUser)

	result := sut.actionClearSubUserData(httptest.NewRecorder(), r)

	// deletion itself runs asynchronously, so only the acceptance of the request is
	// asserted here; the data removal is covered by TestSettingsHandler_ClearUserData_*
	assert.Equal(t, http.StatusAccepted, result.code)
	assert.Equal(t, "deletion in progress, this may take a couple of seconds", result.success)
	assert.Empty(t, result.error)

	// clearing data never deletes the sub-user account itself
	userSrvc.AssertNotCalled(t, "Delete", mock.Anything)

	assert.Eventually(t, func() bool {
		return !sut.isAggregationLocked(subUser.ID)
	}, 2*time.Second, 10*time.Millisecond)
	summarySrvc.AssertCalled(t, "DeleteByUser", subUser.ID)
}

func TestSettingsHandler_ActionClearSubUserData_RejectsForeignSubUser(t *testing.T) {
	sut, userSrvc, summarySrvc, durationSrvc, heartbeatSrvc := newSubUserClearHandler(t)

	mainUser := &models.User{ID: "main-1"}
	foreignSubUser := &models.User{ID: "sub-foreign", ParentID: "other-main"}

	userSrvc.On("GetUserById", foreignSubUser.ID).Return(foreignSubUser, nil)

	r := postForm(t, url.Values{"subuser_id": {foreignSubUser.ID}})
	middlewares.SetPrincipal(r, mainUser)

	result := sut.actionClearSubUserData(httptest.NewRecorder(), r)

	assert.Equal(t, http.StatusBadRequest, result.code)
	assert.Equal(t, "sub-user does not belong to the current user", result.error)
	summarySrvc.AssertNotCalled(t, "DeleteByUser", mock.Anything)
	durationSrvc.AssertNotCalled(t, "DeleteByUser", mock.Anything)
	heartbeatSrvc.AssertNotCalled(t, "DeleteByUser", mock.Anything)
}

func TestSettingsHandler_ActionClearSubUserData_RejectsMissingSubUser(t *testing.T) {
	sut, _, summarySrvc, _, _ := newSubUserClearHandler(t)

	mainUser := &models.User{ID: "main-1"}

	r := postForm(t, url.Values{})
	middlewares.SetPrincipal(r, mainUser)

	result := sut.actionClearSubUserData(httptest.NewRecorder(), r)

	assert.Equal(t, http.StatusBadRequest, result.code)
	assert.Equal(t, "missing sub-user", result.error)
	summarySrvc.AssertNotCalled(t, "DeleteByUser", mock.Anything)
}

// TestSettingsHandler_ActionClearData_RejectsWhileViewingSubUserDataSpace guards against a
// data-loss accident: settings always act on the main account, so clearing data while a
// sub-user's data space is being viewed would silently wipe the main account instead.
func TestSettingsHandler_ActionClearData_RejectsWhileViewingSubUserDataSpace(t *testing.T) {
	sut, userSrvc, summarySrvc, durationSrvc, heartbeatSrvc := newSubUserClearHandler(t)

	mainUser := &models.User{ID: "main-1"}
	subUser := &models.User{ID: "sub-1", ParentID: mainUser.ID, Nickname: "Work"}

	userSrvc.On("GetUserById", subUser.ID).Return(subUser, nil)

	r := postForm(t, url.Values{})
	r.AddCookie(&http.Cookie{Name: middlewares.SubUserCookieKey, Value: subUser.ID})
	middlewares.SetPrincipal(r, mainUser)

	result := sut.actionClearData(httptest.NewRecorder(), r)

	assert.Equal(t, http.StatusBadRequest, result.code)
	assert.Equal(t, "you are viewing a sub-user data space, switch back to your main data space to clear its data", result.error)
	summarySrvc.AssertNotCalled(t, "DeleteByUser", mock.Anything)
	durationSrvc.AssertNotCalled(t, "DeleteByUser", mock.Anything)
	heartbeatSrvc.AssertNotCalled(t, "DeleteByUser", mock.Anything)
}

func TestSettingsHandler_ActionClearData_AcceptsInMainDataSpace(t *testing.T) {
	sut, _, _, _, _ := newSubUserClearHandler(t)

	mainUser := &models.User{ID: "main-1"}

	r := postForm(t, url.Values{})
	middlewares.SetPrincipal(r, mainUser)

	result := sut.actionClearData(httptest.NewRecorder(), r)

	assert.Equal(t, http.StatusAccepted, result.code)

	// the lock is released again once the asynchronous deletion finished
	assert.Eventually(t, func() bool {
		return !sut.isAggregationLocked(mainUser.ID)
	}, 2*time.Second, 10*time.Millisecond)
}

func TestSettingsPage_SubUserRowOffersClearDataAction(t *testing.T) {
	user := &models.User{ID: "main-user", ApiKey: "main-key"}
	subUser := &models.User{ID: "clear-me", ParentID: user.ID, Nickname: "Work", ApiKey: "sub-key"}

	html := renderSettingsPage(t, user, []*models.User{subUser})

	assert.Contains(t, html, `name="action" value="clear_subuser_data"`)
	assert.Contains(t, html, `name="subuser_id" value="clear-me"`)
	assert.Contains(t, html, ">Clear data</button>")
	// clearing data must stay clearly separated from deleting the whole sub-user
	assert.Contains(t, html, `name="action" value="delete_subuser"`)
}

func TestSettingsPage_DangerZoneWarnsWhenViewingSubUserDataSpace(t *testing.T) {
	user := &models.User{ID: "main-user", ApiKey: "main-key"}
	subUser := &models.User{ID: "sub-1", ParentID: user.ID, Nickname: "Work", ApiKey: "sub-key"}

	html := renderSettingsPageWithActiveSubUser(t, user, []*models.User{subUser}, subUser)

	assert.Contains(t, html, "You are viewing a sub-user data space.")
	assert.Contains(t, i18n.TranslateHTMLString(html), "当前正在查看子用户的数据空间")
}

func TestSettingsPage_DangerZoneHasNoSubUserWarningInMainDataSpace(t *testing.T) {
	user := &models.User{ID: "main-user", ApiKey: "main-key"}

	html := renderSettingsPage(t, user, nil)

	assert.NotContains(t, html, "You are viewing a sub-user data space.")
}
