package application

import (
	"context"
	"time"

	"github.com/wyw14/cry019/internal/domain"
)

type Repository interface {
	CreateUser(context.Context, domain.User) error
	UpdateUser(context.Context, domain.User) error
	UserByID(context.Context, string) (domain.User, error)
	UserByEmail(context.Context, string) (domain.User, error)
	ListUsers(context.Context) ([]domain.User, error)

	CreateCaseFile(context.Context, domain.CaseFile) error
	UpdateCaseFile(context.Context, domain.CaseFile) error
	CaseFileByID(context.Context, string) (domain.CaseFile, error)
	ListCaseFiles(context.Context) ([]domain.CaseFile, error)
	UpsertMembership(context.Context, domain.Membership) error
	Membership(context.Context, string, string) (domain.Membership, error)
	ListMemberships(context.Context, string) ([]domain.Membership, error)
	TransferOwnership(context.Context, string, string, string) error

	CreateInvitation(context.Context, domain.Invitation) error
	InvitationByID(context.Context, string) (domain.Invitation, error)
	UpdateInvitation(context.Context, domain.Invitation) error
	ListInvitations(context.Context, string) ([]domain.Invitation, error)

	CreateLead(context.Context, domain.Lead) error
	UpdateLead(context.Context, domain.Lead) error
	LeadByID(context.Context, string) (domain.Lead, error)
	ListLeads(context.Context, string) ([]domain.Lead, error)
	CreateComment(context.Context, domain.Comment) error
	ListComments(context.Context, string) ([]domain.Comment, error)

	AppendActivity(context.Context, domain.Activity) error
	ListActivities(context.Context, string) ([]domain.Activity, error)
	AppendAudit(context.Context, domain.AuditEvent) error
	ListAudits(context.Context) ([]domain.AuditEvent, error)

	StoreRefreshToken(context.Context, domain.RefreshToken) error
	RefreshToken(context.Context, string) (domain.RefreshToken, error)
	UpdateRefreshToken(context.Context, domain.RefreshToken) error
	ConsumeRefreshToken(context.Context, string, time.Time) (domain.RefreshToken, error)
	RevokeTokenFamily(context.Context, string, time.Time) error

	DoIdempotent(context.Context, string, func() (string, error)) (string, error)
}

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	New() string
}

type PasswordHasher interface {
	Hash(string) (string, error)
	Compare(string, string) error
}

type TokenManager interface {
	IssueAccess(user domain.User) (string, error)
	ParseAccess(string) (string, error)
	NewRefreshToken() (plain, hash, familyID string, err error)
	HashRefresh(string) string
}

type RequestMeta struct {
	RequestID string
}

type SearchFilter struct {
	Query    string
	Tags     []string
	AuthorID string
	Status   domain.LeadStatus
	From     *time.Time
	To       *time.Time
	Page     int
	PageSize int
	Sort     string
}
