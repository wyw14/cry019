package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry019/internal/domain"
)

type CaseFileService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewCaseFileService(repo Repository, clock Clock, ids IDGenerator) *CaseFileService {
	return &CaseFileService{repo: repo, clock: clock, ids: ids}
}

func (s *CaseFileService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.CaseFile, error) {
	if strings.TrimSpace(name) == "" {
		return domain.CaseFile{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.CaseFile{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateCaseFile(ctx, ws); err != nil {
		return domain.CaseFile{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{CaseFileID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.CaseFile{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CaseFileID: ws.ID, Action: "caseFile.create", TargetType: "caseFile", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *CaseFileService) Invite(ctx context.Context, actorID, caseFileID, email string, role domain.CaseFileRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, caseFileID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageCaseFile(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), CaseFileID: caseFileID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CaseFileID: caseFileID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *CaseFileService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{CaseFileID: invite.CaseFileID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *CaseFileService) TransferOwnership(ctx context.Context, actorID, caseFileID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, caseFileID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, caseFileID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	caseFile, err := s.repo.CaseFileByID(ctx, caseFileID)
	if err != nil {
		return err
	}
	caseFile.OwnerID = targetID
	caseFile.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateCaseFile(ctx, caseFile); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CaseFileID: caseFileID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
