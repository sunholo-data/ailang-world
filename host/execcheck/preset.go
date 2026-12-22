package execcheck

import (
	"encoding/json"
	"errors"

	"github.com/sunholo-data/ailang-world/host/broker"
)

type Preset struct {
	Name, Repo, Base, Profile string
	Exec, Long                bool
}

// ParsePreset reads only the fields needed for the advisory check.
func ParsePreset(data []byte) (Preset, error) {
	var raw struct {
		Name, Repo, Base, Profile string
		Grants                    json.RawMessage
	}
	err := json.Unmarshal(data, &raw)
	p := Preset{Name: raw.Name, Repo: raw.Repo, Base: raw.Base, Profile: raw.Profile}
	if err != nil || p.Profile == "" {
		return p, err
	}
	var grants []json.RawMessage
	if p.Name == "" || p.Repo == "" || p.Base == "" || json.Unmarshal(raw.Grants, &grants) != nil || len(grants) == 0 {
		return p, errors.New("invalid preset")
	}
	invalid := errors.New("invalid preset grant")
	var exec, long bool
	for _, grant := range grants {
		var fields map[string]json.RawMessage
		var g struct {
			Set, Effect, Scope string
			Budget             *int64
		}
		if json.Unmarshal(grant, &fields) != nil || json.Unmarshal(grant, &g) != nil || g.Budget == nil || *g.Budget < 0 {
			return p, invalid
		}
		if _, set := fields["set"]; set {
			if len(fields) != 2 || g.Set != "se-tools" || fields["budget"] == nil {
				return p, invalid
			}
			for _, expanded := range broker.SEToolsGrants() {
				exec = exec || expanded.Effect == broker.EffectWorkspaceExec
				long = long || expanded.Effect == broker.EffectWorkspaceExecLong
			}
		} else {
			if len(fields) != 3 || g.Effect == "" || g.Scope == "" || fields["effect"] == nil || fields["scope"] == nil || fields["budget"] == nil {
				return p, invalid
			}
			exec = exec || g.Effect == broker.EffectWorkspaceExec
			long = long || g.Effect == broker.EffectWorkspaceExecLong
		}
	}
	p.Exec, p.Long = exec, long
	return p, nil
}
