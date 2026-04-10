package domain

type ClubRepository interface {
	Create(t *Club) (*Club, error)
	GetAll() ([]Club, error)
	GetByID(id int64) (*Club, error)
	GetByName(name string) (*Club, error)
}
