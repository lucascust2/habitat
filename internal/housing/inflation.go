package housing

import (
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"time"

	"github.com/lucascust2/real-estate-speculation/internal/stats"
)

type table map[string]map[int]float64

func (t table) set(area string, ym int, value float64) {
	if t[area] == nil {
		t[area] = map[int]float64{}
	}
	t[area][ym] = value
}

type study struct {
	out    io.Writer
	series map[string]table
	err    error
}

func (s *study) printf(format string, args ...any) { fmt.Fprintf(s.out, format+"\n", args...) }

func (s *study) value(measure, area string, ym int) float64 {
	v, ok := s.series[measure][area][ym]
	if !ok && s.err == nil {
		s.err = fmt.Errorf("no %s observation for %s in %d", measure, area, ym)
	}
	return v
}

func (s *study) real(measure, area, country string, from, to int) float64 {
	cpi := "cpi_" + map[string]string{"BR": "br", "US": "us"}[country]
	return 100 * (s.value(measure, area, to)/s.value(measure, area, from)/
		(s.value(cpi, country, to)/s.value(cpi, country, from)) - 1)
}

type filter func(early, late deal) bool

// compare prints one matched sample ending in 2025.
func (s *study) compare(name string, early, late map[homeKey][]deal, cpi map[int]float64, keep filter) {
	if keep != nil {
		kept := map[homeKey][]deal{}
		for key, a := range early {
			if b := late[key]; len(a) == 1 && len(b) == 1 && keep(a[0], b[0]) {
				kept[key] = a
			}
		}
		early = kept
	}
	pairs := matched(early, late, cpi)
	if len(pairs) < minPairs {
		s.printf("%s: fewer than %d pairs", name, minPairs)
		return
	}
	real := column(pairs, realPct)
	quartiles := stats.Quantiles(real, 4, false)
	s.printf("%s: pairs=%d above=%d median=%+.2f%% middle=%+.1f%%..%+.1f%% gap=%+.0f", name, len(pairs),
		above(pairs), stats.Median(real), quartiles[0], quartiles[2],
		stats.Median(column(pairs, func(p pair) float64 { return p.gap })))
}

func (s *study) matches(folder string) {
	beloSales, err := belo(folder)
	if err != nil {
		s.err = err
		return
	}
	islandSales, err := newYork(folder, 5)
	if err != nil {
		s.err = err
		return
	}
	apartments, houses := homeYears{}, homeYears{}
	for _, e := range beloSales {
		if e.kind == "apartment" {
			apartments.add(e)
		}
	}
	for _, e := range islandSales {
		if e.kind == "house" {
			houses.add(e)
		}
	}
	br, us := s.series["cpi_br"]["BR"], s.series["cpi_us"]["US"]
	december := map[int]float64{}
	for year := 2003; year <= 2025; year++ {
		for m := 1; m <= 12; m++ {
			december[year*100+m] = s.value("cpi_us", "US", year*100+12)
		}
	}
	for _, start := range []int{2008, 2015, 2019} {
		s.printf("start %d", start)
		s.compare("  Belo Horizonte apartments", apartments[start], apartments[2025], br, nil)
		s.compare("  Staten Island houses", houses[start], houses[2025], us, nil)
		s.compare("  BH declared at least 80% of tax base", apartments[start], apartments[2025], br,
			func(a, b deal) bool { return a.price >= 0.8*a.base && b.price >= 0.8*b.base })
		s.compare("  NYC amounts at least $100,000", houses[start], houses[2025], us,
			func(a, b deal) bool { return a.price >= 100000 && b.price >= 100000 })
		s.compare("  NYC December indices", houses[start], houses[2025], december, nil)
	}
	s.printf("pooled 2008-10")
	s.compare("  Belo Horizonte apartments", apartments.window(2008, 2010), apartments[2025], br, nil)
	s.compare("  Staten Island houses", houses.window(2008, 2010), houses[2025], us, nil)
	repeated := func(start int) map[homeKey][]deal {
		out := map[homeKey][]deal{}
		for key, deals := range apartments[start] {
			if len(apartments[2008][key]) == 1 && len(apartments[2015][key]) == 1 && len(apartments[2025][key]) == 1 {
				out[key] = deals
			}
		}
		return out
	}
	for _, start := range []int{2008, 2015} {
		s.compare(fmt.Sprintf("BH keys present in 2008, 2015 and 2025, from %d", start),
			repeated(start), apartments[2025], br, nil)
	}
	s.lots(beloSales)
}

func median(plots []sale, value func(sale) float64) float64 {
	x := make([]float64, len(plots))
	for i, p := range plots {
		x[i] = value(p)
	}
	return stats.Median(x)
}

var lotYears = []int{2008, 2015, 2019, 2025}

func (s *study) lots(events []sale) {
	cpi := s.series["cpi_br"]["BR"]
	years := map[int][]sale{}
	for _, e := range events {
		if e.kind == "lot" && cpi[e.ym] != 0 {
			years[e.ym/100] = append(years[e.ym/100], e)
		}
	}
	real := func(p sale) float64 { return p.price * cpi[202512] / cpi[p.ym] }
	base := func(p sale) float64 { return p.base * cpi[202512] / cpi[p.ym] }
	nominal := func(p sale) float64 { return p.price }
	for _, year := range lotYears {
		records := years[year]
		var exact []sale
		for _, p := range records {
			if p.lot == 360 {
				exact = append(exact, p)
			}
		}
		pay := ""
		if v, ok := s.series["br_pay"]["Belo Horizonte"][year*100+12]; ok {
			pay = fmt.Sprintf(" pay=%.0f months=%.1f", v, median(records, nominal)/v)
		}
		s.printf("lots %d: records=%d lot=%.0f declared=%.0f dec2025=%.0f base=%.0f ratio=%.2f exact360=%.0f(%d)%s",
			year, len(records), median(records, func(p sale) float64 { return p.lot }), median(records, nominal),
			median(records, real), median(records, base),
			median(records, func(p sale) float64 { return p.price / p.base }), median(exact, real), len(exact), pay)
	}
	s.printf("2025 lot price holding the 2015 months of pay: %.0f", median(years[2015], nominal)*
		s.value("br_pay", "Belo Horizonte", 202512)/s.value("br_pay", "Belo Horizonte", 201512))

	group := func(year int, zoned bool) map[zone][]sale {
		out := map[zone][]sale{}
		for _, p := range years[year] {
			if p.base <= 0 || p.area == "" || zoned && p.zoning == "" {
				continue
			}
			key := zone{district: p.area}
			if zoned {
				key.zoning = p.zoning
			}
			out[key] = append(out[key], p)
		}
		return out
	}
	ratios := func(name string, start, end int, zoned bool, among []zone) []zone {
		first, final := group(start, zoned), group(end, zoned)
		var prices, bases []float64
		var keys []zone
		higher, early, late := 0, 0, 0
		for key, records := range first {
			if min(len(records), len(final[key])) < 3 || among != nil && !slices.Contains(among, key) {
				continue
			}
			perM2 := func(value func(sale) float64) float64 {
				per := func(p sale) float64 { return value(p) / p.lot }
				return median(final[key], per) / median(records, per)
			}
			price := perM2(real)
			if price > 1 {
				higher++
			}
			prices, bases, keys = append(prices, price), append(bases, perM2(base)), append(keys, key)
			early, late = early+len(records), late+len(final[key])
		}
		if len(prices) == 0 {
			s.printf("%s %d-%d: no comparable groups", name, start, end)
			return nil
		}
		s.printf("%s %d-%d: groups=%d higher=%d records=%d/%d declared=%.2f base=%.2f", name, start, end,
			len(prices), higher, early, late, stats.Median(prices), stats.Median(bases))
		return keys
	}
	ratios("neighborhoods", 2008, 2025, false, nil)
	ratios("zoning groups", 2008, 2025, true, nil)
	ratios("zoning groups", 2015, 2025, true, nil)
	shared := map[zone]int{}
	for _, year := range lotYears {
		for key, records := range group(year, true) {
			if len(records) >= 3 {
				shared[key]++
			}
		}
	}
	maps.DeleteFunc(shared, func(_ zone, n int) bool { return n < len(lotYears) })
	among := slices.Collect(maps.Keys(shared))
	for _, start := range lotYears[:3] {
		ratios("zoning groups in all four years", start, 2025, true, among)
	}
}

func (s *study) wider(folder string) {
	r := &reader{folder: folder}
	purchases := table{}
	for _, row := range r.csv("fh.csv") {
		if row["place_id"] == "USA" && row["hpi_type"] == "traditional" && row["hpi_flavor"] == "purchase-only" &&
			row["frequency"] == "monthly" && row["index_nsa"] != "" && row["index_nsa"] != "." {
			purchases.set("US", r.integer(row["yr"])*100+r.integer(row["period"]), r.float(row["index_nsa"]))
		}
	}
	listings := map[string]table{"sale": {}, "rent": {}}
	for _, sheet := range r.sheets("fl.xlsx") {
		if !slices.Contains([]string{"São Paulo", "Belo Horizonte", "Porto Alegre"}, sheet.Name) {
			continue
		}
		rows, err := sheet.All()
		if err != nil {
			r.fail(err)
			break
		}
		for _, row := range rows {
			if day, ok := row.Cell(1).(time.Time); ok {
				for name, at := range map[string]int{"sale": 2, "rent": 22} {
					if v := r.number(row.Cell(at)); v > 0 {
						listings[name].set(sheet.Name, month(day), v)
					}
				}
			}
		}
	}
	if r.err != nil {
		s.err = r.err
		return
	}
	s.series["purchase_only"] = purchases
	s.series["sale_index"], s.series["rent_index"] = listings["sale"], listings["rent"]
	for _, year := range []int{2001, 2008, 2015, 2019, 2025} {
		from := year*100 + 12
		s.printf("December %d to 2025: IVG-R %+.2f%% FHFA %+.2f%% IPCA level %.2f CPI-U level %.3f", year,
			s.real("ivgr", "BR", "BR", from, 202512), s.real("purchase_only", "US", "US", from, 202512),
			s.value("cpi_br", "BR", from), s.value("cpi_us", "US", from))
	}
	for _, city := range []string{"São Paulo", "Belo Horizonte", "Porto Alegre"} {
		s.printf("FipeZAP %s December 2019 to 2025: sale %+.2f%% rent %+.2f%%", city,
			s.real("sale_index", city, "BR", 201912, 202512), s.real("rent_index", city, "BR", 201912, 202512))
	}
	for _, year := range []int{2008, 2015, 2025} {
		from := year*100 + 12
		price := 60 * s.value("asking_sale", "São Paulo", from)
		s.printf("São Paulo 60 m2 December %d: %.0f, in December 2025 money %.0f", year, price,
			price*s.value("cpi_br", "BR", 202512)/s.value("cpi_br", "BR", from))
	}
	s.printf("Minas Gerais construction cost: %.2f to %.2f, %+.2f%% after IPCA",
		s.value("construction", "Minas Gerais", 201512), s.value("construction", "Minas Gerais", 202512),
		s.real("construction", "Minas Gerais", "BR", 201512, 202512))
}

// Inflation prints the figures of research/inflation.md from the housing inputs.
func Inflation(folder string, out io.Writer) error {
	observations, err := markets(folder)
	if err != nil {
		return err
	}
	s := &study{out: out, series: map[string]table{}}
	for _, o := range observations {
		if s.series[o.measure] == nil {
			s.series[o.measure] = table{}
		}
		s.series[o.measure].set(o.area, o.ym, o.value)
	}
	s.matches(filepath.Clean(folder))
	if s.err != nil {
		return s.err
	}
	s.wider(folder)
	return s.err
}
