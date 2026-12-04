ALTER TABLE organization_members
  ADD COLUMN status varchar(32) NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE INDEX organization_members_org_status ON organization_members(organization_id, status);

ALTER TABLE project_members
  ADD COLUMN status varchar(32) NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE INDEX project_members_project_status ON project_members(project_id, status);

CREATE TABLE api_key_quota_requests (
  id uuid PRIMARY KEY,
  api_key_id uuid NOT NULL REFERENCES api_keys(id) ON DELETE RESTRICT,
  owner_user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE RESTRICT,
  mentor_reviewer_id uuid REFERENCES users(id) ON DELETE RESTRICT,
  teacher_reviewer_id uuid REFERENCES users(id) ON DELETE RESTRICT,
  current_monthly_credits_milli bigint NOT NULL CHECK (current_monthly_credits_milli BETWEEN 0 AND 1000000000000),
  requested_monthly_credits_milli bigint NOT NULL CHECK (requested_monthly_credits_milli BETWEEN 0 AND 1000000000000),
  mentor_approved_monthly_credits_milli bigint CHECK (mentor_approved_monthly_credits_milli BETWEEN 0 AND 1000000000000),
  teacher_approved_monthly_credits_milli bigint CHECK (teacher_approved_monthly_credits_milli BETWEEN 0 AND 1000000000000),
  reason varchar(1000) NOT NULL CHECK (btrim(reason) <> ''),
  status varchar(32) NOT NULL DEFAULT 'pending_mentor' CHECK (status IN ('pending_mentor','pending_teacher','approved','rejected')),
  mentor_reviewed_at timestamptz,
  mentor_comment varchar(1000),
  teacher_reviewed_at timestamptz,
  teacher_comment varchar(1000),
  created_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL
);

CREATE UNIQUE INDEX api_key_quota_requests_open_key ON api_key_quota_requests(api_key_id) WHERE status IN ('pending_mentor','pending_teacher');
CREATE INDEX api_key_quota_requests_status_created ON api_key_quota_requests(status, created_at);
CREATE INDEX api_key_quota_requests_project_status_created ON api_key_quota_requests(project_id, status, created_at);
CREATE INDEX api_key_quota_requests_owner_created ON api_key_quota_requests(owner_user_id, created_at);
