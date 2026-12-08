package launcher

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/lukasmetzner/tobu/internal/finder"
	"github.com/lukasmetzner/tobu/internal/history"
	"github.com/lukasmetzner/tobu/internal/multiplexer"
	"github.com/lukasmetzner/tobu/internal/picker"
)

type Launcher struct {
	Finder      finder.Finder
	Multiplexer multiplexer.Multiplexer
	History     history.History
	Commands    [][]string
}

func (l Launcher) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return l.pick(ctx)
	}

	dir, err := l.resolve(ctx, args)
	if err != nil {
		return err
	}

	current, err := l.Multiplexer.CurrentSession(ctx)
	if err != nil {
		return err
	}
	return l.open(ctx, current, target{session: l.Multiplexer.SessionName(dir), dir: dir})
}

func (l Launcher) pick(ctx context.Context) error {
	sessions, err := l.Multiplexer.Sessions(ctx)
	if err != nil {
		return err
	}

	current, err := l.Multiplexer.CurrentSession(ctx)
	if err != nil {
		return err
	}

	dirs, err := l.Finder.Directories(ctx)
	if err != nil {
		return err
	}

	recent, err := l.History.Load()
	if err != nil {
		return err
	}

	targets := collect(sessions, current, recent, dirs, l.Multiplexer.SessionName)
	if len(targets) == 0 {
		return errors.New("no open sessions and no directories to pick from")
	}

	deleteSession := func(i int) ([]picker.Item, error) {
		t := targets[i]
		if !t.running {
			return items(targets), nil
		}
		if err := l.Multiplexer.Delete(ctx, t.session); err != nil {
			return nil, err
		}
		sessions = slices.DeleteFunc(sessions, func(name string) bool { return name == t.session })
		targets = collect(sessions, current, recent, dirs, l.Multiplexer.SessionName)
		return items(targets), nil
	}

	selected, err := picker.Run(ctx, items(targets), deleteSession)
	if err != nil {
		return err
	}
	return l.open(ctx, current, targets[selected])
}

func (l Launcher) resolve(ctx context.Context, args []string) (string, error) {
	if len(args) == 1 && isDir(args[0]) {
		return filepath.Abs(args[0])
	}
	return l.Finder.Query(ctx, args)
}

func (l Launcher) open(ctx context.Context, current string, t target) error {
	if t.dir != "" {
		if err := l.Finder.Visit(ctx, t.dir); err != nil {
			return err
		}
	}
	if err := l.History.Record(current, t.session); err != nil {
		return err
	}
	if t.running {
		return l.Multiplexer.Attach(t.session)
	}
	return l.Multiplexer.Open(ctx, multiplexer.Session{
		Name:     t.session,
		Dir:      t.dir,
		Commands: l.Commands,
	})
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
