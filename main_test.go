package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWalkSkipsIgnored(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("x"), 0644)
	os.Mkdir(filepath.Join(dir, "node_modules"), 0755)
	os.WriteFile(filepath.Join(dir, "node_modules", "skip.js"), []byte("y"), 0645)

	ignores := map[string]bool{"node_modules": true}
	names := collectNames(dir, ignores, 0)

	if contains(names, "node_modules") {
		t.Fatalf("忽略项不应出现: %v", names)
	}
	if !contains(names, "└── keep.txt") {
		t.Fatalf("应保留 keep.txt: %v", names)
	}
}

func collectNames(root string, ignores map[string]bool, maxDepth int) []string {
	out := make([]string, 0)
	walkTree(root, 0, ignores, maxDepth, &out)
	return out
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
