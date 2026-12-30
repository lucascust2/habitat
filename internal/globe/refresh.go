package globe

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lucascust2/real-estate-speculation/internal/source"
)

func Verify(root, directory, manifest string) error {
	if source.Within(directory, root) {
		return errors.New("keep source files outside the repository")
	}
	entries, err := source.Manifest(manifest)
	if err != nil {
		return err
	}
	changed, err := source.Check(directory, entries, source.Digest)
	if err != nil {
		return err
	}
	if changed != "" {
		return errors.New("review the changed source before rebuilding: " + changed)
	}
	return nil
}

func (b Builder) rebuild(inputs string, check bool) error {
	if err := Verify(b.Root, inputs, filepath.Join(b.Root, "research", "globe_sources.txt")); err != nil {
		return err
	}
	data := filepath.Join(b.Root, "app", "globe", "data")
	scratch, err := os.MkdirTemp(filepath.Dir(data), "stage-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	stage := Builder{b.Root, scratch}
	for _, step := range []func() error{
		func() error { return stage.Markets(inputs) },
		func() error { return stage.Places(inputs) },
		func() error { return stage.NewYork(inputs) },
		func() error { return stage.SaoPaulo(inputs) },
		func() error { return stage.Neighborhoods(inputs) },
		stage.Roofs,
	} {
		if err := step(); err != nil {
			return err
		}
	}
	test := exec.Command("node", "--test", "app/globe.test.cjs")
	test.Dir, test.Env = b.Root, append(os.Environ(), "HABITAT_DATA="+scratch)
	test.Stdout, test.Stderr = os.Stdout, os.Stderr
	if err := test.Run(); err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(scratch, "*.json"))
	if err != nil {
		return err
	}
	var changed []string
	previous := map[string][]byte{}
	for _, file := range files {
		name := filepath.Base(file)
		next, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		old, err := os.ReadFile(filepath.Join(data, name))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err != nil || !bytes.Equal(old, next) {
			changed = append(changed, name)
			if err == nil {
				previous[name] = old
			}
		}
	}
	if check && len(changed) > 0 {
		return errors.New("different outputs: " + strings.Join(changed, ", "))
	}
	for i, name := range changed {
		if err := os.Rename(filepath.Join(scratch, name), filepath.Join(data, name)); err != nil {
			for _, done := range changed[:i] {
				if old, ok := previous[done]; ok {
					err = errors.Join(err, os.WriteFile(filepath.Join(data, done), old, 0o644))
				} else {
					err = errors.Join(err, os.Remove(filepath.Join(data, done)))
				}
			}
			return err
		}
	}
	fmt.Printf("Validated %d aggregate files, replaced %d.\n", len(files), len(changed))
	return nil
}

func (b Builder) Refresh(inputs string, check bool) error {
	if inputs != "" {
		return b.rebuild(inputs, check)
	}
	tmp, err := os.MkdirTemp("", "globe-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := source.Download(tmp, filepath.Join(b.Root, "research", "globe_sources.txt"), b.Root); err != nil {
		return err
	}
	return b.rebuild(tmp, check)
}
