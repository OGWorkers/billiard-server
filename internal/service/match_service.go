package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
	"billiard-server/internal/ws"
	"errors"
)

type MatchService struct {
	matchRepo      *repository.MatchRepository
	bracketRepo    *repository.BracketRepository
	tournamentRepo *repository.TournamentRepository
	bracketRules   *BracketRulesService
	hub            *ws.Hub
}

func NewMatchService(
	matchRepo *repository.MatchRepository,
	bracketRepo *repository.BracketRepository,
	tournamentRepo *repository.TournamentRepository,
	bracketRules *BracketRulesService,
	hub *ws.Hub,
) *MatchService {
	return &MatchService{
		matchRepo:      matchRepo,
		bracketRepo:    bracketRepo,
		tournamentRepo: tournamentRepo,
		bracketRules:   bracketRules,
		hub:            hub,
	}
}

func (s *MatchService) UpdateScores(matchID int64, userID int64, p1Score, p2Score int) error {
	match, tour, err := s.guardManager(matchID, userID)
	if err != nil {
		return err
	}

	if match.Player1ID == nil || match.Player2ID == nil {
		return errors.New("Игроки не назначены")
	}

	bracket, err := s.bracketRepo.GetByID(match.BracketID)
	if err != nil {
		return err
	}

	target := bracket.TargetValue

	if p1Score < 0 || p2Score < 0 {
		return errors.New("Счёт не может быть отрицательным")
	}
	neededWins, err := requiredWins(bracket.MatchesRule, target)
	if err != nil {
		return err
	}
	if err := validateScoreRange(bracket.MatchesRule, target, neededWins, p1Score, p2Score); err != nil {
		return err
	}

	updates := map[string]interface{}{
		"player1_score": p1Score,
		"player2_score": p2Score,
	}

	p1Reached := p1Score >= neededWins
	p2Reached := p2Score >= neededWins

	if p1Reached || p2Reached {
		if p1Score > p2Score {
			updates["winner_id"] = *match.Player1ID
		} else if p2Score > p1Score {
			updates["winner_id"] = *match.Player2ID
		} else {
			return errors.New("Ничья не допускается")
		}

		updates["status"] = domain.MatchStatusFinished
	} else {
		updates["status"] = domain.MatchStatusOngoing
	}

	if err := s.matchRepo.UpdateScores(matchID, updates); err != nil {
		return err
	}

	bracketChanged := false
	if updates["winner_id"] != nil {
		winnerID := updates["winner_id"].(int64)
		if err := s.bracketRules.AdvanceMatchResult(match, winnerID); err != nil {
			return err
		}
		if err := s.bracketRules.AutoAdvanceVirtualByes(match.BracketID); err != nil {
			return err
		}
		bracketChanged = true
	}

	matchPayload := map[string]any{
		"id":     matchID,
		"score1": p1Score,
		"score2": p2Score,
		"status": updates["status"],
	}
	if w, ok := updates["winner_id"]; ok {
		matchPayload["winnerId"] = w
	}
	s.publishMatchUpdated(tour.ID, matchPayload)

	if bracketChanged {
		s.publishBracketUpdated(tour.ID)
	}

	return nil
}

func requiredWins(rule domain.MatchesRule, target int) (int, error) {
	if target <= 0 {
		return 0, errors.New("Недопустимое целевое значение сетки")
	}
	switch rule {
	case domain.MatchRuleBestOf:
		if target%2 == 0 {
			return 0, errors.New("Целевое значение best_of должно быть нечётным")
		}
		return (target / 2) + 1, nil
	case domain.MatchRuleRaceTo:
		return target, nil
	default:
		// Backward-compatible default to race_to semantics.
		return target, nil
	}
}

func validateScoreRange(rule domain.MatchesRule, target, neededWins, p1Score, p2Score int) error {
	switch rule {
	case domain.MatchRuleBestOf:
		if p1Score > neededWins || p2Score > neededWins {
			return errors.New("Счёт не может превышать число побед для best_of")
		}
		if p1Score+p2Score > target {
			return errors.New("Общее число игр не может превышать целевое значение best_of")
		}
	case domain.MatchRuleRaceTo:
		if p1Score > target || p2Score > target {
			return errors.New("Счёт не может превышать целевое значение для race_to")
		}
	}
	return nil
}

func loserOf(match *domain.Match, winnerID int64) *int64 {
	if match.Player1ID != nil && *match.Player1ID != winnerID {
		return match.Player1ID
	}
	if match.Player2ID != nil && *match.Player2ID != winnerID {
		return match.Player2ID
	}
	return nil
}

func (s *MatchService) guardManager(matchID int64, userID int64) (*domain.Match, *domain.Tournament, error) {
	match, err := s.matchRepo.GetByID(matchID)
	if err != nil {
		return nil, nil, err
	}

	tour, err := s.tournamentRepo.GetByBracketID(match.BracketID)
	if err != nil {
		return nil, nil, err
	}

	if !isTourClubManager(tour, userID) {
		return nil, nil, httpx.ErrForbidden()
	}

	if tour.Status != domain.TournamentStatusOngoing {
		return nil, nil, errors.New("Турнир должен быть в процессе")
	}

	return match, tour, nil
}

func (s *MatchService) StartMatch(matchID int64, userID int64) error {
	match, tour, err := s.guardManager(matchID, userID)
	if err != nil {
		return err
	}

	if match.Status != domain.MatchStatusUpcoming {
		return errors.New("Матч уже начат")
	}

	if err := s.matchRepo.UpdateStatus(matchID, domain.MatchStatusOngoing); err != nil {
		return err
	}

	s.publishMatchUpdated(tour.ID, map[string]any{
		"id":     matchID,
		"status": string(domain.MatchStatusOngoing),
	})

	return nil
}

func (s *MatchService) PauseMatch(matchID int64, userID int64) error {
	match, tour, err := s.guardManager(matchID, userID)
	if err != nil {
		return err
	}

	if match.Status != domain.MatchStatusOngoing {
		return errors.New("Приостановить можно только текущий матч")
	}

	if err := s.matchRepo.UpdateStatus(matchID, domain.MatchStatusPaused); err != nil {
		return err
	}

	s.publishMatchUpdated(tour.ID, map[string]any{
		"id":     matchID,
		"status": string(domain.MatchStatusPaused),
	})

	return nil
}

func (s *MatchService) ResumeMatch(matchID int64, userID int64) error {
	match, tour, err := s.guardManager(matchID, userID)
	if err != nil {
		return err
	}

	if match.Status != domain.MatchStatusPaused {
		return errors.New("Возобновить можно только приостановленный матч")
	}

	if err := s.matchRepo.UpdateStatus(matchID, domain.MatchStatusOngoing); err != nil {
		return err
	}

	s.publishMatchUpdated(tour.ID, map[string]any{
		"id":     matchID,
		"status": string(domain.MatchStatusOngoing),
	})

	return nil
}

func (s *MatchService) publishMatchUpdated(tournamentID int64, match map[string]any) {
	if s.hub == nil {
		return
	}
	s.hub.Publish(ws.TournamentRoom(tournamentID), ws.EventTournamentMatchUpdated, map[string]any{
		"tournamentId": tournamentID,
		"match":        match,
	})
}

func (s *MatchService) publishBracketUpdated(tournamentID int64) {
	if s.hub == nil {
		return
	}
	s.hub.Publish(ws.TournamentRoom(tournamentID), ws.EventTournamentBracketUpdated, map[string]any{
		"tournamentId": tournamentID,
	})
}
