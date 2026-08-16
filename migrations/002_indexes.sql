CREATE INDEX IF NOT EXISTS idx_leads_caseFile_status ON leads(caseFile_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_leads_creator ON leads(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_leads_tags ON leads USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_lead_time ON comments(lead_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_caseFile_time ON audit_events(caseFile_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
