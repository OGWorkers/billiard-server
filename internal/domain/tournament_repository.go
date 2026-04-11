package domain

type TournamentRepository interface {
	Create(t *Tournament) error
	GetAll(clubID *int64) ([]Tournament, error)
	GetByID(id int64) (*Tournament, error)
}
