package mapper

import (
	"strings"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/match"
	"billiard-server/internal/dto/tournament"
	"time"
)

func trimCoverURL(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

func ToTournamentModel(t *tournament.CreateTournamentRequest, createdAt time.Time) *domain.Tournament {
	bid := t.BranchID
	return &domain.Tournament{
		Title:        t.Title,
		Description:  t.Description,
		BilliardType: t.BilliardType,
		Scale:        t.Scale,
		ClubID:       t.ClubID,
		BranchID:     &bid,
		CoverURL:     trimCoverURL(t.CoverURL),
		Status:       domain.TournamentStatusUpcoming,
		StartDate:    t.StartDate,
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
	}
}

func ToTournamentBranchDTO(b *domain.ClubBranch) *tournament.TournamentBranchDTO {
	if b == nil || b.ID == 0 {
		return nil
	}
	return &tournament.TournamentBranchDTO{
		ID:           b.ID,
		ClubID:       b.ClubID,
		City:         b.City,
		Address:      b.Address,
		ContactPhone: b.ContactPhone,
	}
}

func ToTournamentResponse(t *domain.Tournament) tournament.TournamentResponse {

	club := ToTournamentClubForTournament(t)

	participants := make([]tournament.TournamentParticipantDTO, 0, len(t.Participants))

	for _, participant := range t.Participants {
		participants = append(participants, ToTournamentPlayer(participant))
	}

	return tournament.TournamentResponse{
		ID:                t.ID,
		Slug:              t.Slug,
		Title:             t.Title,
		Description:       t.Description,
		BilliardType:      t.BilliardType,
		Scale:             t.Scale,
		CoverURL:          t.CoverURL,
		ClubID:            t.ClubID,
		Club:              club,
		BranchID:          t.BranchID,
		Branch:            ToTournamentBranchDTO(t.Branch),
		StartDate:         t.StartDate,
		EndDate:           t.EndDate,
		ParticipantsCount: tournamentParticipantsCount(t),
		Status:            string(t.Status),
		Players:           participants,
	}
}

func ToTournamentPlayer(tp domain.TournamentParticipant) tournament.TournamentParticipantDTO {
	return tournament.TournamentParticipantDTO{
		ID:        tp.ID,
		UserID:    tp.UserID,
		FirstName: tp.User.FirstName,
		LastName:  tp.User.LastName,
		PhotoURL:  tp.User.PhotoURL,
		Seed:      tp.Seed,
	}
}

func tournamentParticipantsCount(t *domain.Tournament) int {
	if len(t.Participants) > 0 {
		return len(t.Participants)
	}
	return t.ParticipantsCount
}

func ToTournamentList(t *domain.Tournament) tournament.TournamentListResponse {

	club := ToTournamentClubForTournament(t)

	return tournament.TournamentListResponse{
		ID:                t.ID,
		Slug:              t.Slug,
		Title:             t.Title,
		Description:       t.Description,
		BilliardType:      t.BilliardType,
		Scale:             t.Scale,
		CoverURL:          t.CoverURL,
		Club:              club,
		BranchID:          t.BranchID,
		Branch:            ToTournamentBranchDTO(t.Branch),
		StartDate:         t.StartDate,
		EndDate:           t.EndDate,
		Status:            string(t.Status),
		ParticipantsCount: tournamentParticipantsCount(t),
	}
}

func ToMatchResponse(m *domain.Match) match.MatchResponse {
	return match.MatchResponse{
		ID:               m.ID,
		Player1ID:        m.Player1ID,
		Player2ID:        m.Player2ID,
		WinnerID:         m.WinnerID,
		MatchOrder:       m.MatchOrder,
		Score1:           safeInt(m.Player1Score),
		Score2:           safeInt(m.Player2Score),
		Type:             string(m.Type),
		NextMatchID:      m.NextMatchID,
		NextLoserMatchID: m.NextLoserMatchID,
		Status:           string(m.Status),
	}
}

func ToMatchResponses(matches []domain.Match) []match.MatchResponse {
	res := make([]match.MatchResponse, len(matches))

	for i := range matches {
		res[i] = ToMatchResponse(&matches[i])
	}

	return res
}

func ToBracketResponse(bracket domain.Bracket, matches []domain.Match) tournament.BracketResponse {
	var resp tournament.BracketResponse
	if bracket.Type == domain.BracketDoubleElimination {
		resp = toDoubleEliminationResponse(bracket, matches)
	} else {
		resp = toSingleEliminationResponse(bracket, matches)
	}
	resp.HasThirdPlace = bracket.HasThirdPlace
	return resp
}

func toSingleEliminationResponse(bracket domain.Bracket, matches []domain.Match) tournament.BracketResponse {
	roundMap := make(map[int][]domain.Match)
	var thirdPlace *match.MatchResponse
	maxRound := 0

	for _, m := range matches {
		if m.Type == domain.MatchTypeThirdPlace {
			tmp := ToMatchResponse(&m)
			thirdPlace = &tmp
			continue
		}
		roundMap[m.Round] = append(roundMap[m.Round], m)
		if m.Round > maxRound {
			maxRound = m.Round
		}
	}

	rounds := make([]tournament.RoundResponse, 0, maxRound)
	for r := 1; r <= maxRound; r++ {
		rounds = append(rounds, tournament.RoundResponse{
			Round:   r,
			Matches: ToMatchResponses(roundMap[r]),
		})
	}

	return tournament.BracketResponse{
		MatchesRule: string(bracket.MatchesRule),
		TargetValue: bracket.TargetValue,
		Type:        string(bracket.Type),
		Rounds:      rounds,
		ThirdPlace:  thirdPlace,
	}
}

func toDoubleEliminationResponse(bracket domain.Bracket, matches []domain.Match) tournament.BracketResponse {
	wbRoundMap := make(map[int][]domain.Match)
	lbRoundMap := make(map[int][]domain.Match)
	var grandFinal *match.MatchResponse
	var grandFinalReset *match.MatchResponse
	maxWBRound := 0
	maxLBRound := 0

	for _, m := range matches {
		switch m.Type {
		case domain.MatchTypeWinners:
			wbRoundMap[m.Round] = append(wbRoundMap[m.Round], m)
			if m.Round > maxWBRound {
				maxWBRound = m.Round
			}
		case domain.MatchTypeLosers:
			lbRoundMap[m.Round] = append(lbRoundMap[m.Round], m)
			if m.Round > maxLBRound {
				maxLBRound = m.Round
			}
		case domain.MatchTypeFinal:
			tmp := ToMatchResponse(&m)
			if m.Round == 1 {
				grandFinal = &tmp
			} else if m.Round == 2 {
				grandFinalReset = &tmp
			}
		}
	}

	winnersRounds := make([]tournament.RoundResponse, 0, maxWBRound)
	for r := 1; r <= maxWBRound; r++ {
		winnersRounds = append(winnersRounds, tournament.RoundResponse{
			Round:   r,
			Matches: ToMatchResponses(wbRoundMap[r]),
		})
	}

	losersRounds := make([]tournament.RoundResponse, 0, maxLBRound)
	for r := 1; r <= maxLBRound; r++ {
		losersRounds = append(losersRounds, tournament.RoundResponse{
			Round:   r,
			Matches: ToMatchResponses(lbRoundMap[r]),
		})
	}

	return tournament.BracketResponse{
		MatchesRule:     string(bracket.MatchesRule),
		TargetValue:     bracket.TargetValue,
		Type:            string(bracket.Type),
		WinnersRounds:   winnersRounds,
		LosersRounds:    losersRounds,
		GrandFinal:      grandFinal,
		GrandFinalReset: grandFinalReset,
		Final:           grandFinal,
	}
}

func ToApplicationModel(req *tournament.CreateApplicationRequest, userID int64) *domain.TournamentApplication {
	return &domain.TournamentApplication{
		TournamentID: req.TournamentID,
		UserID:       userID,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		MiddleName:   req.MiddleName,
		BirthDate:    req.BirthDate,
		Email:        req.Email,
		Phone:        req.Phone,
		Gender:       req.Gender,
		CountryCode:  req.CountryCode,
		City:         req.City,
		Bio:          req.Bio,
		Status:       domain.ApplicationStatusPending,
	}
}

func ToApplicationResponse(app *domain.TournamentApplication) tournament.ApplicationResponse {
	return tournament.ApplicationResponse{
		ID:              app.ID,
		TournamentID:    app.TournamentID,
		TournamentTitle: "",
		TournamentSlug:  "",
		UserID:          app.UserID,
		FirstName:    app.FirstName,
		LastName:     app.LastName,
		MiddleName:   app.MiddleName,
		BirthDate:    app.BirthDate,
		Email:        app.Email,
		Phone:        app.Phone,
		Gender:       app.Gender,
		CountryCode:  app.CountryCode,
		City:         app.City,
		Bio:          app.Bio,
		Status:       string(app.Status),
		CreatedAt:    app.CreatedAt,
		UpdatedAt:    app.UpdatedAt,
	}
}

func safeInt(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}
