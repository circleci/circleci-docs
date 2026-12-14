package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"
)

func TestSnapshotChanges(t *testing.T) {
	root := t.TempDir()
	page := filepath.Join(root, "modules", "ROOT", "pages", "index.adoc")
	write(t, page, "= Home\n")
	assert.Assert(t, cmp.Len(scan([]string{root}), 1))

	tests := []struct {
		name   string
		change func(t *testing.T)
		want   bool
	}{
		{
			name:   "nothing changed",
			change: func(*testing.T) {},
			want:   false,
		},
		{
			name: "hidden file added",
			change: func(t *testing.T) {
				write(t, filepath.Join(root, "modules", ".index.adoc.swp"), "x")
			},
			want: false,
		},
		{
			name: "file in hidden folder added",
			change: func(t *testing.T) {
				write(t, filepath.Join(root, ".cache", "x.adoc"), "x")
			},
			want: false,
		},
		{
			name: "file edited",
			change: func(t *testing.T) {
				write(t, page, "= Home page\n")
			},
			want: true,
		},
		{
			name: "modification time changed",
			change: func(t *testing.T) {
				later := time.Now().Add(time.Minute)
				err := os.Chtimes(page, later, later)
				assert.NilError(t, err)
			},
			want: true,
		},
		{
			name: "file added",
			change: func(t *testing.T) {
				write(t, filepath.Join(root, "modules", "ROOT", "nav.adoc"), "* xref:index.adoc[]\n")
			},
			want: true,
		},
		{
			name: "file removed",
			change: func(t *testing.T) {
				err := os.Remove(page)
				assert.NilError(t, err)
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := scan([]string{root})
			tt.change(t)
			assert.Check(t, cmp.Equal(scan([]string{root}).changed(before), tt.want))
		})
	}
}

func TestScanAcceptsFilesAndMissingRoots(t *testing.T) {
	root := t.TempDir()
	playbook := filepath.Join(root, "antora-playbook.yml")
	write(t, playbook, "site: {}\n")

	snap := scan([]string{playbook, filepath.Join(root, "does-not-exist")})
	assert.Check(t, cmp.Len(snap, 1))
	_, ok := snap[playbook]
	assert.Check(t, ok, "scan = %v, want the playbook", snap)
}

func TestWatchReportsTheSetThatChanged(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const interval = 500 * time.Millisecond
		root := t.TempDir()
		docs := filepath.Join(root, "docs")
		ui := filepath.Join(root, "ui", "src")
		write(t, filepath.Join(docs, "a.adoc"), "a")
		write(t, filepath.Join(ui, "site.css"), "a")

		changes := make(chan bool, 10)
		ctx, cancel := context.WithCancel(t.Context())
		t.Cleanup(cancel)
		go watch(ctx, interval, []watchSet{
			{ui: false, roots: []string{docs}},
			{ui: true, roots: []string{ui}},
		}, func(ui bool) { changes <- ui })

		// tick lets one polling interval pass and returns the changes the
		// watcher reported.
		tick := func() []bool {
			time.Sleep(interval)
			synctest.Wait()
			var got []bool
			for len(changes) > 0 {
				got = append(got, <-changes)
			}
			return got
		}

		synctest.Wait()
		assert.Check(t, cmp.Len(tick(), 0), "change reported with no edits")

		write(t, filepath.Join(ui, "site.css"), "changed")
		assert.Check(t, cmp.DeepEqual(tick(), []bool{true}))

		write(t, filepath.Join(docs, "a.adoc"), "changed")
		assert.Check(t, cmp.DeepEqual(tick(), []bool{false}))
	})
}

func write(t *testing.T, path, body string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	assert.NilError(t, err)
	err = os.WriteFile(path, []byte(body), 0o644)
	assert.NilError(t, err)
}
