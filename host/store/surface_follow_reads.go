package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// Row 220 M3: bounded, read-only keyset pages for the surface follower's
// episode overlay. Unlike ListSessions' single 500-row page, a caller can
// read every row and can tell a complete read from a bounded one.

// MaxOverlayPage caps one page of either read.
const MaxOverlayPage = 500

// SessionCursor is the keyset position after a page: (created_at,
// credential_id). The zero value starts at the beginning.
type SessionCursor struct {
	CreatedAt    int64
	CredentialID string
}

// ListSessionsAfter returns up to limit rows strictly after cursor, in
// ListSessions' order, and the cursor after the last row returned.
func (c *Credentials) ListSessionsAfter(ctx context.Context, cursor SessionCursor, limit int) ([]SessionRow, SessionCursor, error) {
	if err := requireDeadline(ctx); err != nil {
		return nil, cursor, err
	}
	if limit <= 0 || limit > MaxOverlayPage {
		limit = MaxOverlayPage
	}
	rows, err := c.db.QueryContext(ctx, sessionColumns(c.version)+` FROM session_credentials
WHERE created_at > ? OR (created_at = ? AND credential_id > ?)
ORDER BY created_at, credential_id LIMIT ?;`, cursor.CreatedAt, cursor.CreatedAt, cursor.CredentialID, limit)
	if err != nil {
		return nil, cursor, fmt.Errorf("store: list sessions after: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []SessionRow
	for rows.Next() {
		var r SessionRow
		var project, digest sql.NullString
		if err := rows.Scan(&r.CredentialID, &r.EpisodeID, &r.GrantsJSON, &r.ExpiresAt, &r.CreatedAt, &project, &digest); err != nil {
			return nil, cursor, fmt.Errorf("store: list sessions after: scan: %w", err)
		}
		r.Project, r.ProfileDigest = project.String, digest.String
		out = append(out, r)
		cursor = SessionCursor{CreatedAt: r.CreatedAt, CredentialID: r.CredentialID}
	}
	if err := rows.Err(); err != nil {
		return nil, cursor, fmt.Errorf("store: list sessions after: %w", err)
	}
	return out, cursor, nil
}

// EpisodeStartSummary is the narrow projection of one start record that the
// overlay needs. The latest launch contributes only its end time and a
// derived failure flag. Preset bytes, paths, the remote and checks stay in SQLite.
// Repo is the recorded source path; callers map it to a configured repo and
// must never serialize it.
type EpisodeStartSummary struct {
	AppName    string
	AppVersion int64
	Episode    string
	StartedAt  string
	Repo       string
	BaseSHA    string
	Branch     string
	Agent      string
	Model      string
	TaskTitle  string
	TTLS       int64
	Resumes    []EpisodeResume

	RunEndedAt time.Time
	RunFailed  bool
}

// ListEpisodeStartSummaries returns up to limit starts with episode > after,
// ordered by episode. A store older than version 3 has no starts.
func (c *Credentials) ListEpisodeStartSummaries(ctx context.Context, after string, limit int) ([]EpisodeStartSummary, error) {
	if err := requireDeadline(ctx); err != nil {
		return nil, err
	}
	if c.version < 3 {
		return nil, nil
	}
	if limit <= 0 || limit > MaxOverlayPage {
		limit = MaxOverlayPage
	}
	rows, err := c.db.QueryContext(ctx, `SELECT episode,
  json_extract(start_json, '$.started_at'), json_extract(start_json, '$.repo'),
  json_extract(start_json, '$.base.sha'), json_extract(start_json, '$.branch'),
  json_extract(start_json, '$.agent'), json_extract(start_json, '$.model'),
  json_extract(start_json, '$.task.title'), json_extract(start_json, '$.ttl_s'),
  json_extract(start_json, '$.resumes'),
  CASE WHEN json_valid(json_extract(start_json,'$.preset.bytes')) THEN
    json_extract(json_extract(start_json,'$.preset.bytes'),'$.app') END,
  CASE WHEN json_type(start_json, '$.launches[#-1].ended_at') = 'text'
    THEN json_extract(start_json, '$.launches[#-1].ended_at') END,
  CASE WHEN json_type(start_json, '$.launches[#-1].exit') = 'integer' THEN
    CASE json_extract(start_json, '$.launches[#-1].finish_reason')
      WHEN 'exit' THEN json_extract(start_json, '$.launches[#-1].exit') != 0
      WHEN 'canceled' THEN 1
      WHEN 'timeout' THEN 1
      WHEN 'signal' THEN 1
      WHEN 'error' THEN 1
      WHEN 'incomplete' THEN 1
    END
  END
FROM episode_starts WHERE episode > ? ORDER BY episode LIMIT ?;`, after, limit)
	if err != nil {
		return nil, fmt.Errorf("store: list episode starts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []EpisodeStartSummary
	for rows.Next() {
		var s EpisodeStartSummary
		var startedAt, repo, base, branch, agent, model, title, resumes sql.NullString
		var ttl sql.NullInt64
		var app, runEnded sql.NullString
		var runFailed sql.NullBool
		if err := rows.Scan(&s.Episode, &startedAt, &repo, &base, &branch, &agent, &model, &title, &ttl, &resumes, &app, &runEnded, &runFailed); err != nil {
			return nil, fmt.Errorf("store: list episode starts: scan: %w", err)
		}
		s.StartedAt, s.Repo, s.BaseSHA, s.Branch = startedAt.String, repo.String, base.String, branch.String
		s.Agent, s.Model, s.TaskTitle, s.TTLS = agent.String, model.String, title.String, ttl.Int64
		if app.Valid {
			var pin struct {
				Name    string `json:"name"`
				Version int64  `json:"version"`
			}
			if json.Unmarshal([]byte(app.String), &pin) == nil && pin.Name != "" && pin.Version > 0 && len(pin.Name) <= 51 {
				s.AppName, s.AppVersion = pin.Name, pin.Version
			}
		}
		if resumes.Valid && resumes.String != "" {
			if err := json.Unmarshal([]byte(resumes.String), &s.Resumes); err != nil {
				return nil, fmt.Errorf("store: list episode starts: %s resumes: %w", s.Episode, err)
			}
		}
		if runFailed.Valid {
			if ended, err := time.Parse(time.RFC3339, runEnded.String); err == nil {
				s.RunEndedAt, s.RunFailed = ended.UTC(), runFailed.Bool
			}
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list episode starts: %w", err)
	}
	return out, nil
}

// ListConsumedMintRequestStartSummaries synthesizes EpisodeStartSummary rows
// from consumed mint_requests (version >= 4) so episodes minted via
// `episode start --request` + `approve` (which do not write episode_starts)
// still project onto the Surface overlay with their recorded repo, branch,
// agent, model, TTL, and mint time.
func (c *Credentials) ListConsumedMintRequestStartSummaries(ctx context.Context, after string, limit int) ([]EpisodeStartSummary, error) {
	if err := requireDeadline(ctx); err != nil {
		return nil, err
	}
	if c.version < 4 {
		return nil, nil
	}
	if limit <= 0 || limit > MaxOverlayPage {
		limit = MaxOverlayPage
	}
	rows, err := c.db.QueryContext(ctx, `SELECT episode_id, consumed_at,
  json_extract(CAST(request AS TEXT), '$.repo'),
  json_extract(CAST(request AS TEXT), '$.branch'),
  json_extract(CAST(request AS TEXT), '$.agent'),
  json_extract(CAST(request AS TEXT), '$.model'),
  json_extract(CAST(request AS TEXT), '$.ttl_s')
FROM mint_requests
WHERE consumed_at IS NOT NULL AND credential_id != 'dismissed' AND episode_id > ?
ORDER BY episode_id, consumed_at DESC
LIMIT ?;`, after, limit)
	if err != nil {
		return nil, fmt.Errorf("store: list consumed mint requests: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []EpisodeStartSummary
	lastEp := ""
	for rows.Next() {
		var s EpisodeStartSummary
		var consumedAt int64
		var repo, branch, agent, model sql.NullString
		var ttl sql.NullInt64
		if err := rows.Scan(&s.Episode, &consumedAt, &repo, &branch, &agent, &model, &ttl); err != nil {
			return nil, fmt.Errorf("store: list consumed mint requests: scan: %w", err)
		}
		if s.Episode == lastEp {
			continue
		}
		lastEp = s.Episode
		s.StartedAt = time.Unix(consumedAt, 0).UTC().Format(time.RFC3339)
		s.Repo, s.Branch, s.Agent, s.Model, s.TTLS = repo.String, branch.String, agent.String, model.String, ttl.Int64
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list consumed mint requests: %w", err)
	}
	return out, nil
}
