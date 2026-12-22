package execcheck

import (
	"path/filepath"
	"strings"
)

// splitScript decodes words and marks unquoted control tokens with NUL.
// A redirect and its target are dropped: they are not operands, and an output
// file need not exist.
func splitScript(s string) ([]string, bool) {
	var tokens []string
	var word strings.Builder
	var quote byte
	active, redirect := false, false
	flush := func() {
		if active {
			if !redirect {
				tokens = append(tokens, word.String())
			}
			redirect = false
			word.Reset()
			active = false
		}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' && quote != '\'' {
			if i+1 == len(s) {
				return nil, false
			}
			next := s[i+1]
			if quote == 0 || strings.ContainsRune("\"$`\\\n", rune(next)) {
				i++
				if next != '\n' {
					word.WriteByte(next)
					active = true
				}
				continue
			}
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			} else {
				word.WriteByte(c)
			}
			continue
		}
		switch {
		case c == '\'' || c == '"':
			quote = c
			active = true
		case c == '#' && !active, c == '<' && i+1 < len(s) && s[i+1] == '<':
			return nil, false
		case c == '(' && i+1 < len(s) && s[i+1] == '(':
			return nil, false
		case c == '<' || c == '>':
			if i+1 < len(s) && s[i+1] == '(' {
				return nil, false
			}
			if strings.Trim(word.String(), "0123456789") == "" {
				word.Reset()
				active = false
			}
			flush()
			redirect = true
			for i+1 < len(s) && strings.ContainsRune("<>&|", rune(s[i+1])) {
				i++
			}
		case strings.ContainsRune(" \t\r", rune(c)):
			flush()
		case strings.ContainsRune("; &|()\n", rune(c)):
			flush()
			tokens = append(tokens, "\x00"+string(c))
		default:
			word.WriteByte(c)
			active = true
		}
	}
	if quote != 0 {
		return nil, false
	}
	flush()
	return tokens, true
}

type word struct {
	path   string
	linked bool
}

func staticWord(s string) bool {
	return s != "" && !strings.HasPrefix(s, "-") && !strings.ContainsAny(s, "$*?~=:`")
}

func relativeWord(cwd, s string) string {
	if cwd == "" || !staticWord(s) || filepath.IsAbs(s) {
		return ""
	}
	p := filepath.Join(cwd, s)
	if p == ".." || strings.HasPrefix(p, "../") {
		return ""
	}
	return p
}

// words decodes only explicit paths. A dynamic directory makes subsequent
// relative paths unknown, but absolute paths are still independent of cwd.
func words(root string, argv []string) ([]word, bool) {
	var out []word
	if len(argv) == 0 {
		return out, true
	}
	if strings.Contains(argv[0], "/") {
		out = append(out, word{path: argv[0]})
	}
	cwd := filepath.Clean(root)
	complete := true
	var stack, links []string
	emit := func(s string) {
		if !strings.Contains(s, "/") || !staticWord(s) {
			return
		}
		if filepath.IsAbs(s) {
			out = append(out, word{path: s})
			return
		}
		if p := relativeWord(cwd, s); p != "" && p != "." {
			linked := false
			for _, link := range links {
				if p == link || strings.HasPrefix(p, link+"/") {
					linked = true
					break
				}
			}
			out = append(out, word{p, linked})
		}
	}
	shell := filepath.Base(argv[0])
	if (shell == "sh" || shell == "bash") && len(argv) > 1 && argv[1] != "-c" && strings.HasPrefix(argv[1], "-") {
		for _, option := range argv[1:] {
			if option == "--" {
				break
			}
			if strings.HasPrefix(option, "-") && !strings.HasPrefix(option, "--") && strings.Contains(option, "c") {
				return out, false
			}
		}
	}
	if len(argv) < 3 || (shell != "sh" && shell != "bash") || argv[1] != "-c" {
		for _, s := range argv[1:] {
			emit(s)
		}
		return out, true
	}
	tokens, ok := splitScript(argv[2])
	if !ok {
		return out, false
	}
	scriptPrefix := out
	unsupported := false
	simple := func(args []string) {
		if len(args) == 0 {
			return
		}
		command := args[0]
		if filepath.IsAbs(command) {
			command = filepath.Base(command)
		}
		switch command {
		case "if", "then", "elif", "else", "fi", "while", "until", "do", "done", "for", "case", "esac", "function", "select", "{", "}", "!", "[[", "((", "command", "builtin", "env", "eval", "source", ".", "pushd", "popd":
			unsupported = true
			return
		}
		if strings.Contains(args[0], "=") {
			unsupported = true
			return
		}
		emit(args[0])
		switch command {
		case "[", "test", "echo", "printf", "trap", "find", "mkdir", "touch", "rm":
			// Their path arguments need not exist.
			return
		case "cd":
			if len(args) != 2 {
				cwd = ""
			} else {
				cwd = relativeWord(cwd, args[1])
			}
			if cwd == "" {
				complete = false
			}
			return
		case "ln":
			if target, name, ok := symbolicLink(args[1:]); ok {
				if !staticWord(name) {
					unsupported = true
					return
				}
				if filepath.IsAbs(target) {
					emit(target)
				}
				if p := relativeWord(cwd, name); p != "" {
					links = append(links, p)
				}
				return
			}
		}
		for _, s := range args[1:] {
			emit(s)
		}
	}
	start := 0
	for i, token := range tokens {
		if !strings.HasPrefix(token, "\x00") {
			continue
		}
		simple(tokens[start:i])
		if unsupported {
			return scriptPrefix, false
		}
		start = i + 1
		switch token {
		case "\x00(":
			stack = append(stack, cwd)
		case "\x00)":
			if len(stack) == 0 {
				return out, false
			}
			cwd = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
		}
	}
	simple(tokens[start:])
	if unsupported {
		return scriptPrefix, false
	}
	return out, complete && len(stack) == 0
}

func symbolicLink(args []string) (string, string, bool) {
	symbolic, intoDir := false, false
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		option := args[0]
		if option == "--" {
			args = args[1:]
			break
		}
		if option == "--symbolic" || (!strings.HasPrefix(option, "--") && strings.Contains(option, "s")) {
			symbolic = true
		}
		if strings.HasPrefix(option, "--target-directory") || (!strings.HasPrefix(option, "--") && strings.Contains(option, "t")) {
			intoDir = true
		}
		args = args[1:]
	}
	if !symbolic || len(args) == 0 {
		return "", "", false
	}
	if intoDir || len(args) > 2 {
		return "", "", true // several names, or a directory option: not decoded
	}
	target, name := args[0], "."
	if len(args) == 2 {
		name = args[1]
	}
	if !staticWord(name) {
		return target, name, true
	}
	if name == "." || strings.HasSuffix(name, "/") {
		base := filepath.Base(target)
		if !staticWord(base) || base == "." || base == ".." {
			return target, "", true
		}
		name = filepath.Join(name, base)
	}
	return target, name, true
}
