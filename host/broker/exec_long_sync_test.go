package broker

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func readLongRecord(t *testing.T, path string) execLongRecord {
	t.Helper()
	var rec execLongRecord
	if err := json.Unmarshal([]byte(longRead(t, path)), &rec); err != nil {
		t.Fatal(err)
	}
	return rec
}

func TestExecLongDurableWriteSyncs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ep", "entry.json")
	var events []string
	if err := writeRunRecord(path, execLongRecord{Status: execLongIntent}, func(f *os.File) error {
		if f.Name() == filepath.Dir(path) {
			events = append(events, "directory")
			if got := readLongRecord(t, path); got.Status != execLongIntent {
				t.Fatalf("directory flushed before publication: %+v", got)
			}
		} else {
			events = append(events, "file")
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("file flushed after publication: %v", err)
			}
		}
		return f.Sync()
	}); err != nil || !reflect.DeepEqual(events, []string{"file", "directory"}) {
		t.Fatalf("sync order: %v, %v", events, err)
	}
}
