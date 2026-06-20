package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/pkg/slug"
	"billiard-server/internal/repository"
	"billiard-server/internal/ws"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type TournamentService struct {
	repo             *repository.TournamentRepository
	bracketBuilder   *BracketBuilder
	bracketRules     *BracketRulesService
	bracketRepo      *repository.BracketRepository
	clubRepo         *repository.ClubRepository
	branchRepo       *repository.ClubBranchRepository
	matchRepo        *repository.MatchRepository
	playerStats      *PlayerStatsService
	subscriptionRepo *repository.SubscriptionRepository
	hub              *ws.Hub
	db               *gorm.DB
}

func NewTournamentService(
	r *repository.TournamentRepository,
	bracketBuilder *BracketBuilder,
	bracketRules *BracketRulesService,
	bracketRepo *repository.BracketRepository,
	clubRepo *repository.ClubRepository,
	branchRepo *repository.ClubBranchRepository,
	matchRepo *repository.MatchRepository,
	playerStats *PlayerStatsService,
	subscriptionRepo *repository.SubscriptionRepository,
	hub *ws.Hub,
	db *gorm.DB,
) *TournamentService {
	return &TournamentService{
		repo:             r,
		bracketBuilder:   bracketBuilder,
		bracketRules:     bracketRules,
		bracketRepo:      bracketRepo,
		clubRepo:         clubRepo,
		branchRepo:       branchRepo,
		matchRepo:        matchRepo,
		playerStats:      playerStats,
		subscriptionRepo: subscriptionRepo,
		hub:              hub,
		db:               db,
	}
}

func (s *TournamentService) CreateTournament(
	req *tournament.CreateTournamentRequest,
	userID int64,
) (*tournament.TournamentResponse, error) {
	if err := requireActiveOrganizerSubscription(s.subscriptionRepo, userID); err != nil {
		return nil, err
	}

	req.BilliardType = normalizeTournamentTextValue(req.BilliardType)
	if !domain.IsValidBilliardType(req.BilliardType) {
		return nil, httpx.ErrBadRequest("Тип бильярда должен быть: russian_pyramid или heyball")
	}
	req.Scale = normalizeTournamentTextValue(req.Scale)
	if !domain.IsValidTournamentScale(req.Scale) {
		return nil, httpx.ErrBadRequest("Масштаб турнира должен быть: open, city, regional или national")
	}

	club, err := s.clubRepo.GetByID(req.ClubID)
	if err != nil {
		return nil, httpx.ErrNotFound("club")
	}

	if !isClubManager(club, userID) {
		return nil, httpx.ErrForbidden()
	}

	br, err := s.branchRepo.GetByID(req.BranchID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("branch")
		}
		return nil, err
	}
	if br.ClubID != req.ClubID {
		return nil, httpx.ErrBadRequest("филиал не принадлежит выбранному клубу")
	}

	model := mapper.ToTournamentModel(req, time.Now())

	model.Slug, err = slug.EnsureUnique(model.Title, s.repo.IsSlugTaken)
	if err != nil {
		return nil, err
	}

	created, err := s.repo.Create(model)
	if err != nil {
		return nil, err
	}

	bracket := &domain.Bracket{
		TournamentID: created.ID,
		Type:         domain.BracketSingleElimination,
		IsLocked:     false,
	}

	if req.Bracket != nil {
		b := req.Bracket
		if b.MatchesRule != nil {
			bracket.MatchesRule = domain.MatchesRule(*b.MatchesRule)
		}
		if b.TargetValue != nil {
			bracket.TargetValue = *b.TargetValue
		}
		if b.HasThirdPlace != nil {
			bracket.HasThirdPlace = *b.HasThirdPlace
		}
		if b.Type != nil {
			bracket.Type = domain.BracketType(*b.Type)
		}
	}

	_, err = s.bracketRepo.CreateBracket(bracket)
	if err != nil {
		return nil, err
	}

	res := mapper.ToTournamentResponse(created)
	return &res, nil
}

func (s *TournamentService) GetAll(q tournament.ListQuery) (*tournament.PaginatedTournaments, error) {
	normalizeTournamentPagination(&q)

	tours, total, err := s.repo.GetAll(q)
	if err != nil {
		return nil, err
	}

	data := make([]tournament.TournamentListResponse, 0, len(tours))
	for i := range tours {
		data = append(data, mapper.ToTournamentList(&tours[i]))
	}

	totalPages := int(total) / q.Limit
	if int(total)%q.Limit != 0 {
		totalPages++
	}

	return &tournament.PaginatedTournaments{
		Data: data,
		Meta: tournament.PaginationMeta{
			Total:       total,
			Page:        q.Page,
			Limit:       q.Limit,
			TotalPages:  totalPages,
			HasNextPage: q.Page < totalPages,
			HasPrevPage: q.Page > 1,
		},
	}, nil
}

func normalizeTournamentPagination(q *tournament.ListQuery) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.Limit < 1 {
		q.Limit = 20
	}
	if q.Limit > 100 {
		q.Limit = 100
	}
}

func (s *TournamentService) GetByID(id int64) (tournament.TournamentResponse, error) {
	t, err := s.getTournamentByID(id)
	if err != nil {
		return tournament.TournamentResponse{}, err
	}

	return mapper.ToTournamentResponse(t), nil
}

func (s *TournamentService) GetBySlug(slug string) (tournament.TournamentResponse, error) {
	t, err := s.repo.GetBySlug(slug)
	if err != nil {
		return tournament.TournamentResponse{}, httpx.ErrNotFound("tournament")
	}

	return mapper.ToTournamentResponse(t), nil
}

func (s *TournamentService) Update(
	id int64,
	userID int64,
	req tournament.UpdateTournamentRequest,
) (*tournament.TournamentResponse, error) {
	if err := requireActiveOrganizerSubscription(s.subscriptionRepo, userID); err != nil {
		return nil, err
	}

	tour, err := s.getTournamentByID(id)
	if err != nil {
		return nil, err
	}

	if !isTourClubManager(tour, userID) {
		return nil, httpx.ErrForbidden()
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return nil, errors.New("Турнир нельзя изменить")
	}

	updates := map[string]interface{}{}

	if req.Title != nil {
		updates["title"] = *req.Title
	}

	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.BilliardType != nil {
		v := normalizeTournamentTextValue(*req.BilliardType)
		if !domain.IsValidBilliardType(v) {
			return nil, httpx.ErrBadRequest("Тип бильярда должен быть: russian_pyramid или heyball")
		}
		updates["billiard_type"] = v
	}
	if req.Scale != nil {
		v := normalizeTournamentTextValue(*req.Scale)
		if !domain.IsValidTournamentScale(v) {
			return nil, httpx.ErrBadRequest("Масштаб турнира должен быть: open, city, regional или national")
		}
		updates["scale"] = v
	}

	if req.StartDate != nil {
		updates["start_date"] = *req.StartDate
	}

	effectiveClubID := tour.ClubID
	if req.ClubID != nil {
		effectiveClubID = *req.ClubID
		updates["club_id"] = *req.ClubID
	}

	if req.BranchID != nil || req.ClubID != nil {
		var targetBranchID int64
		switch {
		case req.BranchID != nil:
			targetBranchID = *req.BranchID
		case req.ClubID != nil:
			primary, err := s.branchRepo.GetPrimaryByClubID(*req.ClubID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, httpx.ErrBadRequest("у клуба нет филиала для привязки турнира")
				}
				return nil, err
			}
			targetBranchID = primary.ID
		default:
			targetBranchID = 0
		}
		if targetBranchID != 0 {
			br, err := s.branchRepo.GetByID(targetBranchID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, httpx.ErrNotFound("branch")
				}
				return nil, err
			}
			if br.ClubID != effectiveClubID {
				return nil, httpx.ErrBadRequest("филиал не принадлежит выбранному клубу")
			}
			updates["branch_id"] = targetBranchID
		}
	}

	if req.CoverURL != nil {
		v := strings.TrimSpace(*req.CoverURL)
		if v == "" {
			updates["cover_url"] = nil
		} else {
			updates["cover_url"] = v
		}
	}

	updates["updated_at"] = gorm.Expr("NOW()")

	var bracketUpdates = map[string]interface{}{}

	if req.Bracket != nil {
		bracket := req.Bracket

		if bracket.MatchesRule != nil {
			bracketUpdates["matches_rule"] = *bracket.MatchesRule
		}
		if bracket.TargetValue != nil {
			bracketUpdates["target_value"] = *bracket.TargetValue
		}
		if bracket.HasThirdPlace != nil {
			bracketUpdates["has_third_place"] = *bracket.HasThirdPlace
		}
		if bracket.Type != nil {
			bracketUpdates["type"] = *bracket.Type
		}

		bracketUpdates["updated_at"] = gorm.Expr("NOW()")
	}

	if (len(updates) + len(bracketUpdates)) == 0 {
		return nil, errors.New("Нет данных для обновления")
	}

	if len(updates) != 0 {
		if err := s.repo.Update(id, updates); err != nil {
			return nil, err
		}
	}

	updatedTour, err := s.getTournamentByID(id)
	if err != nil {
		return nil, err
	}

	var bracketID = updatedTour.Bracket.ID

	if len(bracketUpdates) != 0 {
		if err := s.bracketRepo.Update(bracketID, bracketUpdates); err != nil {
			return nil, err
		}
		if err := s.clearOpenBracket(id); err != nil {
			return nil, err
		}
	}

	if len(updates) != 0 || len(bracketUpdates) != 0 {
		s.publishTournamentUpdated(id, string(updatedTour.Status))
	}

	tResponse := mapper.ToTournamentResponse(updatedTour)

	return &tResponse, nil
}

func (s *TournamentService) Delete(tournamentID int64, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !isTourClubManager(tour, userID) {
		return httpx.ErrForbidden()
	}

	return s.repo.Delete(tournamentID)
}

func (s *TournamentService) RegisterUser(tournamentID, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return errors.New("Регистрация на турнир закрыта")
	}

	var count int64
	err = s.repo.CountParticipant(tournamentID, userID, &count)
	if err != nil {
		return err
	}

	if count > 0 {
		return errors.New("Вы уже зарегистрированы на этот турнир")
	}

	if err := s.repo.AddPlayer(tournamentID, userID); err != nil {
		return err
	}

	if err := s.clearOpenBracket(tournamentID); err != nil {
		return err
	}

	s.publishTournamentParticipantsUpdated(tournamentID)

	return nil
}

func (s *TournamentService) UnRegisterUser(tournamentID, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if tour.Status == domain.TournamentStatusFinished {
		return errors.New("Турнир завершён")
	}

	var count int64
	err = s.repo.CountParticipant(tournamentID, userID, &count)
	if err != nil {
		return err
	}

	if count == 0 {
		return errors.New("Вы не зарегистрированы на этот турнир")
	}

	if err := s.repo.RemovePlayer(tournamentID, userID); err != nil {
		return err
	}

	if tour.Status == domain.TournamentStatusUpcoming {
		if err := s.clearOpenBracket(tournamentID); err != nil {
			return err
		}
	}

	s.publishTournamentParticipantsUpdated(tournamentID)

	return nil
}

func (s *TournamentService) UpdateParticipantSeeds(tournamentID, userID int64, order []int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !isTourClubManager(tour, userID) {
		return httpx.ErrForbidden()
	}

	if tour.Status == domain.TournamentStatusFinished {
		return errors.New("Турнир завершён")
	}

	participants, err := s.repo.GetParticipants(tournamentID)
	if err != nil {
		return err
	}

	if err := validateParticipantOrder(order, participants); err != nil {
		return err
	}

	if err := s.repo.UpdateSeeds(tournamentID, order); err != nil {
		return err
	}

	s.publishTournamentParticipantsUpdated(tournamentID)

	return nil
}

func validateParticipantOrder(order []int64, participants []domain.TournamentParticipant) error {
	if len(order) != len(participants) {
		return httpx.ErrBadRequest("Порядок должен содержать всех участников ровно один раз")
	}

	known := make(map[int64]bool, len(participants))
	for _, p := range participants {
		known[p.UserID] = true
	}

	seen := make(map[int64]bool, len(order))
	for _, uid := range order {
		if !known[uid] {
			return httpx.ErrBadRequest("Порядок содержит неизвестного участника")
		}
		if seen[uid] {
			return httpx.ErrBadRequest("Порядок содержит дубликат участника")
		}
		seen[uid] = true
	}

	return nil
}

func (s *TournamentService) StartTournament(tournamentID, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !isTourClubManager(tour, userID) {
		return httpx.ErrForbidden()
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return errors.New("Турнир нельзя запустить")
	}

	bracket, err := s.repo.GetBracketByTournamentID(tournamentID)
	if err != nil {
		return err
	}

	matches, err := s.repo.GetMatchesByBracketId(bracket.ID)
	if err != nil {
		return err
	}
	if len(matches) == 0 {
		return errors.New("Сгенерируйте сетку перед запуском турнира")
	}

	if err := s.repo.LockBracket(bracket.ID); err != nil {
		return err
	}

	if err := s.repo.UpdateStatus(tournamentID, string(domain.TournamentStatusOngoing)); err != nil {
		return err
	}

	s.publishTournamentUpdated(tournamentID, string(domain.TournamentStatusOngoing))

	return nil
}

func (s *TournamentService) FinishTournament(tournamentID, userID int64) (*tournament.FinishTournamentResponse, error) {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return nil, err
	}

	if !isTourClubManager(tour, userID) {
		return nil, httpx.ErrForbidden()
	}

	if tour.Status != domain.TournamentStatusOngoing {
		return nil, errors.New("Турнир нельзя завершить")
	}

	bracket := tour.Bracket
	var resp *tournament.FinishTournamentResponse

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.repo.UpdateStatusTx(tx, tournamentID, string(domain.TournamentStatusFinished)); err != nil {
			return err
		}
		matches, err := s.repo.GetMatchesByBracketIdTx(tx, bracket.ID)
		if err != nil {
			return err
		}
		if err := s.playerStats.ApplyTournamentFinishTx(tx, tour, matches); err != nil {
			return err
		}
		resp = buildFinishTournamentResponse(tour, matches)
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.publishTournamentUpdated(tournamentID, string(domain.TournamentStatusFinished))

	return resp, nil
}

func (s *TournamentService) getTournamentByID(tournamentID int64) (*domain.Tournament, error) {
	tour, err := s.repo.GetByID(tournamentID)
	if err != nil {
		return nil, errors.New("Турнир не найден")
	}
	return tour, nil
}

func (s *TournamentService) GetBracket(tournamentID int64) (tournament.BracketResponse, error) {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return tournament.BracketResponse{}, err
	}

	bracket := tour.Bracket

	matches, err := s.repo.GetMatchesByBracketId(bracket.ID)
	if err != nil {
		return tournament.BracketResponse{}, err
	}

	return mapper.ToBracketResponse(bracket, matches), nil
}

// PreviewBracket builds an in-memory bracket for the given variant (or an
// explicit slot layout) without persisting anything. Manager only.
func (s *TournamentService) PreviewBracket(
	tournamentID, userID int64,
	variant string,
	explicitSlots []int64,
) (tournament.BracketResponse, []int64, error) {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return tournament.BracketResponse{}, nil, err
	}

	if !isTourClubManager(tour, userID) {
		return tournament.BracketResponse{}, nil, httpx.ErrForbidden()
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return tournament.BracketResponse{}, nil, httpx.ErrBadRequest("Сетку можно сгенерировать только до начала турнира")
	}

	participants, err := s.repo.GetParticipants(tournamentID)
	if err != nil {
		return tournament.BracketResponse{}, nil, err
	}

	if len(participants) < 2 {
		return tournament.BracketResponse{}, nil, httpx.ErrBadRequest("необходимо как минимум 2 участника")
	}

	size := nextPowerOfTwo(len(participants))

	var slots []int64
	if len(explicitSlots) > 0 {
		if err := validateSlots(explicitSlots, participants, size); err != nil {
			return tournament.BracketResponse{}, nil, err
		}
		slots = explicitSlots
	} else {
		if !IsValidSeedVariant(variant) {
			return tournament.BracketResponse{}, nil, httpx.ErrBadRequest("Вариант должен быть: strength, random или split")
		}
		slots = ComputeSlots(participants, SeedVariant(variant), size)
	}

	bracket := tour.Bracket
	matches := s.bracketBuilder.BuildFromSlots(slots, bracket)
	linkPreviewMatches(matches, bracket.Type)

	return mapper.ToBracketResponse(bracket, matches), slots, nil
}

// SaveBracket persists the chosen slot layout. Manager only, before the
// tournament starts.
func (s *TournamentService) SaveBracket(tournamentID, userID int64, slots []int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !isTourClubManager(tour, userID) {
		return httpx.ErrForbidden()
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return httpx.ErrBadRequest("Сетку можно сгенерировать только до начала турнира")
	}

	bracket := tour.Bracket
	if bracket.IsLocked {
		return errors.New("Сетка заблокирована")
	}

	participants, err := s.repo.GetParticipants(tournamentID)
	if err != nil {
		return err
	}

	if err := validateSlots(slots, participants, nextPowerOfTwo(len(participants))); err != nil {
		return err
	}

	matches := s.bracketBuilder.BuildFromSlots(slots, bracket)
	if len(matches) == 0 {
		return httpx.ErrBadRequest("Нет данных для построения сетки")
	}

	if err := s.matchRepo.DeleteByBracketID(bracket.ID); err != nil {
		return err
	}
	if err := s.matchRepo.ReplaceByBracketID(bracket.ID, matches); err != nil {
		return err
	}
	if err := s.bracketRules.ApplyGraphLinks(bracket, matches); err != nil {
		return err
	}
	if err := s.bracketRules.AutoAdvanceVirtualByes(bracket.ID); err != nil {
		return err
	}

	s.publishTournamentBracketUpdated(tournamentID)

	return nil
}

func validateSlots(slots []int64, participants []domain.TournamentParticipant, size int) error {
	if len(slots) != size {
		return httpx.ErrBadRequest("Количество слотов должно соответствовать размеру сетки")
	}

	known := make(map[int64]bool, len(participants))
	for _, p := range participants {
		known[p.UserID] = true
	}

	seen := make(map[int64]bool, len(participants))
	nonZero := 0
	for _, uid := range slots {
		if uid == 0 {
			continue
		}
		nonZero++
		if !known[uid] {
			return httpx.ErrBadRequest("Слоты содержат неизвестного участника")
		}
		if seen[uid] {
			return httpx.ErrBadRequest("Слоты содержат дубликат участника")
		}
		seen[uid] = true
	}

	if nonZero != len(participants) {
		return httpx.ErrBadRequest("Слоты должны содержать каждого участника ровно один раз")
	}

	for i := 0; i+1 < len(slots); i += 2 {
		if slots[i] == 0 && slots[i+1] == 0 {
			return httpx.ErrBadRequest("В матче не может быть двух пропусков")
		}
	}

	return nil
}

// clearOpenBracket removes generated matches of an unlocked bracket so the
// organizer regenerates it after the roster or configuration changed.
func (s *TournamentService) clearOpenBracket(tournamentID int64) error {
	bracket, err := s.repo.GetBracketByTournamentID(tournamentID)
	if err != nil {
		return err
	}

	if bracket.IsLocked {
		return nil
	}

	if err := s.matchRepo.DeleteByBracketID(bracket.ID); err != nil {
		return err
	}

	s.publishTournamentBracketUpdated(tournamentID)

	return nil
}

func (s *TournamentService) publishTournamentUpdated(tournamentID int64, status string) {
	if s.hub == nil {
		return
	}
	s.hub.Publish(ws.TournamentRoom(tournamentID), ws.EventTournamentUpdated, map[string]any{
		"tournamentId": tournamentID,
		"status":       status,
	})
}

func (s *TournamentService) publishTournamentParticipantsUpdated(tournamentID int64) {
	if s.hub == nil {
		return
	}
	s.hub.Publish(ws.TournamentRoom(tournamentID), ws.EventTournamentParticipantsUpdated, map[string]any{
		"tournamentId": tournamentID,
	})
}

func (s *TournamentService) publishTournamentBracketUpdated(tournamentID int64) {
	if s.hub == nil {
		return
	}
	s.hub.Publish(ws.TournamentRoom(tournamentID), ws.EventTournamentBracketUpdated, map[string]any{
		"tournamentId": tournamentID,
	})
}

func isTourClubManager(tour *domain.Tournament, userID int64) bool {
	return isClubManager(&tour.Club, userID)
}

func buildFinishTournamentResponse(
	tour *domain.Tournament,
	matches []domain.Match,
) *tournament.FinishTournamentResponse {
	resp := &tournament.FinishTournamentResponse{TournamentID: tour.ID}
	byUser := make(map[int64]domain.TournamentParticipant, len(tour.Participants))
	for _, p := range tour.Participants {
		byUser[p.UserID] = p
	}

	setPlace := func(dst **tournament.PlaceEntry, uid *int64) {
		if uid == nil {
			return
		}
		entry := tournament.PlaceEntry{UserID: *uid}
		if p, ok := byUser[*uid]; ok {
			entry.FirstName = p.User.FirstName
			entry.LastName = p.User.LastName
		}
		*dst = &entry
	}

	top1ID, top2ID, top3ID := resolvePodiumUserIDs(tour, matches)
	setPlace(&resp.Top1, top1ID)
	setPlace(&resp.Top2, top2ID)
	setPlace(&resp.Top3, top3ID)

	return resp
}

func loserByWinner(m *domain.Match, winnerID *int64) *int64 {
	if m == nil || winnerID == nil {
		return nil
	}
	if m.Player1ID != nil && *m.Player1ID != *winnerID {
		return m.Player1ID
	}
	if m.Player2ID != nil && *m.Player2ID != *winnerID {
		return m.Player2ID
	}
	return nil
}

func normalizeTournamentTextValue(v string) string {
	return strings.ToLower(strings.TrimSpace(v))
}
