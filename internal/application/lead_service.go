package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry019/internal/domain"
)

type LeadService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateLeadInput struct {
	CaseFileID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.LeadVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewLeadService(repo Repository, clock Clock, ids IDGenerator) *LeadService {
	return &LeadService{repo: repo, clock: clock, ids: ids}
}

func (s *LeadService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateLeadInput, meta RequestMeta) (domain.Lead, error) {
	member, err := s.repo.Membership(ctx, in.CaseFileID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.Lead{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.Lead{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.CaseFileID, actorID, "lead.create", idempotencyKey)
	leadID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		lead := domain.Lead{ID: s.ids.New(), CaseFileID: in.CaseFileID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.LeadDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateLead(ctx, lead); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), CaseFileID: in.CaseFileID, ActorID: actorID, LeadID: lead.ID, Kind: "lead.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CaseFileID: in.CaseFileID, Action: "lead.create", TargetType: "lead", TargetID: lead.ID, RequestID: meta.RequestID, CreatedAt: now})
		return lead.ID, nil
	})
	if err != nil {
		return domain.Lead{}, err
	}
	return s.repo.LeadByID(ctx, leadID)
}

func (s *LeadService) Transition(ctx context.Context, actorID, leadID string, to domain.LeadStatus, meta RequestMeta) (domain.Lead, error) {
	lead, err := s.repo.LeadByID(ctx, leadID)
	if err != nil {
		return domain.Lead{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Lead{}, err
	}
	member, _ := s.repo.Membership(ctx, lead.CaseFileID, actorID)
	if !domain.CanEditLead(actor, lead, &member) || !lead.CanTransition(to) {
		return domain.Lead{}, domain.ErrForbidden
	}
	lead.Status = to
	lead.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateLead(ctx, lead); err != nil {
		return domain.Lead{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), CaseFileID: lead.CaseFileID, ActorID: actorID, LeadID: lead.ID, Kind: "lead." + string(to), CreatedAt: lead.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, CaseFileID: lead.CaseFileID, Action: "lead.transition", TargetType: "lead", TargetID: lead.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: lead.UpdatedAt})
	return lead, nil
}
