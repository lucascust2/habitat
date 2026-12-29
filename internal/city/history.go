package city

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/lucascust2/real-estate-speculation/internal/geo"
	"github.com/lucascust2/real-estate-speculation/internal/globe"
	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/source"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/store"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

const (
	spArchive = spStudy + "dist/"
	nyArchive = "https://raw.githubusercontent.com/Ahmed-Gomaa1/NYC-Property-Sales-Data-Pipeline/ab8962a993f890bbfb16a77eb56a69993f3f75b8/Data/"
)

func fetchHistory(root, directory string) error {
	if source.Within(directory, root) {
		return errors.New("use a private directory outside the repository")
	}
	type job struct {
		source.Entry
		digest func(string) (string, error)
	}
	var jobs []job
	for _, manifest := range []string{"history_sources.txt", "building_sources.txt", "globe_sources.txt"} {
		entries, err := source.Manifest(filepath.Join(root, "research", manifest))
		if err != nil {
			return err
		}
		for _, e := range entries {
			switch {
			case manifest == "history_sources.txt":
				if strings.HasSuffix(e.Name, ".json") {
					e.URL = spArchive + e.Name[1:]
				} else {
					e.URL = nyArchive + e.Name
				}
				jobs = append(jobs, job{e, source.SHA256})
			case strings.HasPrefix(e.Name, "brook") || slices.Contains([]string{"pluto.csv", "footprints.geojson", "ny-blocks.csv", "nta.geojson"}, e.Name):
				jobs = append(jobs, job{e, source.Digest})
			}
		}
	}
	failures := make([]error, len(jobs))
	slots := make(chan struct{}, 5)
	var group sync.WaitGroup
	for i, j := range jobs {
		slots <- struct{}{}
		group.Go(func() {
			defer func() { <-slots }()
			path := filepath.Join(directory, j.Name)
			if failures[i] = source.Ensure(j.URL, path); failures[i] != nil {
				return
			}
			found, err := j.digest(path)
			if err == nil && found != j.Digest {
				err = errors.New("changed source: " + j.Name)
			}
			failures[i] = err
		})
	}
	group.Wait()
	return errors.Join(failures...)
}

type parcel struct {
	x, y        float64
	built, size int
}

type record struct {
	key        string
	size, rate float64
}

type study struct {
	parcels map[string]parcel
	links   map[int]string
	sales   map[int][]record
}

type roof struct {
	ring  geo.Ring
	year  int
	area  any
	point geo.Point
}

func areaShapes(rings []geo.Ring) *geo.Index {
	shapes := make([]geo.Multi, len(rings))
	for i, r := range rings {
		shapes[i] = geo.Multi{{r}}
	}
	return geo.NewIndex(shapes)
}

func closeRing(points []geo.Point) geo.Ring {
	if len(points) > 0 && points[0] != points[len(points)-1] {
		points = append(points, points[0])
	}
	return points
}

func projected(grid *geo.UTM, p geo.Point) geo.Point {
	x, y := grid.Forward(p[0], p[1])
	return geo.Point{x, y}
}

func pinheiros(root, directory string, points map[int]geo.Point) (study, error) {
	s := study{parcels: map[string]parcel{}, links: map[int]string{}, sales: map[int][]record{}}
	data, err := object(directory, "d62.json")
	if err != nil {
		return s, err
	}
	grid := geo.SaoPaulo()
	var shapes []geo.Ring
	var ids []string
	lots, _ := data.Get("lots").([]any)
	for i, item := range lots {
		lot, ok := item.(*jsonfmt.Dict)
		if !ok {
			return s, errors.New("bad lot")
		}
		u, _ := lot.Get("u").([]any)
		tp, _ := lot.Get("tp").([]any)
		if len(u) == 0 || !truthy(u[4]) || len(tp) == 0 || jsonfmt.Float(u[1]) < 5 {
			continue
		}
		key := fmt.Sprintf("%08d", i)
		center, _ := lot.Get("c").([]any)
		at := projected(grid, geo.Point{jsonfmt.Float(center[0]), jsonfmt.Float(center[1])})
		s.parcels[key] = parcel{at[0], at[1], int(jsonfmt.Float(u[4])), int(jsonfmt.Float(tp[0].([]any)[0]))}
		rings, _ := lot.Get("g").([]any)
		if len(rings) != 1 {
			continue
		}
		deltas, _ := rings[0].([]any)
		var ring geo.Ring
		x, y := 0.0, 0.0
		for k := 0; k+1 < len(deltas); k += 2 {
			x += jsonfmt.Float(deltas[k])
			y += jsonfmt.Float(deltas[k+1])
			ring = append(ring, projected(grid, geo.Point{x / 1e6, y / 1e6}))
		}
		if len(ring) >= 3 {
			shapes = append(shapes, closeRing(ring))
			ids = append(ids, key)
		}
	}
	index := areaShapes(shapes)
	counts := map[string]int{}
	for i, p := range points {
		if found := index.Containing(p); len(found) == 1 {
			s.links[i] = ids[found[0]]
			counts[ids[found[0]]]++
		}
	}
	maps.DeleteFunc(s.links, func(_ int, k string) bool { return counts[k] != 1 })
	cpi, err := store.CPI(root, "br")
	if err != nil {
		return s, err
	}
	paid, err := payments(data, cpi)
	if err != nil {
		return s, err
	}
	for _, p := range paid {
		key := fmt.Sprintf("%08d", p.lot)
		if _, ok := s.parcels[key]; ok {
			s.sales[p.year] = append(s.sales[p.year], record{key, p.size, p.rate})
		}
	}
	return s, nil
}

func nyLot(block, lot int) string { return fmt.Sprintf("3%05d%04d", block, lot) }

func brooklyn(root, directory string, points map[int]geo.Point) (study, error) {
	s := study{parcels: map[string]parcel{}, links: map[int]string{}, sales: map[int][]record{}}
	grid := geo.NewYork()
	key := func(r map[string]string) (string, error) {
		block, err := stats.Float(r["block"])
		if err != nil {
			return "", err
		}
		lot, err := stats.Float(r["lot"])
		return nyLot(int(block), int(lot)), err
	}
	rows, err := Read(directory, "pluto.csv", 50000)
	if err != nil {
		return s, err
	}
	for _, r := range rows {
		class := r["bldgclass"]
		if !strings.HasPrefix(class, "A") && !strings.HasPrefix(class, "B") || r["unitstotal"] != r["unitsres"] {
			continue
		}
		id, err := key(r)
		if err != nil {
			return s, err
		}
		var x [4]float64
		for i, name := range []string{"longitude", "latitude", "yearbuilt", "bldgarea"} {
			text := r[name]
			if i >= 2 && text == "" {
				text = "0"
			}
			if x[i], err = stats.Float(text); err != nil {
				return s, err
			}
		}
		at := projected(grid, geo.Point{x[0], x[1]})
		s.parcels[id] = parcel{at[0], at[1], int(x[2]), int(x[3])}
	}
	footprints, err := globe.ReadFeatures(filepath.Join(directory, "footprints.geojson"), nil)
	if err != nil {
		return s, err
	}
	shapes := make([]geo.Multi, len(footprints))
	ids := make([]string, len(footprints))
	counts := map[string]int{}
	for i, f := range footprints {
		shapes[i], ids[i] = f.Shape, f.Text("base_bbl")
		counts[ids[i]]++
	}
	index := geo.NewIndex(shapes)
	for i, p := range points {
		if found := index.Containing(p); len(found) == 1 {
			id := ids[found[0]]
			if _, ok := s.parcels[id]; ok && counts[id] == 1 {
				s.links[i] = id
			}
		}
	}
	cpi, err := store.CPI(root, "us")
	if err != nil {
		return s, err
	}
	for _, start := range []int{2016, 2021, 2026} {
		rows, err := Read(directory, fmt.Sprintf("brook%d.csv", start), 50000)
		if err != nil {
			return s, err
		}
		for _, r := range rows {
			date := r["sale_date"]
			if len(date) < 7 {
				return s, errors.New("bad sale date")
			}
			ym, err := strconv.Atoi(date[:4] + date[5:7])
			if err != nil {
				return s, err
			}
			if ym%100 > 8 || r["lot"] == "" || r["block"] == "" {
				continue
			}
			id, err := key(r)
			if err != nil {
				return s, err
			}
			size, price := stats.Amount(r["gross_square_feet"]), stats.Amount(r["sale_price"])
			if _, ok := s.parcels[id]; ok && globe.PlausibleHome(size, price) {
				then, ok := cpi[ym]
				if !ok {
					return s, fmt.Errorf("no price index for %d", ym)
				}
				s.sales[ym/100] = append(s.sales[ym/100], record{id, size, price / size * cpi[store.BaseMonth] / then})
			}
		}
	}
	return s, nil
}

type pooled struct {
	key        string
	size, rate float64
}

type choice struct {
	score          float64
	key            string
	rate, distance float64
}

func comparable(target string, parcels map[string]parcel, pool []pooled) []int {
	home := parcels[target]
	size := float64(home.size)
	var choices []choice
	for _, p := range pool {
		if p.key == target || p.size < 0.65*size || p.size > 1.35*size {
			continue
		}
		other := parcels[p.key]
		dx, dy := home.x-other.x, home.y-other.y
		distance := float64(dx*dx) + float64(dy*dy)
		if distance > 2500*2500 {
			continue
		}
		age := 12 * float64(min(max(home.built-other.built, other.built-home.built), 60))
		scale := 1500 * (p.size/size - 1)
		choices = append(choices, choice{distance + float64(age*age) + float64(scale*scale), p.key, p.rate, distance})
	}
	if len(choices) < minimum {
		return nil
	}
	slices.SortFunc(choices, func(a, b choice) int {
		return cmp.Or(cmp.Compare(a.score, b.score), cmp.Compare(a.key, b.key), cmp.Compare(a.rate, b.rate))
	})
	var rates []float64
	radius := 0.0
	for _, c := range choices[:minimum] {
		rates = append(rates, c.rate)
		radius = max(radius, c.distance)
	}
	q := stats.Quantiles(rates, 4, true)
	return []int{stats.RoundInt(q[1]), stats.RoundInt(q[0]), stats.RoundInt(q[2]), stats.RoundInt(math.Sqrt(radius))}
}

type observation struct{ actual, estimate, overall float64 }

func readRoofs(path string) ([]roof, error) {
	value, err := jsonfmt.ReadFile(path)
	if err != nil {
		return nil, err
	}
	list, ok := value.([]any)
	if !ok {
		return nil, errors.New("unexpected roofs: " + path)
	}
	result := make([]roof, len(list))
	for i, item := range list {
		fields, ok := item.([]any)
		if !ok || len(fields) != 4 {
			return nil, errors.New("unexpected roof in " + path)
		}
		points, _ := fields[3].([]any)
		var ring geo.Ring
		for _, p := range points {
			xy, _ := p.([]any)
			ring = append(ring, geo.Point{jsonfmt.Float(xy[0]), jsonfmt.Float(xy[1])})
		}
		result[i] = roof{ring: closeRing(ring), year: int(jsonfmt.Float(fields[1])), area: fields[2]}
	}
	return result, nil
}

func buildStudy(root, directory, name string, load func(string, string, map[int]geo.Point) (study, error)) (*jsonfmt.Dict, error) {
	br := name == "pinheiros"
	roofs, err := readRoofs(filepath.Join(root, "app", "globe", "data", name+".json"))
	if err != nil {
		return nil, err
	}
	points := map[int]geo.Point{}
	centers := map[int][]float64{}
	for i, r := range roofs {
		if area, _ := r.area.(string); area == "" {
			continue
		}
		shape := geo.Multi{{r.ring}}
		point := shape.Centroid()
		points[i] = point
		if shape.Location(point) <= 0 {
			point = shape.InteriorPoint()
		}
		centers[i] = []float64{stats.Round(point[0], 7), stats.Round(point[1], 7)}
	}
	if br {
		// A parcel date is only unambiguous when a single footprint matched it (2).
		footprints, err := globe.ReadFootprints(root, name)
		if err != nil {
			return nil, err
		}
		grid := geo.SaoPaulo()
		for i, p := range points {
			if footprints[i].Match != 2.0 {
				delete(points, i)
				continue
			}
			points[i] = projected(grid, p)
		}
	}
	s, err := load(root, directory, points)
	if err != nil {
		return nil, err
	}
	fmt.Println(name, len(s.links), "candidate roofs")
	type result struct {
		series *jsonfmt.Dict
		entry  *jsonfmt.Dict
	}
	results := map[int]result{}
	var order []int
	var errorsFound, baseline []float64
	checks := map[int][]observation{}
	var checked []int
	lower, upper := 800, 5000
	if br {
		lower, upper = 30, 200
	}
	linked := slices.Sorted(maps.Keys(s.links))
	for _, year := range slices.Sorted(maps.Keys(s.sales)) {
		sizes, rates := map[string][]float64{}, map[string][]float64{}
		var keys []string
		for _, r := range s.sales[year] {
			if built := s.parcels[r.key].built; built < 1750 || built > year {
				continue
			}
			if sizes[r.key] == nil {
				keys = append(keys, r.key)
			}
			sizes[r.key] = append(sizes[r.key], r.size)
			rates[r.key] = append(rates[r.key], r.rate)
		}
		pool := make([]pooled, len(keys))
		byKey := map[string]pooled{}
		for i, k := range keys {
			pool[i] = pooled{k, stats.Median(sizes[k]), stats.Median(rates[k])}
			byKey[k] = pool[i]
		}
		sorted := make([]float64, len(pool))
		for i, p := range pool {
			sorted[i] = p.rate
		}
		slices.Sort(sorted)
		for _, i := range linked {
			key := s.links[i]
			home := s.parcels[key]
			if home.built < 1750 || home.built > year || roofs[i].year > year || home.size < lower || home.size > upper {
				continue
			}
			estimate := comparable(key, s.parcels, pool)
			if estimate == nil {
				continue
			}
			r, ok := results[i]
			if !ok {
				r.series = jsonfmt.NewDict()
				r.entry = jsonfmt.NewDict("at", centers[i], "parent", roofs[i].area, "size", home.size, "built", home.built, "series", r.series)
				results[i] = r
				order = append(order, i)
			}
			r.series.Set(strconv.Itoa(year), estimate)
			own, ok := byKey[key]
			if !ok || own.size < 0.65*float64(home.size) || own.size > 1.35*float64(home.size) {
				continue
			}
			errorsFound = append(errorsFound, math.Abs(float64(estimate[0])/own.rate-1))
			overall := stats.MedianWithout(sorted, own.rate)
			if checks[i] == nil {
				checked = append(checked, i)
			}
			checks[i] = append(checks[i], observation{own.rate, float64(estimate[0]), overall})
			baseline = append(baseline, math.Abs(overall/own.rate-1))
		}
		fmt.Println(year, len(pool), len(results), len(errorsFound))
	}
	usable := jsonfmt.NewDict()
	for _, i := range order {
		if results[i].series.Len() >= 2 {
			usable.Set(strconv.Itoa(i), results[i].entry)
		}
	}
	if len(errorsFound) < minimum || usable.Len() < minimum {
		return nil, errors.New("check join coverage for " + name)
	}
	validation := jsonfmt.NewDict("n", len(errorsFound), "error", stats.Round(100*stats.Median(errorsFound), 1),
		"baseline", stats.Round(100*stats.Median(baseline), 1))
	var estimated, pooledChange []float64
	for _, i := range checked {
		if v := checks[i]; len(v) > 1 {
			a, b := v[0], v[len(v)-1]
			observed := b.actual / a.actual
			estimated = append(estimated, math.Abs(b.estimate/a.estimate-observed))
			pooledChange = append(pooledChange, math.Abs(b.overall/a.overall-observed))
		}
	}
	if len(estimated) >= 10 {
		validation.Set("pairs", len(estimated)).Set("change", stats.Round(100*stats.Median(estimated), 1)).
			Set("poolChange", stats.Round(100*stats.Median(pooledChange), 1))
	}
	text, _ := jsonfmt.Marshal(validation, jsonfmt.Default)
	fmt.Println("usable", usable.Len(), string(text))
	return jsonfmt.NewDict("validation", validation, "roofs", usable), nil
}

func districtHistory(root, directory string) (*jsonfmt.Dict, error) {
	index, err := store.CPI(root, "br")
	if err != nil {
		return nil, err
	}
	result := jsonfmt.NewDict()
	for i := 1; i <= 96; i++ {
		data, err := object(directory, fmt.Sprintf("d%d.json", i))
		if err != nil {
			return nil, err
		}
		if code, err := strconv.Atoi(fmt.Sprint(data.Get("cd"))); err != nil || code != i {
			return nil, fmt.Errorf("unexpected district file d%d.json", i)
		}
		paid, err := payments(data, index)
		if err != nil {
			return nil, err
		}
		groups := map[int][]globe.Sale{}
		for _, p := range paid {
			groups[p.year] = append(groups[p.year], globe.Sale{Price: p.rate, Size: p.size})
		}
		samples := globe.Summarize(groups, 40, 90)
		if samples.Len() < 2 {
			samples = jsonfmt.NewDict()
		}
		result.Set(fmt.Sprintf("sp-3550308%02d", i), samples)
	}
	return result, nil
}

type annualSale struct {
	borough, block, lot, year, month int
	size, price                      float64
}

func annualSales(path string) ([]annualSale, error) {
	rows, cols, epoch, err := financeTable(path, "BOROUGH", "BUILDING CLASS CATEGORY", "BLOCK", "LOT", "GROSS SQUARE FEET", "SALE PRICE", "SALE DATE")
	if err != nil {
		return nil, err
	}
	wanted, err := strconv.Atoi(filepath.Base(path)[:4])
	if err != nil {
		return nil, err
	}
	var result []annualSale
	for _, row := range rows {
		value := func(i int) any { return row.Cell(cols[i]) }
		kind := strings.TrimSpace(tabular.Text(value(1)))
		size, sized := tabular.Number(value(4))
		price, priced := tabular.Number(value(5))
		if !strings.HasPrefix(kind, "01") && !strings.HasPrefix(kind, "02") || !sized || !priced || !globe.PlausibleHome(size, price) {
			continue
		}
		serial, ok := tabular.Number(value(6))
		if !ok {
			return nil, errors.New("bad sale date in " + path)
		}
		day := epoch.AddDate(0, 0, int(serial))
		if day.Month() > 8 || day.Year() != wanted {
			continue
		}
		s := annualSale{year: day.Year(), month: int(day.Month()), size: size, price: price}
		for i, target := range map[int]*int{0: &s.borough, 2: &s.block, 3: &s.lot} {
			if *target, err = integer(value(i)); err != nil {
				return nil, err
			}
		}
		result = append(result, s)
	}
	return result, nil
}

func newYorkHistory(root, directory string) (*jsonfmt.Dict, map[int][]record, error) {
	areas, err := globe.NYAreas(filepath.Join(directory, "nta.geojson"))
	if err != nil {
		return nil, nil, err
	}
	points, err := Read(directory, "ny-blocks.csv", 50000)
	if err != nil {
		return nil, nil, err
	}
	blocks, err := globe.NYBlocks(points, areas)
	if err != nil {
		return nil, nil, err
	}
	cpi, err := store.CPI(root, "us")
	if err != nil {
		return nil, nil, err
	}
	sales := map[int][]record{}
	for year := 2010; year <= 2016; year++ {
		for _, borough := range archiveBoroughs {
			list, err := annualSales(filepath.Join(directory, fmt.Sprintf("%d_%s.xls", year, borough)))
			if err != nil {
				return nil, nil, err
			}
			found := 0
			for _, s := range list {
				if s.borough < 1 || s.borough > 4 {
					return nil, nil, errors.New("unexpected borough in the annual workbooks")
				}
				rate := s.price / s.size * cpi[store.BaseMonth] / cpi[s.year*100+s.month]
				if area := blocks[globe.Block{Borough: globe.BoroughCodes[s.borough], Number: s.block}]; area != "" {
					areas.Add(area, s.year, globe.Sale{Price: rate, Size: s.size})
					found++
				}
				if s.borough == 3 && s.year < 2016 {
					sales[s.year] = append(sales[s.year], record{nyLot(s.block, s.lot), s.size, rate})
				}
			}
			if found == 0 {
				return nil, nil, fmt.Errorf("no located sales for %d %s", year, borough)
			}
		}
	}
	value, err := jsonfmt.ReadFile(filepath.Join(root, "app", "globe", "data", "ny.json"))
	if err != nil {
		return nil, nil, err
	}
	list, ok := value.([]any)
	if !ok {
		return nil, nil, errors.New("unexpected ny.json")
	}
	history := jsonfmt.NewDict()
	matched, overlapping := 0, 0
	for _, item := range list {
		r, ok := item.(*jsonfmt.Dict)
		if !ok {
			return nil, nil, errors.New("unexpected ny.json")
		}
		id, _ := r.Get("id").(string)
		current, _ := r.Get("samples").(*jsonfmt.Dict)
		samples := globe.Summarize(areas.Groups[id], 1200, 2500)
		if check := samples.Get("2016"); check != nil && current.Has("2016") {
			overlapping++
			if same(check.([]any), current.Get("2016").([]any)) {
				matched++
			}
		}
		samples.Delete("2016")
		if samples.Len() > 0 && samples.Len()+current.Len() >= 2 {
			history.Set(id, samples)
		}
	}
	fmt.Println("2016 exact matches", matched, overlapping)
	if overlapping != 105 || matched != overlapping {
		return nil, nil, errors.New("check NYC overlap")
	}
	return history, sales, nil
}

func same(computed, published []any) bool {
	return slices.EqualFunc(computed, published, func(a, b any) bool {
		n, _ := b.(json.Number)
		x, err := n.Float64()
		switch v := a.(type) {
		case int:
			return err == nil && float64(v) == x
		case float64:
			return err == nil && v == x
		}
		return false
	})
}

func History(root, directory string) error {
	if err := fetchHistory(root, directory); err != nil {
		return err
	}
	pin, err := buildStudy(root, directory, "pinheiros", pinheiros)
	if err != nil {
		return err
	}
	history, err := districtHistory(root, directory)
	if err != nil {
		return err
	}
	additions, older, err := newYorkHistory(root, directory)
	if err != nil {
		return err
	}
	for _, id := range additions.Keys() {
		history.Set(id, additions.Get(id))
	}
	park, err := buildStudy(root, directory, "brooklyn", func(root, directory string, points map[int]geo.Point) (study, error) {
		s, err := brooklyn(root, directory, points)
		if err != nil {
			return s, err
		}
		for year, records := range older {
			s.sales[year] = slices.DeleteFunc(slices.Clone(records), func(r record) bool {
				_, ok := s.parcels[r.key]
				return !ok
			})
		}
		return s, nil
	})
	if err != nil {
		return err
	}
	for name, value := range map[string]*jsonfmt.Dict{"pinheiros-study": pin, "brooklyn-study": park, "history": history} {
		data, err := jsonfmt.Marshal(value, jsonfmt.CompactASCII)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(directory, name+".json"), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
