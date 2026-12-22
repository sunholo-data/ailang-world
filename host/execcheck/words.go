package execcheck

import "strings"

// splitScript decodes words and marks unquoted control tokens with NUL.
func splitScript(s string) ([]string, bool) {
	var tokens []string
	var word strings.Builder
	var quote byte
	active := false
	flush := func() {
		if active {
			tokens = append(tokens, word.String())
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
