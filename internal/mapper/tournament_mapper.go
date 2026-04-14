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

	club := ToTournamentClub(t.Club)

	participants := make([]tournament.TournamentParticipantDTO, 0, len(t.Participants))

	for _, participant := range t.Participants {
		participants = append(participants, ToTournamentPlayer(participant))
	}

	return tournament.TournamentResponse{
		ID:                t.ID,
		Title:             t.Title,
		Description:       t.Description,
		ClubID:            t.ClubID,
		Club:              club,
		StartDate:         t.StartDate,
		EndDate:           t.EndDate,
		ParticipantsCount: len(t.Participants),
		Status:            string(t.Status),
		Players:           participants,
	}
}

func ToTournamentPlayer(tp domain.TournamentParticipant) tournament.TournamentParticipantDTO {
	return tournament.TournamentParticipantDTO{
		UserID:    tp.User.ID,
		FirstName: tp.User.FirstName,
		LastName:  tp.User.LastName,
		PhotoURL:  tp.User.PhotoURL,
	}
}

func ToTournamentList(t *domain.Tournament) tournament.TournamentListResponse {

	club := ToTournamentClub(t.Club)

	return tournament.TournamentListResponse{
		ID:                t.ID,
		Title:             t.Title,
		Description:       t.Description,
		Club:              club,
		StartDate:         t.StartDate,
		EndDate:           t.EndDate,
		Status:            string(t.Status),
		ParticipantsCount: len(t.Participants),
	}
}
