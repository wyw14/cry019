package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry019/internal/domain"
)

func (s *Store) CreateLead(ctx context.Context, lead domain.Lead) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.leads[lead.ID]; exists {
		return domain.ErrConflict
	}
	s.leads[lead.ID] = cloneLead(lead)
	return nil
}

func (s *Store) UpdateLead(ctx context.Context, lead domain.Lead) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.leads[lead.ID]; !exists {
		return domain.ErrNotFound
	}
	s.leads[lead.ID] = cloneLead(lead)
	return nil
}

func (s *Store) LeadByID(ctx context.Context, id string) (domain.Lead, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Lead{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	lead, ok := s.leads[id]
	if !ok {
		return domain.Lead{}, domain.ErrNotFound
	}
	return cloneLead(lead), nil
}

func (s *Store) ListLeads(ctx context.Context, caseFileID string) ([]domain.Lead, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Lead, 0, len(s.leads))
	for _, lead := range s.leads {
		if lead.CaseFileID == caseFileID && lead.DeletedAt == nil {
			items = append(items, cloneLead(lead))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.leads[comment.LeadID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.LeadID] = append(s.comments[comment.LeadID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, leadID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[leadID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.CaseFileID] = append(s.activities[activity.CaseFileID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, caseFileID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[caseFileID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
