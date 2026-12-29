// Package transfers counts repeat records of the same property in municipal
// transfer files. Only aggregate counts leave the package.
package transfers

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/source"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

type event struct {
	key     [3]int
	day     time.Time
	address string
}

func registry(parts ...string) (key [3]int, ok bool) {
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n <= 0 {
			return key, false
		}
		key[i] = n
	}
	return key, true
}

func portoAlegre(path string) ([]event, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer archive.Close()
	if len(archive.File) != 1 {
		return nil, errors.New("expected one file in " + path)
	}
	member, err := archive.File[0].Open()
	if err != nil {
		return nil, err
	}
	defer member.Close()
	return portoAlegreEvents(member)
}

func portoAlegreEvents(r io.Reader) ([]event, error) {
	var rows []map[string]string
	// A guide covering several units may include parking or an entire building.
	guides := map[string]int{}
	for row, err := range tabular.Records(r, ';') {
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
		guides[row["numero_guia"]]++
	}
	var out []event
	for _, row := range rows {
		guide, paid := row["numero_guia"], row["data_pagamento"]
		if guide == "" || guides[guide] != 1 || paid == "" || row["finalidade_construcao"] != "APARTAMENTO" {
			continue
		}
		share, err := stats.Float(row["perc_transmitido"])
		if err != nil || share != 100 {
			continue
		}
		key, ok := registry(row["n_zona_reg_imoveis"], row["n_matricula_reg_imoveis"])
		if !ok {
			continue
		}
		day, err := time.Parse(time.DateOnly, paid)
		if err != nil {
			return nil, err
		}
		address := fmt.Sprintf("%q %q %q", row["logradouro"], row["n_endereco"], row["n_unidade"])
		out = append(out, event{key, day, address})
	}
	return out, nil
}

// brooklyn reads one-family sales from a NYC workbook whose header is on headerRow.
// With conditions, strict holds the arm's-length subset.
func brooklyn(path string, headerRow int, conditions bool) (out, strict []event, err error) {
	book, err := tabular.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer book.Close()
	rows, err := book.Sheets[0].All()
	if err != nil {
		return nil, nil, err
	}
	if len(rows) < headerRow {
		return nil, nil, errors.New("missing header in " + path)
	}
	columns := map[string]int{}
	for i, label := range rows[headerRow-1] {
		columns[strings.Join(strings.Fields(tabular.Text(label)), " ")] = i
	}
	required := []string{"BOROUGH", "BLOCK", "LOT", "BUILDING CLASS CATEGORY", "RESIDENTIAL UNITS",
		"COMMERCIAL UNITS", "SALE PRICE", "SALE DATE", "ADDRESS"}
	if conditions {
		required = append(required, "Conditionoftransfer_1")
	}
	for _, name := range required {
		if _, ok := columns[name]; !ok {
			return nil, nil, fmt.Errorf("missing column %s in %s", name, path)
		}
	}
	for _, r := range rows[headerRow:] {
		cell := func(name string) any { return r.Cell(columns[name]) }
		number := func(name string) (float64, bool) { return tabular.Number(cell(name)) }
		if tabular.Text(cell("BOROUGH")) != "3" || !strings.HasPrefix(tabular.Text(cell("BUILDING CLASS CATEGORY")), "01 ") {
			continue
		}
		homes, _ := number("RESIDENTIAL UNITS")
		shops, numeric := number("COMMERCIAL UNITS")
		if price, _ := number("SALE PRICE"); homes != 1 || !numeric || shops != 0 || price < 10000 {
			continue
		}
		key, ok := registry(tabular.Text(cell("BOROUGH")), tabular.Text(cell("BLOCK")), tabular.Text(cell("LOT")))
		if !ok {
			continue
		}
		day, ok := cell("SALE DATE").(time.Time)
		if !ok {
			return nil, nil, errors.New("sale without a date in " + path)
		}
		sale := event{key, day, tabular.Text(cell("ADDRESS"))}
		out = append(out, sale)
		if conditions && cell("Conditionoftransfer_1") == "A" {
			strict = append(strict, sale)
		}
	}
	return out, strict, nil
}

// rolling returns every current-year sale and the arm's-length subset.
func rolling(path string) (all, strict []event, err error) {
	all, strict, err = brooklyn(path, 5, true)
	if err != nil {
		return nil, nil, err
	}
	for _, list := range []*[]event{&all, &strict} {
		months := map[time.Month]bool{}
		*list = slices.DeleteFunc(*list, func(e event) bool {
			current := e.day.Year() == 2026 && e.day.Month() <= time.September
			if current {
				months[e.day.Month()] = true
			}
			return !current
		})
		if len(months) != 9 {
			return nil, nil, errors.New("rolling file does not cover January through September 2026")
		}
	}
	return all, strict, nil
}

type Quarter struct{ Total, Short, Year int }

var cutoff = time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)

func label(year, quarter int) string { return fmt.Sprintf("%d Q%d", year, quarter) }

func labels() []string {
	var out []string
	for year := 2022; year <= 2026; year++ {
		for q := 1; q <= 4 && (year < 2026 || q < 4); q++ {
			out = append(out, label(year, q))
		}
	}
	return out
}

// summarize compares each property-day with the immediately preceding one.
// changed counts longer-window repeats whose address text differs.
func summarize(events []event) (map[string]Quarter, map[int]int) {
	byKey := map[[3]int]map[time.Time]string{}
	for _, e := range events {
		if e.day.Before(cutoff) {
			if byKey[e.key] == nil {
				byKey[e.key] = map[time.Time]string{}
			}
			byKey[e.key][e.day] = e.address
		}
	}
	quarters := map[string]Quarter{}
	for _, name := range labels() {
		quarters[name] = Quarter{}
	}
	changed := map[int]int{}
	for _, days := range byKey {
		var previous time.Time
		for _, day := range sortedDays(days) {
			if day.Year() >= 2022 {
				name := label(day.Year(), (int(day.Month())-1)/3+1)
				q := quarters[name]
				q.Total++
				if gap := int(day.Sub(previous).Hours() / 24); !previous.IsZero() && gap >= 31 && gap <= 365 {
					q.Year++
					if days[day] != days[previous] {
						changed[day.Year()]++
					}
					if gap <= 180 {
						q.Short++
					}
				}
				quarters[name] = q
			}
			previous = day
		}
	}
	return quarters, changed
}

func sortedDays(days map[time.Time]string) []time.Time {
	return slices.SortedFunc(maps.Keys(days), time.Time.Compare)
}

func ordered(quarters map[string]Quarter) *jsonfmt.Dict {
	d := jsonfmt.NewDict()
	for _, name := range labels() {
		q := quarters[name]
		d.Set(name, jsonfmt.NewDict("total", q.Total, "short", q.Short, "year", q.Year))
	}
	return d
}

// Run writes the quarterly aggregates of both cities as JSON to output and
// prints the address and arm's-length checks.
func Run(root, folder, output string, download bool, log io.Writer) error {
	if source.Within(folder, root) {
		return errors.New("raw data must be outside the repository")
	}
	if download {
		if err := source.Download(folder, filepath.Join(root, "research", "inputs.txt"), root); err != nil {
			return err
		}
	}
	var br, us []event
	for year := 20; year <= 26; year++ {
		events, err := portoAlegre(filepath.Join(folder, fmt.Sprintf("poa%d", year)))
		if err != nil {
			return err
		}
		br = append(br, events...)
	}
	for year := 21; year <= 25; year++ {
		events, _, err := brooklyn(filepath.Join(folder, fmt.Sprintf("bk%db.xlsx", year)), 7, false)
		if err != nil {
			return err
		}
		us = append(us, events...)
	}
	recent, strict, err := rolling(filepath.Join(folder, "bk26b.xlsx"))
	if err != nil {
		return err
	}
	brQuarters, brChanged := summarize(br)
	sensitivity, _ := summarize(slices.Concat(us, strict))
	usQuarters, usChanged := summarize(append(us, recent...))
	for name, quarters := range map[string]map[string]Quarter{"br": brQuarters, "us": usQuarters} {
		for quarter, q := range quarters {
			if q.Total == 0 {
				return fmt.Errorf("empty quarter %s in %s, check source schema and coverage", quarter, name)
			}
		}
	}
	fmt.Fprintln(log, "br repeats with different address text", brChanged)
	fmt.Fprintln(log, "us repeats with different address text", usChanged)
	for _, name := range labels() {
		if strings.HasPrefix(name, "2026") {
			fmt.Fprintf(log, "Brooklyn arm's-length %s %+v\n", name, sensitivity[name])
		}
	}
	data, err := jsonfmt.Marshal(jsonfmt.NewDict("br", ordered(brQuarters), "us", ordered(usQuarters)),
		jsonfmt.Format{Item: ",", Key: ": ", Indent: 2})
	if err != nil {
		return err
	}
	return os.WriteFile(output, append(data, '\n'), 0o644)
}
