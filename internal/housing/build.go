package housing

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lucascust2/real-estate-speculation/internal/source"
	"github.com/lucascust2/real-estate-speculation/internal/store"
)

const snapshot = "2026-12-28"

func Build(root, folder, output string, download bool) (err error) {
	if source.Within(folder, root) {
		return errors.New("raw data must be outside the repository")
	}
	manifest := filepath.Join(root, "research", "housing_sources.txt")
	if download {
		if err := source.Download(folder, manifest, root); err != nil {
			return err
		}
	}
	if _, err := os.Stat(output); err == nil {
		return errors.New("choose an unused output filename: " + output)
	}
	tmp, err := os.MkdirTemp(filepath.Dir(output), "build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	staged := filepath.Join(tmp, "research.sqlite")
	if err := populate(root, folder, manifest, staged); err != nil {
		return err
	}
	return os.Link(staged, output)
}

func populate(root, folder, manifest, path string) error {
	entries, err := source.Manifest(manifest)
	if err != nil {
		return err
	}
	changed, err := source.Check(folder, entries, source.Digest)
	if err != nil {
		return err
	}
	if changed != "" {
		return fmt.Errorf("changed source %s, review the new release before rebuilding", changed)
	}
	observations, err := markets(folder)
	if err != nil {
		return err
	}
	schema, err := os.ReadFile(filepath.Join(root, "research", "housing.sql"))
	if err != nil {
		return err
	}
	db, err := store.Open(path, false)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.Exec(string(schema)); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, e := range entries {
		if _, err := tx.Exec("INSERT INTO inputs VALUES(?,?,?,?)", e.Name, e.Digest, e.URL, snapshot); err != nil {
			return err
		}
	}
	for _, s := range catalog {
		if _, err := tx.Exec("INSERT INTO series VALUES(?,?,?,?,?)", s.measure, s.country, s.units, s.description, s.files); err != nil {
			return err
		}
	}
	insert, err := tx.Prepare("INSERT INTO observations VALUES(?,?,?,?)")
	if err != nil {
		return err
	}
	for _, o := range observations {
		if o.ym < 198001 || o.ym > 202611 {
			continue
		}
		if _, err := insert.Exec(o.measure, o.area, o.ym, o.value); err != nil {
			return fmt.Errorf("%s %s %d: %w", o.measure, o.area, o.ym, err)
		}
	}
	if err := scenarios(tx); err != nil {
		return err
	}
	if err := access(tx, folder); err != nil {
		return err
	}
	if err := localSamples(tx, folder); err != nil {
		return err
	}
	var state string
	if err := tx.QueryRow("PRAGMA integrity_check").Scan(&state); err != nil || state != "ok" {
		return errors.Join(errors.New("failed database integrity check"), err)
	}
	broken, err := tx.Query("PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	unlinked := broken.Next()
	broken.Close()
	if unlinked {
		return errors.New("unlinked market series")
	}
	return tx.Commit()
}

func localSamples(tx *sql.Tx, folder string) error {
	cpiBR, err := store.Series(tx, "cpi_br", "")
	if err != nil {
		return err
	}
	cpiUS, err := store.Series(tx, "cpi_us", "")
	if err != nil {
		return err
	}
	fmt.Println("Processing Belo Horizonte")
	events, err := belo(folder)
	if err != nil {
		return err
	}
	if err := municipal(tx, "Belo Horizonte", "BRL", events, cpiBR); err != nil {
		return err
	}
	for _, b := range []struct {
		borough int
		area    string
	}{{5, "Staten Island"}, {3, "Brooklyn"}} {
		fmt.Println("Processing", b.area)
		events, err := newYork(folder, b.borough)
		if err != nil {
			return err
		}
		if err := municipal(tx, b.area, "USD", events, cpiUS); err != nil {
			return err
		}
	}
	return nil
}
