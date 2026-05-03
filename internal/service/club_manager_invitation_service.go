package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

const clubManagerInvitationTTL = 72 * time.Hour

type ClubManagerInvitationService struct {
	invRepo   *repository.ClubManagerInvitationRepository
	clubRepo  *repository.ClubRepository
	userRepo  *repository.UserRepository
	notifRepo *repository.NotificationRepository
}

func NewClubManagerInvitationService(
	invRepo *repository.ClubManagerInvitationRepository,
	clubRepo *repository.ClubRepository,
	userRepo *repository.UserRepository,
	notifRepo *repository.NotificationRepository,
) *ClubManagerInvitationService {
	return &ClubManagerInvitationService{
		invRepo:   invRepo,
		clubRepo:  clubRepo,
		userRepo:  userRepo,
		notifRepo: notifRepo,
	}
}

func (s *ClubManagerInvitationService) Create(clubID, senderID, recipientID int64) (*club.ManagerInvitationResponse, error) {
	if senderID == recipientID {
		return nil, httpx.ErrBadRequest("cannot invite yourself")
	}

	clubRow, err := s.clubRepo.GetByID(clubID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("club")
		}
		return nil, err
	}

	if !userManagesClub(clubRow, senderID) {
		return nil, httpx.ErrForbidden()
	}

	recipient, err := s.userRepo.GetByID(recipientID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("user")
		}
		return nil, err
	}

	if recipient.Type != domain.UserTypeJuridical {
		return nil, httpx.ErrBadRequest("user must have juridical status")
	}

	if userManagesClub(clubRow, recipientID) {
		return nil, httpx.ErrBadRequest("user is already a club manager")
	}

	now := time.Now()
	active, err := s.invRepo.HasActivePending(clubID, recipientID, now)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, httpx.ErrBadRequest("active invitation for this user and club already exists")
	}

	expiresAt := now.Add(clubManagerInvitationTTL)

	inv := &domain.ClubManagerInvitation{
		ClubID:      clubID,
		SenderID:    senderID,
		RecipientID: recipientID,
		Status:      domain.ClubManagerInvitationPending,
		ExpiresAt:   expiresAt,
	}

	if err := s.invRepo.Create(inv); err != nil {
		return nil, err
	}

	created, err := s.invRepo.GetByID(inv.ID)
	if err != nil {
		return nil, err
	}

	title := "Приглашение руководить клубом"
	msg := fmt.Sprintf(
		"%s %s приглашает вас стать руководителем клуба «%s». Заявка действительна до %s.",
		created.Sender.FirstName, created.Sender.LastName, created.Club.Name,
		expiresAt.Format(time.RFC3339),
	)
	if err := s.notifRepo.Create(created.RecipientID, title, msg); err != nil {
		return nil, err
	}

	resp := mapper.ToManagerInvitationResponse(created)
	return &resp, nil
}

func userManagesClub(c *domain.Club, userID int64) bool {
	for _, m := range c.Managers {
		if m.ID == userID {
			return true
		}
	}
	return false
}

func (s *ClubManagerInvitationService) Respond(invitationID, actingUserID int64, status domain.ClubManagerInvitationStatus) error {
	if !domain.IsValidClubManagerInvitationRecipientResponse(status) {
		return httpx.ErrBadRequest("status must be approved or rejected")
	}

	inv, err := s.invRepo.GetByID(invitationID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("invitation")
		}
		return err
	}

	if inv.RecipientID != actingUserID {
		return httpx.ErrForbidden()
	}

	if inv.Status != domain.ClubManagerInvitationPending {
		return httpx.ErrBadRequest("invitation already processed")
	}

	now := time.Now()
	if now.After(inv.ExpiresAt) {
		return httpx.ErrBadRequest("invitation has expired")
	}

	clubName := inv.Club.Name
	senderID := inv.SenderID

	if status == domain.ClubManagerInvitationRejected {
		if err := s.invRepo.UpdateStatusTx(s.userRepo.GetDB(), invitationID, domain.ClubManagerInvitationRejected); err != nil {
			return err
		}
		title := "Ответ по заявке на руководство клубом"
		msg := fmt.Sprintf("Пользователь отклонил приглашение стать руководителем клуба «%s».", clubName)
		return s.notifRepo.Create(senderID, title, msg)
	}

	return s.userRepo.Transaction(func(txRepo *repository.UserRepository) error {
		tx := txRepo.GetDB()
		txClubRepo := repository.NewClubRepository(tx)
		if err := txClubRepo.AddManager(inv.ClubID, inv.RecipientID); err != nil {
			return err
		}
		if err := s.invRepo.UpdateStatusTx(tx, invitationID, domain.ClubManagerInvitationApproved); err != nil {
			return err
		}
		title := "Ответ по заявке на руководство клубом"
		msg := fmt.Sprintf("Пользователь принял приглашение стать руководителем клуба «%s».", clubName)
		return s.notifRepo.CreateTx(tx, senderID, title, msg)
	})
}

func (s *ClubManagerInvitationService) ListIncoming(userID int64) ([]club.ManagerInvitationResponse, error) {
	list, err := s.invRepo.ListIncoming(userID)
	if err != nil {
		return nil, err
	}
	out := make([]club.ManagerInvitationResponse, 0, len(list))
	for i := range list {
		r := mapper.ToManagerInvitationResponse(&list[i])
		out = append(out, r)
	}
	return out, nil
}

func (s *ClubManagerInvitationService) ListOutgoing(userID int64) ([]club.ManagerInvitationResponse, error) {
	list, err := s.invRepo.ListOutgoing(userID)
	if err != nil {
		return nil, err
	}
	out := make([]club.ManagerInvitationResponse, 0, len(list))
	for i := range list {
		r := mapper.ToManagerInvitationResponse(&list[i])
		out = append(out, r)
	}
	return out, nil
}

func (s *ClubManagerInvitationService) Revoke(invitationID, senderID int64) error {
	inv, err := s.invRepo.GetByID(invitationID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("invitation")
		}
		return err
	}

	if inv.SenderID != senderID {
		return httpx.ErrForbidden()
	}

	if inv.Status != domain.ClubManagerInvitationPending {
		return httpx.ErrBadRequest("invitation already processed")
	}

	return s.invRepo.UpdateStatus(invitationID, domain.ClubManagerInvitationCancelled)
}
