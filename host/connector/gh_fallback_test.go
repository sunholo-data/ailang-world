package connector

import (
	"errors"
	"os"
	"testing"
	"time"
)

type fakeFileInfo struct {
	name string
	mode os.FileMode
	dir  bool
}

func (f fakeFileInfo) Name() string       { return f.name }
func (f fakeFileInfo) Size() int64        { return 0 }
func (f fakeFileInfo) Mode() os.FileMode  { return f.mode }
func (f fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (f fakeFileInfo) IsDir() bool        { return f.dir }
func (f fakeFileInfo) Sys() any           { return nil }

func TestResolveGHBinary(t *testing.T) {
	t.Run("prefers PATH when present", func(t *testing.T) {
		got, err := resolveGHBinary(
			func(string) (string, error) { return "/custom/bin/gh", nil },
			func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
		)
		if err != nil || got != "/custom/bin/gh" {
			t.Fatalf("got (%q, %v), want (/custom/bin/gh, nil)", got, err)
		}
	})

	t.Run("falls back to homebrew path under minimal launchd PATH", func(t *testing.T) {
		got, err := resolveGHBinary(
			func(string) (string, error) { return "", errors.New("not in PATH") },
			func(p string) (os.FileInfo, error) {
				if p == "/opt/homebrew/bin/gh" {
					return fakeFileInfo{name: "gh", mode: 0o755}, nil
				}
				return nil, os.ErrNotExist
			},
		)
		if err != nil || got != "/opt/homebrew/bin/gh" {
			t.Fatalf("got (%q, %v), want (/opt/homebrew/bin/gh, nil)", got, err)
		}
	})

	t.Run("skips directories and non-executable files", func(t *testing.T) {
		got, err := resolveGHBinary(
			func(string) (string, error) { return "", errors.New("not in PATH") },
			func(p string) (os.FileInfo, error) {
				if p == "/opt/homebrew/bin/gh" {
					return fakeFileInfo{name: "gh", mode: 0o644}, nil
				}
				if p == "/usr/local/bin/gh" {
					return fakeFileInfo{name: "gh", mode: 0o755}, nil
				}
				return nil, os.ErrNotExist
			},
		)
		if err != nil || got != "/usr/local/bin/gh" {
			t.Fatalf("got (%q, %v), want (/usr/local/bin/gh, nil)", got, err)
		}
	})

	t.Run("returns PATH error when no candidate exists", func(t *testing.T) {
		_, err := resolveGHBinary(
			func(string) (string, error) { return "", errors.New("not in PATH") },
			func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
		)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}
