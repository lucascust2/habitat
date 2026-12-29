package globe

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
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
	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
)

// extraction collects the buildings of one sample inside a square around its centre.
type extraction struct {
	sample Sample
	x, y   float64
	crop   geo.Box
	out    []any
}

func newExtraction(sample Sample) *extraction {
	x, y := sample.Grid.Forward(sample.Lon, sample.Lat)
	r := sample.Radius
	return &extraction{sample: sample, x: x, y: y, crop: geo.Box{MinX: x - r, MinY: y - r, MaxX: x + r, MaxY: y + r}}
}

func (e *extraction) inside(p geo.Point) bool {
	return p[0] > e.crop.MinX && p[0] < e.crop.MaxX && p[1] > e.crop.MinY && p[1] < e.crop.MaxY
}

func (e *extraction) add(polygon geo.Polygon, height any, year, match int, home bool) {
	shape := geo.Multi{polygon}
	if !e.inside(shape.Centroid()) || shape.Area() < 18 {
		return
	}
	ring := shape.Simplify(0.7)[0][0]
	var coordinates []float64
	for _, p := range ring[:len(ring)-1] {
		coordinates = append(coordinates, stats.Round(p[0]-e.x, 1), stats.Round(e.y-p[1], 1))
	}
	residential := 0
	if home {
		residential = 1
	}
	e.out = append(e.out, []any{height, year, match, coordinates, residential})
}

func (e *extraction) project(shape geo.Multi) geo.Multi {
	for _, polygon := range shape {
		for _, ring := range polygon {
			for i, p := range ring {
				x, y := e.sample.Grid.Forward(p[0], p[1])
				ring[i] = geo.Point{x, y}
			}
		}
	}
	return shape
}

func (e *extraction) save(root string) error {
	data, err := jsonfmt.Marshal(e.out, jsonfmt.CompactASCII)
	if err != nil {
		return err
	}
	fmt.Println(e.sample.Name, len(e.out), "buildings")
	return os.WriteFile(footprintPath(root, e.sample.Name), append(data, '\n'), 0o644)
}

func field(d *jsonfmt.Dict, key string) float64 {
	switch v := d.Get(key).(type) {
	case string:
		x, _ := stats.Float(v)
		return x
	default:
		return jsonfmt.Float(v)
	}
}

func brooklynFootprints(extracts string, e *extraction) error {
	value, err := jsonfmt.ReadFile(filepath.Join(extracts, "units"))
	if err != nil {
		return err
	}
	units, ok := value.([]any)
	if !ok {
		return errors.New("unexpected units extract")
	}
	homes := map[string]bool{}
	for _, item := range units {
		if row, ok := item.(*jsonfmt.Dict); ok && field(row, "unitsres") > 0 {
			lot, _, _ := strings.Cut(jsonfmt.Text(row.Get("bbl")), ".")
			homes[lot] = true
		}
	}
	features, err := ReadFeatures(filepath.Join(extracts, "bk.geojson"), nil)
	if err != nil {
		return err
	}
	for _, f := range features {
		p := f.Properties
		var height any = 0
		match := 0
		if h := field(p, "height_roof") * 0.3048; h > 0 {
			height, match = stats.Round(h, 1), 1
		}
		year := int(field(p, "construction_year"))
		if year <= 1600 || year > lastYear {
			year = 0
		}
		lot := jsonfmt.Text(p.Get("mappluto_bbl"))
		if lot == "" {
			lot = jsonfmt.Text(p.Get("base_bbl"))
		}
		for _, polygon := range e.project(f.Shape) {
			e.add(polygon, height, year, match, homes[lot])
		}
	}
	return nil
}

type taxRecord struct {
	condo       string
	floors      int
	year        int
	residential bool
}

func digits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// taxRecords parses only the block ranges used for this sample. Tax keys never enter the output.
func taxRecords(path string, blocks map[string]bool) (map[string]taxRecord, []string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	values := map[string]taxRecord{}
	var order []string
	for _, n := range []int64{7, 8, 9, 10, 11, 43, 44, 45, 46} {
		window := make([]byte, 10001601)
		size, err := f.ReadAt(window, n*10000000-800)
		if err != nil && err != io.EOF {
			return nil, nil, err
		}
		lines := bytes.Split(bytes.TrimRight(window[:size], "\r\n"), []byte("\n"))
		for i := 1; i+1 < len(lines); i++ {
			line := bytes.TrimRight(lines[i], "\r")
			if len(line) < 6 || !blocks[string(line[:6])] {
				continue
			}
			r := strings.Split(strings.ToValidUTF8(string(line), "\ufffd"), ";")
			if len(r) != 29 || !digits(r[20]) || !digits(r[19]) || len(r[0]) < 10 || !digits(r[0][:10]) {
				continue
			}
			floors, _ := strconv.Atoi(r[20])
			year, _ := strconv.Atoi(r[19])
			residential := false
			for _, prefix := range []string{"Apartamento em", "Resid", "Flat residencia", "Loja e resid"} {
				residential = residential || strings.HasPrefix(r[22], prefix)
			}
			key := r[0][:10]
			if _, ok := values[key]; !ok {
				order = append(order, key)
			}
			values[key] = taxRecord{r[4][:min(2, len(r[4]))], floors, year, residential}
		}
	}
	return values, order, nil
}

func touches(box geo.Box, shape geo.Multi) bool {
	corners := geo.Ring{{box.MinX, box.MinY}, {box.MaxX, box.MinY}, {box.MaxX, box.MaxY}, {box.MinX, box.MaxY}, {box.MinX, box.MinY}}
	for _, polygon := range shape {
		for _, ring := range polygon {
			for i := 1; i < len(ring); i++ {
				if box.Has(ring[i]) {
					return true
				}
				for j := 1; j < len(corners); j++ {
					if geo.SegmentsCross(ring[i-1], ring[i], corners[j-1], corners[j]) {
						return true
					}
				}
			}
		}
	}
	return slices.ContainsFunc(corners, func(p geo.Point) bool { return shape.Location(p) >= 0 })
}

func pinheirosFootprints(extracts string, e *extraction) error {
	data, err := os.ReadFile(filepath.Join(extracts, "lots.zip"))
	if err != nil {
		return err
	}
	shapes, fields, records, err := Shapefile(data, false)
	if err != nil {
		return err
	}
	blocks := map[string]bool{}
	for _, r := range records {
		blocks[r[fields[0]]+r[fields[1]]] = true
	}
	values, order, err := taxRecords(filepath.Join(extracts, "IPTU_2026.csv"), blocks)
	if err != nil {
		return err
	}
	floors, years := map[string][]int{}, map[string][]int{}
	homes := map[string]bool{}
	for _, key := range order {
		v := values[key]
		lot := key[:6]
		if v.condo != "00" {
			lot += "0000" + v.condo
		} else {
			lot += key[6:] + "00"
		}
		if v.floors > 0 && v.floors < 85 {
			floors[lot] = append(floors[lot], v.floors)
			years[lot] = append(years[lot], v.year)
			if v.residential {
				homes[lot] = true
			}
		}
	}
	type info struct {
		floors, year int
		home         bool
	}
	var lots []geo.Multi
	var infos []info
	for i, r := range records {
		lot := r[fields[0]] + r[fields[1]] + r[fields[2]] + r[fields[3]]
		if floors[lot] == nil {
			continue
		}
		if shape := geo.FromShapefile(shapes[i].Rings); touches(e.crop, shape) {
			lots = append(lots, shape)
			infos = append(infos, info{stats.MedianLow(floors[lot]), stats.MedianLow(years[lot]), homes[lot]})
		}
	}
	index := geo.NewIndex(lots)
	found := map[int][]geo.Polygon{}
	var matched []int
	f, err := os.Open(filepath.Join(extracts, "sp.gz"))
	if err != nil {
		return err
	}
	defer f.Close()
	unzipped, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	lines := bufio.NewReader(unzipped)
	for {
		line, err := lines.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 && nearPinheiros(line) {
			value, err := jsonfmt.Unmarshal(line)
			if err != nil {
				return err
			}
			record, ok := value.(*jsonfmt.Dict)
			if !ok {
				return errors.New("unexpected footprint line")
			}
			geometry, ok := record.Get("geometry").(*jsonfmt.Dict)
			if !ok {
				return errors.New("footprint without geometry")
			}
			shape, err := geo.Decode(jsonfmt.Text(geometry.Get("type")), geometry.Get("coordinates"))
			if err != nil {
				return err
			}
			for _, polygon := range e.project(shape) {
				g := geo.Multi{polygon}
				centre := g.Centroid()
				if !e.inside(centre) || g.Area() < 18 {
					continue
				}
				if at := index.Containing(centre); len(at) == 1 {
					if found[at[0]] == nil {
						matched = append(matched, at[0])
					}
					found[at[0]] = append(found[at[0]], polygon)
				} else {
					e.add(polygon, 0, 0, 0, false)
				}
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	for _, i := range matched {
		group := found[i]
		slices.SortStableFunc(group, func(a, b geo.Polygon) int {
			return cmp.Compare(b.Area(), a.Area())
		})
		year := infos[i].year
		if year <= 1700 || year > lastYear {
			year = 0
		}
		match := 3
		if len(group) == 1 {
			match = 2
		}
		for j, polygon := range group {
			if j > 0 {
				e.add(polygon, 0, 0, 0, false)
			} else {
				e.add(polygon, infos[i].floors*3, year, match, infos[i].home)
			}
		}
	}
	return nil
}

func nearPinheiros(line []byte) bool {
	_, rest, _ := bytes.Cut(line, []byte("[[["))
	first, _, _ := bytes.Cut(rest, []byte("]"))
	fields := strings.Split(string(first), ",")
	if len(fields) != 2 {
		return false
	}
	lon, err := stats.Float(fields[0])
	if err != nil {
		return false
	}
	lat, err := stats.Float(fields[1])
	return err == nil && lon > -46.71 && lon < -46.67 && lat > -23.59 && lat < -23.54
}

func (b Builder) Extract(extracts string) error {
	if err := b.external(extracts); err != nil {
		return err
	}
	readers := map[string]func(string, *extraction) error{"pinheiros": pinheirosFootprints, "brooklyn": brooklynFootprints}
	samples := map[string]Sample{}
	for _, s := range Samples() {
		samples[s.Name] = s
	}
	for _, name := range slices.Sorted(maps.Keys(readers)) {
		e := newExtraction(samples[name])
		if err := readers[name](extracts, e); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if err := e.save(b.Root); err != nil {
			return err
		}
	}
	return nil
}
