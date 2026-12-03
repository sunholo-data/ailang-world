package broker

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestSkillLawDrift(t *testing.T) {
	common := map[string]func(*testing.T, []any) bool{
		"noDotDotSegment": func(t *testing.T, a []any) bool { return execNoDotDotSegment(xString(t, a, 0)) },
		"pathOk":          func(t *testing.T, a []any) bool { return execPathOk(xString(t, a, 0)) },
		"inputKeyAllowed": func(t *testing.T, a []any) bool {
			phase, key := xString(t, a, 0), xString(t, a, 1)
			return key == "phase" || key == "args" || (phase == "finish" && key == "results")
		},
		"nameOk": func(t *testing.T, a []any) bool { return skillNameOK(xString(t, a, 0)) },
		"frontmatterOk": func(t *testing.T, a []any) bool {
			return skillFrontmatterOK(xBool(t, a, 0), xBool(t, a, 1), xString(t, a, 2), xString(t, a, 3), xString(t, a, 4))
		},
		"grantsClaimFree":    func(t *testing.T, a []any) bool { return skillGrantsClaimFree(xString(t, a, 0)) },
		"descriptionBytesOk": func(t *testing.T, a []any) bool { return skillDescriptionBytesOK(int(xInt(t, a, 0))) },
		"contentBytesOk":     func(t *testing.T, a []any) bool { return skillContentBytesOK(int(xInt(t, a, 0))) },
	}
	pattern := regexp.MustCompile(`matches\(("(?:\\.|[^"\\])*"), (name|line)\)`)
	for _, module := range []string{"skill_list", "skill_read"} {
		t.Run(module, func(t *testing.T) {
			file := filepath.Join("..", "..", "packages", "se-tools", "se_tools", module+".ail")
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			src := string(raw)
			if !strings.HasPrefix(src, "module se_tools/"+module+"\n") {
				t.Fatal("wrong skill module")
			}
			for _, rawMatch := range patternMatches(pattern, src, t) {
				if rawMatch[2] == "name" && rawMatch[1] != skillName.String() ||
					rawMatch[2] == "line" && rawMatch[1] != skillGrant.String() {
					t.Fatalf("law regexp drift: %v", rawMatch)
				}
			}
			laws := parseExecSketchTests(t, src)
			keys := skillListKeys
			ownName := "catalogCountOk"
			ownLaw := func(t *testing.T, a []any) bool { return skillCatalogCountOK(int(xInt(t, a, 0))) }
			if module == "skill_read" {
				keys = skillReadKeys
				ownName = "maxCharsOk"
				ownLaw = func(t *testing.T, a []any) bool {
					n := int(xInt(t, a, 0))
					return n >= skillMinChars && n <= skillMaxChars
				}
			}
			var want []string
			for name := range common {
				want = append(want, name)
			}
			want = append(want, "argKeyAllowed", "main", ownName)
			var names []string
			for name := range laws {
				names = append(names, name)
			}
			slices.Sort(names)
			slices.Sort(want)
			if !slices.Equal(names, want) {
				t.Fatalf("skill law names: got %v, want %v", names, want)
			}
			for _, name := range names {
				if name == "main" {
					continue
				} // Exact plan bytes run in pinned Leg 2b.
				fn := common[name]
				switch name {
				case ownName:
					fn = ownLaw
				case "argKeyAllowed":
					fn = func(t *testing.T, a []any) bool { k := xString(t, a, 0); return k != "op" && keys[k] }
				}
				for _, row := range laws[name] {
					if got := fn(t, row.args); got != row.want {
						t.Errorf("skill law %s line %d: Go=%v, AILANG=%v", name, row.line, got, row.want)
					}
				}
			}
		})
	}
}

func patternMatches(pattern *regexp.Regexp, src string, t *testing.T) [][]string {
	t.Helper()
	matches := pattern.FindAllStringSubmatch(src, -1)
	if len(matches) != 4 {
		t.Fatalf("skill law regexp count = %d, want four (body and contract for each regexp)", len(matches))
	}
	for _, match := range matches {
		decoded, err := strconv.Unquote(match[1])
		if err != nil {
			t.Fatal(err)
		}
		match[1] = decoded
	}
	return matches
}
