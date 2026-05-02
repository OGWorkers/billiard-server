package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/repository"
	"sort"
	"strconv"
)

type BracketRulesService struct {
	matchRepo *repository.MatchRepository
}

type incomingEdge struct {
	sourceID int64
	isLoser  bool
}

func NewBracketRulesService(matchRepo *repository.MatchRepository) *BracketRulesService {
	return &BracketRulesService{matchRepo: matchRepo}
}

func (s *BracketRulesService) ApplyGraphLinks(bracket domain.Bracket, matches []domain.Match) error {
	index := make(map[string]int64, len(matches))
	maxWBRound := 0
	maxLBRound := 0
	wbRoundCounts := map[int]int{}
	lbRoundCounts := map[int]int{}

	for _, m := range matches {
		index[typeKey(m.Type, m.Round, m.MatchOrder)] = m.ID
		switch m.Type {
		case domain.MatchTypeWinners:
			wbRoundCounts[m.Round]++
			if m.Round > maxWBRound {
				maxWBRound = m.Round
			}
		case domain.MatchTypeLosers:
			lbRoundCounts[m.Round]++
			if m.Round > maxLBRound {
				maxLBRound = m.Round
			}
		}
	}

	update := func(matchID int64, nextMatchID *int64, nextLoserMatchID *int64) error {
		return s.matchRepo.UpdateRoutingLinks(matchID, nextMatchID, nextLoserMatchID)
	}

	// Single elimination: plain winner tree.
	if bracket.Type == domain.BracketSingleElimination {
		maxNormalRound := 0
		for _, m := range matches {
			if m.Type == domain.MatchTypeNormal && m.Round > maxNormalRound {
				maxNormalRound = m.Round
			}
		}
		thirdPlaceID, hasThirdPlace := index[typeKey(domain.MatchTypeThirdPlace, 1, 0)]

		for _, m := range matches {
			if m.Type != domain.MatchTypeNormal {
				continue
			}
			var nextID *int64
			var nextLoserID *int64
			if v, ok := index[typeKey(domain.MatchTypeNormal, m.Round+1, m.MatchOrder/2)]; ok {
				vCopy := v
				nextID = &vCopy
			}
			// Semifinal losers go to 3rd-place match when enabled.
			if hasThirdPlace && maxNormalRound >= 2 && m.Round == maxNormalRound-1 {
				v := thirdPlaceID
				nextLoserID = &v
			}
			if err := update(m.ID, nextID, nextLoserID); err != nil {
				return err
			}
		}
		if hasThirdPlace {
			if err := update(thirdPlaceID, nil, nil); err != nil {
				return err
			}
		}
		return nil
	}

	gfID, hasGF := index[typeKey(domain.MatchTypeFinal, 1, 0)]
	gfResetID, hasGFReset := index[typeKey(domain.MatchTypeFinal, 2, 0)]

	// WB winner path.
	for r := 1; r < maxWBRound; r++ {
		for i := 0; i < wbRoundCounts[r]; i++ {
			currID := index[typeKey(domain.MatchTypeWinners, r, i)]
			nextID := index[typeKey(domain.MatchTypeWinners, r+1, i/2)]
			nextIDCopy := nextID
			if err := update(currID, &nextIDCopy, nil); err != nil {
				return err
			}
		}
	}

	// WBF winner to GF.
	if hasGF && maxWBRound > 0 {
		wbfID := index[typeKey(domain.MatchTypeWinners, maxWBRound, 0)]
		gfIDCopy := gfID
		if err := update(wbfID, &gfIDCopy, nil); err != nil {
			return err
		}
	}

	// LB winner path.
	for r := 1; r < maxLBRound; r++ {
		currCount := lbRoundCounts[r]
		nextCount := lbRoundCounts[r+1]
		for i := 0; i < currCount; i++ {
			currID := index[typeKey(domain.MatchTypeLosers, r, i)]
			nextOrder := i
			if currCount != nextCount {
				nextOrder = i / 2
			}
			nextID := index[typeKey(domain.MatchTypeLosers, r+1, nextOrder)]
			nextIDCopy := nextID
			if err := update(currID, &nextIDCopy, nil); err != nil {
				return err
			}
		}
	}

	// LBF winner to GF.
	if hasGF && maxLBRound > 0 {
		lbfID := index[typeKey(domain.MatchTypeLosers, maxLBRound, 0)]
		gfIDCopy := gfID
		if err := update(lbfID, &gfIDCopy, nil); err != nil {
			return err
		}
	}

	// WB loser routing to LB.
	for r := 1; r <= maxWBRound; r++ {
		lbRound := 1
		if r >= 2 {
			lbRound = 2 * (r - 1)
		}
		for i := 0; i < wbRoundCounts[r]; i++ {
			wbID := index[typeKey(domain.MatchTypeWinners, r, i)]
			lbOrder := i
			if r == 1 {
				lbOrder = i / 2
			}
			lbID, ok := index[typeKey(domain.MatchTypeLosers, lbRound, lbOrder)]
			if !ok {
				if err := update(wbID, nil, nil); err != nil {
					return err
				}
				continue
			}
			lbIDCopy := lbID
			if err := update(wbID, getNextWinner(index, r, i, maxWBRound, gfID, hasGF), &lbIDCopy); err != nil {
				return err
			}
		}
	}

	// GF links are handled by runtime rules (reset condition).
	if hasGF {
		if err := update(gfID, nil, nil); err != nil {
			return err
		}
	}
	if hasGFReset {
		if err := update(gfResetID, nil, nil); err != nil {
			return err
		}
	}

	return nil
}

func getNextWinner(index map[string]int64, wbRound, order, maxWBRound int, gfID int64, hasGF bool) *int64 {
	if wbRound < maxWBRound {
		if id, ok := index[typeKey(domain.MatchTypeWinners, wbRound+1, order/2)]; ok {
			v := id
			return &v
		}
		return nil
	}
	if hasGF {
		v := gfID
		return &v
	}
	return nil
}

func (s *BracketRulesService) AdvanceMatchResult(match *domain.Match, winnerID int64) error {
	if match.Type == domain.MatchTypeFinal && match.Round == 1 {
		return s.advanceGrandFinal(match, winnerID)
	}

	if match.NextMatchID != nil {
		if err := s.matchRepo.AssignPlayerToMatch(*match.NextMatchID, winnerID); err != nil {
			return err
		}
	}

	if match.NextLoserMatchID != nil {
		if loserID := loserOf(match, winnerID); loserID != nil {
			if err := s.matchRepo.AssignPlayerToMatch(*match.NextLoserMatchID, *loserID); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *BracketRulesService) AutoAdvanceVirtualByes(bracketID int64) error {
	for {
		matches, err := s.matchRepo.GetByBracketID(bracketID)
		if err != nil {
			return err
		}

		byID := make(map[int64]*domain.Match, len(matches))
		incoming := make(map[int64][]incomingEdge)

		sort.Slice(matches, func(i, j int) bool {
			ti, tj := typeRank(matches[i].Type), typeRank(matches[j].Type)
			if ti != tj {
				return ti < tj
			}
			if matches[i].Round != matches[j].Round {
				return matches[i].Round < matches[j].Round
			}
			return matches[i].MatchOrder < matches[j].MatchOrder
		})

		for i := range matches {
			m := &matches[i]
			byID[m.ID] = m
			if m.NextMatchID != nil {
				incoming[*m.NextMatchID] = append(incoming[*m.NextMatchID], incomingEdge{
					sourceID: m.ID,
					isLoser:  false,
				})
			}
			if m.NextLoserMatchID != nil {
				incoming[*m.NextLoserMatchID] = append(incoming[*m.NextLoserMatchID], incomingEdge{
					sourceID: m.ID,
					isLoser:  true,
				})
			}
		}

		progressed := false
		for i := range matches {
			m := &matches[i]
			if m.Type == domain.MatchTypeFinal || m.Status == domain.MatchStatusFinished {
				continue
			}
			if !hasExactlyOnePlayer(m) {
				continue
			}

			edges := incoming[m.ID]
			if len(edges) == 0 {
				continue
			}

			allResolved := true
			possibleContributors := 0
			memoCanProduce := map[int64]bool{}
			visiting := map[int64]bool{}
			for _, edge := range edges {
				src := byID[edge.sourceID]
				if src == nil {
					allResolved = false
					break
				}
				if src.WinnerID == nil {
					if canStillProduceParticipant(src.ID, byID, incoming, memoCanProduce, visiting) {
						allResolved = false
						break
					}
					continue
				}

				if edge.isLoser {
					if loserOf(src, *src.WinnerID) != nil {
						possibleContributors++
					}
				} else {
					possibleContributors++
				}
			}

			if !allResolved || possibleContributors > 1 {
				continue
			}

			winnerID := singlePlayerID(m)
			if winnerID == nil {
				continue
			}

			if err := s.matchRepo.UpdateScores(m.ID, map[string]interface{}{
				"winner_id": winnerID,
				"status":    domain.MatchStatusFinished,
			}); err != nil {
				return err
			}

			m.WinnerID = winnerID
			m.Status = domain.MatchStatusFinished
			if err := s.AdvanceMatchResult(m, *winnerID); err != nil {
				return err
			}

			progressed = true
			break
		}

		if !progressed {
			return nil
		}
	}
}

func (s *BracketRulesService) advanceGrandFinal(gf *domain.Match, winnerID int64) error {
	feeders, err := s.matchRepo.GetByNextMatchID(gf.ID)
	if err != nil {
		return err
	}

	var wbChampionID *int64
	var lbChampionID *int64
	for i := range feeders {
		f := feeders[i]
		if f.WinnerID == nil {
			continue
		}
		switch f.Type {
		case domain.MatchTypeWinners:
			wbChampionID = f.WinnerID
		case domain.MatchTypeLosers:
			lbChampionID = f.WinnerID
		}
	}

	// Reset is required only when LB champion beats WB champion in GF(1).
	if lbChampionID == nil || wbChampionID == nil || winnerID != *lbChampionID {
		return nil
	}

	reset, err := s.matchRepo.GetByBracketTypeRoundOrder(gf.BracketID, domain.MatchTypeFinal, 2, 0)
	if err != nil || reset == nil {
		return err
	}

	loserID := loserOf(gf, winnerID)
	if loserID == nil {
		return nil
	}

	if err := s.matchRepo.AssignPlayerToMatch(reset.ID, winnerID); err != nil {
		return err
	}
	return s.matchRepo.AssignPlayerToMatch(reset.ID, *loserID)
}

func typeKey(t domain.MatchType, round, order int) string {
	return string(t) + "_" + strconv.Itoa(round) + "_" + strconv.Itoa(order)
}

// Порядок обхода для virtual bye: сначала losers (нижняя сетка), затем winners, остальное.
func typeRank(t domain.MatchType) int {
	switch t {
	case domain.MatchTypeLosers:
		return 0
	case domain.MatchTypeWinners:
		return 1
	case domain.MatchTypeNormal:
		return 2
	default:
		return 3
	}
}

func hasExactlyOnePlayer(m *domain.Match) bool {
	return (m.Player1ID != nil && m.Player2ID == nil) || (m.Player1ID == nil && m.Player2ID != nil)
}

func singlePlayerID(m *domain.Match) *int64 {
	if m.Player1ID != nil && m.Player2ID == nil {
		return m.Player1ID
	}
	if m.Player1ID == nil && m.Player2ID != nil {
		return m.Player2ID
	}
	return nil
}

func canStillProduceParticipant(
	matchID int64,
	byID map[int64]*domain.Match,
	incoming map[int64][]incomingEdge,
	memo map[int64]bool,
	visiting map[int64]bool,
) bool {
	if v, ok := memo[matchID]; ok {
		return v
	}
	if visiting[matchID] {
		return false
	}
	visiting[matchID] = true
	defer delete(visiting, matchID)

	m := byID[matchID]
	if m == nil {
		memo[matchID] = false
		return false
	}
	// Завершённый матч больше не «производит» новых участников для downstream:
	// победитель/проигравший уже были проброшены при завершении.
	if m.Status == domain.MatchStatusFinished || m.WinnerID != nil {
		memo[matchID] = false
		return false
	}
	if m.Player1ID != nil || m.Player2ID != nil {
		memo[matchID] = true
		return true
	}

	for _, edge := range incoming[matchID] {
		if canStillProduceParticipant(edge.sourceID, byID, incoming, memo, visiting) {
			memo[matchID] = true
			return true
		}
	}

	memo[matchID] = false
	return false
}
