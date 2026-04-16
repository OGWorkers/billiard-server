package service

import (
	domain_dto "billiard-server/internal/domain/dto/user"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/dto/user_settings"
	"billiard-server/internal/mapper"
	"billiard-server/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(r *repository.UserRepository) *UserService {
	return &UserService{
		repo: r,
	}
}

func (s *UserService) GetByID(id int64) (user.UserProfileResponse, error) {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	resp := mapper.ToUserProfile(u)

	mapper.ApplyUserPrivacy(&resp, &u.Settings)

	return resp, nil
}

func (s *UserService) Update(id int64, req user.UserUpdateRequest) (user.UserProfileResponse, error) {

	patch := domain_dto.UserUpdatePatch{
		FirstName:  req.FirstName,
		LastName:   req.LastName,
		MiddleName: req.MiddleName,
		PhotoURL:   req.PhotoURL,
		BirthDate:  req.BirthDate,
		Email:      req.Email,
		Phone:      req.Phone,
		Gender:     req.Gender,
		Country:    req.Country,
		City:       req.City,
	}

	u, err := s.repo.UpdateProfile(id, patch)
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	return mapper.ToUserProfile(&u), nil
}

func (s *UserService) UpdateSettings(id int64, req user_settings.UserSettingsUpdateRequest) (user_settings.UserSettingsRespose, error) {

	settings, err := s.repo.UpdateSettings(id, req)
	if err != nil {
		return user_settings.UserSettingsRespose{}, err
	}

	return mapper.ToUserSettingsResponse(settings), nil
}
