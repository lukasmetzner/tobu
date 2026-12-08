package history

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoadMissingFile(t *testing.T) {
	got, err := New(filepath.Join(t.TempDir(), "history")).Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

func TestRecord(t *testing.T) {
	h := New(filepath.Join(t.TempDir(), "tobu", "history"))
	steps := []struct {
		names []string
		want  []string
	}{
		{names: []string{"", "a"}, want: []string{"a"}},
		{names: []string{"a", "b"}, want: []string{"b", "a"}},
		{names: []string{"b", "c"}, want: []string{"c", "b", "a"}},
		{names: []string{"c", "a"}, want: []string{"a", "c", "b"}},
		{names: []string{"has space"}, want: []string{"has space", "a", "c", "b"}},
	}
	for _, step := range steps {
		if err := h.Record(step.names...); err != nil {
			t.Fatal(err)
		}
		got, err := h.Load()
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, step.want) {
			t.Errorf("after Record(%q) = %q, want %q", step.names, got, step.want)
		}
	}
}

func TestRecordCapsEntries(t *testing.T) {
	h := New(filepath.Join(t.TempDir(), "history"))
	for i := range maxEntries + 5 {
		if err := h.Record(fmt.Sprint(i)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := h.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != maxEntries || got[0] != fmt.Sprint(maxEntries+4) {
		t.Errorf("got %d entries starting with %q", len(got), got[0])
	}
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/state")
	if got, _ := DefaultPath(); got != "/state/tobu/history" {
		t.Errorf("got %q", got)
	}

	t.Setenv("XDG_STATE_HOME", "relative")
	t.Setenv("HOME", "/home/user")
	if got, _ := DefaultPath(); got != "/home/user/.local/state/tobu/history" {
		t.Errorf("got %q", got)
	}
}
