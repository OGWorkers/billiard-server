package site_contact

import "time"

type SiteContactData struct {
	TelegramURL          *string   `json:"telegramUrl"`
	WhatsAppURL          *string   `json:"whatsappUrl"`
	Phone                *string   `json:"phone"`
	Email                *string   `json:"email"`
	Address              *string   `json:"address"`
	Company              *string   `json:"company"`
	Inn                  *string   `json:"inn"`
	Kpp                  *string   `json:"kpp"`
	Ogrn                 *string   `json:"ogrn"`
	LegalAddress         *string   `json:"legalAddress"`
	Bank                 *string   `json:"bank"`
	Bik                  *string   `json:"bik"`
	CorrespondentAccount *string   `json:"correspondentAccount"`
	CheckingAccount      *string   `json:"checkingAccount"`
	UpdatedAt            time.Time `json:"updatedAt"`
}

type SiteContactResponse struct {
	Data SiteContactData `json:"data"`
}
