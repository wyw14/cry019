package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry019/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, caseFileID string, filter SearchFilter) ([]domain.Lead, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, caseFileID, actorID)
	leads, err := s.repo.ListLeads(ctx, caseFileID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.Lead, 0, len(leads))
	for _, lead := range leads {
		if !domain.CanViewLead(actor, lead, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(lead.Title+" "+lead.Body), query) {
			continue
		}
		if filter.AuthorID != "" && lead.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && lead.Status != filter.Status {
			continue
		}
		if filter.From != nil && lead.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && lead.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(lead.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, lead)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.Lead{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, caseFileID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, caseFileID, actorID)
	items, err := s.repo.ListActivities(ctx, caseFileID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.LeadID == "" {
			visible = append(visible, item)
			continue
		}
		lead, err := s.repo.LeadByID(ctx, item.LeadID)
		if err == nil && domain.CanViewLead(actor, lead, &member) {
			visible = append(visible, item)
		}
	}
	return visible, nil
}

func (s *DiscoveryService) CaseFileStats(ctx context.Context, actorID, caseFileID string, now time.Time) (domain.Stats, error) {
	leads, err := s.Search(ctx, actorID, caseFileID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleLeads: len(leads)}
	for _, lead := range leads {
		if lead.Status == domain.LeadPublished {
			stats.Published++
		}
		if lead.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[lead.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, lead.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
