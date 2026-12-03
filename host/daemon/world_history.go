package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

const (
	historyScope          = "history"
	historyOp             = "world_history"
	historyCallBudget     = 3 * time.Second
	historyIdentityBudget = 2 * time.Second
	historyOutputBudget   = time.Second
	historyDeadline       = "HistoryDeadlineRefusal"
	historyArguments      = "HistoryArgumentsRefusal"
	historyPayload        = "HistoryPayloadRefusal"

	historyAliasNote    = "No landed episode alias was resolved in this snapshot."
	historyPathMissNote = "File evidence is incomplete. This path may have changed in the retained window."
	historyPathHitNote  = "File evidence is incomplete. More changes to this path may exist in the retained window."
	historyStaleNote    = "The accepted index is stale or updating. This lookup may miss changes beyond the accepted head."
)

// A flight lives until EvalSymlinks returns, even if all its waiters time
// out. It has no cache: a later call resolves the operator's path anew.
type historyResolver struct {
	mu      sync.Mutex
	flights map[string]*historyFlight
}

type historyFlight struct {
	done chan struct{}
	path string
	err  error
}

func (r *historyResolver) resolve(ctx context.Context, path string, eval func(string) (string, error)) (string, error) {
	r.mu.Lock()
	if err := ctx.Err(); err != nil {
		r.mu.Unlock()
		return "", err
	}
	if r.flights == nil {
		r.flights = make(map[string]*historyFlight)
	}
	flight := r.flights[path]
	if flight == nil {
		flight = &historyFlight{done: make(chan struct{})}
		r.flights[path] = flight
		go func() {
			flight.path, flight.err = eval(path)
			r.mu.Lock()
			delete(r.flights, path)
			close(flight.done)
			r.mu.Unlock()
		}()
	}
	r.mu.Unlock()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-flight.done:
		if err := ctx.Err(); err != nil {
			return "", err
		}
		return flight.path, flight.err
	}
}

type historyHandler struct {
	d       *Daemon
	episode string
}

type historyStartRead func(context.Context, string) (*store.EpisodeStart, error)

func (h historyHandler) Execute(ctx context.Context, req broker.EffectRequest, raw []byte) ([]byte, error) {
	read := func(readCtx context.Context, episode string) (*store.EpisodeStart, error) {
		return h.d.readEpisodeStart(readCtx, episode, func(path string) (*store.Credentials, error) {
			return store.OpenCredentialsReadOnlyContext(readCtx, path)
		})
	}
	return h.execute(ctx, req, raw, read, filepath.EvalSymlinks)
}

func (h historyHandler) execute(ctx context.Context, req broker.EffectRequest, raw []byte,
	read historyStartRead, eval func(string) (string, error),
) ([]byte, error) {
	refusal := &broker.AilangToolRefusalError{Effect: req.Effect}
	refuse := func(why string) ([]byte, error) {
		refusal.Why = why
		return episodeContextRefused(refusal)
	}
	if req.Effect != broker.EffectWorkspaceRead || req.Scope != historyScope {
		return refuse("HistoryScopeRefusal")
	}
	ctx, cancel := context.WithTimeout(ctx, historyCallBudget)
	defer cancel()
	if ctx.Err() != nil {
		return refuse(historyDeadline)
	}
	args, op, why := decodeHistory(raw)
	refusal.Op = op
	if why != "" {
		return refuse(why)
	}
	follow := h.d.follow
	if follow == nil {
		return refuse(historySourceRefusal(false, false, false, false, "", false))
	}

	authority, release := context.WithTimeout(ctx, historyIdentityBudget)
	defer release()
	start, err := read(authority, h.episode)
	if authority.Err() != nil {
		return refuse(historyDeadline)
	}
	if err != nil || start == nil {
		return refuse(historySourceRefusal(true, err != nil, start != nil, false, "", false))
	}
	if !filepath.IsAbs(start.Repo) {
		return refuse(historySourceRefusal(true, false, true, false, "", false))
	}
	dir, err := h.d.historyPaths.resolve(authority, start.Repo, eval)
	if authority.Err() != nil {
		return refuse(historyDeadline)
	}
	release()
	if err != nil {
		return refuse(historySourceRefusal(true, false, true, false, "", false))
	}
	var repo surfacefollow.Repo
	for _, configured := range follow.config.Repos {
		if historySameRepo(dir, configured.Repo) {
			repo = configured
			break
		}
	}
	if repo.ID == "" {
		return refuse(historySourceRefusal(true, false, true, true, "", false))
	}

	projection, done := context.WithTimeout(ctx, historyOutputBudget)
	defer done()
	if projection.Err() != nil {
		return refuse(historyDeadline)
	}
	snap := h.d.followSnapshot()
	part := historyPartition(snap, repo.ID)
	if projection.Err() != nil {
		return refuse(historyDeadline)
	}
	if part == nil {
		return refuse(historySourceRefusal(true, false, true, true, repo.ID, false))
	}
	out, err := projectHistory(projection, snap, part, repo.Limit, args)
	if projection.Err() != nil {
		return refuse(historyDeadline)
	}
	return out, err
}

type historySelector struct {
	key   string
	value string
	pr    int64
}

// Read the members as raw JSON so null is present, integers keep their token
// form, and duplicate keys are rejected instead of taking the last value.
func historyFields(raw []byte) map[string]json.RawMessage {
	dec := json.NewDecoder(bytes.NewReader(raw))
	token, err := dec.Token()
	if err != nil || token != json.Delim('{') {
		return nil
	}
	fields := make(map[string]json.RawMessage, 2)
	for dec.More() {
		token, err := dec.Token()
		key, ok := token.(string)
		if err != nil || !ok || fields[key] != nil {
			return nil
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil
		}
		fields[key] = value
	}
	if _, err := dec.Token(); err != nil {
		return nil
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil
	}
	return fields
}

func decodeHistory(raw []byte) (historySelector, string, string) {
	var zero historySelector
	fields := historyFields(raw)
	op, ok := historyString(fields["op"])
	if !ok {
		return zero, "", historyPayload
	}
	if !historyOpOK(op) {
		return zero, "rejected-op", "HistoryOpRefusal"
	}
	delete(fields, "op")
	for key := range fields {
		if !historyArgKeyOK(key) {
			return zero, op, historyArguments
		}
	}
	present := func(key string) int {
		if fields[key] != nil {
			return 1
		}
		return 0
	}
	if !historyExactlyOne(present("path"), present("row"), present("pr"), present("episode")) {
		return zero, op, historyArguments
	}
	for key, raw := range fields {
		if key == "pr" {
			pr, err := strconv.ParseInt(string(raw), 10, 64)
			if err == nil && historyPROK(pr) {
				return historySelector{key: key, pr: pr}, op, ""
			}
			break
		}
		if s, ok := historyString(raw); ok && historyStringSelectorOK(key, s) {
			return historySelector{key: key, value: s}, op, ""
		}
	}
	return zero, op, historyArguments
}

func historyString(raw json.RawMessage) (string, bool) {
	var s string
	if len(raw) == 0 || raw[0] != '"' || !utf8.Valid(raw) || json.Unmarshal(raw, &s) != nil {
		return "", false
	}
	// encoding/json substitutes U+FFFD for lone UTF-16 surrogates. Retain
	// valid escaped pairs and a literal U+FFFD without matching invalid input.
	if strings.ContainsRune(s, utf8.RuneError) && !historyValidEscapes(raw) {
		return "", false
	}
	return s, true
}

func historyValidEscapes(raw []byte) bool {
	for i := 1; i < len(raw)-1; i++ {
		if raw[i] != '\\' {
			continue
		}
		i++
		if raw[i] != 'u' {
			continue
		}
		code, _ := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
		i += 4
		if code >= 0xDC00 && code <= 0xDFFF {
			return false
		}
		if code < 0xD800 || code > 0xDBFF {
			continue
		}
		if i+6 >= len(raw)-1 || string(raw[i+1:i+3]) != `\u` {
			return false
		}
		next, _ := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
		if next < 0xDC00 || next > 0xDFFF {
			return false
		}
		i += 6
	}
	return true
}

// Pure twins of se_tools/world_history.ail.
func historyExactlyOne(path, row, pr, episode int) bool  { return path+row+pr+episode == 1 }
func historyArgKeyOK(k string) bool                      { return k == "path" || k == "row" || k == "pr" || k == "episode" }
func historyOpOK(op string) bool                         { return op == historyOp }
func historyPROK(pr int64) bool                          { return pr > 0 && pr <= 2147483647 }
func historySameRepo(caller, candidate string) bool      { return caller != "" && caller == candidate }
func historyCompleteList(present bool, omitted int) bool { return present && omitted == 0 }
func historyCap(hits int) int                            { return min(hits, 20) }
func historyDigitOrEnd(s string, i int) bool {
	for _, r := range s {
		if i == 0 {
			return r >= '0' && r <= '9'
		}
		i--
	}
	return true
}
func historyRowOK(s string) bool {
	if !strings.HasPrefix(s, "row-") || len(s) < 5 || len(s) > 14 || s[4] < '1' || s[4] > '9' {
		return false
	}
	for i := 5; i < len(s); i++ {
		if !historyDigitOrEnd(s, i) {
			return false
		}
	}
	return true
}
func historyEpisodeOK(s string, ascii bool) bool { return ascii && len(s) >= 1 && len(s) <= 64 }

func historyStringSelectorOK(key, s string) bool {
	switch key {
	case "path":
		printable := !strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) })
		return historyPathOK(s, printable)
	case "row":
		return historyRowOK(s)
	case "episode":
		return historyEpisodeOK(s, surface.EpisodeGrammar.MatchString(s))
	default:
		return false
	}
}

func historyPathOK(path string, printable bool) bool {
	if !printable || path == "" || utf8.RuneCountInString(path) > 512 ||
		strings.HasPrefix(path, "/") || strings.HasPrefix(path, "-") ||
		strings.ContainsAny(path, `:\`) || strings.HasSuffix(path, "/") || strings.Contains(path, "//") {
		return false
	}
	for segment := range strings.SplitSeq(path, "/") {
		if segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func historySourceRefusal(follow, readFailed, hasStart, canonical bool, repo string, accepted bool) string {
	switch {
	case !follow:
		return "NoHistoryIndexRefusal"
	case readFailed:
		return "HistoryStartReadRefusal"
	case !hasStart:
		return "HistoryIdentityUnavailable"
	case !canonical:
		return "HistoryRepoCanonicalizationRefusal"
	case repo == "":
		return "HistoryRepoNotFollowed"
	case !accepted:
		return "HistoryPartitionUnavailable"
	default:
		return ""
	}
}

func historyMatchStatus(hit, alias, incomplete, fresh bool) string {
	switch {
	case hit:
		return "matched"
	case alias || incomplete || !fresh:
		return "indeterminate"
	default:
		return "no_indexed_match"
	}
}

type historyText struct {
	Text string `json:"untrusted_text"`
}

type historyState struct {
	PR     *int          `json:"pr"`
	Branch historyText   `json:"branch"`
	Title  historyText   `json:"title"`
	At     string        `json:"merged_at"`
	Merge  string        `json:"merge_commit"`
	Brane  *string       `json:"brane_key"`
	Paths  []historyText `json:"matching_landed_paths,omitempty"`
}

type historySource struct {
	Repo      string `json:"repo"`
	Head      string `json:"head"`
	BuiltAt   string `json:"built_at"`
	CheckedAt string `json:"checked_at"`
	Freshness string `json:"freshness"`
}

type historyFileCoverage struct {
	Complete int  `json:"file_lists_complete"`
	Partial  int  `json:"file_lists_partial"`
	Missing  int  `json:"file_lists_missing"`
	All      bool `json:"file_coverage_complete"`
}

type historyCoverage struct {
	Merges int     `json:"merge_count"`
	Oldest *string `json:"oldest_merged_at"`
	Newest *string `json:"newest_merged_at"`
	Limit  int     `json:"limit"`
	*historyFileCoverage
}

type historyResult struct {
	OK        bool            `json:"ok"`
	Lookup    string          `json:"lookup"`
	States    []historyState  `json:"states"`
	Total     int             `json:"total_indexed_matches"`
	Truncated bool            `json:"truncated"`
	Source    historySource   `json:"source"`
	Coverage  historyCoverage `json:"coverage"`
	Status    string          `json:"match_status"`
	Note      *string         `json:"note"`
}

func historyPartition(snap *surfacefollow.Snapshot, id string) *surface.FollowPartition {
	if snap != nil {
		for i := range snap.Envelope.Repos {
			if historySameRepo(id, snap.Envelope.Repos[i].ID) {
				return &snap.Envelope.Repos[i]
			}
		}
	}
	return nil
}

func historyAliasTarget(ctx context.Context, open *surface.FollowOpen, repo, episode string) string {
	if open == nil {
		return ""
	}
	id, err := surface.QualifyID(repo, "episode", episode)
	if err != nil {
		return ""
	}
	for _, alias := range open.Aliases {
		if ctx.Err() != nil {
			return ""
		}
		if alias.ID == id {
			owner, kind, step, err := surface.ParseQualifiedID(alias.Target)
			if err == nil && kind == "commit" && historySameRepo(repo, owner) {
				return step
			}
			return ""
		}
	}
	return ""
}

type historyHit struct {
	state surface.State
	at    int64
	index int
}

func historyBefore(at int64, index int, otherAt int64, otherIndex int) bool {
	return at > otherAt || (at == otherAt && index > otherIndex)
}

func (a historySelector) matches(s surface.State, target string, changes []surface.Change) bool {
	switch a.key {
	case "path":
		return slices.ContainsFunc(changes, func(c surface.Change) bool { return a.value == c.Path })
	case "row":
		return s.Brane == a.value
	case "pr":
		return int64(s.PR) == a.pr
	default:
		return s.ID == target
	}
}

func projectHistory(ctx context.Context, snap *surfacefollow.Snapshot, part *surface.FollowPartition,
	limit int, arg historySelector,
) ([]byte, error) {
	res := historyResult{OK: true, Lookup: arg.key, States: []historyState{},
		Source: historySource{Repo: part.ID, Head: part.Head, BuiltAt: part.BuiltAt,
			CheckedAt: part.CheckedAt, Freshness: "stale"}, Coverage: historyCoverage{Limit: limit}}
	for _, status := range snap.Status.Repos {
		if historySameRepo(part.ID, status.ID) {
			res.Source.Freshness, res.Source.CheckedAt = status.State, status.CheckedAt
			break
		}
	}
	var target string
	if arg.key == "episode" {
		target = historyAliasTarget(ctx, snap.Envelope.Open, part.ID, arg.value)
	}
	if arg.key == "path" {
		res.Coverage.historyFileCoverage = &historyFileCoverage{}
	}
	mergeTimes := make(map[string]int64, len(part.Index.States)/2)
	for _, state := range part.Index.States {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if state.Kind == surface.KindShared {
			at, err := time.Parse(time.RFC3339, state.At)
			if err != nil {
				return nil, err // accepted indices have validated RFC 3339 times
			}
			mergeTimes[state.ID] = at.Unix()
		}
	}
	var hits []historyHit
	var oldest, newest int64
	for pos, step := range part.Index.States {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if step.Kind != surface.KindStep {
			continue
		}
		secs := mergeTimes[step.Merge]
		if res.Coverage.Merges == 0 {
			oldest, newest = secs, secs
		}
		oldest, newest = min(oldest, secs), max(newest, secs)
		res.Coverage.Merges++
		var files surface.FileChanges
		if c := res.Coverage.historyFileCoverage; c != nil {
			var present bool
			files, present = part.Index.LandedFiles[step.Merge]
			switch {
			case historyCompleteList(present, files.Truncated):
				c.Complete++
			case present:
				c.Partial++
			default:
				c.Missing++
			}
		}
		if arg.matches(step, target, files.Changes) {
			hits = append(hits, historyHit{step, secs, pos})
		}
	}
	if res.Coverage.Merges != 0 {
		lo, hi := historyTime(oldest), historyTime(newest)
		res.Coverage.Oldest, res.Coverage.Newest = &lo, &hi
	}
	res.Total = len(hits)
	cap := historyCap(res.Total)
	res.Truncated = cap < res.Total
	slices.SortFunc(hits, func(a, b historyHit) int {
		if historyBefore(a.at, a.index, b.at, b.index) {
			return -1
		}
		if historyBefore(b.at, b.index, a.at, a.index) {
			return 1
		}
		return 0
	})
	for _, hit := range hits[:cap] {
		s := hit.state
		row := historyState{At: historyTime(hit.at), Merge: s.Merge,
			Title: historyText{surface.SanitizeOpenText(s.Title, 200)}, Branch: historyText{surface.SanitizeOpenText(s.Branch, 128)}}
		if s.PR > 0 {
			row.PR = &s.PR
		}
		if historyRowOK(s.Brane) {
			row.Brane = &s.Brane
		}
		if arg.key == "path" {
			row.Paths = []historyText{{arg.value}}
		}
		res.States = append(res.States, row)
	}
	incomplete := false
	if c := res.Coverage.historyFileCoverage; c != nil {
		c.All = c.Complete == res.Coverage.Merges
		incomplete = !c.All
	}
	hit, alias, fresh := res.Total > 0, arg.key == "episode", res.Source.Freshness == "fresh"
	res.Status = historyMatchStatus(hit, alias, incomplete, fresh)
	note := ""
	switch {
	case alias && !hit:
		note = historyAliasNote
	case incomplete && !hit:
		note = historyPathMissNote
	case incomplete:
		note = historyPathHitNote
	case !hit && !fresh:
		note = historyStaleNote
	}
	if note != "" {
		res.Note = &note
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return json.Marshal(res)
}

func historyTime(unix int64) string { return time.Unix(unix, 0).UTC().Format(time.RFC3339) }
