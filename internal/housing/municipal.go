package housing

import (
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

// homeKey identifies an apparent match. Built is the construction year.
type homeKey struct {
	built int
	match string
}

type deal struct {
	ym          int
	price, base float64
}

// sale is a qualifying home, or a vacant lot when kind is "lot".
type sale struct {
	kind   string
	ym     int
	price  float64
	key    homeKey
	lot    float64
	base   float64
	area   string
	zoning string
}

func brNumber(text string) (float64, error) {
	text = strings.TrimSpace(text)
	if text == "" || text == "-" {
		return 0, nil
	}
	return stats.Float(strings.Replace(strings.ReplaceAll(text, ".", ""), ",", ".", 1))
}

func normalized(text string) string {
	return strings.Join(strings.Fields(strings.ToUpper(text)), " ")
}

var unitMarker = regexp.MustCompile(`\bAP(T|TO)?[ .]*\d`)

// itbiSale applies the Belo Horizonte apartment, house and vacant lot filters.
func itbiSale(r []string) (sale, bool, error) {
	var none sale
	if len(r) != 14 || r[8] != "LV" && r[8] != "AP" && r[8] != "CA" {
		return none, false, nil
	}
	var n [6]float64
	for i, column := range []int{3, 4, 5, 7, 10, 11} {
		var err error
		if n[i], err = brNumber(r[column]); err != nil {
			return none, false, err
		}
	}
	lot, floor, total, fraction, price, base := n[0], n[1], n[2], n[3], n[4], n[5]
	if price < 10000 || lot <= 0 || fraction <= 0 {
		return none, false, nil
	}
	if len(r[13]) < 7 {
		return none, false, errors.New("bad payment date " + r[13])
	}
	ym, err := strconv.Atoi(r[13][len(r[13])-4:] + r[13][3:5])
	if err != nil {
		return none, false, err
	}
	neighborhood := normalized(r[1])
	if r[8] == "LV" && r[9] == "TERRITORIAL" && floor == total && total == 0 {
		if lot < 300 || lot > 450 || fraction != 1 {
			return none, false, nil
		}
		return sale{kind: "lot", ym: ym, price: price, lot: lot, base: base,
			area: neighborhood, zoning: strings.TrimSpace(r[12])}, true, nil
	}
	if r[9] != "RESIDENCIAL" || floor != total || neighborhood == "" {
		return none, false, nil
	}
	built, err := brNumber(r[2])
	if err != nil {
		return none, false, err
	}
	address := normalized(r[0])
	if address == "" || built < 1800 || built > 2000 {
		return none, false, nil
	}
	var kind string
	switch {
	case r[8] == "AP" && floor >= 30 && floor <= 200 && unitMarker.MatchString(address):
		kind = "apartment"
	case r[8] == "CA" && fraction == 1 && floor >= 30 && floor <= 400:
		kind = "house"
	default:
		return none, false, nil
	}
	key := homeKey{int(built), fmt.Sprintf("%q %q %v %v %q %v", address, neighborhood, lot, floor, r[6], fraction)}
	return sale{kind: kind, ym: ym, price: price, base: base, key: key}, true, nil
}

func belo(folder string) ([]sale, error) {
	var out []sale
	for number := 3; number <= 33; number++ {
		name := fmt.Sprintf("bh%d.csv", number)
		f, err := os.Open(filepath.Join(folder, name))
		if err != nil {
			return nil, err
		}
		header := true
		for row, err := range tabular.CSV(f, ';') {
			if err == nil && header {
				header = false
				if len(row) != 14 {
					err = errors.New("changed ITBI header")
				}
				if err == nil {
					continue
				}
			}
			var s sale
			var ok bool
			if err == nil {
				s, ok, err = itbiSale(row)
			}
			if err != nil {
				f.Close()
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			if ok {
				out = append(out, s)
			}
		}
		f.Close()
	}
	return out, nil
}

func legacyRows(path string) ([]tabular.Row, error) {
	rows, epoch, err := tabular.XLS(path)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if len(r) >= 21 {
			if serial, ok := r[20].(float64); ok {
				r[20] = epoch.Add(time.Duration(math.Round(serial*86400)) * time.Second)
			}
		}
	}
	return rows, nil
}

func workbookRows(path string) ([]tabular.Row, error) {
	book, err := tabular.Open(path)
	if err != nil {
		return nil, err
	}
	defer book.Close()
	return book.Sheets[0].All()
}

// nycSale applies the one-family class A house and class V0 lot filters.
func nycSale(r tabular.Row, day time.Time) (sale, bool) {
	number := func(i int) float64 { x, _ := tabular.Number(r.Cell(i)); return x }
	price, size := number(19), number(14)
	if price < 10000 || size <= 0 {
		return sale{}, false
	}
	floor, built := number(15), number(16)
	code := strings.TrimSpace(tabular.Text(r.Cell(18)))
	if code == "V0" && floor == 0 && size >= 3000 && size <= 5000 {
		return sale{kind: "lot", ym: month(day), price: price, lot: size * 0.09290304}, true
	}
	if !strings.HasPrefix(code, "A") || built < 1800 || built > 2000 || floor <= 0 ||
		number(11) != 1 || number(12) != 0 || tabular.Empty(r.Cell(4)) || tabular.Empty(r.Cell(5)) {
		return sale{}, false
	}
	key := homeKey{int(built), fmt.Sprintf("%v %v %v %v %q", number(4), number(5), size, floor, code)}
	return sale{kind: "house", ym: month(day), price: price, key: key}, true
}

func newYork(folder string, borough int) ([]sale, error) {
	prefix := map[int]string{3: "bk", 5: "si"}[borough]
	var out []sale
	for year := 2003; year <= 2026; year++ {
		name := fmt.Sprintf("%s%d.xls", prefix, year)
		read := legacyRows
		if year >= 2018 {
			name, read = name+"x", workbookRows
		}
		records, err := read(filepath.Join(folder, name))
		if err != nil {
			return nil, err
		}
		months := map[time.Month]bool{}
		for _, r := range records {
			if len(r) < 21 {
				continue
			}
			day, ok := r[20].(time.Time)
			if !ok || day.Year() != year {
				continue
			}
			if x, _ := stats.Float(tabular.Text(r.Cell(0))); int(x) != borough {
				return nil, errors.New("unexpected borough in " + name)
			}
			months[day.Month()] = true
			if s, ok := nycSale(r, day); ok {
				out = append(out, s)
			}
		}
		expected := 12
		if year == 2026 {
			expected = 11
		}
		if len(months) != expected || expected == 11 && months[time.December] {
			return nil, fmt.Errorf("missing or extra sale months in %s: %v", name, slices.Sorted(maps.Keys(months)))
		}
	}
	return out, nil
}

type pair struct {
	built                              int
	before, benchmark, after, gap, pct float64
}

// matched keeps homes with exactly one record in each window and both indices.
func matched(early, late map[homeKey][]deal, cpi map[int]float64) []pair {
	var out []pair
	for key, previous := range early {
		current := late[key]
		if len(previous) != 1 || len(current) != 1 {
			continue
		}
		a, b := previous[0], current[0]
		from, okA := cpi[a.ym]
		to, okB := cpi[b.ym]
		if !okA || !okB {
			continue
		}
		benchmark := a.price * to / from
		out = append(out, pair{key.built, a.price, benchmark, b.price, b.price - benchmark, 100 * (b.price/benchmark - 1)})
	}
	return out
}

// homeYears indexes deals by sale year and match key.
type homeYears map[int]map[homeKey][]deal

func (h homeYears) add(s sale) {
	year := s.ym / 100
	if h[year] == nil {
		h[year] = map[homeKey][]deal{}
	}
	h[year][s.key] = append(h[year][s.key], deal{s.ym, s.price, s.base})
}

func (h homeYears) window(first, last int) map[homeKey][]deal {
	out := map[homeKey][]deal{}
	for year := first; year <= last; year++ {
		for key, deals := range h[year] {
			out[key] = append(out[key], deals...)
		}
	}
	return out
}

func column(pairs []pair, value func(pair) float64) []float64 {
	out := make([]float64, len(pairs))
	for i, p := range pairs {
		out[i] = value(p)
	}
	return out
}

func realPct(p pair) float64 { return p.pct }

func above(pairs []pair) int {
	n := 0
	for _, p := range pairs {
		if p.pct > 0 {
			n++
		}
	}
	return n
}

const minPairs = 10

func summarizeHomes(db *sql.Tx, area, kind, currency string, years homeYears, cpi map[int]float64) error {
	var windows [][2]int
	for _, y := range slices.Sorted(maps.Keys(years)) {
		windows = append(windows, [2]int{y, y})
	}
	windows = append(windows, [2]int{2008, 2012}, [2]int{2013, 2017}, [2]int{2018, 2020})
	for _, w := range windows {
		earlier := years.window(w[0], w[1])
		for _, end := range []int{2025, 2026} {
			if w[1] >= end {
				continue
			}
			samples := map[string][]pair{}
			for _, p := range matched(earlier, years[end], cpi) {
				samples["1800-2000"] = append(samples["1800-2000"], p)
				if p.built >= 1980 && p.built <= 1999 {
					decade := "1990-1999"
					if p.built < 1990 {
						decade = "1980-1989"
					}
					samples["1980-1999"] = append(samples["1980-1999"], p)
					samples[decade] = append(samples[decade], p)
				}
			}
			for _, cohort := range slices.Sorted(maps.Keys(samples)) {
				s := samples[cohort]
				if len(s) < minPairs {
					continue
				}
				if _, err := db.Exec("INSERT INTO repeats VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
					area, kind, currency, cohort, w[0], w[1], end, len(s), above(s),
					stats.Median(column(s, func(p pair) float64 { return p.before })),
					stats.Median(column(s, func(p pair) float64 { return p.benchmark })),
					stats.Median(column(s, func(p pair) float64 { return p.after })),
					stats.Median(column(s, func(p pair) float64 { return p.gap })),
					stats.Median(column(s, realPct))); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// plot is a lot record per m2, in December 2025 money.
type plot struct{ price, base float64 }

type groupChange struct {
	groups, higher    int
	priceRatio, basis float64
}

// groupRatios compares medians of groups with three or more records in both years.
func groupRatios[K comparable](first, final map[K][]plot) (groupChange, bool) {
	var prices, bases []float64
	higher := 0
	middle := func(plots []plot, value func(plot) float64) float64 {
		x := make([]float64, len(plots))
		for i, p := range plots {
			x[i] = value(p)
		}
		return stats.Median(x)
	}
	price := func(p plot) float64 { return p.price }
	base := func(p plot) float64 { return p.base }
	for key, records := range first {
		other := final[key]
		if min(len(records), len(other)) < 3 {
			continue
		}
		ratio := middle(other, price) / middle(records, price)
		if ratio > 1 {
			higher++
		}
		prices = append(prices, ratio)
		bases = append(bases, middle(other, base)/middle(records, base))
	}
	if len(prices) < 10 {
		return groupChange{}, false
	}
	return groupChange{len(prices), higher, stats.Median(prices), stats.Median(bases)}, true
}

type zone struct{ district, zoning string }

func checkCoverage(events []sale) error {
	seen := map[int]bool{}
	for _, e := range events {
		seen[e.ym] = true
	}
	expected := map[int]bool{}
	for year := 2008; year <= 2026; year++ {
		for m := 1; m <= 12; m++ {
			if ym := year*100 + m; ym <= 202611 {
				expected[ym] = true
			}
		}
	}
	if !maps.Equal(seen, expected) {
		return errors.New("unexpected Belo Horizonte coverage")
	}
	return nil
}

func municipal(db *sql.Tx, area, currency string, events []sale, cpi map[int]float64) error {
	if currency == "BRL" {
		if err := checkCoverage(events); err != nil {
			return err
		}
	}
	homes := map[string]homeYears{}
	lots := map[int][][4]*float64{}
	groups := map[int]map[zone][]plot{}
	for _, e := range events {
		year := e.ym / 100
		if e.kind != "lot" {
			if homes[e.kind] == nil {
				homes[e.kind] = homeYears{}
			}
			homes[e.kind].add(e)
			continue
		}
		index, ok := cpi[e.ym]
		if !ok {
			continue
		}
		multiplier := cpi[202512] / index
		real := e.price * multiplier
		record := [4]*float64{&e.lot, &e.price, &real, nil}
		if e.base != 0 {
			base := e.base * multiplier
			record[3] = &base
			if base != 0 && e.area != "" && e.zoning != "" {
				if groups[year] == nil {
					groups[year] = map[zone][]plot{}
				}
				z := zone{e.area, e.zoning}
				groups[year][z] = append(groups[year][z], plot{real / e.lot, base / e.lot})
			}
		}
		lots[year] = append(lots[year], record)
	}
	for _, kind := range slices.Sorted(maps.Keys(homes)) {
		if err := summarizeHomes(db, area, kind, currency, homes[kind], cpi); err != nil {
			return err
		}
	}
	for _, year := range slices.Sorted(maps.Keys(lots)) {
		records := lots[year]
		if len(records) < 10 {
			continue
		}
		var medians [4]any
		for i := range medians {
			values := make([]float64, 0, len(records))
			for _, r := range records {
				if r[i] != nil {
					values = append(values, *r[i])
				}
			}
			if len(values) == len(records) {
				medians[i] = stats.Median(values)
			}
		}
		if _, err := db.Exec("INSERT INTO lots VALUES(?,?,?,?,?,?,?,?)", area, year, currency, len(records),
			medians[0], medians[1], medians[2], medians[3]); err != nil {
			return err
		}
	}
	for _, year := range slices.Sorted(maps.Keys(groups)) {
		for _, end := range []int{2025, 2026} {
			if year >= end {
				continue
			}
			if c, ok := groupRatios(groups[year], groups[end]); ok {
				if _, err := db.Exec("INSERT INTO lot_groups VALUES(?,?,?,?,?,?)",
					year, end, c.groups, c.higher, c.priceRatio, c.basis); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
