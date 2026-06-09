package site_contact

import "billiard-server/internal/pkg/jsontypes"

type UpdateSiteContactRequest struct {
	TelegramURL          jsontypes.OptionalString `json:"telegramUrl"`
	WhatsAppURL          jsontypes.OptionalString `json:"whatsappUrl"`
	Phone                jsontypes.OptionalString `json:"phone"`
	Email                jsontypes.OptionalString `json:"email"`
	Address              jsontypes.OptionalString `json:"address"`
	Company              jsontypes.OptionalString `json:"company"`
	Inn                  jsontypes.OptionalString `json:"inn"`
	Kpp                  jsontypes.OptionalString `json:"kpp"`
	Ogrn                 jsontypes.OptionalString `json:"ogrn"`
	LegalAddress         jsontypes.OptionalString `json:"legalAddress"`
	Bank                 jsontypes.OptionalString `json:"bank"`
	Bik                  jsontypes.OptionalString `json:"bik"`
	CorrespondentAccount jsontypes.OptionalString `json:"correspondentAccount"`
	CheckingAccount      jsontypes.OptionalString `json:"checkingAccount"`
}
