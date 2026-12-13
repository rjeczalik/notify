// Copyright (c) 2014-2015 The Notify Authors. All rights reserved.
// Use of this source code is governed by the MIT license that can be
// found in the LICENSE file.

package notify

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"
)

func lockDir(t *testing.T, dir string) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a non-root Unix user to make a directory unreadable")
	}
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0755) })
}

func TestNodeAddDirSkipsUnreadableSubdir(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a/deep/", "locked/", "z/"} {
		if err := tmpcreateall(dir, name); err != nil {
			t.Fatal(err)
		}
	}
	lockDir(t, filepath.Join(dir, "locked"))

	var visited []string
	err := newnode(dir).AddDir(func(nd node) error {
		rel, err := filepath.Rel(dir, nd.Name)
		visited = append(visited, filepath.ToSlash(rel))
		return err
	})
	if err != nil {
		t.Fatalf("want err=nil; got %v", err)
	}
	sort.Strings(visited)
	want := []string{".", "a", "a/deep", "locked", "z"}
	if !reflect.DeepEqual(visited, want) {
		t.Fatalf("want visited=%v; got %v", want, visited)
	}
}

func TestNodeAddDirFailsOnUnreadableRoot(t *testing.T) {
	dir := t.TempDir()
	lockDir(t, dir)

	if err := newnode(dir).AddDir(func(node) error { return nil }); !os.IsPermission(err) {
		t.Fatalf("want permission error; got %v", err)
	}
}
