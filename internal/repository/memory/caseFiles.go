package memory

import (
	"context"
	"errors"

	"github.com/wyw14/cry019/internal/domain"
)

func (s *Store) CreateCaseFile(ctx context.Context, ws domain.CaseFile) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.caseFiles[ws.ID]; exists {
		return domain.ErrConflict
	}
	s.caseFiles[ws.ID] = ws
	return nil
}

func (s *Store) UpdateCaseFile(ctx context.Context, ws domain.CaseFile) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.caseFiles[ws.ID]; !exists {
		return domain.ErrNotFound
	}
	s.caseFiles[ws.ID] = ws
	return nil
}

func (s *Store) CaseFileByID(ctx context.Context, id string) (domain.CaseFile, error) {
	if err := checkContext(ctx); err != nil {
		return domain.CaseFile{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.caseFiles[id]
	if !ok {
		return domain.CaseFile{}, domain.ErrNotFound
	}
	return ws, nil
}

func (s *Store) ListCaseFiles(ctx context.Context) ([]domain.CaseFile, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.CaseFile, 0, len(s.caseFiles))
	for _, ws := range s.caseFiles {
		items = append(items, ws)
	}
	return items, nil
}

func (s *Store) UpsertMembership(ctx context.Context, member domain.Membership) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	if fail && member.Role == domain.RoleOwner {
		return errors.New("simulated membership update failure")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[member.CaseFileID] == nil {
		s.members[member.CaseFileID] = map[string]domain.Membership{}
	}
	s.members[member.CaseFileID][member.UserID] = member
	return nil
}

func (s *Store) Membership(ctx context.Context, caseFileID, userID string) (domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Membership{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[caseFileID][userID]
	if !ok {
		return domain.Membership{}, domain.ErrNotFound
	}
	return member, nil
}

func (s *Store) ListMemberships(ctx context.Context, caseFileID string) ([]domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Membership, 0, len(s.members[caseFileID]))
	for _, member := range s.members[caseFileID] {
		items = append(items, member)
	}
	return items, nil
}

func (s *Store) TransferOwnership(ctx context.Context, caseFileID, fromID, toID string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ws, ok := s.caseFiles[caseFileID]
	if !ok {
		return domain.ErrNotFound
	}
	from, fromOK := s.members[caseFileID][fromID]
	to, toOK := s.members[caseFileID][toID]
	if !fromOK || !toOK || ws.OwnerID != fromID {
		return domain.ErrInvalidTransition
	}
	ws.OwnerID = toID
	s.caseFiles[caseFileID] = ws
	if fail {
		return errors.New("simulated transaction failure")
	}
	from.Role = domain.RoleAdmin
	to.Role = domain.RoleOwner
	s.members[caseFileID][fromID] = from
	s.members[caseFileID][toID] = to
	return nil
}

func (s *Store) CreateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := s.wait(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; exists {
		return domain.ErrConflict
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Invitation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	invite, ok := s.invites[id]
	if !ok {
		return domain.Invitation{}, domain.ErrNotFound
	}
	return invite, nil
}

func (s *Store) UpdateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; !exists {
		return domain.ErrNotFound
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) ListInvitations(ctx context.Context, caseFileID string) ([]domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Invitation{}
	for _, invite := range s.invites {
		if invite.CaseFileID == caseFileID {
			items = append(items, invite)
		}
	}
	return items, nil
}
