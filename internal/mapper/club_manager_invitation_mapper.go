package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
)

func ToManagerInvitationResponse(inv *domain.ClubManagerInvitation) club.ManagerInvitationResponse {
	out := club.ManagerInvitationResponse{
		ID:          inv.ID,
		ClubID:      inv.ClubID,
		ClubName:    inv.Club.Name,
		SenderID:    inv.SenderID,
		RecipientID: inv.RecipientID,
		Status:      string(inv.Status),
		CreatedAt:   inv.CreatedAt,
		UpdatedAt:   inv.UpdatedAt,
		ExpiresAt:   inv.ExpiresAt,
	}
	if inv.Sender.ID != 0 {
		out.Sender = &club.ClubManagerDTO{
			ID:        inv.Sender.ID,
			FirstName: inv.Sender.FirstName,
			LastName:  inv.Sender.LastName,
			PhotoURL:  inv.Sender.PhotoURL,
		}
	}
	if inv.Recipient.ID != 0 {
		out.Recipient = &club.ClubManagerDTO{
			ID:        inv.Recipient.ID,
			FirstName: inv.Recipient.FirstName,
			LastName:  inv.Recipient.LastName,
			PhotoURL:  inv.Recipient.PhotoURL,
		}
	}
	return out
}

func ToJuridicalSearchItems(users []domain.User) []club.JuridicalUserSearchItem {
	out := make([]club.JuridicalUserSearchItem, 0, len(users))
	for i := range users {
		u := &users[i]
		out = append(out, club.JuridicalUserSearchItem{
			ID:        u.ID,
			FirstName: u.FirstName,
			LastName:  u.LastName,
			PhotoURL:  u.PhotoURL,
		})
	}
	return out
}
