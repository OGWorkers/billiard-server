package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/site_contact"
)

func ToSiteContactData(s *domain.SiteContactSettings) site_contact.SiteContactData {
	return site_contact.SiteContactData{
		TelegramURL:          s.TelegramURL,
		WhatsAppURL:          s.WhatsAppURL,
		Phone:                s.Phone,
		Email:                s.Email,
		Address:              s.Address,
		Company:              s.Company,
		Inn:                  s.Inn,
		Kpp:                  s.Kpp,
		Ogrn:                 s.Ogrn,
		LegalAddress:         s.LegalAddress,
		Bank:                 s.Bank,
		Bik:                  s.Bik,
		CorrespondentAccount: s.CorrespondentAccount,
		CheckingAccount:      s.CheckingAccount,
		UpdatedAt:            s.UpdatedAt,
	}
}

func ToSiteContactResponse(s *domain.SiteContactSettings) site_contact.SiteContactResponse {
	return site_contact.SiteContactResponse{
		Data: ToSiteContactData(s),
	}
}
