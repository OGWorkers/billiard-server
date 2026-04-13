package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/tournament"
	"time"
)

func ToTournamentModel(t *tournament.CreateTournamentRequest, createdAt time.Time) *domain.Tournament {
	return &domain.Tournament{
		Title:       t.Title,
		Description: t.Description,
		ClubID:      t.ClubID,
		Status:      domain.TournamentStatusUpcoming,
		StartDate:   t.StartDate,
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
	}
}

func ToTournamentResponse(t *domain.Tournament) tournament.TournamentResponse {

	players := make([]tournament.TournamentPlayerDTO, 0, len(t.Players))

	for i := range t.Players {
		players = append(players, ToTournamentPlayer(t.Players[i]))
	}

	club := ToTournamentClub(t.Club)

	return tournament.TournamentResponse{
		ID:                t.ID,
		Title:             t.Title,
		Description:       t.Description,
		ClubID:            t.ClubID,
		Club:              club,
		StartDate:         t.StartDate,
		EndDate:           t.EndDate,
		ParticipantsCount: len(t.Players),
		Status:            string(t.Status),
		Players:           players,
		Matches:           t.Matches,
	}
}

func ToTournamentList(t *domain.Tournament) tournament.TournamentListResponse {

	players := make([]tournament.TournamentPlayerDTO, 0, len(t.Players))

	for i := range t.Players {
		players = append(players, ToTournamentPlayer(t.Players[i]))
	}

	club := ToTournamentClub(t.Club)

	return tournament.TournamentListResponse{
		ID:                t.ID,
		Title:             t.Title,
		Description:       t.Description,
		Club:              club,
		StartDate:         t.StartDate,
		EndDate:           t.EndDate,
		Status:            string(t.Status),
		ParticipantsCount: len(t.Players),
	}
}
