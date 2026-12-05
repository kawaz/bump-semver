package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func tempWriteFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}
	return dir
}

// nonVcsTempDir returns a fresh empty directory that has no `.jj` / `.git`
// in itself or any ancestor, for tests asserting behaviour outside a VCS.
// t.TempDir() alone is not enough: when TMPDIR points inside a repository
// (e.g. <repo>/tmp.local/<id>/), detectVcs walks up and finds that repo.
// The walk in detectVcs is our own os.Stat loop, so GIT_CEILING_DIRECTORIES
// or jj settings cannot bound it; picking a verified location is the only
// way. The ancestor check is written independently of probeRepoMarkers so
// the fixture does not depend on the code under test.
func nonVcsTempDir(t *testing.T) string {
	t.Helper()
	roots := []string{os.TempDir()}
	if runtime.GOOS != "windows" {
		roots = append(roots, "/tmp")
	}
	var rejected []string
	for _, root := range roots {
		if marker := findVcsMarkerUpward(root); marker != "" {
			rejected = append(rejected, root+" (found "+marker+")")
			continue
		}
		dir, err := os.MkdirTemp(root, "bump-semver-novcs-")
		if err != nil {
			rejected = append(rejected, root+" ("+err.Error()+")")
			continue
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		if marker := findVcsMarkerUpward(dir); marker != "" {
			t.Fatalf("nonVcsTempDir: %s unexpectedly sits under %s", dir, marker)
		}
		return dir
	}
	t.Fatalf("nonVcsTempDir: no candidate directory outside a VCS repository: %s", strings.Join(rejected, "; "))
	return ""
}

// findVcsMarkerUpward returns the first `.jj` / `.git` path found in dir or
// its ancestors (checking both the given path and its symlink-resolved
// form, since os.Getwd may report either), or "" if none exists.
func findVcsMarkerUpward(dir string) string {
	starts := []string{dir}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil && resolved != dir {
		starts = append(starts, resolved)
	}
	for _, start := range starts {
		d, err := filepath.Abs(start)
		if err != nil {
			return start + " (abs: " + err.Error() + ")"
		}
		for {
			for _, name := range []string{".jj", ".git"} {
				p := filepath.Join(d, name)
				if _, err := os.Stat(p); err == nil {
					return p
				}
			}
			parent := filepath.Dir(d)
			if parent == d {
				break
			}
			d = parent
		}
	}
	return ""
}

func mustRun(t *testing.T, argv ...string) string {
	t.Helper()
	var stdout bytes.Buffer
	if err := run(argv, bytes.NewReader(nil), &stdout, &bytes.Buffer{}); err != nil {
		t.Fatalf("run %v: %v", argv, err)
	}
	return stdout.String()
}

func tryRun(argv ...string) error {
	return run(argv, bytes.NewReader(nil), &bytes.Buffer{}, &bytes.Buffer{})
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return string(got)
}

// inspectVia routes Inspect through detectHandler so tests exercise the
// real dispatcher (DR-0005 path-aware confidence-ranked candidates).
func inspectVia(path string, content []byte) (Inspection, error) {
	h, err := detectHandler(path)
	if err != nil {
		return Inspection{}, err
	}
	return h.Inspect(content)
}

// replaceVia is the symmetric helper for Replace. It runs Inspect first to
// pin the resolved rule on the handler, then delegates to Replace.
func replaceVia(path string, content []byte, current, newVersion string) ([]byte, error) {
	h, err := detectHandler(path)
	if err != nil {
		return nil, err
	}
	if _, err := h.Inspect(content); err != nil {
		return nil, err
	}
	return h.Replace(content, current, newVersion)
}
