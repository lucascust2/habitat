package globe

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"iter"
	"os"
	"path/filepath"
	"strings"

	"github.com/lucascust2/real-estate-speculation/internal/geo"
	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/source"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

type Builder struct {
	Root, Dest string
}

func New(root string) Builder {
	dest := os.Getenv("HABITAT_DATA")
	if dest == "" {
		dest = filepath.Join(root, "app", "globe", "data")
	}
	return Builder{root, dest}
}

func (b Builder) external(directory string) error {
	if source.Within(directory, b.Root) {
		return errors.New("use an external input directory")
	}
	return nil
}

func (b Builder) save(name string, value any, format jsonfmt.Format) error {
	data, err := jsonfmt.Marshal(value, format)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(b.Dest, name), data, 0o644)
}

type Feature struct {
	Properties *jsonfmt.Dict
	Shape      geo.Multi
}

func (f Feature) Text(key string) string { return jsonfmt.Text(f.Properties.Get(key)) }

func ReadFeatures(path string, keep func(Feature) bool) ([]Feature, error) {
	value, err := jsonfmt.ReadFile(path)
	if err != nil {
		return nil, err
	}
	collection, ok := value.(*jsonfmt.Dict)
	if !ok {
		return nil, errors.New("not a feature collection: " + path)
	}
	list, ok := collection.Get("features").([]any)
	if !ok {
		return nil, errors.New("not a feature collection: " + path)
	}
	var result []Feature
	for _, item := range list {
		record, ok := item.(*jsonfmt.Dict)
		if !ok {
			return nil, errors.New("bad feature in " + path)
		}
		properties, _ := record.Get("properties").(*jsonfmt.Dict)
		f := Feature{Properties: properties}
		if keep != nil && !keep(f) {
			continue
		}
		geometry, ok := record.Get("geometry").(*jsonfmt.Dict)
		if !ok {
			return nil, errors.New("missing geometry in " + path)
		}
		kind, _ := geometry.Get("type").(string)
		if f.Shape, err = geo.Decode(kind, geometry.Get("coordinates")); err != nil {
			return nil, err
		}
		result = append(result, f)
	}
	return result, nil
}

func zipRows(path string, sep rune, latin1 bool) iter.Seq2[[]string, error] {
	return func(yield func([]string, error) bool) {
		archive, err := zip.OpenReader(path)
		if err != nil {
			yield(nil, err)
			return
		}
		defer archive.Close()
		member, err := archive.File[0].Open()
		if err != nil {
			yield(nil, err)
			return
		}
		defer member.Close()
		var reader io.Reader = member
		if latin1 {
			data, err := io.ReadAll(member)
			if err != nil {
				yield(nil, err)
				return
			}
			reader = strings.NewReader(tabular.Latin1(data))
		}
		header := true
		for row, err := range tabular.CSV(reader, sep) {
			if header && err == nil {
				header = false
				continue
			}
			if !yield(row, err) {
				return
			}
		}
	}
}

func zipFirst(data []byte) (io.ReadCloser, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	if len(archive.File) == 0 {
		return nil, errors.New("empty archive")
	}
	return archive.File[0].Open()
}
