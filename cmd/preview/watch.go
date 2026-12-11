package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// watchSet is a group of files or folders that trigger the same kind of
// build.
type watchSet struct {
	ui    bool
	roots []string
}

type fileState struct {
	modTime time.Time
	size    int64
}

type snapshot map[string]fileState

// scan records the modification time and size of every file under roots.
// It skips hidden files and folders, such as editor swap files and .DS_Store.
func scan(roots []string) snapshot {
	snap := snapshot{}
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				// A file can disappear between listing a folder and
				// reading it. Ignore it and pick up the change next time.
				if errors.Is(err, fs.ErrNotExist) {
					return nil
				}
				return err
			}
			if path != root && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil //nolint:nilerr // the file was removed during the walk
			}
			snap[path] = fileState{modTime: info.ModTime(), size: info.Size()}
			return nil
		})
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("watch %s: %v", root, err)
		}
	}
	return snap
}

// changed reports whether any file was added, removed or modified.
func (s snapshot) changed(other snapshot) bool {
	if len(s) != len(other) {
		return true
	}
	for path, state := range s {
		o, ok := other[path]
		if !ok || !o.modTime.Equal(state.modTime) || o.size != state.size {
			return true
		}
	}
	return false
}

// watch polls each set every interval and calls onChange when a file in the
// set changes. It returns when ctx is cancelled.
func watch(ctx context.Context, interval time.Duration, sets []watchSet, onChange func(ui bool)) {
	snaps := make([]snapshot, len(sets))
	for i, set := range sets {
		snaps[i] = scan(set.roots)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		for i, set := range sets {
			next := scan(set.roots)
			if next.changed(snaps[i]) {
				snaps[i] = next
				onChange(set.ui)
			}
		}
	}
}
