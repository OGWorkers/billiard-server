package user_settings

// UserMeSettingsResponse — только для владельца: полные контакты + флаги видимости.
type UserMeSettingsResponse struct {
	Email           *string `json:"email,omitempty"`
	Phone           string  `json:"phone"`
	ShowEmail       bool    `json:"showEmail"`
	ShowPhoneNumber bool    `json:"showPhoneNumber"`
}
