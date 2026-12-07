-- Episode-owned reservations survive credential expiry and revocation.
CREATE TABLE package_reservations (
    episode_id TEXT NOT NULL CHECK (episode_id <> ''),
    scope      TEXT NOT NULL CHECK (scope <> ''),
    parent_dev TEXT NOT NULL,
    parent_ino TEXT NOT NULL,
    root_dev   TEXT NOT NULL,
    root_ino   TEXT NOT NULL,
    PRIMARY KEY (episode_id, scope)
) WITHOUT ROWID;
