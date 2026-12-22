package broker

// SEToolsGrants returns the worktree (effect, scope) pairs from the se-tools
// manifest. Operator knowledge skills require an explicit skills-scope grant.
func SEToolsGrants() []Capability {
	return []Capability{
		{Effect: EffectWorkspaceRead, Scope: "worktree"},
		{Effect: EffectWorkspaceWrite, Scope: "worktree"},
		{Effect: EffectAilangCheck, Scope: "worktree"},
		{Effect: EffectAilangRun, Scope: "worktree"},
		{Effect: EffectAilangRunEnv, Scope: "worktree"},
		{Effect: EffectAilangRunNet, Scope: "worktree"},
		{Effect: EffectAilangDiscover, Scope: "worktree"},
		{Effect: EffectAilangCLI, Scope: "worktree"},
		{Effect: EffectWorkspaceExec, Scope: "worktree"},
		{Effect: EffectWorkspaceDelete, Scope: "worktree"},
	}
}
