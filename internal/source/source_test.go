package source

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func digest(t *testing.T, path string) string {
	t.Helper()
	d, err := Digest(path)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDigestIgnoresRowOrderButNotRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ny2026.csv")
	write(t, path, "year,value\n2026,40\n2026,42\n")
	first := digest(t, path)
	write(t, path, "year,value\n2026,42\n2026,40\n")
	if digest(t, path) != first {
		t.Fatal("row order changed the digest")
	}
	write(t, path, "year,value\n2026,42\n2026,40\n2026,40\n")
	if digest(t, path) == first {
		t.Fatal("a duplicated record kept the digest")
	}
}

func TestDigestIgnoresBLSResponseTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c2020.json")
	write(t, path, `{"status":"ok","responseTime":1,"v":[1,2.5]}`)
	first := digest(t, path)
	write(t, path, `{"v":[1,2.5],"responseTime":900,"status":"ok"}`)
	if digest(t, path) != first {
		t.Fatal("server timing changed the digest")
	}
}

func TestWithin(t *testing.T) {
	root := t.TempDir()
	if !Within(filepath.Join(root, "a", "b"), root) || !Within(root, root) {
		t.Fatal("paths inside the root were not detected")
	}
	if Within(t.TempDir(), root) {
		t.Fatal("an external directory was rejected")
	}
}
