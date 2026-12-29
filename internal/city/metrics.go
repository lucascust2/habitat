// Package city builds the neighborhood indicators, the nearby-sale estimates and
// the public model tiles from private inputs.
package city

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

const Last = 2026

func Read(directory, name string, limit int) ([]map[string]string, error) {
	f, err := os.Open(filepath.Join(directory, name))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var rows []map[string]string
	for row, err := range tabular.Records(f, ',') {
		if err != nil {
			return nil, err
		}
		if len(rows)+1 >= limit {
			return nil, errors.New("possible truncation: " + name)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func Eligible(start, end, built int) bool {
	return built <= start && start < end && end <= Last && (end-start >= 10 || built > Last-10)
}

type set = map[string]bool

func both(a, b set) set {
	result := set{}
	for k := range a {
		if b[k] {
			result[k] = true
		}
	}
	return result
}

func BusinessDeeds(directory string) (*jsonfmt.Dict, error) {
	result := jsonfmt.NewDict()
	for _, year := range []int{2015, 2016, 2024, 2025, 2026} {
		documents := map[string]set{}
		for _, source := range []string{"deeds", "legal", "llc"} {
			rows, err := Read(directory, fmt.Sprintf("%s%d.csv", source, year), 400000)
			if err != nil {
				return nil, err
			}
			ids := set{}
			for _, r := range rows {
				ids[r["document_id"]] = true
			}
			documents[source] = ids
		}
		deeds := both(documents["deeds"], documents["legal"])
		corporate := both(deeds, documents["llc"])
		counts := []any{len(corporate), len(deeds)}
		if year == 2016 || year == 2026 {
			rows, err := Read(directory, fmt.Sprintf("corporate%d.csv", year), 250000)
			if err != nil {
				return nil, err
			}
			entities := map[string]set{}
			for _, row := range rows {
				if corporate[row["document_id"]] {
					if entities[row["entity"]] == nil {
						entities[row["entity"]] = set{}
					}
					entities[row["entity"]][row["document_id"]] = true
				}
			}
			all := set{}
			for _, ids := range entities {
				for id := range ids {
					all[id] = true
				}
			}
			if len(all) != len(corporate) {
				return nil, fmt.Errorf("company grantees missing for %d", year)
			}
			// Count documents once, including transfers with multiple grantees.
			for _, threshold := range []int{2, 5} {
				repeat := set{}
				for _, ids := range entities {
					if len(ids) >= threshold {
						for id := range ids {
							repeat[id] = true
						}
					}
				}
				counts = append(counts, len(repeat))
			}
		}
		result.Set(strconv.Itoa(year), counts)
	}
	return result, nil
}

func Resales(directory string) (*jsonfmt.Dict, error) {
	series, err := object(directory, "serie_apto.json")
	if err != nil {
		return nil, err
	}
	layout, err := jsonfmt.Marshal([]any{series.Get("q0"), series.Get("k")}, jsonfmt.CompactASCII)
	if err != nil {
		return nil, err
	}
	if string(layout) != `["1T2006",["rel","f312","f1224","rev","neg"]]` {
		return nil, errors.New("changed resale series layout")
	}
	regions, ok := series.Get("r").(*jsonfmt.Dict)
	if !ok {
		return nil, errors.New("unexpected serie_apto.json")
	}
	result := jsonfmt.NewDict()
	for _, key := range regions.Keys() {
		buckets, ok := regions.Get(key).(*jsonfmt.Dict)
		if !ok {
			return nil, errors.New("unexpected resale region " + key)
		}
		rows := jsonfmt.NewDict()
		first := 0
		for year := 2007; year <= Last; year++ {
			i := (year - 2006) * 4
			total := func(field int) int {
				sum := 0
				for _, name := range buckets.Keys() {
					fields, _ := buckets.Get(name).([]any)
					values, _ := fields[field].([]any)
					for _, v := range values[min(i, len(values)):min(i+2, len(values))] {
						n, _ := v.(json.Number)
						count, _ := strconv.Atoi(string(n))
						sum += count
					}
				}
				return sum
			}
			if total(4) >= 30 {
				rows.Set(strconv.Itoa(year), []any{total(1), total(4), total(0) + total(1)})
				if first == 0 {
					first = year
				}
			}
		}
		if rows.Has(strconv.Itoa(Last)) && first <= 2016 {
			name := key
			if key != "SP" {
				name = "sp-3550308" + strings.Repeat("0", max(0, 2-len(key))) + key
			}
			result.Set(name, rows)
		}
	}
	return result, nil
}

func years(values map[int][]float64) []int {
	var result []int
	for year, v := range values {
		if len(v) >= minimum {
			result = append(result, year)
		}
	}
	slices.Sort(result)
	return result
}
