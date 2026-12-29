package globe

import (
	"errors"
	"path/filepath"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/source"
)

func (b Builder) Places(directory string) error {
	entries, err := source.Manifest(filepath.Join(b.Root, "research", "globe_sources.txt"))
	if err != nil {
		return err
	}
	changed, err := source.Check(directory, entries, source.Digest, "cities.csv", "us.zip")
	if err != nil {
		return err
	}
	if changed != "" {
		return errors.New("changed source: " + changed)
	}
	records, err := jsonfmt.ReadFile(filepath.Join(b.Dest, "markets.json"))
	if err != nil {
		return err
	}
	list, ok := records.([]any)
	if !ok {
		return errors.New("unexpected markets.json")
	}
	result, err := places(directory, list)
	if err != nil {
		return err
	}
	return b.save("places.json", result, jsonfmt.Compact)
}
