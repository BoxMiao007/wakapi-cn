package view

import (
	"time"

	"github.com/muety/wakapi/models"
)

type SettingsViewModel struct {
	SharedLoggedInViewModel
	LanguageMappings      []*models.LanguageMapping
	Aliases               []*SettingsVMCombinedAlias
	Labels                []*SettingsVMCombinedLabel
	Projects              []string
	SubscriptionPrice     string
	DataRetentionMonths   int
	UserFirstData         time.Time
	SupportContact        string
	InviteLink            string
	ReadmeCardCustomTitle string
	ApiKeys               []*SettingsApiKeys
	WebAuthnCredentials   []*models.WebAuthnCredential
	DisableWebAuthn       bool
	SubUsers              []*models.User
	// ActiveSubUser is the sub-user whose data space the current browser session is
	// viewing, or nil when the main data space is active. Settings pages always act on
	// the logged-in main account, so destructive actions must warn about this mismatch.
	ActiveSubUser *models.User
	WakatimeOAuthEnabled  bool
}

type SettingsVMCombinedAlias struct {
	Key    string
	Type   uint8
	Values []string
}

type SettingsVMCombinedLabel struct {
	Key    string
	Values []string
}

type SettingsApiKeys struct {
	Name     string
	Value    string
	ReadOnly bool
}

func (s *SettingsViewModel) SubscriptionsEnabled() bool {
	return s.SubscriptionPrice != ""
}

// TimekeepSubUsers returns the user's sub-users which are marked as integration
// data spaces (e.g. the single dedicated Timekeep data space).
func (s *SettingsViewModel) TimekeepSubUsers() []*models.User {
	subUsers := make([]*models.User, 0, len(s.SubUsers))
	for _, subUser := range s.SubUsers {
		if subUser.IntegrationMode {
			subUsers = append(subUsers, subUser)
		}
	}
	return subUsers
}

// HasTimekeepDataSpace reports whether the current account or any of its sub-users
// is configured as an integration data space.
func (s *SettingsViewModel) HasTimekeepDataSpace() bool {
	return (s.User != nil && s.User.IntegrationMode) || len(s.TimekeepSubUsers()) > 0
}

func (s *SettingsViewModel) WithSuccess(m string) *SettingsViewModel {
	s.SetSuccess(m)
	return s
}

func (s *SettingsViewModel) WithError(m string) *SettingsViewModel {
	s.SetError(m)
	return s
}
