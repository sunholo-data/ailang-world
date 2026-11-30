package store

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
)

func TestCommitFinishRecord(t *testing.T) {
	const episode, used = "world/episode-finish/test", "world/episode-finish-used/test"
	for _, mode := range []string{"fresh", "used-only", "old-with-newer-head", "foreign-used", "repair-foreign-used", "rollback", "terminal-failure"} {
		t.Run(mode, func(t *testing.T) {
			s := openMem(t)
			ctx := boundedTestContext(t)
			old, newer := obj("old", "world/episode-finish/v1"), obj("newer", "world/episode-finish/v1")
			next := obj("next", "world/episode-finish/v1")
			put := func(name string, object Object) {
				t.Helper()
				if err := s.PutObject(ctx, object); err != nil {
					t.Fatal(err)
				}
				if err := s.SetRegistryHead(ctx, name, object.Hash); err != nil {
					t.Fatal(err)
				}
			}
			heads := func() [2]hashref.HashRef {
				t.Helper()
				var out [2]hashref.HashRef
				for i, name := range []string{episode, used} {
					ref, _, err := s.GetRegistryHead(ctx, name)
					if err != nil {
						t.Fatal(err)
					}
					out[i] = ref
				}
				return out
			}
			put(episode, old)
			usedName := used
			switch mode {
			case "used-only":
				put(used, next)
			case "old-with-newer-head":
				put(used, next)
				put(episode, newer)
			case "foreign-used", "repair-foreign-used":
				put(used, newer)
			case "terminal-failure":
				usedName = ""
			case "rollback":
				_, err := s.db.ExecContext(ctx, `CREATE TRIGGER block_finish BEFORE INSERT ON epoch_registry_heads
					WHEN NEW.registry_name='world/episode-finish-used/test' BEGIN SELECT RAISE(ABORT,'fixture used head refused'); END`)
				if err != nil {
					t.Fatal(err)
				}
			}
			before := heads()
			repair := mode == "used-only" || mode == "old-with-newer-head" || mode == "repair-foreign-used"
			err := s.CommitFinishRecord(ctx, episode, usedName, old.Hash, next, repair)
			switch mode {
			case "repair-foreign-used":
				_, found, readErr := s.GetObject(ctx, next.Hash)
				if !IsRegistryCASConflict(err) || heads() != before || found || readErr != nil {
					t.Fatalf("repair accepted a foreign used head or leaked a record: %v %v", err, readErr)
				}
			case "old-with-newer-head", "foreign-used":
				if !IsRegistryCASConflict(err) || heads() != before {
					t.Fatalf("%s: conflict wrote heads: %v", mode, err)
				}
			case "rollback":
				_, found, readErr := s.GetObject(ctx, next.Hash)
				if err == nil || !strings.Contains(err.Error(), "fixture used head refused") || heads() != before || found || readErr != nil {
					t.Fatalf("failed used-head write leaked object or heads: %v %v", err, readErr)
				}
			default:
				want := [2]hashref.HashRef{next.Hash, next.Hash}
				if usedName == "" {
					want[1] = hashref.HashRef{}
				}
				saved, found, readErr := s.GetObject(ctx, next.Hash)
				if err != nil || heads() != want || readErr != nil || !found || !bytes.Equal(saved.Payload, next.Payload) {
					t.Fatalf("%s: record was not committed: %v (object: %v)", mode, err, readErr)
				}
				if usedName != "" && s.CommitFinishRecord(ctx, episode, used, old.Hash, next, true) != nil {
					t.Fatal("read-back of the exact record must be idempotent")
				}
			}
		})
	}
}
