package user

type RegisterRequest struct {
	FirstName  string `json:"firstName" binding:"required"`
	LastName   string `json:"lastName" binding:"required"`
	MiddleName string `json:"middleName"`

	BirthDate *string `json:"birthDate"`

	Email string `json:"email" binding:"required,email"`
	Phone string `json:"phone" binding:"required"`

	Gender string `json:"gender" binding:"required"`
	City   string `json:"city" binding:"required"`

	Password string `json:"password" binding:"required,min=6"`
}
