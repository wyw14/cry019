package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	CaseFileID string         `json:"caseFile_id"`
	ActorID     string         `json:"actor_id"`
	LeadID      string         `json:"lead_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	CaseFileID string         `json:"caseFile_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	CaseFiles    int            `json:"active_caseFiles"`
	Published     int            `json:"published_leads"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisibleLeads  int            `json:"visible_leads"`
	PrivateHidden int            `json:"-"`
}
