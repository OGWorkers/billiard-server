package service

import (
	"billiard-server/internal/domain"
	"math/rand"
	"sort"
)

type SeedVariant string

const (
	SeedVariantStrength SeedVariant = "strength"
	SeedVariantRandom   SeedVariant = "random"
	SeedVariantSplit    SeedVariant = "split"
)

func IsValidSeedVariant(v string) bool {
	switch SeedVariant(v) {
	case SeedVariantStrength, SeedVariantRandom, SeedVariantSplit:
		return true
	default:
		return false
	}
}

// ComputeSlots returns a round-1 slot layout (length size, 0 = BYE) for the
// given seeding variant.
func ComputeSlots(participants []domain.TournamentParticipant, variant SeedVariant, size int) []int64 {
	return SlotsFromOrder(ComputeSeedOrder(participants, variant), size)
}

// ComputeSeedOrder returns participant user IDs ordered for the given variant.
// participants must be sorted by seed ascending (strongest first).
func ComputeSeedOrder(participants []domain.TournamentParticipant, variant SeedVariant) []int64 {
	switch variant {
	case SeedVariantRandom:
		ids := participantUserIDs(participants)
		rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
		return ids
	case SeedVariantSplit:
		return splitByCityOrder(participants)
	default:
		return participantUserIDs(participants)
	}
}

func participantUserIDs(ps []domain.TournamentParticipant) []int64 {
	ids := make([]int64, len(ps))
	for i, p := range ps {
		ids[i] = p.UserID
	}
	return ids
}

// splitByCityOrder spreads players of the same city apart: it groups players by
// city (keeping seed order inside a group) and then picks round-robin across
// groups. Combined with standard bracket seeding this reduces early clashes of
// players from the same city/region.
func splitByCityOrder(ps []domain.TournamentParticipant) []int64 {
	type cityGroup struct {
		city string
		ids  []int64
	}

	groups := make(map[string]*cityGroup)
	order := make([]string, 0)

	for _, p := range ps {
		city := p.User.City
		g, ok := groups[city]
		if !ok {
			g = &cityGroup{city: city}
			groups[city] = g
			order = append(order, city)
		}
		g.ids = append(g.ids, p.UserID)
	}

	// Bigger city groups first so their players get distributed the widest.
	sort.SliceStable(order, func(i, j int) bool {
		return len(groups[order[i]].ids) > len(groups[order[j]].ids)
	})

	res := make([]int64, 0, len(ps))
	for round := 0; len(res) < len(ps); round++ {
		for _, city := range order {
			g := groups[city]
			if round < len(g.ids) {
				res = append(res, g.ids[round])
			}
		}
	}

	return res
}
