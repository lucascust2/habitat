package city

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lucascust2/real-estate-speculation/internal/geo"
	"github.com/lucascust2/real-estate-speculation/internal/globe"
	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/source"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/store"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

const minimum = globe.MinRecords

func summarize(values map[int][]float64) *jsonfmt.Dict {
	result := jsonfmt.NewDict()
	for _, year := range years(values) {
		result.Set(strconv.Itoa(year), []any{stats.Round(stats.Median(values[year]), 2), len(values[year])})
	}
	return result
}

type lotKey struct{ borough, block, lot int }

type property struct {
	id          lotKey
	lon, lat    float64
	built, size int
	area        string
}

type properties struct {
	list  []property
	index map[lotKey]int
}

func (p *properties) put(x property) {
	if i, ok := p.index[x.id]; ok {
		p.list[i] = x
		return
	}
	p.index[x.id] = len(p.list)
	p.list = append(p.list, x)
}

type sale struct {
	key        int
	size, rate float64
}

func object(directory, name string) (*jsonfmt.Dict, error) {
	value, err := jsonfmt.ReadFile(filepath.Join(directory, name))
	if err != nil {
		return nil, err
	}
	d, ok := value.(*jsonfmt.Dict)
	if !ok {
		return nil, errors.New("unexpected " + name)
	}
	return d, nil
}

func columns(d *jsonfmt.Dict, names ...string) ([][]any, error) {
	result := make([][]any, len(names))
	for i, name := range names {
		list, ok := d.Get(name).([]any)
		if !ok || i > 0 && len(list) != len(result[0]) {
			return nil, errors.New("columns differ: " + name)
		}
		result[i] = list
	}
	return result, nil
}

var origin = time.Date(2006, 1, 1, 0, 0, 0, 0, time.UTC)

type payment struct {
	year       int
	lot        int
	size, rate float64
}

func payments(data *jsonfmt.Dict, index map[int]float64) ([]payment, error) {
	deals, ok := data.Get("deals").(*jsonfmt.Dict)
	if !ok {
		return nil, errors.New("district without deals")
	}
	c, err := columns(deals, "li", "d", "t", "ok", "v", "v100", "a")
	if err != nil {
		return nil, err
	}
	var result []payment
	for i := range c[0] {
		price, full, size := jsonfmt.Float(c[4][i]), jsonfmt.Float(c[5][i]), jsonfmt.Float(c[6][i])
		if jsonfmt.Float(c[2][i]) != 0 || !truthy(c[3][i]) || price != full || size < 20 || size > 400 {
			continue
		}
		day := origin.AddDate(0, 0, int(jsonfmt.Float(c[1][i])))
		if day.Month() <= 8 && price > 10000 && price/size >= 500 && price/size <= 100000 {
			then, ok := index[day.Year()*100+int(day.Month())]
			if !ok {
				return nil, fmt.Errorf("no price index for %s", day.Format("2006-01"))
			}
			result = append(result, payment{day.Year(), int(jsonfmt.Float(c[0][i])), size, price / size * index[store.BaseMonth] / then})
		}
	}
	return result, nil
}

func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case []any:
		return len(x) > 0
	}
	return jsonfmt.Float(v) != 0
}

func brazil(root, directory string, context *jsonfmt.Dict) (properties, map[int][]sale, error) {
	props, sales := properties{index: map[lotKey]int{}}, map[int][]sale{}
	index, err := store.CPI(root, "br")
	if err != nil {
		return props, nil, err
	}
	lots := map[int][]float64{}
	supply := jsonfmt.NewDict()
	context.Set("supply", supply)
	for district := 1; district <= 96; district++ {
		data, err := object(directory, fmt.Sprintf("d%d.json", district))
		if err != nil {
			return props, nil, err
		}
		area := fmt.Sprintf("sp-3550308%02d", district)
		units := 0
		records, _ := data.Get("lots").([]any)
		for i, item := range records {
			r, ok := item.(*jsonfmt.Dict)
			if !ok {
				return props, nil, errors.New("bad lot in " + area)
			}
			u, _ := r.Get("u").([]any)
			tp, _ := r.Get("tp").([]any)
			center, _ := r.Get("c").([]any)
			rings, _ := r.Get("g").([]any)
			if len(u) == 0 || len(tp) == 0 || jsonfmt.Float(u[1]) < 5 || !truthy(u[4]) || len(center) < 2 || len(rings) != 1 {
				continue
			}
			first, ok := tp[0].([]any)
			if !ok {
				return props, nil, errors.New("bad unit type in " + area)
			}
			size, built := jsonfmt.Float(first[0]), jsonfmt.Float(u[4])
			if size >= 30 && size <= 200 && built >= 1750 && built <= Last {
				if built >= 2016 && built <= 2025 {
					units += int(jsonfmt.Float(u[1]))
				}
				props.put(property{lotKey{district, i, 0}, jsonfmt.Float(center[0]), jsonfmt.Float(center[1]), int(built), int(size), area})
			}
		}
		supply.Set(area, units)
		paid, err := payments(data, index)
		if err != nil {
			return props, nil, fmt.Errorf("%s: %w", area, err)
		}
		for _, p := range paid {
			if j, ok := props.index[lotKey{district, p.lot, 0}]; ok && p.year >= props.list[j].built {
				sales[p.year] = append(sales[p.year], sale{j, p.size, p.rate})
			}
		}
		deals, _ := data.Get("deals").(*jsonfmt.Dict)
		c, err := columns(deals, "d", "t", "ok", "v", "v100", "at")
		if err != nil {
			return props, nil, err
		}
		for i := range c[0] {
			price, full, size := jsonfmt.Float(c[3][i]), jsonfmt.Float(c[4][i]), jsonfmt.Float(c[5][i])
			if jsonfmt.Float(c[1][i]) != 5 || !truthy(c[2][i]) || price != full || size < 100 || size > 500 || price <= 10000 {
				continue
			}
			day := origin.AddDate(0, 0, int(jsonfmt.Float(c[0][i])))
			if day.Month() <= 8 {
				then, ok := index[day.Year()*100+int(day.Month())]
				if !ok {
					return props, nil, fmt.Errorf("no price index for %s", day.Format("2006-01"))
				}
				lots[day.Year()] = append(lots[day.Year()], price/size*index[store.BaseMonth]/then)
			}
		}
	}
	context.Set("land", summarize(lots))
	return props, sales, nil
}

type transfer struct {
	day               time.Time
	borough           int
	block, lot        int
	kind              string
	size, land, price float64
}

func financeTable(path string, wanted ...string) (rows []tabular.Row, cols []int, epoch time.Time, err error) {
	rows, epoch, err = tabular.XLS(path)
	if err != nil {
		return nil, nil, epoch, err
	}
	start := slices.IndexFunc(rows[:min(10, len(rows))], func(r tabular.Row) bool {
		return strings.TrimSpace(tabular.Text(r.Cell(0))) == "BOROUGH"
	})
	if start < 0 {
		return nil, nil, epoch, errors.New("no header in " + path)
	}
	header := make([]string, len(rows[start]))
	for i, v := range rows[start] {
		header[i] = strings.Join(strings.Fields(tabular.Text(v)), " ")
	}
	for _, name := range wanted {
		i := slices.Index(header, name)
		if i < 0 {
			return nil, nil, epoch, errors.New("missing column " + name + " in " + path)
		}
		cols = append(cols, i)
	}
	return rows[start+1:], cols, epoch, nil
}

func integer(v any) (int, error) {
	if n, ok := tabular.Number(v); ok {
		return int(n), nil
	}
	n, err := stats.Float(tabular.Text(v))
	return int(n), err
}

var archiveBoroughs = []string{"bronx", "brooklyn", "manhattan", "queens"}

func archivedTransfers(directory string, first, last int, yield func(transfer)) error {
	for year := first; year <= last; year++ {
		for _, borough := range archiveBoroughs {
			rows, cols, epoch, err := financeTable(filepath.Join(directory, fmt.Sprintf("%d_%s.xls", year, borough)),
				"BOROUGH", "BLOCK", "LOT", "BUILDING CLASS CATEGORY", "GROSS SQUARE FEET", "LAND SQUARE FEET", "SALE PRICE", "SALE DATE")
			if err != nil {
				return err
			}
			for _, row := range rows {
				value := func(i int) any { return row.Cell(cols[i]) }
				price := stats.Amount(tabular.Text(value(6)))
				serial, ok := tabular.Number(value(7))
				if !ok || serial == 0 || price < 10000 {
					continue
				}
				day := epoch.AddDate(0, 0, int(serial))
				if day.Year() != year {
					continue
				}
				var ids [3]int
				for i := range ids {
					if ids[i], err = integer(value(i)); err != nil {
						return err
					}
				}
				kind := strings.TrimSpace(tabular.Text(value(3)))
				yield(transfer{day, ids[0], ids[1], ids[2], kind[:min(2, len(kind))],
					stats.Amount(tabular.Text(value(4))), stats.Amount(tabular.Text(value(5))), price})
			}
		}
	}
	return nil
}

func transfers(directory string, yield func(transfer)) error {
	if err := archivedTransfers(directory, 2010, 2015, yield); err != nil {
		return err
	}
	for year := 2016; year <= Last; year++ {
		rows, err := Read(directory, fmt.Sprintf("sales%d.csv", year), 120000)
		if err != nil {
			return err
		}
		for _, r := range rows {
			day, err := time.Parse("2006-01-02", r["sale_date"][:min(10, len(r["sale_date"]))])
			if err != nil {
				return err
			}
			if day.Year() != year || r["lot"] == "" || r["block"] == "" {
				continue
			}
			borough, err := strconv.Atoi(r["borough"])
			if err != nil {
				return err
			}
			kind := strings.TrimSpace(r["building_class_category"])
			yield(transfer{day, borough, int(stats.Amount(r["block"])), int(stats.Amount(r["lot"])), kind[:min(2, len(kind))],
				stats.Amount(r["gross_square_feet"]), stats.Amount(r["land_square_feet"]), stats.Amount(r["sale_price"])})
		}
	}
	return nil
}

type segmentKey struct{ area, segment string }

func apartment(kind string) string {
	switch kind {
	case "09", "10":
		return "coop"
	case "04", "12", "13", "15":
		return "condo"
	}
	return ""
}

type counter struct{ all, rapid, short int }

func (c counter) dict() *jsonfmt.Dict {
	if c.all == 0 {
		return jsonfmt.NewDict()
	}
	return jsonfmt.NewDict("all", c.all, "rapid", c.rapid, "short", c.short)
}

func newYork(root, directory string, context *jsonfmt.Dict) (properties, map[int][]sale, error) {
	props, sales := properties{index: map[lotKey]int{}}, map[int][]sale{}
	index, err := store.CPI(root, "us")
	if err != nil {
		return props, nil, err
	}
	areas, err := globe.NYAreas(filepath.Join(directory, "nta.geojson"))
	if err != nil {
		return props, nil, err
	}
	points, err := Read(directory, "ny-blocks.csv", 50000)
	if err != nil {
		return props, nil, err
	}
	blocks, err := globe.NYBlocks(points, areas)
	if err != nil {
		return props, nil, err
	}
	for b, code := range globe.BoroughCodes[1:] {
		rows, err := Read(directory, "lots"+code+".csv", 300000)
		if err != nil {
			return props, nil, err
		}
		for _, r := range rows {
			n, err := stats.Float(r["block"])
			if err != nil {
				return props, nil, err
			}
			area := blocks[globe.Block{Borough: code, Number: int(n)}]
			if area == "" || r["latitude"] == "" || r["longitude"] == "" {
				continue
			}
			var x [5]float64
			for i, key := range []string{"lot", "longitude", "latitude", "yearbuilt", "bldgarea"} {
				if x[i], err = stats.Float(r[key]); err != nil {
					return props, nil, err
				}
			}
			props.put(property{lotKey{b + 1, int(n), int(x[0])}, x[1], x[2], int(x[3]), int(x[4]), area})
		}
	}
	area := func(t transfer) string {
		if t.borough < 1 || t.borough >= len(globe.BoroughCodes) {
			return ""
		}
		return blocks[globe.Block{Borough: globe.BoroughCodes[t.borough], Number: t.block}]
	}
	flats := map[segmentKey]map[int][]float64{}
	dates := map[lotKey]map[time.Time]bool{}
	var homes []lotKey // in first-sale order
	lots := map[int][]float64{}
	if err := transfers(directory, func(t transfer) {
		y, name := t.day.Year(), area(t)
		home := t.kind == "01" || t.kind == "02"
		sized := globe.PlausibleHome(t.size, t.price)
		id := lotKey{t.borough, t.block, t.lot}
		if t.borough != 5 && home && t.lot > 0 && t.block > 0 && sized {
			if dates[id] == nil {
				dates[id] = map[time.Time]bool{}
				homes = append(homes, id)
			}
			dates[id][t.day] = true
		}
		if t.day.Month() > 8 || name == "" || t.price < 10000 {
			return
		}
		value := t.price * index[store.BaseMonth] / index[y*100+int(t.day.Month())]
		switch {
		case home && sized:
			if j, ok := props.index[id]; ok && y >= props.list[j].built {
				sales[y] = append(sales[y], sale{j, t.size, value / t.size})
			}
		case apartment(t.kind) != "":
			key := segmentKey{name, apartment(t.kind)}
			if flats[key] == nil {
				flats[key] = map[int][]float64{}
			}
			flats[key][y] = append(flats[key][y], value)
		case t.kind == "05" && t.land >= 1000 && t.land <= 5000:
			lots[y] = append(lots[y], value/t.land)
		}
	}); err != nil {
		return props, nil, err
	}
	// Check the mirrored workbooks against the city API before combining years.
	overlap := map[segmentKey][]float64{}
	if err := archivedTransfers(directory, 2016, 2016, func(t transfer) {
		name := area(t)
		if name == "" || t.day.Month() > 8 || apartment(t.kind) == "" {
			return
		}
		key := segmentKey{name, apartment(t.kind)}
		overlap[key] = append(overlap[key], t.price*index[store.BaseMonth]/index[201600+int(t.day.Month())])
	}); err != nil {
		return props, nil, err
	}
	checked := 0
	for key, values := range overlap {
		if len(values) >= minimum {
			checked++
			if !slices.Equal(slices.Sorted(slices.Values(values)), slices.Sorted(slices.Values(flats[key][2016]))) {
				return props, nil, fmt.Errorf("review 2016 apartment overlap %v", key)
			}
		}
	}
	context.Set("overlap", checked)
	keys := slices.SortedFunc(maps.Keys(flats), func(a, b segmentKey) int {
		if c := strings.Compare(a.area, b.area); c != 0 {
			return c
		}
		return strings.Compare(a.segment, b.segment)
	})
	for _, key := range keys {
		series := flats[key]
		kept := years(series)
		if !slices.Contains(kept, Last) || Last-kept[0] < 10 {
			continue
		}
		if !context.Has("apartments") {
			context.Set("apartments", jsonfmt.NewDict())
		}
		byArea := context.Get("apartments").(*jsonfmt.Dict)
		if !byArea.Has(key.area) {
			byArea.Set(key.area, jsonfmt.NewDict())
		}
		byArea.Get(key.area).(*jsonfmt.Dict).Set(key.segment, summarize(series))
	}
	context.Set("land", summarize(lots))
	turnover(context, blocks, homes, dates)
	return props, sales, nil
}

type place struct {
	area string
	year int
}

func turnover(context *jsonfmt.Dict, blocks map[globe.Block]string, homes []lotKey, dates map[lotKey]map[time.Time]bool) {
	counts := map[place]*counter{}
	var order []place
	for _, id := range homes {
		name := blocks[globe.Block{Borough: globe.BoroughCodes[id.borough], Number: id.block}]
		ordered := slices.SortedFunc(maps.Keys(dates[id]), time.Time.Compare)
		for i, d := range ordered {
			if d.Month() > 8 || d.Year() < 2011 {
				continue
			}
			delay := 999
			if i > 0 {
				delay = int(d.Sub(ordered[i-1]).Hours() / 24)
			}
			for _, code := range []string{"NYC", name} {
				if code == "" {
					continue
				}
				key := place{code, d.Year()}
				if counts[key] == nil {
					counts[key] = &counter{}
					order = append(order, key)
				}
				row := counts[key]
				row.all++
				if delay >= 31 && delay <= 365 {
					row.rapid++
				}
				if delay >= 31 && delay <= 180 {
					row.short++
				}
			}
		}
	}
	local := jsonfmt.NewDict()
	for _, key := range order {
		if key.area == "NYC" || key.year != 2016 {
			continue
		}
		first, last := counts[key], counts[place{key.area, Last}]
		if last != nil && first.all >= minimum && last.all >= minimum {
			local.Set(key.area, []any{[]any{first.rapid, first.all}, []any{last.rapid, last.all}})
		}
	}
	context.Set("localResales", local)
	city := jsonfmt.NewDict()
	for year := 2011; year <= Last; year++ {
		var c counter
		if found := counts[place{"NYC", year}]; found != nil {
			c = *found
		}
		city.Set(strconv.Itoa(year), c.dict())
	}
	context.Set("turnover", city)
}

type check struct {
	year, id                  int
	observed, prior, adjusted float64
}

func roundScaled(x float64) float64 { return math.RoundToEven(x*100) / 100 }

func fit(props properties, sales map[int][]sale, country string) ([][]int32, *jsonfmt.Dict, error) {
	list := props.list
	n := len(list)
	grid, start := geo.NewYork(), 2010
	if country == "BR" {
		grid, start = geo.SaoPaulo(), 2006
	}
	xy := make([]geo.Point, n)
	series := make([][]int32, n)
	for i, p := range list {
		x, y := grid.Forward(p.lon, p.lat)
		xy[i] = geo.Point{x, y}
		series[i] = make([]int32, Last-start+1)
	}
	var checks []check
	// Search in metres, log size and age. Recheck both hard limits and
	// exclude the target before computing either price estimator.
	search := func(i int, size float64) vector4 {
		return vector4{xy[i][0], xy[i][1], math.Log(size) * 1500, float64(list[i].built) * 12}
	}
	for y := start; y <= Last; y++ {
		grouped := map[int][]sale{}
		var pool []int
		for _, s := range sales[y] {
			if grouped[s.key] == nil {
				pool = append(pool, s.key)
			}
			grouped[s.key] = append(grouped[s.key], s)
		}
		areas, rates := make([]float64, len(pool)), make([]float64, len(pool))
		points := make([]vector4, len(pool))
		actual := map[int]int{}
		for i, j := range pool {
			var a, r []float64
			for _, s := range grouped[j] {
				a, r = append(a, s.size), append(r, s.rate)
			}
			areas[i], rates[i] = stats.Median(a), stats.Median(r)
			points[i] = search(j, areas[i])
			if size := float64(list[j].size); 0.65*size <= areas[i] && areas[i] <= 1.35*size {
				actual[j] = i
			}
		}
		if len(pool) >= 31 {
			tree := newKDTree(points)
			results := make([]*check, n)
			var group sync.WaitGroup
			workers := runtime.GOMAXPROCS(0)
			for w := range workers {
				group.Go(func() {
					found := make([]neighbor, 0, 80)
					rate, scaled := make([]float64, 0, minimum), make([]float64, 0, minimum)
					for i := w; i < n; i += workers {
						p := list[i]
						if p.built > y || country == "US" && y < 2016 && p.id.borough == 5 {
							continue
						}
						size := float64(p.size)
						found = tree.nearest(search(i, size), min(80, len(pool)), found)
						rate, scaled = rate[:0], scaled[:0]
						for _, f := range found {
							k := int(f.index)
							j := pool[k]
							dx, dy := xy[i][0]-xy[j][0], xy[i][1]-xy[j][1]
							if i == j || areas[k] < 0.65*size || areas[k] > 1.35*size || float64(dx*dx)+float64(dy*dy) > 2500*2500 {
								continue
							}
							if len(rate) < minimum {
								rate = append(rate, rates[k])
								// Price per unit of floor area generally varies with size.
								scaled = append(scaled, rates[k]*math.Pow(areas[k]/size, 0.25))
							}
						}
						if len(rate) < minimum {
							continue
						}
						base, adjusted := stats.Median(rate), stats.Median(scaled)
						series[i][y-start] = int32(math.RoundToEven(adjusted))
						if k, ok := actual[i]; ok {
							results[i] = &check{y, i, rates[k], base, adjusted}
						}
					}
				})
			}
			group.Wait()
			for _, c := range results {
				if c != nil {
					checks = append(checks, *c)
				}
			}
		}
		priced := 0
		for i := range series {
			if series[i][y-start] != 0 {
				priced++
			}
		}
		fmt.Println(country, y, len(pool), priced)
	}
	return series, validation(checks, country), nil
}

func validation(checks []check, country string) *jsonfmt.Dict {
	scores := jsonfmt.NewDict()
	for _, period := range []struct {
		label  string
		recent bool
	}{{"prior", false}, {"recent", true}} {
		var prior, adjusted []float64
		for _, c := range checks {
			if (c.year >= 2025) == period.recent {
				prior = append(prior, math.Abs(c.prior/c.observed-1))
				adjusted = append(adjusted, math.Abs(c.adjusted/c.observed-1))
			}
		}
		scores.Set(period.label, []any{len(prior), roundScaled(100 * stats.Median(prior)), roundScaled(100 * stats.Median(adjusted))})
	}
	// Use the first and last held-out observations for the same parcel.
	// The units sold within a condominium may still differ across years.
	pairs := map[int][]check{}
	var order []int
	for _, c := range checks {
		if pairs[c.id] == nil {
			order = append(order, c.id)
		}
		pairs[c.id] = append(pairs[c.id], c)
	}
	var prior, adjusted []float64
	for _, id := range order {
		a, b := pairs[id][0], pairs[id][len(pairs[id])-1]
		if b.year-a.year >= 10 {
			observed := b.observed / a.observed
			prior = append(prior, math.Abs(b.prior/a.prior-observed)*100)
			adjusted = append(adjusted, math.Abs(b.adjusted/a.adjusted-observed)*100)
		}
	}
	scores.Set("change", []any{len(prior), roundScaled(stats.Median(prior)), roundScaled(stats.Median(adjusted))})
	text, _ := jsonfmt.Marshal(scores, jsonfmt.Default)
	fmt.Println(country, string(text))
	return scores
}

func tile(lon, lat float64) string {
	x := int((lon + 180) / 360 * 16384)
	y := int((1 - math.Asinh(math.Tan(lat*math.Pi/180))/math.Pi) * 8192)
	return strconv.Itoa(x) + "-" + strconv.Itoa(y)
}

func save(directory, code string, props properties, series [][]int32, scores, context *jsonfmt.Dict) error {
	db, err := store.Open(filepath.Join(directory, "city.sqlite"), false)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range []string{
		"CREATE TABLE IF NOT EXISTS profiles(id INTEGER PRIMARY KEY, country TEXT, area TEXT, tile TEXT, data TEXT)",
		"CREATE VIRTUAL TABLE IF NOT EXISTS bounds USING rtree(id, west,east,south,north)",
	} {
		if _, err := tx.Exec(statement); err != nil {
			return err
		}
	}
	for _, statement := range []string{
		"DELETE FROM bounds WHERE id IN (SELECT id FROM profiles WHERE country=?)",
		"DELETE FROM profiles WHERE country=?",
	} {
		if _, err := tx.Exec(statement, code); err != nil {
			return err
		}
	}
	profile, err := tx.Prepare("INSERT INTO profiles VALUES (?,?,?,?,?)")
	if err != nil {
		return err
	}
	bounds, err := tx.Prepare("INSERT INTO bounds VALUES (?,?,?,?,?)")
	if err != nil {
		return err
	}
	start, offset := 2010, 1000000
	if code == "BR" {
		start, offset = 2006, 100000
	}
	count := jsonfmt.NewDict()
	total := 0
	for i, p := range props.list {
		row := series[i]
		first := slices.IndexFunc(row, func(v int32) bool { return v != 0 })
		if row[len(row)-1] == 0 || !Eligible(start+first, Last, p.built) {
			continue
		}
		id, name := i+offset, tile(p.lon, p.lat)
		data, err := jsonfmt.Marshal([]any{id, stats.Round(p.lon, 6), stats.Round(p.lat, 6), p.built, p.size, p.area, row}, jsonfmt.CompactASCII)
		if err != nil {
			return err
		}
		if _, err := profile.Exec(id, code, p.area, name, string(data)); err != nil {
			return err
		}
		if _, err := bounds.Exec(id, p.lon, p.lon, p.lat, p.lat); err != nil {
			return err
		}
		n, _ := count.Get(p.area).(int)
		count.Set(p.area, n+1)
		total++
	}
	if _, err := tx.Exec("CREATE INDEX IF NOT EXISTS profiles_tile ON profiles(tile)"); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	context.Set("validation", scores).Set("profiles", count)
	data, err := jsonfmt.Marshal(context, jsonfmt.Default)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(directory, code+".json"), data, 0o644); err != nil {
		return err
	}
	fmt.Println(code, total, count.Len())
	return nil
}

func Verify(root, directory string) error {
	if source.Within(directory, root) {
		return errors.New("keep the study outside Git")
	}
	check := func(manifest string, digest func(string) (string, error), names ...string) error {
		entries, err := source.Manifest(filepath.Join(root, "research", manifest))
		if err != nil {
			return err
		}
		changed, err := source.Check(directory, entries, digest, names...)
		if err != nil {
			return err
		}
		if changed != "" {
			return errors.New("changed source: " + changed)
		}
		return nil
	}
	if err := check("city_sources.json", source.SHA256); err != nil {
		return err
	}
	if err := check("history_sources.txt", source.SHA256); err != nil {
		return err
	}
	return check("globe_sources.txt", source.Digest, "ny-blocks.csv", "nta.geojson")
}

func Study(root, directory string, countries []string) error {
	if err := Verify(root, directory); err != nil {
		return err
	}
	if len(countries) == 0 {
		countries = []string{"BR", "US"}
	}
	for _, code := range countries {
		build := newYork
		switch code {
		case "BR":
			build = brazil
		case "US":
		default:
			return errors.New("unknown country " + code)
		}
		context := jsonfmt.NewDict()
		props, sales, err := build(root, directory, context)
		if err != nil {
			return err
		}
		fmt.Println(code, len(props.list))
		series, scores, err := fit(props, sales, code)
		if err != nil {
			return err
		}
		if err := save(directory, code, props, series, scores, context); err != nil {
			return err
		}
	}
	return nil
}
