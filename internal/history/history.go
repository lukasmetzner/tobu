package history

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const maxEntries = 100

// History keeps session names ordered from most to least recently used.
type History struct {
	path string
}

func New(path string) History {
	return History{path: path}
}

func DefaultPath() (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "tobu", "history"), nil
}

func (h History) Load() ([]string, error) {
	data, err := os.ReadFile(h.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(strings.Split(string(data), "\n"), func(name string) bool { return name == "" }), nil
}

// Record marks names as used in the given order, so the last one becomes the most recent.
func (h History) Record(names ...string) error {
	entries, err := h.Load()
	if err != nil {
		return err
	}
	for _, name := range names {
		if name == "" {
			continue
		}
		entries = slices.DeleteFunc(entries, func(e string) bool { return e == name })
		entries = slices.Insert(entries, 0, name)
	}
	return h.save(entries[:min(len(entries), maxEntries)])
}

func (h History) save(entries []string) error {
	dir := filepath.Dir(h.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".history-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()

	if _, err := file.WriteString(strings.Join(entries, "\n") + "\n"); err != nil {
		return errors.Join(err, file.Close())
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), h.path)
}
