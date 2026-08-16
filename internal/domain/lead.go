package domain

import "time"

type LeadVisibility string

const (
	VisibilityPublic    LeadVisibility = "public"
	VisibilityCaseFile LeadVisibility = "caseFile"
	VisibilityPrivate   LeadVisibility = "private"
)

type LeadStatus string

const (
	LeadDraft     LeadStatus = "draft"
	LeadPublished LeadStatus = "published"
	LeadArchived  LeadStatus = "archived"
)

type Lead struct {
	ID          string         `json:"id"`
	CaseFileID string         `json:"caseFile_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  LeadVisibility `json:"visibility"`
	Status      LeadStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	LeadID    string    `json:"lead_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c Lead) CanTransition(to LeadStatus) bool {
	switch c.Status {
	case LeadDraft:
		return to == LeadPublished || to == LeadArchived
	case LeadPublished:
		return to == LeadArchived || to == LeadDraft
	case LeadArchived:
		return to == LeadDraft
	default:
		return false
	}
}

func CanViewLead(actor User, lead Lead, member *Membership) bool {
	if actor.Status != UserActive || lead.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if lead.CreatorID == actor.ID || lead.AssigneeID == actor.ID {
		return true
	}
	switch lead.Visibility {
	case VisibilityPublic:
		return lead.Status == LeadPublished
	case VisibilityCaseFile:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditLead(actor User, lead Lead, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == lead.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
