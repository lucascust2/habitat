package globe

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lucascust2/real-estate-speculation/internal/geo"
	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/store"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

const firstYear, lastYear = 1980, 2026

func (b Builder) world(directory string) ([]*jsonfmt.Dict, error) {
	series := map[string]*jsonfmt.Dict{}
	for r, err := range zipRows(filepath.Join(directory, "bis.zip"), ',', false) {
		if err != nil {
			return nil, err
		}
		code, _, _ := strings.Cut(r[4], ":")
		if !strings.HasPrefix(r[5], "R:") || !strings.HasPrefix(r[6], "628:") || !strings.HasSuffix(r[7], "Q2") {
			continue
		}
		year, err := strconv.Atoi(r[7][:4])
		if err != nil {
			return nil, err
		}
		if year < firstYear || year > lastYear || r[8] == "" {
			continue
		}
		value, err := stats.Float(r[8])
		if err != nil {
			return nil, err
		}
		if series[code] == nil {
			series[code] = jsonfmt.NewDict()
		}
		series[code].Set(strconv.Itoa(year), stats.Round(value, 4))
	}
	wanted := func(f Feature) bool { c := f.Text("ISO_A2_EH"); return c == "US" || c == "BR" }
	features, err := ReadFeatures(filepath.Join(directory, "countries.json"), wanted)
	if err != nil {
		return nil, err
	}
	var output []*jsonfmt.Dict
	var land []any
	added := map[string]bool{}
	for _, f := range features {
		code := f.Text("ISO_A2_EH")
		simple := f.Shape.Simplify(0.025).SetPrecision(0.001)
		if len(simple) == 0 {
			continue
		}
		kind, coordinates := simple.GeoJSON()
		land = append(land, jsonfmt.NewDict("type", "Feature",
			"properties", jsonfmt.NewDict("id", code, "name", f.Properties.Get("NAME")),
			"geometry", jsonfmt.NewDict("type", kind, "coordinates", coordinates)))
		if series[code] != nil && !added[code] {
			added[code] = true
			output = append(output, jsonfmt.NewDict("id", code, "name", f.Properties.Get("NAME"), "kind", "country",
				"country", code, "at", []any{f.Properties.Get("LABEL_X"), f.Properties.Get("LABEL_Y")},
				"values", series[code]))
		}
	}
	if err := b.states(directory); err != nil {
		return nil, err
	}
	return output, b.save("land.json", jsonfmt.NewDict("type", "FeatureCollection", "features", land), jsonfmt.Compact)
}

func (b Builder) states(directory string) error {
	wanted := func(f Feature) bool { c := f.Text("iso_a2"); return c == "US" || c == "BR" }
	features, err := ReadFeatures(filepath.Join(directory, "provinces.json"), wanted)
	if err != nil {
		return err
	}
	shapes := make([]geo.Multi, len(features))
	for i, f := range features {
		shapes[i] = f.Shape
	}
	var states []any
	for i, shape := range geo.CoverageSimplify(shapes, 0.025) {
		simple := shape.SetPrecision(0.001)
		if len(simple) == 0 {
			continue
		}
		kind, coordinates := simple.GeoJSON()
		f := features[i]
		states = append(states, jsonfmt.NewDict("type", "Feature",
			"properties", jsonfmt.NewDict("id", f.Properties.Get("iso_3166_2"), "name", f.Properties.Get("name"), "country", f.Properties.Get("iso_a2")),
			"geometry", jsonfmt.NewDict("type", kind, "coordinates", coordinates)))
	}
	return b.save("states.json", jsonfmt.NewDict("type", "FeatureCollection", "features", states), jsonfmt.Compact)
}

var (
	placeSuffix = regexp.MustCompile(` (city|town|village|CDP|borough|municipality|urban county|consolidated government|unified government|metro government|metropolitan government).*$`)
	states      = map[string]string{"Belém": "15", "Campo Grande": "50", "Praia Grande": "35", "Santa Maria": "43", "Santo André": "35", "São Vicente": "35"}
)

type usPlace struct{ name, state string }

func point(row []string, lon, lat int) (geo.Point, error) {
	x, err := stats.Float(row[lon])
	if err != nil {
		return geo.Point{}, err
	}
	y, err := stats.Float(row[lat])
	return geo.Point{x, y}, err
}

func (b Builder) markets(directory string) ([]*jsonfmt.Dict, error) {
	br := map[string]geo.Point{}
	cities, err := tabular.ReadRecords(filepath.Join(directory, "cities.csv"))
	if err != nil {
		return nil, err
	}
	for _, r := range cities {
		if state, ok := states[r["nome"]]; ok && state != r["codigo_uf"] {
			continue
		}
		x, err := stats.Float(r["longitude"])
		if err != nil {
			return nil, err
		}
		y, err := stats.Float(r["latitude"])
		if err != nil {
			return nil, err
		}
		br[r["nome"]] = geo.Point{x, y}
	}
	us := map[usPlace]geo.Point{}
	var order []usPlace
	set := func(key usPlace, at geo.Point) {
		if _, ok := us[key]; !ok {
			order = append(order, key)
		}
		us[key] = at
	}
	// Municipal points for coastal cities can land offshore. Use central ZCTA
	// points as camera anchors without changing the FHFA area or its series.
	centers := map[string]usPlace{"94102": {"San Francisco", "CA"}, "02108": {"Boston", "MA"},
		"04101": {"Portland", "ME"}, "78401": {"Corpus Christi", "TX"}, "32401": {"Panama City", "FL"}}
	for _, gazetteer := range []struct {
		file     string
		lon, lat int
		key      func([]string) (usPlace, bool)
	}{
		{"us.zip", 11, 10, func(r []string) (usPlace, bool) {
			return usPlace{placeSuffix.ReplaceAllString(r[3], ""), r[0]}, true
		}},
		// Five metropolitan divisions are named for counties rather than cities.
		{"counties.zip", 9, 8, func(r []string) (usPlace, bool) {
			return usPlace{r[3], r[0]}, strings.HasSuffix(r[3], " County")
		}},
		{"zcta.zip", 6, 5, func(r []string) (usPlace, bool) {
			key, ok := centers[r[0]]
			return key, ok
		}},
	} {
		for r, err := range zipRows(filepath.Join(directory, gazetteer.file), '\t', true) {
			if err != nil {
				return nil, err
			}
			if key, ok := gazetteer.key(r); ok {
				at, err := point(r, gazetteer.lon, gazetteer.lat)
				if err != nil {
					return nil, err
				}
				set(key, at)
			}
		}
	}
	names := map[string][]string{}
	for _, key := range order {
		names[key.state] = append(names[key.state], key.name)
	}
	for _, list := range names {
		slices.SortStableFunc(list, func(a, b string) int { return utf8.RuneCountInString(b) - utf8.RuneCountInString(a) })
	}
	db, err := store.Open(filepath.Join(b.Root, "research", "housing.sqlite"), true)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT measure,area,ym,value,deflated FROM adjusted WHERE measure IN ('asking_sale','fhfa','sp_long')
		AND ym%100=6 AND ym BETWEEN 198006 AND 202606 AND deflated IS NOT NULL ORDER BY ym`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	data, prices := map[string]*jsonfmt.Dict{}, map[string]*jsonfmt.Dict{}
	for rows.Next() {
		var measure, area string
		var ym int
		var value, adjusted float64
		if err := rows.Scan(&measure, &area, &ym, &value, &adjusted); err != nil {
			return nil, err
		}
		year := strconv.Itoa(ym / 100)
		if measure == "asking_sale" {
			if prices[area] == nil {
				prices[area] = jsonfmt.NewDict()
			}
			prices[area].Set(year, stats.RoundInt(value))
			if area == "São Paulo" {
				continue
			}
		}
		if data[area] == nil {
			data[area] = jsonfmt.NewDict()
		}
		data[area].Set(year, stats.Round(adjusted*10000, 5))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var output []*jsonfmt.Dict
	for _, area := range slices.Sorted(maps.Keys(data)) {
		var item *jsonfmt.Dict
		switch {
		case prices[area] != nil:
			at, ok := br[area]
			if !ok {
				return nil, errors.New("no coordinates for " + area)
			}
			item = jsonfmt.NewDict("id", "br-"+area, "kind", "city", "name", area, "country", "BR", "at", at, "prices", prices[area])
		case strings.Contains(area, ", "):
			cities, state, _ := strings.Cut(area, ", ")
			code := state[:min(2, len(state))]
			city, _, _ := strings.Cut(cities, "-")
			for _, name := range names[code] {
				if cities == name || strings.HasPrefix(cities, name+"-") {
					city = name
					break
				}
			}
			at, ok := us[usPlace{city, code}]
			if !ok {
				fmt.Println("unmatched", area)
				continue
			}
			item = jsonfmt.NewDict("id", "us-"+area, "kind", "metro", "name", city+", "+code, "country", "US", "at", at, "area", area)
		default:
			continue
		}
		output = append(output, item.Set("values", data[area]))
	}
	return output, nil
}

func (b Builder) Markets(directory string) error {
	records, err := b.world(directory)
	if err != nil {
		return err
	}
	local, err := b.markets(directory)
	if err != nil {
		return err
	}
	records = append(records, local...)
	ids := map[any]bool{}
	kinds := map[string]int{}
	for _, r := range records {
		ids[r.Get("id")] = true
		kinds[r.Get("kind").(string)]++
	}
	fmt.Println(kinds)
	if len(ids) != len(records) {
		return errors.New("duplicate market ids")
	}
	if !maps.Equal(kinds, map[string]int{"city": 56, "metro": 410, "country": 2}) {
		return errors.New("review coverage before promoting an unexpected market count")
	}
	return b.save("markets.json", records, jsonfmt.Compact)
}

var usSuffix = regexp.MustCompile(` (city|town|village|borough|municipality|urban county|consolidated government|unified government|metro government|metropolitan government).*$`)

var ufs = func() map[string]string {
	codes := strings.Fields("11 12 13 14 15 16 17 21 22 23 24 25 26 27 28 29 31 32 33 35 41 42 43 50 51 52 53")
	names := strings.Fields("RO AC AM RR PA AP TO MA PI CE RN PB PE AL SE BA MG ES RJ SP PR SC RS MS MT GO DF")
	result := map[string]string{}
	for i, code := range codes {
		result[code] = names[i]
	}
	return result
}()

func number(v any) (float64, error) {
	if n, ok := v.(json.Number); ok {
		return n.Float64()
	}
	return 0, errors.New("expected a number")
}

func places(directory string, records []any) ([]any, error) {
	covered := map[string]bool{}
	br := map[string]geo.Point{}
	for _, item := range records {
		r, ok := item.(*jsonfmt.Dict)
		if !ok {
			return nil, errors.New("unexpected market record")
		}
		name, _ := r.Get("name").(string)
		switch r.Get("kind") {
		case "metro":
			covered[name] = true
		case "city":
			at, ok := r.Get("at").([]any)
			if !ok || len(at) != 2 {
				return nil, errors.New("city without coordinates: " + name)
			}
			x, err := number(at[0])
			if err != nil {
				return nil, err
			}
			y, err := number(at[1])
			if err != nil {
				return nil, err
			}
			br[name] = geo.Point{x, y}
		}
	}
	var result []any
	cities, err := tabular.ReadRecords(filepath.Join(directory, "cities.csv"))
	if err != nil {
		return nil, err
	}
	for _, r := range cities {
		name := r["nome"]
		x, err := stats.Float(r["longitude"])
		if err != nil {
			return nil, err
		}
		y, err := stats.Float(r["latitude"])
		if err != nil {
			return nil, err
		}
		if at, ok := br[name]; !ok || at != (geo.Point{x, y}) {
			result = append(result, []any{"BR" + r["codigo_ibge"], name + ", " + ufs[r["codigo_uf"]], x, y})
		}
	}
	for row, err := range zipRows(filepath.Join(directory, "us.zip"), '\t', true) {
		if err != nil {
			return nil, err
		}
		if row[5] != "A" || row[0] == "PR" {
			continue
		}
		label := usSuffix.ReplaceAllString(row[3], "") + ", " + row[0]
		if covered[label] {
			continue
		}
		at, err := point(row, 11, 10)
		if err != nil {
			return nil, err
		}
		result = append(result, []any{"US" + row[1], label, stats.Round(at[0], 5), stats.Round(at[1], 5)})
	}
	return result, nil
}
