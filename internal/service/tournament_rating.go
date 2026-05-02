package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/repository"
	"math"

	"gorm.io/gorm"
)

// Глобальная категория рейтинга (единая для игрока).
const defaultRatingCategoryID int64 = 1

const (
	pointsFirstPlace  = 25
	pointsSecondPlace = 18
	pointsThirdPlace  = 12
	pointsParticipate = 5
)

// participantScale слегка усиливает награду на больших полях (опционально по ТЗ).
func participantScale(participantCount int) float64 {
	if participantCount <= 8 {
		return 1.0
	}
	extra := float64(participantCount-8) * 0.02
	if extra > 0.30 {
		extra = 0.30
	}
	return 1.0 + extra
}

func scaledPoints(base int, participantCount int) int64 {
	s := participantScale(participantCount)
	return int64(math.Round(float64(base) * s))
}

// resolvePodiumUserIDs определяет занявших 1–3 места по тем же правилам, что и ответ finish.
// Третье место только если оно явно выведено (матч за 3-е в SE или LBF в DE) — без «виртуальной бронзы».
func resolvePodiumUserIDs(tour *domain.Tournament, matches []domain.Match) (top1, top2, top3 *int64) {
	switch tour.Bracket.Type {
	case domain.BracketSingleElimination:
		maxNormalRound := 0
		var final, thirdPlace *domain.Match
		for i := range matches {
			m := &matches[i]
			if m.Type == domain.MatchTypeNormal && m.Round > maxNormalRound {
				maxNormalRound = m.Round
				final = m
			}
			if m.Type == domain.MatchTypeThirdPlace {
				thirdPlace = m
			}
		}
		if final != nil && final.WinnerID != nil {
			top1 = final.WinnerID
			top2 = loserByWinner(final, final.WinnerID)
		}
		if tour.Bracket.HasThirdPlace && thirdPlace != nil && thirdPlace.WinnerID != nil {
			top3 = thirdPlace.WinnerID
		}
	case domain.BracketDoubleElimination:
		var gf1, gfReset, lbf *domain.Match
		maxLBRound := 0
		for i := range matches {
			m := &matches[i]
			if m.Type == domain.MatchTypeFinal && m.Round == 1 {
				gf1 = m
			}
			if m.Type == domain.MatchTypeFinal && m.Round == 2 {
				gfReset = m
			}
			if m.Type == domain.MatchTypeLosers && m.Round > maxLBRound {
				maxLBRound = m.Round
				lbf = m
			}
		}
		decisive := gf1
		if gfReset != nil && gfReset.WinnerID != nil {
			decisive = gfReset
		}
		if decisive != nil && decisive.WinnerID != nil {
			top1 = decisive.WinnerID
			top2 = loserByWinner(decisive, decisive.WinnerID)
		}
		// В DE бронза — проигравший в финале нижней сетки (как в buildFinishTournamentResponse).
		if lbf != nil && lbf.WinnerID != nil {
			top3 = loserByWinner(lbf, lbf.WinnerID)
		}
	}
	return top1, top2, top3
}

type userTournamentAgg struct {
	rating                                              int64
	matchesPlayed, wins, losses                       int64
	firstPlaces, secondPlaces, thirdPlaces            int64
}

func aggregateFinishedBracketMatches(matches []domain.Match) map[int64]*userTournamentAgg {
	out := make(map[int64]*userTournamentAgg)
	ensure := func(uid int64) *userTournamentAgg {
		s := out[uid]
		if s == nil {
			s = &userTournamentAgg{}
			out[uid] = s
		}
		return s
	}

	for i := range matches {
		m := &matches[i]
		if m.Status != domain.MatchStatusFinished || m.WinnerID == nil {
			continue
		}
		if m.Player1ID != nil {
			u := ensure(*m.Player1ID)
			u.matchesPlayed++
			if *m.WinnerID == *m.Player1ID {
				u.wins++
			} else if m.Player2ID != nil {
				u.losses++
			}
		}
		if m.Player2ID != nil {
			u := ensure(*m.Player2ID)
			u.matchesPlayed++
			if *m.WinnerID == *m.Player2ID {
				u.wins++
			} else if m.Player1ID != nil {
				u.losses++
			}
		}
	}
	return out
}

func applyTournamentRatingTx(
	tx *gorm.DB,
	statsRepo *repository.PlayerStatsRepository,
	tour *domain.Tournament,
	matches []domain.Match,
) error {
	n := len(tour.Participants)
	if n == 0 {
		return nil
	}

	pTop1, pTop2, pTop3 := resolvePodiumUserIDs(tour, matches)
	agg := aggregateFinishedBracketMatches(matches)

	participantIDs := make(map[int64]struct{}, n)
	for _, p := range tour.Participants {
		participantIDs[p.UserID] = struct{}{}
	}

	for uid := range participantIDs {
		if _, ok := agg[uid]; !ok {
			agg[uid] = &userTournamentAgg{}
		}
	}

	for uid, row := range agg {
		if _, ok := participantIDs[uid]; !ok {
			continue
		}
		if pTop1 != nil && *pTop1 == uid {
			row.rating += scaledPoints(pointsFirstPlace, n)
			row.firstPlaces++
		}
		if pTop2 != nil && *pTop2 == uid {
			row.rating += scaledPoints(pointsSecondPlace, n)
			row.secondPlaces++
		}
		if pTop3 != nil && *pTop3 == uid {
			row.rating += scaledPoints(pointsThirdPlace, n)
			row.thirdPlaces++
		}
		if row.matchesPlayed >= 1 {
			row.rating += scaledPoints(pointsParticipate, n)
		}
	}

	for uid, row := range agg {
		if _, ok := participantIDs[uid]; !ok {
			continue
		}
		if row.rating == 0 && row.matchesPlayed == 0 && row.wins == 0 && row.losses == 0 &&
			row.firstPlaces == 0 && row.secondPlaces == 0 && row.thirdPlaces == 0 {
			continue
		}
		err := statsRepo.ApplyTournamentDeltaTx(tx, uid, defaultRatingCategoryID, repository.TournamentStatsDelta{
			RatingDelta:   row.rating,
			MatchesDelta:  row.matchesPlayed,
			WinsDelta:     row.wins,
			LossesDelta:   row.losses,
			FirstDelta:    row.firstPlaces,
			SecondDelta:   row.secondPlaces,
			ThirdDelta:    row.thirdPlaces,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
