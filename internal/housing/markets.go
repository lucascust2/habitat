// Package housing builds the market database that the atlas adjusts for inflation.
package housing

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

type series struct{ measure, country, units, description, files string }

var catalog = []series{
	{"cpi_br", "BR", "index", "IBGE IPCA, national, 1737 variable 2266", "ipca.json"},
	{"cpi_us", "US", "index", "BLS CPI-U, all items, unadjusted CUUR0000SA0", "c19*.json,c20*.json"},
	{"fhfa", "US", "index", "FHFA traditional all-transactions, quarterly NSA incl. appraisals", "fh.csv"},
	{"new_home", "US", "USD", "Census/HUD median new home sold, monthly, includes land", "census.xlsx"},
	{"us_income", "US", "USD/year", "Census CPS H-8 national median household income, current dollars", "income.xlsx"},
	{"us_rate", "US", "percent", "Freddie Mac 30-year fixed, last release of month", "pmms.csv"},
	{"sp_long", "BR", "index", "FipeZAP Histórico linked to São Paulo advertised sale index at Dec 2008", "hist.xlsx,fl.xlsx"},
	{"asking_sale", "BR", "BRL/m2", "FipeZAP advertised apartment sale, column R", "fl.xlsx"},
	{"asking_rent", "BR", "BRL/m2/month", "FipeZAP advertised apartment rent, column AL", "fl.xlsx"},
	{"ivgr", "BR", "index", "BCB 21340 smoothed metropolitan financed collateral values", "bcb.json"},
	{"construction", "BR", "BRL/m2", "IBGE SINAPI 2296 variable 48 state construction cost", "sin.json"},
	{"br_pay", "BR", "BRL/month", "PNAD 4660 variable 5929 mean usual worker earnings, annual survey", "earn.json"},
	{"minimum", "BR", "BRL/month", "Ipeadata MTE12_SALMIN12 statutory minimum, highest before unification", "minwage.json"},
	{"br_rate", "BR", "percent", "BCB 20774 directed household housing finance, annual rate", "brm.json"},
}

type observation struct {
	measure, area string
	ym            int
	value         float64
}

func month(t time.Time) int { return t.Year()*100 + int(t.Month()) }

// linked splices the historical index onto the current one at December 2008.
func linked(history, modern map[int]float64) (map[int]float64, error) {
	const join = 200812
	if history[join] == 0 || modern[join] == 0 {
		return nil, errors.New("FipeZAP series no longer overlap")
	}
	for d, v := range history {
		if other, ok := modern[d]; ok && d >= join && math.Abs(v/other-1) > 0.001 {
			return nil, errors.New("FipeZAP overlapping observations no longer agree")
		}
	}
	ratio := modern[join] / history[join]
	result := map[int]float64{}
	for d, v := range history {
		if d < join {
			result[d] = v * ratio
		}
	}
	for d, v := range modern {
		if d >= join {
			result[d] = v
		}
	}
	return result, nil
}

type reader struct {
	folder string
	out    []observation
	err    error
}

func (r *reader) add(measure, area string, ym int, value float64) {
	r.out = append(r.out, observation{measure, area, ym, value})
}

func (r *reader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *reader) float(v any) float64 {
	x, err := stats.Float(fmt.Sprint(v))
	if err != nil {
		r.fail(err)
	}
	return x
}

func (r *reader) number(v any) float64 {
	x, _ := tabular.Number(v)
	return x
}

func (r *reader) integer(v any) int {
	x, err := strconv.Atoi(fmt.Sprint(v))
	if err != nil {
		r.fail(err)
	}
	return x
}

func (r *reader) date(layout string, v any) time.Time {
	t, err := time.Parse(layout, fmt.Sprint(v))
	if err != nil {
		r.fail(err)
	}
	return t
}

func (r *reader) json(name string) any {
	value, err := jsonfmt.ReadFile(filepath.Join(r.folder, name))
	if err != nil {
		r.fail(err)
	}
	return value
}

func (r *reader) records(value any) []*jsonfmt.Dict {
	list, ok := value.([]any)
	if !ok {
		r.fail(errors.New("expected a list of records"))
	}
	result := make([]*jsonfmt.Dict, 0, len(list))
	for _, item := range list {
		d, ok := item.(*jsonfmt.Dict)
		if !ok {
			r.fail(errors.New("expected a record"))
			break
		}
		result = append(result, d)
	}
	return result
}

func (r *reader) dict(value any) *jsonfmt.Dict {
	d, ok := value.(*jsonfmt.Dict)
	if !ok {
		r.fail(errors.New("expected an object"))
		return jsonfmt.NewDict()
	}
	return d
}

func (r *reader) sheets(name string) []*tabular.Sheet {
	book, err := tabular.Open(filepath.Join(r.folder, name))
	if err != nil {
		r.fail(err)
		return nil
	}
	return book.Sheets
}

func (r *reader) rows(name string, sheet int) []tabular.Row {
	sheets := r.sheets(name)
	if sheet >= len(sheets) {
		r.fail(errors.New("missing sheet in " + name))
		return nil
	}
	rows, err := sheets[sheet].All()
	if err != nil {
		r.fail(err)
	}
	return rows
}

func (r *reader) csv(name string) []map[string]string {
	rows, err := tabular.ReadRecords(filepath.Join(r.folder, name))
	if err != nil {
		r.fail(err)
	}
	return rows
}

func markets(folder string) ([]observation, error) {
	r := &reader{folder: folder}
	if list := r.records(r.json("ipca.json")); len(list) > 0 {
		for _, row := range list[1:] {
			r.add("cpi_br", "BR", r.integer(row.Get("D3C")), r.float(row.Get("V")))
		}
	}
	for start := 1980; start < 2021; start += 10 {
		response := r.dict(r.dict(r.json(fmt.Sprintf("c%d.json", start))).Get("Results"))
		list := r.records(response.Get("series"))
		if len(list) == 0 {
			r.fail(errors.New("response without observations"))
			break
		}
		for _, row := range r.records(list[0].Get("data")) {
			period := fmt.Sprint(row.Get("period"))
			if row.Get("value") != "-" && period != "M13" && period != "" {
				r.add("cpi_us", "US", r.integer(fmt.Sprint(row.Get("year"))+period[1:]), r.float(row.Get("value")))
			}
		}
	}
	for _, row := range r.csv("fh.csv") {
		if row["hpi_type"] == "traditional" && row["hpi_flavor"] == "all-transactions" &&
			row["frequency"] == "quarterly" && row["index_nsa"] != "" && row["index_nsa"] != "." {
			area := row["place_name"]
			if row["place_id"] == "USA" {
				area = "US"
			}
			r.add("fhfa", area, r.integer(row["yr"])*100+r.integer(row["period"])*3, r.float(row["index_nsa"]))
		}
	}
	for _, row := range r.rows("census.xlsx", 1) {
		day, ok := row.Cell(0).(time.Time)
		if amount, numeric := tabular.Number(row.Cell(1)); ok && numeric {
			r.add("new_home", "US", month(day), amount)
		}
	}
	r.income()
	r.rates()
	for _, file := range [][2]string{{"bcb.json", "ivgr"}, {"brm.json", "br_rate"}} {
		for _, row := range r.records(r.json(file[0])) {
			r.add(file[1], "BR", month(r.date("02/01/2006", row.Get("data"))), r.float(row.Get("valor")))
		}
	}
	for _, row := range r.records(r.dict(r.json("minwage.json")).Get("value")) {
		day := fmt.Sprint(row.Get("VALDATA"))
		r.add("minimum", "BR", r.integer(strings.Replace(day[:min(7, len(day))], "-", "", 1)), r.float(row.Get("VALVALOR")))
	}
	if list := r.records(r.json("sin.json")); len(list) > 0 {
		for _, row := range list[1:] {
			if row.Get("MN") == "Reais" {
				r.add("construction", fmt.Sprint(row.Get("D1N")), r.integer(row.Get("D3C")), r.float(row.Get("V")))
			}
		}
	}
	areas := map[string]string{"3106200": "Belo Horizonte", "3550308": "São Paulo", "1": "BR"}
	if list := r.records(r.json("earn.json")); len(list) > 0 {
		for _, row := range list[1:] {
			if row.Get("V") == "..." {
				continue
			}
			area, ok := areas[fmt.Sprint(row.Get("D1C"))]
			if !ok {
				r.fail(fmt.Errorf("unknown earnings area %v", row.Get("D1C")))
			}
			r.add("br_pay", area, r.integer(row.Get("D3C"))*100+12, r.float(row.Get("V")))
		}
	}
	r.fipezap()
	return r.out, r.err
}

func (r *reader) income() {
	rows := r.rows("income.xlsx", 0)
	if len(rows) < 10 || rows[9].Cell(0) != "United States" || rows[6].Cell(0) != "Current Dollars" {
		r.fail(errors.New("unexpected CPS H-8 layout"))
		return
	}
	seen := map[int]bool{}
	for i := 1; i < min(len(rows[7]), len(rows[9])); i += 2 {
		label := tabular.Text(rows[7][i])
		year := r.integer(label[:min(4, len(label))])
		if amount, ok := tabular.Number(rows[9][i]); ok && !seen[year] {
			seen[year] = true
			r.add("us_income", "US", year*100+12, amount)
		}
	}
}

func (r *reader) rates() {
	type release struct {
		day  time.Time
		rate float64
	}
	latest := map[int]release{}
	for _, row := range r.csv("pmms.csv") {
		day := r.date("1/2/2006", row["date"])
		current := release{day, r.float(row["pmms30"])}
		old, ok := latest[month(day)]
		if !ok || current.day.After(old.day) || current.day.Equal(old.day) && current.rate > old.rate {
			latest[month(day)] = current
		}
	}
	for _, ym := range slices.Sorted(maps.Keys(latest)) {
		r.add("us_rate", "US", ym, latest[ym].rate)
	}
}

func (r *reader) fipezap() {
	history := map[int]float64{}
	for _, row := range r.rows("hist.xlsx", 0) {
		if day, ok := row.Cell(0).(time.Time); ok {
			value, numeric := tabular.Number(row.Cell(1))
			if !numeric {
				r.fail(fmt.Errorf("FipeZAP history without a value for %d", month(day)))
			}
			history[month(day)] = value
		}
	}
	modern := map[int]float64{}
	sheets := r.sheets("fl.xlsx")
	for _, sheet := range sheets[min(3, len(sheets)):] {
		rows, err := sheet.All()
		if err != nil {
			r.fail(err)
			return
		}
		for _, row := range rows[min(4, len(rows)):] {
			day, ok := row.Cell(1).(time.Time)
			if !ok {
				continue
			}
			ym := month(day)
			if value, numeric := tabular.Number(row.Cell(2)); numeric && sheet.Name == "São Paulo" {
				modern[ym] = value
			}
			for _, column := range []struct {
				measure string
				index   int
			}{{"asking_sale", 17}, {"asking_rent", 37}} {
				if value, numeric := tabular.Number(row.Cell(column.index)); numeric && value > 0 {
					r.add(column.measure, sheet.Name, ym, value)
				}
			}
		}
	}
	joined, err := linked(history, modern)
	if err != nil {
		r.fail(err)
		return
	}
	for _, ym := range slices.Sorted(maps.Keys(joined)) {
		r.add("sp_long", "São Paulo", ym, joined[ym])
	}
}
