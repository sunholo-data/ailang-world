package main

import (
	"context"
	"encoding/json"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
)

type presetStartReader func(context.Context, string, string, string, presetStartInput, func() int64) (*presetStartRead, error)

// operatorStartFacts projects one live read of a headless start into the
// effective mint input and the complete, name-ordered resolution a reviewed
// action signs. It derives the task only from the signed task bytes.
func operatorStartFacts(ctx context.Context, signed approval.OperatorAction, attempt store.OperatorMintAttempt,
	presets, profiles, workspace, hosts string, clock func() int64, readPreset presetStartReader) (store.OperatorMintInput, []approval.OperatorResolved, error) {
	if signed.Kind != "start" || !signed.Options.Headless && operatorFileFact(signed, "launch_destination") == "" {
		return store.OperatorMintInput{}, nil, store.ErrOperatorConflict
	}
	read, err := readPreset(ctx, signed.Options.Preset, presets, profiles, presetStartInput{
		episodes: []string{signed.Episode}, workspaceRoot: workspace, hostsDir: hosts, launching: true, headless: true,
		readTask: func() (string, []byte, error) { return "inline", []byte(signed.Task), nil },
	}, clock)
	if err != nil {
		return store.OperatorMintInput{}, nil, err
	}
	req := read.mint
	if req.prof == nil {
		return store.OperatorMintInput{}, nil, store.ErrOperatorInput
	}
	served, err := store.CanonicalPath(req.credPath)
	if err != nil {
		return store.OperatorMintInput{}, nil, err
	}
	if served != signed.Store {
		return store.OperatorMintInput{}, nil, &approval.BindingError{Field: "store"}
	}
	tokenPath, err := operatorPhysicalTarget(req.outPath)
	if err != nil {
		return store.OperatorMintInput{}, nil, err
	}
	taskPath, err := operatorPhysicalTarget(read.taskCopy)
	if err != nil {
		return store.OperatorMintInput{}, nil, err
	}
	mcp := read.mcp
	if mcp != "" {
		mcp, err = operatorPhysicalTarget(mcp)
		if err != nil {
			return store.OperatorMintInput{}, nil, err
		}
	}
	start, task := *req.start, *req.start.Task
	task.Path = taskPath
	start.Task = &task
	in := store.OperatorMintInput{Attempt: attempt, Start: start, TokenPath: tokenPath,
		Profile: approval.ProfileRef{Project: req.profile, Digest: req.prof.Digest}}
	for _, g := range req.grants {
		in.Grants = append(in.Grants, approval.Grant{Effect: g.Effect, Scope: g.Scope, Budget: g.Budget})
	}
	mint, err := in.Resolution()
	if err != nil {
		return store.OperatorMintInput{}, nil, err
	}
	build, err := json.Marshal(read.health.Build)
	if err != nil {
		return store.OperatorMintInput{}, nil, err
	}
	digest := serviceFileHash(read.launchBinary)
	if digest == "" {
		return store.OperatorMintInput{}, nil, &approval.BindingError{Field: "launch_binary_sha256"}
	}
	facts := []approval.OperatorResolved{{Name: "launch_binary", Value: read.launchBinary},
		{Name: "launch_binary_sha256", Value: digest}}
	if !signed.Options.Headless {
		for _, name := range []string{"launch_destination", "launch_herdr_config"} {
			facts = append(facts, approval.OperatorResolved{Name: name, Value: operatorFileFact(signed, name)})
		}
	}
	facts = append(facts, approval.OperatorResolved{Name: "launch_wall", Value: read.launchWall.String()}, approval.OperatorResolved{Name: "mcp_path", Value: mcp})
	facts = append(facts, mint...)
	facts = append(facts, approval.OperatorResolved{Name: "served_address", Value: read.preset.Daemon.Addr},
		approval.OperatorResolved{Name: "served_build", Value: string(build)},
		approval.OperatorResolved{Name: "served_interpreter", Value: read.health.ToolRef},
		approval.OperatorResolved{Name: "worktree_path", Value: req.dir})
	return in, facts, nil
}

// reconstructOperatorStart requires every signed resolution fact to equal its
// live value before any effect. A change, even one lowering authority, needs a
// fresh review. It is read-only and runs inside the preparation consumer's
// process and episode exclusion.
func reconstructOperatorStart(ctx context.Context, signed approval.OperatorAction, attempt store.OperatorMintAttempt,
	presets, profiles, workspace, hosts string, clock func() int64) (store.OperatorMintInput, error) {
	in, facts, err := operatorStartFacts(ctx, signed, attempt, presets, profiles, workspace, hosts, clock, resolvePresetStart)
	if err != nil {
		return store.OperatorMintInput{}, err
	}
	if len(facts) != len(signed.Resolution) {
		return store.OperatorMintInput{}, &approval.BindingError{Field: "resolution"}
	}
	for i, fact := range facts {
		if signed.Resolution[i] != fact {
			return store.OperatorMintInput{}, &approval.BindingError{Field: fact.Name}
		}
	}
	return in, nil
}
