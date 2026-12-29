package globe

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/lucascust2/real-estate-speculation/internal/geo"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/store"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

var months = strings.Fields("JAN FEV MAR ABR MAI JUN JUL AGO")

type payment struct {
	year int
	sale Sale
}

func Digits(value any, width int) (string, error) {
	n, ok := tabular.Number(value)
	if !ok {
		var err error
		if n, err = strconv.ParseFloat(strings.TrimSpace(tabular.Text(value)), 64); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%0*d", width, int64(n)), nil
}

func transfers(root, directory string) (map[string][]payment, error) {
	byBlock := map[string][]payment{}
	cpi, err := store.CPI(root, "br")
	if err != nil {
		return nil, err
	}
	for year := 2023; year <= lastYear; year++ {
		book, err := tabular.Open(filepath.Join(directory, fmt.Sprintf("%d.xlsx", year)))
		if err != nil {
			return nil, err
		}
		kept := 0
		for month, sheet := range book.Sheets[:min(8, len(book.Sheets))] {
			if !strings.HasPrefix(strings.ToUpper(sheet.Name), months[month]) {
				return nil, errors.New("unexpected sheet: " + sheet.Name)
			}
			header := true
			for r, err := range sheet.Rows() {
				if err != nil {
					return nil, err
				}
				if header {
					header = false
					continue
				}
				if len(r) < 25 || !strings.HasPrefix(tabular.Text(r[7]), "1.") {
					continue
				}
				if share, ok := tabular.Number(r[11]); !ok || share != 100 {
					continue
				}
				if !strings.Contains(strings.ToLower(tabular.Text(r[24])), "apartamento") || tabular.Empty(r[0]) {
					continue
				}
				price, err := tabular.Float(r[8])
				if err != nil {
					return nil, err
				}
				area, err := tabular.Float(r[22])
				if err != nil {
					return nil, err
				}
				if price <= 10000 || area < 20 || area > 400 || price/area < 500 || price/area > 100000 {
					continue
				}
				key, err := Digits(r[0], 11)
				if err != nil {
					return nil, err
				}
				if len(key) != 11 {
					continue
				}
				then, ok := cpi[year*100+month+1]
				if !ok {
					return nil, fmt.Errorf("no price index for %d-%02d", year, month+1)
				}
				byBlock[key[:6]] = append(byBlock[key[:6]], payment{year, Sale{price / area * cpi[store.BaseMonth] / then, area}})
				kept++
			}
		}
		book.Close()
		fmt.Println(year, "filtered records", kept)
	}
	return byBlock, nil
}

type lot struct {
	x, y float64
	file string
}

func ZipMember(archive *zip.Reader, match func(string) bool) ([]byte, error) {
	for _, f := range archive.File {
		if match(f.Name) {
			r, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer r.Close()
			return io.ReadAll(r)
		}
	}
	return nil, errors.New("missing archive member")
}

func Shapefile(data []byte, latin1 bool) ([]tabular.Shape, []string, []map[string]string, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, nil, nil, err
	}
	part := func(extension string) ([]byte, error) {
		return ZipMember(archive, func(name string) bool { return strings.HasSuffix(name, extension) })
	}
	shp, err := part(".shp")
	if err != nil {
		return nil, nil, nil, err
	}
	dbf, err := part(".dbf")
	if err != nil {
		return nil, nil, nil, err
	}
	shapes, err := tabular.SHP(shp)
	if err != nil {
		return nil, nil, nil, err
	}
	fields, records, err := tabular.DBF(dbf, latin1)
	if err == nil && len(records) != len(shapes) {
		err = errors.New("shapes and records differ")
	}
	return shapes, fields, records, err
}

func blocks(directory string, wanted map[string][]payment) (map[string][]lot, error) {
	found := map[string][]lot{}
	districts, err := zip.OpenReader(filepath.Join(directory, "shapes.zip"))
	if err != nil {
		return nil, err
	}
	defer districts.Close()
	for _, file := range districts.File {
		data, err := ZipMember(&districts.Reader, func(name string) bool { return name == file.Name })
		if err != nil {
			return nil, err
		}
		shapes, _, records, err := Shapefile(data, true)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file.Name, err)
		}
		for i, record := range records {
			key := record["lo_setor"] + record["lo_quadra"]
			if _, ok := wanted[key]; ok {
				box := shapes[i].BBox
				found[key] = append(found[key], lot{(box[0] + box[2]) / 2, (box[1] + box[3]) / 2, file.Name})
			}
		}
	}
	return found, nil
}

func (b Builder) SaoPaulo(directory string) error {
	if err := b.external(directory); err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(directory, "distritos.zip"))
	if err != nil {
		return err
	}
	shapes, _, records, err := Shapefile(data, false)
	if err != nil {
		return err
	}
	var rows []Area
	for i, r := range records {
		if r["CD_MUN"] == "3550308" {
			rows = append(rows, Area{"sp-" + r["CD_DIST"], r["NM_DIST"], geo.FromShapefile(shapes[i].Rings)})
		}
	}
	areas, err := NewAreas(rows, 96)
	if err != nil {
		return err
	}
	sales, err := transfers(b.Root, directory)
	if err != nil {
		return err
	}
	parcels, err := blocks(directory, sales)
	if err != nil {
		return err
	}
	grid := geo.SaoPaulo()
	for _, key := range slices.Sorted(maps.Keys(parcels)) {
		var xs, ys []float64
		files := map[string]bool{}
		for _, l := range parcels[key] {
			xs, ys = append(xs, l.x), append(ys, l.y)
			files[l.file] = true
		}
		if len(files) != 1 || slices.Max(xs)-slices.Min(xs) > 1000 || slices.Max(ys)-slices.Min(ys) > 1000 {
			continue
		}
		if district := areas.Locate(grid.Inverse(stats.Median(xs), stats.Median(ys))); district != "" {
			for _, p := range sales[key] {
				areas.Add(district, p.year, p.sale)
			}
		}
	}
	return areas.Write(filepath.Join(b.Dest, "sp.json"), 40, 90)
}
