package housing

import (
	"archive/zip"
	"bufio"
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

var capitals = map[string]string{"31": "Belo Horizonte", "35": "São Paulo"}

type household struct {
	area    string
	income  int
	known   bool
	weights []float64
}

func readPNAD(path string, replicates bool) ([]household, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer archive.Close()
	data, err := archive.Open("PNADC_2025_visita1.txt")
	if err != nil {
		return nil, err
	}
	defer data.Close()
	return renterHouseholds(data, replicates)
}

// renterHouseholds reads the fixed-width annual first visit (dictionary of
// 2026-09-23), keeping one reference person per rented home in the two capitals.
func renterHouseholds(data io.Reader, replicates bool) ([]household, error) {
	var out []household
	lines := bufio.NewScanner(data)
	lines.Buffer(make([]byte, 1<<16), 1<<16)
	for lines.Scan() {
		line := lines.Bytes()
		if len(line) < 491 {
			continue
		}
		area, ok := capitals[string(line[7:9])]
		if !ok || string(line[91:93]) != "01" || line[490] != '3' {
			continue
		}
		if string(line[:4]) != "2025" || len(line) != 3699 {
			return nil, errors.New("review survey layout")
		}
		h := household{area: area}
		if text := bytes.TrimSpace(line[665:673]); len(text) > 0 {
			var err error
			if h.income, err = strconv.Atoi(string(text)); err != nil {
				return nil, err
			}
			h.known = true
		}
		offsets := []int{57}
		if replicates {
			for at := 699; at < 3699; at += 15 {
				offsets = append(offsets, at)
			}
		}
		for _, at := range offsets {
			weight, err := stats.Float(string(line[at : at+15]))
			if err != nil {
				return nil, err
			}
			h.weights = append(h.weights, weight)
		}
		out = append(out, h)
	}
	return out, lines.Err()
}

type band struct{ low, high, weight float64 }

// renterBands reads the renter-occupied row of HINC-01. Incomes come in bands.
func renterBands(path string) ([]band, error) {
	book, err := tabular.Open(path)
	if err != nil {
		return nil, err
	}
	defer book.Close()
	rows, err := book.Sheets[0].All()
	if err != nil {
		return nil, err
	}
	if len(rows) < 112 || rows[111].Cell(0) != "Renter occupied" || rows[7].Cell(42) != "$200,000 and over" {
		return nil, errors.New("review HINC-01 layout")
	}
	var out []band
	for i := range 41 {
		weight, ok := tabular.Number(rows[111].Cell(2 + i))
		if !ok {
			return nil, errors.New("review HINC-01 layout")
		}
		high := math.Inf(1)
		if i < 40 {
			high = float64((i+1)*5000) / 12
		}
		out = append(out, band{float64(i*5000) / 12, high, weight})
	}
	return out, nil
}

// sufficient bounds the share with at least the minimum income, without
// interpolating inside a band.
func sufficient(records []band, minimum float64) (low, high float64) {
	var total, atLow, atHigh float64
	for _, r := range records {
		total += r.weight
		if r.low >= minimum {
			atLow += r.weight
		}
		if r.high >= minimum {
			atHigh += r.weight
		}
	}
	return 100 * atLow / total, 100 * atHigh / total
}

func incomeFloor(records []band, fraction float64) (band, error) {
	var total, seen float64
	for _, r := range records {
		total += r.weight
	}
	ordered := slices.Clone(records)
	slices.SortFunc(ordered, func(a, b band) int {
		for _, pair := range [][2]float64{{b.low, a.low}, {b.high, a.high}, {b.weight, a.weight}} {
			if pair[0] != pair[1] {
				if pair[0] < pair[1] {
					return -1
				}
				return 1
			}
		}
		return 0
	})
	for _, r := range ordered {
		seen += r.weight
		if seen >= total*fraction {
			return r, nil
		}
	}
	return band{}, errors.New("no household income data")
}

func access(db *sql.Tx, folder string) error {
	households, err := readPNAD(filepath.Join(folder, "pnad25.zip"), false)
	if err != nil {
		return err
	}
	samples := map[string][]band{}
	missing := map[string]int{}
	for _, h := range households {
		if !h.known {
			missing[h.area]++
			continue
		}
		samples[h.area] = append(samples[h.area], band{float64(h.income), float64(h.income), h.weights[0]})
	}
	if samples["US"], err = renterBands(filepath.Join(folder, "hinc.xlsx")); err != nil {
		return err
	}
	for _, area := range []string{"US", "São Paulo", "Belo Horizonte"} {
		records := samples[area]
		if area != "US" && len(records) < 100 {
			return errors.New("insufficient sample for " + area)
		}
		currency, sampled, absent := "BRL", any(len(records)), any(missing[area])
		if area == "US" {
			currency, sampled, absent = "USD", nil, nil
		}
		type scenario struct{ cut, rate, price, cost float64 }
		rows, err := db.Query(`SELECT price_cut_pct,annual_rate_pct,price,principal_interest
			FROM interventions WHERE area=? AND year=2025`, area)
		if err != nil {
			return err
		}
		var found []scenario
		for rows.Next() {
			var s scenario
			if err := rows.Scan(&s.cut, &s.rate, &s.price, &s.cost); err != nil {
				return err
			}
			found = append(found, s)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		var rates []float64
		for _, s := range found {
			low, high := sufficient(records, s.cost/0.30)
			if _, err := db.Exec("INSERT INTO renter_access VALUES(?,?,?,?,?,?,?,?,?,?)",
				area, currency, s.cut, s.rate, s.price, s.cost/0.30, low, high, sampled, absent); err != nil {
				return err
			}
			if !slices.Contains(rates, s.rate) {
				rates = append(rates, s.rate)
			}
		}
		for _, rate := range rates {
			for _, share := range []float64{0.50, 0.80, 0.90} {
				floor, err := incomeFloor(records, share)
				if err != nil {
					return err
				}
				factor := 0.30 / (0.8 * monthlyFactor(rate, currency))
				if _, err := db.Exec("INSERT INTO access_target VALUES(?,?,?,?,?,?)",
					area, currency, rate, 100*share, floor.low*factor, floor.high*factor); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// Replicates re-runs fixed-price illustrations with all 200 replicate weights.
// The spread is descriptive, not a design-based confidence interval.
func Replicates(path string, out io.Writer) error {
	households, err := readPNAD(path, true)
	if err != nil {
		return err
	}
	for _, c := range []struct {
		area      string
		reference float64
	}{{"Belo Horizonte", 639976.671}, {"São Paulo", 713817.745}} {
		var group []household
		for _, h := range households {
			if h.area == c.area && h.known {
				group = append(group, h)
			}
		}
		if len(group) == 0 {
			return errors.New("no renter households for " + c.area)
		}
		for _, s := range [][2]float64{{c.reference, 10.78}, {250000, 10.78}, {250000, 5}, {200000, 5}} {
			threshold := s[0] * 0.8 * monthlyFactor(s[1], "BRL") / 0.3
			total := make([]float64, len(group[0].weights))
			pass := make([]float64, len(total))
			for _, h := range group {
				for i, w := range h.weights {
					total[i] += w
					if float64(h.income) >= threshold {
						pass[i] += w
					}
				}
			}
			shares := make([]float64, len(total))
			for i := range total {
				shares[i] = 100 * pass[i] / total[i]
			}
			spread := stats.Quantiles(shares[1:], 20, false)
			fmt.Fprintf(out, "%s price=%.0f rate=%v income=%.0f share=%.2f replicates=%.1f-%.1f\n",
				c.area, s[0], s[1], threshold, shares[0], spread[0], spread[len(spread)-1])
		}
	}
	return nil
}
