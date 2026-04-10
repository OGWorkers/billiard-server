package domain

type UserRepository interface {
	Create(u *User) error
	GetAll() ([]User, error)
	GetByID(id int64) (*User, error)
	GetByEmail(email string) (*User, error)
	GetByPhone(phone string) (*User, error)
}
