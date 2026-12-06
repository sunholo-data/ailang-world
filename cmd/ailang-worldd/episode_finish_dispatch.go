package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/checkrun"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const finishLabelDescription = "Changes made by an agent working through AILANG World (provenance recorded)"

// finishDispatch is the only outward dispatch seam. Prepare resolves gh once
// and queries the label; the other methods are called only after approval.
type finishDispatch interface {
	Prepare(context.Context, string, string) (bool, error)
	RemoteHead(context.Context, string, string, string, string) (string, error)
	Ancestor(context.Context, string, string, string, string) (bool, error)
	Push(context.Context, string, string, string, string, string) error
	CreateLabel(context.Context, string, string) error
	ViewPR(context.Context, string, string, string, *finishPRIntent) (finishPRObservation, bool, error)
	CreatePR(context.Context, string, string, string, string, string, string, bool) (daemon.FinishPR, error)
}

var finishDispatchFactory = func() finishDispatch { return &productionFinishDispatch{} }
var finishBeforeDispatch func()

type productionFinishDispatch struct {
	gh      string
	env     []string
	timeout time.Duration
}

func (p *productionFinishDispatch) ghRun(ctx context.Context, wt string, args ...string) (string, error) {
	argv := append([]string{p.gh}, args...)
	timeout := p.timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	// Two PRs can include the V3 body's full JSON-escaped 60 kB each.
	result, err := checkrun.RunOutput(ctx, argv, wt, timeout, p.env, 1<<20)
	if err != nil {
		return "", err
	}
	if result.ExitCode != 0 {
		return "", fmt.Errorf("gh failed (rc %d): %s", result.ExitCode, result.Stderr)
	}
	return strings.TrimSpace(result.Stdout), nil
}

func (p *productionFinishDispatch) Prepare(ctx context.Context, wt, repo string) (bool, error) {
	if p.gh == "" {
		var err error
		p.gh, err = exec.LookPath("gh")
		if err != nil {
			return false, err
		}
	}
	out, err := p.ghRun(ctx, wt, "label", "list", "-R", repo, "--search", "ailang-world", "--json", "name", "--jq", `any(.[]; .name == "ailang-world")`)
	if err != nil {
		return false, err
	}
	// gh label list --search ... --json name --jq ... exits 0 with empty stdout
	// when no labels match, so treat "" the same as "false".
	switch out {
	case "true":
		return true, nil
	case "false", "":
		return false, nil
	default:
		return false, fmt.Errorf("invalid label lookup result")
	}
}

func (p *productionFinishDispatch) RemoteHead(ctx context.Context, git, wt, remote, branch string) (string, error) {
	out, err := worktree.Output(ctx, git, []string{"-C", wt, "ls-remote", "--heads", remote, "refs/heads/" + branch})
	if err != nil {
		return "", err
	}
	return finishRemoteRef(out, branch)
}

// finishRemoteRef parses one exact `git ls-remote --heads` read of refs/heads/<branch>: "" when the
// branch is absent. The terminal dispatch and (S11) the operator runner's push share it.
func finishRemoteRef(out, branch string) (string, error) {
	fields := strings.Fields(out)
	if len(fields) == 0 {
		return "", nil
	}
	if len(fields) != 2 || fields[1] != "refs/heads/"+branch || !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(fields[0]) {
		return "", fmt.Errorf("invalid ls-remote result")
	}
	return fields[0], nil
}

func (p *productionFinishDispatch) Ancestor(ctx context.Context, git, wt, older, sha string) (bool, error) {
	_, err := worktree.Output(ctx, git, []string{"-C", wt, "merge-base", "--is-ancestor", older, sha})
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	return err == nil, err
}

func (p *productionFinishDispatch) Push(ctx context.Context, git, wt, remote, sha, branch string) error {
	return worktree.Push(ctx, git, wt, remote, sha, branch)
}

func (p *productionFinishDispatch) CreateLabel(ctx context.Context, wt, repo string) error {
	_, err := p.ghRun(ctx, wt, "label", "create", "ailang-world", "-R", repo, "--color", "e73c17", "--description", finishLabelDescription)
	return err
}

const finishPRFields = "url,number,isDraft,state,id,headRepository,headRepositoryOwner,headRefName,headRefOid,baseRefName,title,body,labels"

type finishPRIntent struct {
	Base, SHA, TitleSHA, BodySHA string
	Draft                        bool
}

type finishPRObservation struct {
	daemon.FinishPR
	IsDraft             *bool
	ID                  string
	State               string
	HeadRefName         string
	HeadRefOid          string
	BaseRefName         string
	Title               string
	Body                string
	HeadRepository      struct{ Name string }
	HeadRepositoryOwner struct{ Login string }
	Labels              []struct{ Name string }
}

// ViewPR preserves the terminal's branch lookup. A runner intent instead
// demands a unique candidate across all states and verifies its signed fields.
func (p *productionFinishDispatch) ViewPR(ctx context.Context, wt, repo, branch string, intent *finishPRIntent) (finishPRObservation, bool, error) {
	args := []string{"pr", "view", branch, "-R", repo, "--json", finishPRFields, "--jq", "[.]"}
	if intent != nil {
		// Keep competing base branches and forks visible so they cannot
		// turn a mismatched PR into an apparently empty result.
		args = []string{"pr", "list", "-R", repo, "--head", branch,
			"--state", "all", "--limit", "2", "--json", finishPRFields}
	}
	out, err := p.ghRun(ctx, wt, args...)
	if err != nil {
		if intent == nil && strings.Contains(err.Error(), "no pull requests found") {
			return finishPRObservation{}, false, nil
		}
		return finishPRObservation{}, false, err
	}
	if intent == nil && out == "null" {
		return finishPRObservation{}, false, nil
	}
	var matches []finishPRObservation
	if err := json.Unmarshal([]byte(out), &matches); err != nil || matches == nil || len(matches) > 1 {
		return finishPRObservation{}, false, fmt.Errorf("invalid or ambiguous PR lookup result")
	}
	if len(matches) == 0 {
		return finishPRObservation{}, false, nil
	}
	pr := matches[0]
	pr.Draft = pr.IsDraft != nil && *pr.IsDraft
	if pr.URL == "" || pr.Number <= 0 {
		return finishPRObservation{}, false, fmt.Errorf("invalid PR lookup result")
	}
	if intent == nil {
		return pr, pr.State == "OPEN", nil
	}
	if !pr.matches(repo, branch, *intent) {
		return finishPRObservation{}, false, fmt.Errorf("PR lookup differs from the approved identity")
	}
	return pr, true, nil
}

func (pr finishPRObservation) matches(repo, branch string, intent finishPRIntent) bool {
	if pr.ID == "" || store.OperatorFinishPRNumber(pr.URL, repo) != pr.Number ||
		(pr.State != "OPEN" && pr.State != "CLOSED" && pr.State != "MERGED") ||
		!strings.EqualFold(pr.HeadRepositoryOwner.Login+"/"+pr.HeadRepository.Name, repo) ||
		pr.HeadRefName != branch || pr.HeadRefOid != intent.SHA || pr.BaseRefName != intent.Base ||
		finishSHA([]byte(pr.Title)) != intent.TitleSHA || finishSHA([]byte(pr.Body)) != intent.BodySHA ||
		(pr.IsDraft == nil || pr.Draft != intent.Draft) {
		return false
	}
	for _, label := range pr.Labels {
		if label.Name == "ailang-world" {
			return true
		}
	}
	return false
}

func (p *productionFinishDispatch) CreatePR(ctx context.Context, wt, repo, base, branch, title, body string, draft bool) (daemon.FinishPR, error) {
	args := []string{"pr", "create", "-R", repo, "--base", base, "--head", branch, "--title", title, "--body-file", body, "--label", "ailang-world"}
	if draft {
		args = append(args, "--draft")
	}
	// gh pr create and label create have no --json flag. Create prints one URL.
	out, err := p.ghRun(ctx, wt, args...)
	if err != nil {
		return daemon.FinishPR{}, err
	}
	number := store.OperatorFinishPRNumber(out, repo)
	if number == 0 {
		return daemon.FinishPR{}, fmt.Errorf("invalid PR create result")
	}
	return daemon.FinishPR{URL: out, Number: number, Draft: draft}, nil
}

var finishGitHubRemote = regexp.MustCompile(`^(https://github\.com/|git@github\.com:|ssh://git@github\.com/)([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+)$`)

func finishRepository(remote string) (string, error) {
	m := finishGitHubRemote.FindStringSubmatch(remote)
	if m == nil {
		return "", fmt.Errorf("finish opens PRs on github.com only")
	}
	repo := strings.TrimSuffix(m[3], ".git")
	if repo == "" || repo == "." || repo == ".." || m[2] == "." || m[2] == ".." {
		return "", fmt.Errorf("invalid GitHub repository")
	}
	return m[2] + "/" + repo, nil
}

func finishDispatchOutcome(ctx context.Context, seam finishDispatch, git, wt, remote, repo, branch, sha, base, title, body string, draft, createLabel bool) (string, daemon.FinishPR, error) {
	class := "push-failed"
	fail := func(err error) (string, daemon.FinishPR, error) {
		var timeout interface{ Timeout() bool }
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeout) && timeout.Timeout()) {
			class = "ambiguous"
		}
		return class, daemon.FinishPR{}, err
	}
	head, err := seam.RemoteHead(ctx, git, wt, remote, branch)
	if err != nil {
		return fail(err)
	}
	if head != "" && head != sha {
		ancestor, err := seam.Ancestor(ctx, git, wt, head, sha)
		if err != nil {
			return fail(err)
		}
		if !ancestor {
			return fail(fmt.Errorf("%s on %s is at %s, not an ancestor (F7)", branch, remote, head))
		}
	}
	if head != sha {
		if err := seam.Push(ctx, git, wt, remote, sha, branch); err != nil {
			return fail(err)
		}
	}
	class = "pr-failed"
	if createLabel {
		if err := seam.CreateLabel(ctx, wt, repo); err != nil {
			return fail(err)
		}
	}
	observed, found, err := seam.ViewPR(ctx, wt, repo, branch, nil)
	if err != nil {
		return fail(err)
	}
	pr := observed.FinishPR
	if !found {
		pr, err = seam.CreatePR(ctx, wt, repo, base, branch, title, body, draft)
		if err != nil {
			return fail(err)
		}
	}
	return "done", pr, nil
}
