package source

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const pageSize = 2000

type arcgisPage struct {
	Fields []struct {
		Name string `json:"name"`
	} `json:"fields"`
	Features []struct {
		Attributes map[string]any `json:"attributes"`
		Centroid   *struct{ X, Y float64 }
		Geometry   *struct{ Rings [][][]float64 }
	} `json:"features"`
	Exceeded bool            `json:"exceededTransferLimit"`
	Error    json.RawMessage `json:"error"`
}

// arcgisCSV pages through a layer query and stores it as one table. Shapes are
// reduced to the average vertex of their first ring.
func arcgisCSV(address, path string) error {
	part, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".part*")
	if err != nil {
		return err
	}
	defer os.Remove(part.Name())
	defer part.Close()
	page := part.Name() + ".page"
	defer os.Remove(page)
	out := csv.NewWriter(part)
	var names []string
	for offset := 0; ; {
		if err := retrieve(fmt.Sprintf("%s&resultOffset=%d&resultRecordCount=%d&f=json", address, offset, pageSize), page, ""); err != nil {
			return err
		}
		data, err := os.ReadFile(page)
		if err != nil {
			return err
		}
		var result arcgisPage
		decoder := json.NewDecoder(strings.NewReader(string(data)))
		decoder.UseNumber()
		if err := decoder.Decode(&result); err != nil {
			return err
		}
		if result.Error != nil {
			return errors.New("query failed: " + address + " " + string(result.Error))
		}
		if names == nil {
			for _, f := range result.Fields {
				names = append(names, f.Name)
			}
			if err := out.Write(append(append([]string{}, names...), "x", "y")); err != nil {
				return err
			}
		}
		for _, f := range result.Features {
			row := make([]string, len(names)+2)
			for i, name := range names {
				if v := f.Attributes[name]; v != nil {
					row[i] = fmt.Sprint(v)
				}
			}
			x, y := 0.0, 0.0
			if f.Centroid != nil {
				x, y = f.Centroid.X, f.Centroid.Y
			} else if f.Geometry != nil && len(f.Geometry.Rings) > 0 {
				for _, p := range f.Geometry.Rings[0] {
					x, y = x+p[0], y+p[1]
				}
				n := float64(len(f.Geometry.Rings[0]))
				x, y = x/n, y/n
			}
			if x != 0 {
				row[len(names)] = strconv.FormatFloat(x, 'f', 6, 64)
				row[len(names)+1] = strconv.FormatFloat(y, 'f', 6, 64)
			}
			if err := out.Write(row); err != nil {
				return err
			}
		}
		offset += len(result.Features)
		if !result.Exceeded || len(result.Features) == 0 {
			break
		}
	}
	out.Flush()
	if err := out.Error(); err != nil {
		return err
	}
	if err := part.Close(); err != nil {
		return err
	}
	return os.Rename(part.Name(), path)
}
