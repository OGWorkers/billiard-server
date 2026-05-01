package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
	"errors"
)

type MatchService struct {
	matchRepo      *repository.MatchRepository
	bracketRepo    *repository.BracketRepository
	tournamentRepo *repository.TournamentRepository
}

func NewMatchService(
	matchRepo *repository.MatchRepository,
	bracketRepo *repository.BracketRepository,
	tournamentRepo *repository.TournamentRepository,
) *MatchService {
	return &MatchService{
		matchRepo:      matchRepo,
		bracketRepo:    bracketRepo,
		tournamentRepo: tournamentRepo,
	}
}

func (s *MatchService) UpdateScores(matchID int64, userID int64, p1Score, p2Score int) error {
	match, _, err := s.guardManager(matchID, userID)
	if err != nil {
		return err
	}

	if match.Player1ID == nil || match.Player2ID == nil {
		return errors.New("players not set")
	}

	bracket, err := s.bracketRepo.GetByID(match.BracketID)
	if err != nil {
		return err
	}

	target := bracket.TargetValue

	updates := map[string]interface{}{
		"player1_score": p1Score,
		"player2_score": p2Score,
	}

	p1Reached := p1Score >= target
	p2Reached := p2Score >= target

	if p1Reached || p2Reached {
		if p1Score > p2Score {
			updates["winner_id"] = *match.Player1ID
		} else if p2Score > p1Score {
			updates["winner_id"] = *match.Player2ID
		} else {
			return errors.New("draw is not allowed")
		}

		updates["status"] = domain.MatchStatusFinished
	} else {
		updates["status"] = domain.MatchStatusOngoing
	}

	if err := s.matchRepo.UpdateScores(matchID, updates); err != nil {
		return err
	}

	if updates["winner_id"] != nil {
		winnerID := updates["winner_id"].(int64)

		if match.NextMatchID != nil {
			if err := s.advanceWinner(match, winnerID); err != nil {
				return err
			}
		}

		if match.NextLoserMatchID != nil {
			if loserID := loserOf(match, winnerID); loserID != nil {
				if err := s.advanceLoser(match, *loserID); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (s *MatchService) advanceWinner(match *domain.Match, winnerID int64) error {
	nextMatch, err := s.matchRepo.GetByID(*match.NextMatchID)
	if err != nil {
		return err
	}

	updates := map[string]interface{}{}
	if nextMatch.Player1ID == nil {
		updates["player1_id"] = winnerID
	} else {
		updates["player2_id"] = winnerID
	}

	return s.matchRepo.UpdateScores(nextMatch.ID, updates)
}

func (s *MatchService) advanceLoser(match *domain.Match, loserID int64) error {
	lbMatch, err := s.matchRepo.GetByID(*match.NextLoserMatchID)
	if err != nil {
		return err
	}

	updates := map[string]interface{}{}
	if lbMatch.Player1ID == nil {
		updates["player1_id"] = loserID
	} else {
		updates["player2_id"] = loserID
	}

	return s.matchRepo.UpdateScores(lbMatch.ID, updates)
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
		return nil, nil, errors.New("tournament should be ongoing")
	}

	return match, tour, nil
}

func (s *MatchService) StartMatch(matchID int64, userID int64) error {
	match, _, err := s.guardManager(matchID, userID)
	if err != nil {
		return err
	}

	if match.Status != domain.MatchStatusUpcoming {
		return errors.New("match already started")
	}

	return s.matchRepo.UpdateStatus(matchID, domain.MatchStatusOngoing)
}

func (s *MatchService) PauseMatch(matchID int64, userID int64) error {
	match, _, err := s.guardManager(matchID, userID)
	if err != nil {
		return err
	}

	if match.Status != domain.MatchStatusOngoing {
		return errors.New("only ongoing match can be paused")
	}

	return s.matchRepo.UpdateStatus(matchID, domain.MatchStatusPaused)
}

func (s *MatchService) ResumeMatch(matchID int64, userID int64) error {
	match, _, err := s.guardManager(matchID, userID)
	if err != nil {
		return err
	}

	if match.Status != domain.MatchStatusPaused {
		return errors.New("only paused match can be resumed")
	}

	return s.matchRepo.UpdateStatus(matchID, domain.MatchStatusOngoing)
}
