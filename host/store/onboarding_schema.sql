-- Credentials schema 14. A draft becomes the reviewed action with the same retry key.
CREATE TABLE onboarding_actions (
    id TEXT NOT NULL PRIMARY KEY,
    operation_id TEXT NOT NULL UNIQUE,
    kind TEXT NOT NULL CHECK (kind IN ('profile-propose','preset-create')),
    store TEXT NOT NULL,
    dest_dev TEXT NOT NULL CHECK (typeof(dest_dev) = 'text' AND instr(dest_dev, char(0)) = 0
        AND dest_dev NOT GLOB '*[^0-9]*' AND (dest_dev = '0' OR dest_dev GLOB '[1-9]*')
        AND (length(dest_dev) < 20 OR (length(dest_dev) = 20 AND dest_dev <= '18446744073709551615'))),
    dest_ino TEXT NOT NULL CHECK (typeof(dest_ino) = 'text' AND instr(dest_ino, char(0)) = 0
        AND dest_ino NOT GLOB '*[^0-9]*' AND (dest_ino = '0' OR dest_ino GLOB '[1-9]*')
        AND (length(dest_ino) < 20 OR (length(dest_ino) = 20 AND dest_ino <= '18446744073709551615'))),
    basename TEXT NOT NULL,
    input BLOB NOT NULL CHECK (typeof(input) = 'blob' AND length(input) BETWEEN 1 AND 131072),
    input_digest BLOB NOT NULL CHECK (length(input_digest) = 32),
    created_at INTEGER NOT NULL CHECK (typeof(created_at) = 'integer' AND created_at > 0),
    expires_at INTEGER NOT NULL CHECK (typeof(expires_at) = 'integer' AND expires_at = created_at + 600),
    generation INTEGER NOT NULL CHECK (generation > 0),
    state TEXT NOT NULL CHECK (state IN ('draft','requested','confirmed','claimed','running',
        'succeeded','failed','expired','cancelled','uncertain')),
    envelope BLOB CHECK (typeof(envelope) = 'blob' AND length(envelope) BETWEEN 1 AND 131072 OR envelope IS NULL),
    digest BLOB CHECK (length(digest) = 32),
    challenge BLOB CHECK (length(challenge) = 32),
    artifact BLOB CHECK (typeof(artifact) = 'blob' AND length(artifact) BETWEEN 1 AND 65536 OR artifact IS NULL),
    assertion BLOB,
    approved_by TEXT,
    confirmed_at INTEGER,
    owner TEXT,
    owner_generation INTEGER,
    terminal_at INTEGER,
    CHECK ((envelope IS NULL) = (digest IS NULL) AND (digest IS NULL) = (challenge IS NULL)
        AND (challenge IS NULL) = (artifact IS NULL)),
    CHECK ((assertion IS NULL) = (approved_by IS NULL) AND (approved_by IS NULL) = (confirmed_at IS NULL)),
    CHECK (state NOT IN ('draft','requested') OR assertion IS NULL),
    CHECK (state <> 'draft' OR envelope IS NULL),
    CHECK (state NOT IN ('requested','confirmed','claimed','running','succeeded','uncertain') OR envelope IS NOT NULL),
    CHECK (state NOT IN ('confirmed','claimed','running','succeeded','uncertain') OR assertion IS NOT NULL),
    CHECK ((owner IS NULL) = (owner_generation IS NULL)),
    CHECK ((owner IS NOT NULL) = (state IN ('claimed','running','uncertain'))),
    CHECK ((terminal_at IS NOT NULL) = (state IN ('succeeded','failed','expired','cancelled')))
);
CREATE UNIQUE INDEX onboarding_active_target ON onboarding_actions(store, dest_dev, dest_ino, basename)
WHERE terminal_at IS NULL;
CREATE INDEX onboarding_pending ON onboarding_actions(state, expires_at);
CREATE TRIGGER onboarding_state_transition
BEFORE UPDATE OF state ON onboarding_actions
WHEN (CASE OLD.state
    WHEN 'draft' THEN NEW.state IN ('requested','failed','expired','cancelled')
    WHEN 'requested' THEN NEW.state IN ('confirmed','expired','cancelled')
    WHEN 'confirmed' THEN NEW.state IN ('claimed','expired','cancelled')
    WHEN 'claimed' THEN NEW.state IN ('running','failed','expired','cancelled')
    WHEN 'running' THEN NEW.state IN ('succeeded','failed','uncertain')
    WHEN 'uncertain' THEN NEW.state IN ('succeeded','failed')
    ELSE 0 END) IS NOT TRUE
BEGIN
    SELECT RAISE(ABORT, 'onboarding: illegal state transition');
END;
CREATE TRIGGER onboarding_immutable_review
BEFORE UPDATE OF envelope, digest, challenge, artifact ON onboarding_actions
WHEN OLD.artifact IS NOT NULL
BEGIN
    SELECT RAISE(ABORT, 'frozen onboarding review');
END;
CREATE TRIGGER onboarding_immutable_draft
BEFORE UPDATE OF id, operation_id, kind, store, dest_dev, dest_ino, basename, input, input_digest, created_at, expires_at ON onboarding_actions
BEGIN
    SELECT RAISE(ABORT, 'immutable onboarding draft');
END;

CREATE TABLE onboarding_effects (
    identity BLOB NOT NULL PRIMARY KEY CHECK (length(identity) = 32),
    action_id TEXT NOT NULL REFERENCES onboarding_actions(id),
    phase TEXT NOT NULL CHECK (phase IN ('reserved','observed')),
    reserved_at INTEGER NOT NULL,
    observed_at INTEGER,
    path TEXT NOT NULL,
    staging_ino TEXT,
    installed_ino TEXT,
    digest BLOB NOT NULL CHECK (length(digest) = 32),
    CHECK ((phase = 'observed') = (observed_at IS NOT NULL))
);
