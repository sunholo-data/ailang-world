package broker

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const SkillScope = "skills"

const (
	NoSkillsCorpusRefusal   = "no skills corpus configured: start ailang-worldd serve with --skills-dir DIR"
	skillCatalogueRefusal   = "skills catalogue exceeds 256 directory entries"
	skillContentRefusal     = "SKILL.md exceeds 256 KiB"
	skillNameRefusal        = "invalid skill name"
	skillDirRefusal         = "skill directory must be a non-symlink directory"
	skillFileRefusal        = "SKILL.md must be a non-symlink regular file"
	skillLinkRefusal        = "SKILL.md must have exactly one hard link"
	skillMetadataRefusal    = "invalid SKILL.md frontmatter"
	skillGrantRefusal       = "SKILL.md frontmatter claims world_grants"
	skillDescriptionRefusal = "skill description exceeds 1024 bytes"
	skillMaxCharsRefusal    = "SKILL.md exceeds max_chars"
)

const (
	skillMaxEntries     = 256
	skillMaxBytes       = 256 << 10
	skillMaxDescription = 1024
	skillMinChars       = 1000
	skillMaxChars       = 200000
)

var (
	skillName        = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	skillGrant       = regexp.MustCompile(`^\s*world_grants\s*:`)
	skillMetadataKey = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]*$`)
	skillListKeys    = map[string]bool{"op": true}
	skillReadKeys    = map[string]bool{"op": true, "name": true, "max_chars": true}
)

type skillListing struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Digest      string `json:"skill_sha256"`
}

type excludedSkill struct {
	Name string `json:"name"`
	Why  string `json:"why"`
}

// Write the normal broker provenance envelope around Go-native skill results.
func (h *AilangToolHandler) skillResponse(ok bool, fields map[string]any) ([]byte, error) {
	resp := make(map[string]json.RawMessage, len(fields)+1)
	resp["ok"], _ = json.Marshal(ok)
	for key, value := range fields {
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		resp[key] = raw
	}
	return h.stamp(resp)
}

func (h *AilangToolHandler) skillRefusal(why string) ([]byte, error) {
	return h.skillResponse(false, map[string]any{"refused": why})
}

func openSkillDirectory(at int, name string) (*os.File, error) {
	fd, err := unix.Openat(at, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}

func (h *AilangToolHandler) executeSkillList(ctx context.Context, fields map[string]json.RawMessage) ([]byte, error) {
	if h.skillsDir == "" {
		return h.skillRefusal(NoSkillsCorpusRefusal)
	}
	if ref := checkAllowedKeys(fields, skillListKeys, "skill-list"); ref != nil {
		return h.stamp(ref)
	}
	root, err := openSkillDirectory(unix.AT_FDCWD, h.skillsDir)
	if err != nil {
		return h.skillRefusal("skills corpus cannot be opened")
	}
	defer root.Close()
	names, err := root.Readdirnames(skillMaxEntries + 1)
	if err != nil && err != io.EOF {
		return h.skillRefusal("skills corpus cannot be listed")
	}
	if !skillCatalogCountOK(len(names)) {
		return h.skillRefusal(skillCatalogueRefusal)
	}
	skills, excluded, err := catalogueSkills(ctx, root, names)
	if err != nil {
		return nil, err
	}
	return h.skillResponse(true, map[string]any{"skills": skills, "excluded": excluded})
}

func catalogueSkills(ctx context.Context, root *os.File, names []string) ([]skillListing, []excludedSkill, error) {
	slices.Sort(names)
	skills, excluded := []skillListing{}, []excludedSkill{}
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		item, _, why := loadSkill(root, name)
		if why != "" {
			excluded = append(excluded, excludedSkill{Name: name, Why: why})
			continue
		}
		skills = append(skills, item)
	}
	return skills, excluded, nil
}

func (h *AilangToolHandler) executeSkillRead(fields map[string]json.RawMessage) ([]byte, error) {
	if h.skillsDir == "" {
		return h.skillRefusal(NoSkillsCorpusRefusal)
	}
	if ref := checkAllowedKeys(fields, skillReadKeys, "skill-read"); ref != nil {
		return h.stamp(ref)
	}
	name, _, ref := parseOptionalString(fields, "name", "skill-read")
	if ref != nil {
		return h.stamp(ref)
	}
	cap, ref := parseOptionalIntRange(fields, "max_chars", defaultReadMaxChars, skillMinChars, skillMaxChars, "skill-read")
	if ref != nil {
		return h.stamp(ref)
	}
	root, err := openSkillDirectory(unix.AT_FDCWD, h.skillsDir)
	if err != nil {
		return h.skillRefusal("skills corpus cannot be opened")
	}
	defer root.Close()
	entry, raw, why := loadSkill(root, name)
	if why != "" {
		return h.skillRefusal(why)
	}
	if utf8.RuneCount(raw) > cap {
		return h.skillRefusal(skillMaxCharsRefusal)
	}
	return h.skillResponse(true, map[string]any{
		"name": entry.Name, "content": string(raw), "bytes": len(raw), "skill_sha256": entry.Digest,
	})
}

// Fstatat with AT_SYMLINK_NOFOLLOW is lstat relative to an open directory.
// The second check happens on the opened file, so a racing replacement
// cannot substitute a symlink, hard link, or non-regular file.
func skillEntryMode(dir *os.File, name string, kind uint32) bool {
	var st unix.Stat_t
	err := unix.Fstatat(int(dir.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW)
	return err == nil && uint32(st.Mode)&unix.S_IFMT == kind
}

func openSkillMarkdown(dir *os.File) (*os.File, error) {
	fd, err := unix.Openat(int(dir.Fd()), "SKILL.md", unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), "SKILL.md"), nil
}

func loadSkill(root *os.File, name string) (skillListing, []byte, string) {
	if !skillNameOK(name) {
		return skillListing{}, nil, skillNameRefusal
	}
	if !skillEntryMode(root, name, unix.S_IFDIR) {
		return skillListing{}, nil, skillDirRefusal
	}
	dir, err := openSkillDirectory(int(root.Fd()), name)
	if err != nil {
		return skillListing{}, nil, skillDirRefusal
	}
	defer dir.Close()
	if !skillEntryMode(dir, "SKILL.md", unix.S_IFREG) {
		return skillListing{}, nil, skillFileRefusal
	}
	file, err := openSkillMarkdown(dir)
	if err != nil {
		return skillListing{}, nil, skillFileRefusal
	}
	defer file.Close()
	var st unix.Stat_t
	if err := unix.Fstat(int(file.Fd()), &st); err != nil || st.Mode&unix.S_IFMT != unix.S_IFREG {
		return skillListing{}, nil, skillFileRefusal
	}
	if st.Nlink != 1 {
		return skillListing{}, nil, skillLinkRefusal
	}
	raw, err := io.ReadAll(io.LimitReader(file, skillMaxBytes+1))
	if err != nil {
		return skillListing{}, nil, "SKILL.md cannot be read"
	}
	if !skillContentBytesOK(len(raw)) {
		return skillListing{}, nil, skillContentRefusal
	}
	if !utf8.Valid(raw) {
		return skillListing{}, nil, "SKILL.md must be UTF-8"
	}
	description, why := skillDescription(raw, name)
	if why != "" {
		return skillListing{}, nil, why
	}
	digest := sha256.Sum256(raw)
	return skillListing{Name: name, Description: description, Digest: hex.EncodeToString(digest[:])}, raw, ""
}

func skillNameOK(name string) bool          { return skillName.MatchString(name) }
func skillGrantsClaimFree(line string) bool { return !skillGrant.MatchString(line) }
func skillCatalogCountOK(n int) bool        { return n >= 0 && n <= skillMaxEntries }
func skillContentBytesOK(n int) bool        { return n >= 0 && n <= skillMaxBytes }
func skillDescriptionBytesOK(n int) bool    { return n >= 0 && n <= skillMaxDescription }

func skillFrontmatterOK(delimited, parsed bool, name, directory, description string) bool {
	return delimited && parsed && name == directory && description != ""
}

// Frontmatter is a flat mapping of bare keys and single-line text values.
// Blank lines and comments are accepted. Inspect every header line for a
// grant claim before admitting any parsed metadata, including indented keys.
func skillDescription(raw []byte, directory string) (string, string) {
	lines := bytes.Split(raw, []byte{'\n'})
	if string(bytes.TrimSuffix(lines[0], []byte{'\r'})) != "---" {
		return "", skillMetadataRefusal
	}
	fields := map[string]string{}
	delimited, parsed := false, true
	for _, rawLine := range lines[1:] {
		line := strings.TrimSuffix(string(rawLine), "\r")
		if line == "---" {
			delimited = true
			break
		}
		if !skillGrantsClaimFree(line) {
			return "", skillGrantRefusal
		}
		if trimmed := strings.TrimSpace(line); trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, value, found := strings.Cut(line, ":")
		_, duplicate := fields[key]
		if !found || !skillMetadataKey.MatchString(key) || duplicate {
			parsed = false
			continue
		}
		fields[key] = strings.TrimSpace(value)
	}
	description := fields["description"]
	if !skillFrontmatterOK(delimited, parsed, fields["name"], directory, description) {
		return "", skillMetadataRefusal
	}
	if !skillDescriptionBytesOK(len(description)) {
		return "", skillDescriptionRefusal
	}
	return description, ""
}
