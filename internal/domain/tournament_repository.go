package domain

type TournamentRepository interface {
	Create(t *Tournament) error
	GetAll() ([]Tournament, error)
	GetByID(id int64) (*Tournament, error)
}
