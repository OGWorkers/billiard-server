package service

import (
	"net/mail"
	"net/url"
	"regexp"
	"unicode/utf8"

	"billiard-server/internal/dto/site_contact"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/pkg/jsontypes"
	"billiard-server/internal/repository"
)

type SiteContactService struct {
	repo *repository.SiteContactRepository
}

func NewSiteContactService(repo *repository.SiteContactRepository) *SiteContactService {
	return &SiteContactService{repo: repo}
}

func (s *SiteContactService) Get() (site_contact.SiteContactResponse, error) {
	settings, err := s.repo.Get()
	if err != nil {
		return site_contact.SiteContactResponse{}, err
	}

	return mapper.ToSiteContactResponse(settings), nil
}

func (s *SiteContactService) Update(req site_contact.UpdateSiteContactRequest) (site_contact.SiteContactResponse, error) {
	updates := map[string]interface{}{}

	if err := applyOptionalStringUpdate(updates, "telegram_url", req.TelegramURL, validateHTTPSURL("telegramUrl")); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "whats_app_url", req.WhatsAppURL, validateHTTPSURL("whatsappUrl")); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "phone", req.Phone, validatePhone); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "email", req.Email, validateEmail); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "address", req.Address, nil); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "company", req.Company, nil); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "inn", req.Inn, validateINN); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "kpp", req.Kpp, validateKPP); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "ogrn", req.Ogrn, validateOGRN); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "legal_address", req.LegalAddress, nil); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "bank", req.Bank, nil); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "bik", req.Bik, validateBIK); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "correspondent_account", req.CorrespondentAccount, validateBankAccount); err != nil {
		return site_contact.SiteContactResponse{}, err
	}
	if err := applyOptionalStringUpdate(updates, "checking_account", req.CheckingAccount, validateBankAccount); err != nil {
		return site_contact.SiteContactResponse{}, err
	}

	if len(updates) == 0 {
		return site_contact.SiteContactResponse{}, httpx.ErrBadRequest("Нет данных для обновления")
	}

	if err := s.repo.Update(updates); err != nil {
		return site_contact.SiteContactResponse{}, err
	}

	return s.Get()
}

type stringValidator func(*string) error

func applyOptionalStringUpdate(
	updates map[string]interface{},
	column string,
	field jsontypes.OptionalString,
	validate stringValidator,
) error {
	if !field.Defined() {
		return nil
	}

	value := field.Ptr()
	if validate != nil {
		if err := validate(value); err != nil {
			return err
		}
	}

	updates[column] = value
	return nil
}

func validateHTTPSURL(field string) stringValidator {
	return func(value *string) error {
		if value == nil {
			return nil
		}

		parsed, err := url.Parse(*value)
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			return httpx.ErrBadRequest(field + " должен быть корректным https-адресом")
		}

		return nil
	}
}

func validateEmail(value *string) error {
	if value == nil {
		return nil
	}

	if _, err := mail.ParseAddress(*value); err != nil {
		return httpx.ErrBadRequest("Укажите корректный email")
	}

	return nil
}

func validatePhone(value *string) error {
	if value == nil {
		return nil
	}

	if utf8.RuneCountInString(*value) > 32 {
		return httpx.ErrBadRequest("Телефон должен содержать не более 32 символов")
	}

	return nil
}

var digitsOnly = regexp.MustCompile(`^\d+$`)

func validateINN(value *string) error {
	if value == nil {
		return nil
	}

	if !digitsOnly.MatchString(*value) || (len(*value) != 10 && len(*value) != 12) {
		return httpx.ErrBadRequest("ИНН должен содержать 10 или 12 цифр")
	}

	return nil
}

func validateKPP(value *string) error {
	if value == nil {
		return nil
	}

	if !digitsOnly.MatchString(*value) || len(*value) != 9 {
		return httpx.ErrBadRequest("КПП должен содержать 9 цифр")
	}

	return nil
}

func validateOGRN(value *string) error {
	if value == nil {
		return nil
	}

	if !digitsOnly.MatchString(*value) || (len(*value) != 13 && len(*value) != 15) {
		return httpx.ErrBadRequest("ОГРН должен содержать 13 или 15 цифр")
	}

	return nil
}

func validateBIK(value *string) error {
	if value == nil {
		return nil
	}

	if !digitsOnly.MatchString(*value) || len(*value) != 9 {
		return httpx.ErrBadRequest("БИК должен содержать 9 цифр")
	}

	return nil
}

func validateBankAccount(value *string) error {
	if value == nil {
		return nil
	}

	if !digitsOnly.MatchString(*value) || len(*value) != 20 {
		return httpx.ErrBadRequest("Расчётный счёт должен содержать 20 цифр")
	}

	return nil
}
