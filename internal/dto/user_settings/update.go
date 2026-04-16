package user_settings

type UserSettingsUpdateRequest struct {
	ShowEmail       *bool `json:"showEmail"`
	ShowPhoneNumber *bool `json:"showPhoneNumber"`
}
