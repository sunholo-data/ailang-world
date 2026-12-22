package execcheck

import (
	"reflect"
	"testing"
)

func TestWords(t *testing.T) {
	t.Run("unclosed", func(t *testing.T) {
		for _, script := range []string{"exec x/y 'unclosed", `exec x/y "unclosed`, "exec x/y # comment", "cat <<EOF\nx/y\nEOF"} {
			if got, complete := splitScript(script); complete || len(got) != 0 {
				t.Errorf("script %q: %v complete=%v", script, got, complete)
			}
		}
	})
	t.Run("lexer", func(t *testing.T) {
		script := "a '' \";\" 'a'\\''b' \"a\\q\" \"a\\\"b\" a\\ b\n|"
		want := []string{"a", "", ";", "a'b", "a\\q", "a\"b", "a b", "\x00\n", "\x00|"}
		if got, complete := splitScript(script); !complete || !reflect.DeepEqual(got, want) {
			t.Errorf("tokens %q complete=%v, want %q", got, complete, want)
		}
	})
}
