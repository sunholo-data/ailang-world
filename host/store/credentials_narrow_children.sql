-- Narrowed child credentials (version 13, w-ple-competition-container-and-workers M3).
-- Tracks parent-child lineage, reserved package:<dir>, carved grant budgets,
-- baseline spend at narrow time, and revocation/reclaim state.
-- Active children have revoked_at IS NULL; revoking deletes the child row from
-- session_credentials and stamps revoked_at here so double-reclaim is impossible
-- and lineage remains auditable.
CREATE TABLE IF NOT EXISTS narrow_children (
    child_credential_id  TEXT PRIMARY KEY CHECK (child_credential_id <> ''),
    parent_credential_id TEXT NOT NULL CHECK (parent_credential_id <> ''),
    episode_id           TEXT NOT NULL CHECK (episode_id <> ''),
    package_dir          TEXT NOT NULL DEFAULT '',
    carved_grants_json   TEXT NOT NULL,
    created_at           INTEGER NOT NULL,
    revoked_at           INTEGER
);
CREATE INDEX IF NOT EXISTS idx_narrow_children_episode_active
    ON narrow_children (episode_id) WHERE revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_narrow_children_parent
    ON narrow_children (parent_credential_id);
