package service

import "billiard-server/internal/domain"

// linkPreviewMatches assigns synthetic IDs and next-match links to an
// in-memory bracket so the client can render a connected preview tree without
// persisting anything. IDs are only meaningful within the returned preview.
func linkPreviewMatches(matches []domain.Match, bracketType domain.BracketType) {
	for i := range matches {
		matches[i].ID = int64(i + 1)
	}

	if bracketType == domain.BracketDoubleElimination {
		linkPreviewByType(matches, domain.MatchTypeWinners)
		linkPreviewByType(matches, domain.MatchTypeLosers)
		return
	}

	linkPreviewByType(matches, domain.MatchTypeNormal)
}

// linkPreviewByType links matches of one type round-by-round: a match at
// (round, order) feeds the match at (round+1, order/2).
func linkPreviewByType(matches []domain.Match, matchType domain.MatchType) {
	idByPos := make(map[[2]int]int64)
	maxRound := 0

	for i := range matches {
		m := &matches[i]
		if m.Type != matchType {
			continue
		}
		idByPos[[2]int{m.Round, m.MatchOrder}] = m.ID
		if m.Round > maxRound {
			maxRound = m.Round
		}
	}

	for i := range matches {
		m := &matches[i]
		if m.Type != matchType || m.Round >= maxRound {
			continue
		}
		if nextID, ok := idByPos[[2]int{m.Round + 1, m.MatchOrder / 2}]; ok {
			next := nextID
			m.NextMatchID = &next
		}
	}
}
