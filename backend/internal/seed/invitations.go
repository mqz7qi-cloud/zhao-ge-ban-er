package seed

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"zhaogeban/backend/internal/model"
)

var seedInvitationStatusPattern = []string{
	model.InvitationStatusAccepted,
	model.InvitationStatusAccepted,
	model.InvitationStatusAccepted,
	model.InvitationStatusPending,
	model.InvitationStatusPending,
	model.InvitationStatusRejected,
}

func buildSeedInvitations(posts []model.Post, participants []model.PostParticipant, users []model.User, now int64) []model.PostInvitation {
	activeUsers := make([]model.User, 0, len(users))
	for _, user := range users {
		if user.Role != model.UserRoleUser || user.DeletedAt > 0 {
			continue
		}
		activeUsers = append(activeUsers, user)
	}
	if len(activeUsers) < len(seedInvitationStatusPattern)+1 {
		return nil
	}

	participantIDsByPost := make(map[string][]string)
	participantSetByPost := make(map[string]map[string]struct{})
	for _, participant := range participants {
		if participant.PostID == "" || participant.UserID == "" {
			continue
		}
		if participant.Status != "" && participant.Status != "active" {
			continue
		}
		participantIDsByPost[participant.PostID] = append(participantIDsByPost[participant.PostID], participant.UserID)
		if participantSetByPost[participant.PostID] == nil {
			participantSetByPost[participant.PostID] = map[string]struct{}{}
		}
		participantSetByPost[participant.PostID][participant.UserID] = struct{}{}
	}
	for postID := range participantIDsByPost {
		sort.Strings(participantIDsByPost[postID])
	}

	invitations := make([]model.PostInvitation, 0, len(posts)*len(seedInvitationStatusPattern))
	for postIndex, post := range posts {
		if post.ID == "" || post.AuthorID == "" || post.DeletedAt > 0 || post.CancelledAt > 0 || post.Status != "open" {
			continue
		}
		postInvitations := seedInvitationsForPost(postIndex, post, activeUsers, participantIDsByPost[post.ID], participantSetByPost[post.ID], now)
		invitations = append(invitations, postInvitations...)
	}
	return invitations
}

func seedInvitationsForPost(postIndex int, post model.Post, users []model.User, participantIDs []string, participantSet map[string]struct{}, now int64) []model.PostInvitation {
	used := map[string]struct{}{post.AuthorID: {}}
	for participantID := range participantSet {
		used[participantID] = struct{}{}
	}

	type invitationCandidate struct {
		UserID string
		Status string
	}
	candidates := make([]invitationCandidate, 0, len(seedInvitationStatusPattern))
	for _, participantID := range participantIDs {
		if participantID == post.AuthorID {
			continue
		}
		candidates = append(candidates, invitationCandidate{
			UserID: participantID,
			Status: model.InvitationStatusAccepted,
		})
		if len(candidates) == 3 {
			break
		}
	}

	pendingAndRejected := seedInvitationStatusPattern[3:]
	for _, status := range pendingAndRejected {
		userID := nextSeedInviteeID(users, used, postIndex+len(candidates)*11)
		if userID == "" {
			break
		}
		used[userID] = struct{}{}
		candidates = append(candidates, invitationCandidate{
			UserID: userID,
			Status: status,
		})
	}

	rows := make([]model.PostInvitation, 0, len(candidates))
	for index, candidate := range candidates {
		createdAt := post.CreatedAt + int64((index+1)*9)*int64(time.Minute/time.Millisecond)
		if createdAt <= 0 {
			createdAt = now + int64(index)
		}
		respondedAt := int64(0)
		updatedAt := createdAt
		if candidate.Status != model.InvitationStatusPending {
			respondedAt = createdAt + int64((index+1)*15)*int64(time.Minute/time.Millisecond)
			updatedAt = respondedAt
		}
		rows = append(rows, model.PostInvitation{
			ID:          fmt.Sprintf("invite_%s_%02d", sanitizeSeedID(post.ID), index+1),
			PostID:      post.ID,
			InviterID:   post.AuthorID,
			InviteeID:   candidate.UserID,
			Message:     "这个活动很适合你，一起来吗？",
			Status:      candidate.Status,
			RespondedAt: respondedAt,
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
		})
	}
	return rows
}

func nextSeedInviteeID(users []model.User, used map[string]struct{}, seed int) string {
	if len(users) == 0 {
		return ""
	}
	start := positiveModulo(seed*7+3, len(users))
	for offset := 0; offset < len(users); offset++ {
		user := users[(start+offset)%len(users)]
		if _, ok := used[user.ID]; ok {
			continue
		}
		return user.ID
	}
	return ""
}

func sanitizeSeedID(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "post_")
	value = strings.ReplaceAll(value, "-", "_")
	if value == "" {
		return "seed"
	}
	return value
}
