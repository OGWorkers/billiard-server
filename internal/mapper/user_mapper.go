package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/user"
)

func ToUserResponse(u *domain.User) user.UserResponse {
	return user.UserResponse{
		ID:         u.ID,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		MiddleName: u.MiddleName,
		Email:      u.Email,
		Phone:      u.Phone,
		Gender:     string(u.Gender),
		City:       u.City,
		Rating:     u.Rating,
	}
}
