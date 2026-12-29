package city

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/store"
)

func blsAugust(directory, name string) (map[int]float64, error) {
	values := map[int]float64{}
	for _, start := range []int{2010, 2020} {
		response, err := object(directory, fmt.Sprintf("%s%d.json", name, start))
		if err != nil {
			return nil, err
		}
		data, err := blsData(response)
		if err != nil {
			return nil, err
		}
		series := response.Get("Results").(*jsonfmt.Dict).Get("series").([]any)[0].(*jsonfmt.Dict)
		if series.Get("seriesID") != name {
			return nil, errors.New("unexpected series in " + name)
		}
		for _, item := range data {
			row, ok := item.(*jsonfmt.Dict)
			if !ok || row.Get("period") != "M08" {
				continue
			}
			year, err := strconv.Atoi(fmt.Sprint(row.Get("year")))
			if err != nil {
				return nil, err
			}
			if values[year*100+8], err = stats.Float(fmt.Sprint(row.Get("value"))); err != nil {
				return nil, err
			}
		}
	}
	return values, nil
}

func comparisons(root, directory, code string, result *jsonfmt.Dict) error {
	db, err := store.Open(filepath.Join(root, "research", "housing.sqlite"), true)
	if err != nil {
		return err
	}
	defer db.Close()
	lower := strings.ToLower(code)
	index, err := store.CPI(root, lower)
	if err != nil {
		return err
	}
	rates, err := store.Series(db, lower+"_rate", code)
	if err != nil {
		return err
	}
	result.Set("rates", []any{rates[201608], rates[202608]})
	for _, item := range []struct {
		key, measure, series string
		start, end           int
	}{
		{"rent", "asking_rent", "CUURS12ASEHA", 201608, 202608},
		{"construction", "construction", "WPUIP231100", 201608, 202608},
		{"earnings", "br_pay", "SMU36935610500000003", 201608, 202608},
	} {
		var values map[int]float64
		if code == "BR" {
			if item.key == "earnings" {
				item.start, item.end = 201512, 202512
			}
			values, err = store.Series(db, item.measure, "São Paulo")
		} else {
			values, err = blsAugust(directory, item.series)
		}
		if err != nil {
			return err
		}
		for _, ym := range []int{item.start, item.end} {
			if values[ym] == 0 || index[ym] == 0 {
				return fmt.Errorf("no %s observation for %d", item.key, ym)
			}
		}
		change := 100 * (values[item.end]/values[item.start]*index[item.start]/index[item.end] - 1)
		result.Set(item.key, []any{item.start / 100, item.end / 100, stats.Round(change, 2)})
	}
	return nil
}

func nyCensus(directory string, year int) (vacancy []int, population int, err error) {
	// PL 94-171 H1 is the final three columns of segment 02.
	delimiter := "|"
	if year == 2010 {
		delimiter = ","
	}
	archive, err := zip.OpenReader(filepath.Join(directory, fmt.Sprintf("dec%d.zip", year)))
	if err != nil {
		return nil, 0, err
	}
	defer archive.Close()
	find := func(name string, match func([]byte) bool) ([]byte, error) {
		f, err := archive.Open(name)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 1<<20), 1<<20)
		for scanner.Scan() {
			if match(scanner.Bytes()) {
				return bytes.TrimRight(scanner.Bytes(), "\r"), nil
			}
		}
		return nil, errors.Join(errors.New("record not found in "+name), scanner.Err())
	}
	geography, err := find(fmt.Sprintf("nygeo%d.pl", year), func(line []byte) bool {
		if year == 2010 {
			return bytes.HasPrefix(line, []byte("PLST  NY160")) && len(line) > 50 && string(line[45:50]) == "51000"
		}
		return bytes.Contains(line, []byte("|1600000US3651000|"))
	})
	if err != nil {
		return nil, 0, err
	}
	var key string
	if year == 2010 {
		key = string(geography[18:25])
	} else {
		key = strings.Split(string(geography), delimiter)[7]
	}
	record := func(segment int) ([]string, error) {
		line, err := find(fmt.Sprintf("ny%05d%d.pl", segment, year), func(line []byte) bool {
			fields := bytes.SplitN(line, []byte(delimiter), 6)
			return len(fields) > 4 && string(fields[4]) == key
		})
		return strings.Split(string(line), delimiter), err
	}
	first, err := record(1)
	if err != nil {
		return nil, 0, err
	}
	if population, err = strconv.Atoi(first[5]); err != nil {
		return nil, 0, err
	}
	second, err := record(2)
	if err != nil {
		return nil, 0, err
	}
	var housing [3]int
	for i, text := range second[len(second)-3:] {
		if housing[i], err = strconv.Atoi(strings.TrimSpace(text)); err != nil {
			return nil, 0, err
		}
	}
	if housing[0] != housing[1]+housing[2] {
		return nil, 0, errors.New("census housing totals differ")
	}
	return []int{housing[2], housing[0]}, population, nil
}

func sidra(directory, name string) ([]*jsonfmt.Dict, error) {
	value, err := jsonfmt.ReadFile(filepath.Join(directory, name))
	if err != nil {
		return nil, err
	}
	list, ok := value.([]any)
	if !ok || len(list) < 2 {
		return nil, errors.New("unexpected " + name)
	}
	var rows []*jsonfmt.Dict
	for _, item := range list[1:] {
		row, ok := item.(*jsonfmt.Dict)
		if !ok {
			return nil, errors.New("unexpected " + name)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func indexEvidence(directory string, br, us, apartments *jsonfmt.Dict) error {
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
		"CREATE TABLE IF NOT EXISTS indicators(country TEXT, metric TEXT, data TEXT, PRIMARY KEY(country,metric))",
		"CREATE TABLE IF NOT EXISTS apartments(area TEXT, segment TEXT, year INTEGER, median REAL, sales INTEGER, PRIMARY KEY(area,segment,year))",
		"DELETE FROM indicators",
		"DELETE FROM apartments",
	} {
		if _, err := tx.Exec(statement); err != nil {
			return err
		}
	}
	countries := []struct {
		code string
		info *jsonfmt.Dict
	}{{"BR", br}, {"US", us}}
	for _, c := range countries {
		for _, metric := range c.info.Keys() {
			data, err := jsonfmt.Marshal(c.info.Get(metric), jsonfmt.Default)
			if err != nil {
				return err
			}
			if _, err := tx.Exec("INSERT INTO indicators VALUES(?,?,?)", c.code, metric, string(data)); err != nil {
				return err
			}
		}
	}
	if err := insertApartments(tx, apartments); err != nil {
		return err
	}
	for _, c := range countries {
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM profiles JOIN bounds USING(id) WHERE country=?", c.code).Scan(&n); err != nil {
			return err
		}
		if n != c.info.Get("profiles") {
			return errors.New("incomplete spatial index for " + c.code)
		}
	}
	return tx.Commit()
}

func insertApartments(tx *sql.Tx, apartments *jsonfmt.Dict) error {
	for _, area := range apartments.Keys() {
		types := apartments.Get(area).(*jsonfmt.Dict)
		for _, segment := range types.Keys() {
			history := types.Get(segment).(*jsonfmt.Dict)
			for _, year := range history.Keys() {
				sample := history.Get(year).([]any)
				if _, err := tx.Exec("INSERT INTO apartments VALUES(?,?,?,?,?)", area, segment, year, jsonfmt.Float(sample[0]), sample[1].(json.Number).String()); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func ExportTiles(directory, dest string) (map[string]int, error) {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return nil, err
	}
	db, err := store.Open(filepath.Join(directory, "city.sqlite"), true)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT tile,data FROM profiles ORDER BY tile,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tiles := map[string][]string{}
	for rows.Next() {
		var tile, data string
		if err := rows.Scan(&tile, &data); err != nil {
			return nil, err
		}
		var fields []json.RawMessage
		var built int
		var annual []int
		if err := json.Unmarshal([]byte(data), &fields); err != nil || len(fields) != 7 {
			return nil, errors.New("bad profile in tile " + tile)
		}
		if err := errors.Join(json.Unmarshal(fields[3], &built), json.Unmarshal(fields[6], &annual)); err != nil {
			return nil, err
		}
		first := slices.IndexFunc(annual, func(v int) bool { return v != 0 })
		if first < 0 || annual[len(annual)-1] <= 0 {
			return nil, errors.New("profile without a current price in tile " + tile)
		}
		if start := Last + 1 - len(annual) + first; built > start || !Eligible(start, Last, built) {
			return nil, errors.New("ineligible profile in tile " + tile)
		}
		tiles[tile] = append(tiles[tile], data)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	manifest := map[string]int{}
	for _, tile := range slices.Sorted(maps.Keys(tiles)) {
		var blob bytes.Buffer
		writer, err := gzip.NewWriterLevel(&blob, 6)
		if err != nil {
			return nil, err
		}
		if _, err := writer.Write([]byte("[" + strings.Join(tiles[tile], ",") + "]")); err != nil {
			return nil, err
		}
		if err := writer.Close(); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dest, tile+".bin"), blob.Bytes(), 0o644); err != nil {
			return nil, err
		}
		manifest[tile] = len(tiles[tile])
	}
	return manifest, nil
}

func Publish(root, directory string) error {
	if err := Verify(root, directory); err != nil {
		return err
	}
	br, err := object(directory, "BR.json")
	if err != nil {
		return err
	}
	us, err := object(directory, "US.json")
	if err != nil {
		return err
	}
	if err := comparisons(root, directory, "BR", br); err != nil {
		return err
	}
	resales, err := Resales(directory)
	if err != nil {
		return err
	}
	br.Set("resales", resales)
	if err := comparisons(root, directory, "US", us); err != nil {
		return err
	}
	business, err := BusinessDeeds(directory)
	if err != nil {
		return err
	}
	us.Set("business", business)
	units, err := Read(directory, "units.csv", 500)
	if err != nil {
		return err
	}
	supply := jsonfmt.NewDict()
	for _, r := range units {
		total := 0
		for y := 2016; y < Last; y++ {
			n, err := stats.Float(r[fmt.Sprintf("comp%d", y)])
			if err != nil {
				return err
			}
			total += int(n)
		}
		supply.Set("ny-"+r["nta2010"], total)
	}
	us.Set("supply", supply)
	vacancy, population := jsonfmt.NewDict(), jsonfmt.NewDict()
	us.Set("vacancy", vacancy).Set("population", population)
	for _, year := range []int{2010, 2020} {
		v, p, err := nyCensus(directory, year)
		if err != nil {
			return err
		}
		vacancy.Set(strconv.Itoa(year), v)
		population.Set(strconv.Itoa(year), p)
	}
	residents := jsonfmt.NewDict()
	br.Set("population", residents)
	for _, name := range []string{"population2010.json", "population.json"} {
		rows, err := sidra(directory, name)
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			return errors.New("unexpected " + name)
		}
		n, err := strconv.Atoi(fmt.Sprint(rows[0].Get("V")))
		if err != nil {
			return err
		}
		residents.Set(fmt.Sprint(rows[0].Get("D3C")), n)
	}
	empty := jsonfmt.NewDict()
	br.Set("vacancy", empty)
	for _, census := range []struct {
		year  int
		field string
	}{{2010, "90766"}, {2022, "60002"}} {
		rows, err := sidra(directory, fmt.Sprintf("vacancy%d.json", census.year))
		if err != nil {
			return err
		}
		counts := map[string]int{}
		for _, r := range rows {
			if code := fmt.Sprint(r.Get("D4C")); code == census.field || code == "9697" {
				if counts[code], err = strconv.Atoi(fmt.Sprint(r.Get("V"))); err != nil {
					return err
				}
			}
		}
		empty.Set(strconv.Itoa(census.year), []any{counts[census.field], counts["9697"]})
	}
	apartments, ok := us.Get("apartments").(*jsonfmt.Dict)
	if !ok {
		return errors.New("study without apartments")
	}
	us.Delete("apartments")
	total := 0
	for _, info := range []*jsonfmt.Dict{br, us} {
		counts := info.Get("profiles").(*jsonfmt.Dict)
		profiles := 0
		for _, area := range counts.Keys() {
			profiles += int(jsonfmt.Float(counts.Get(area)))
		}
		total += profiles
		info.Set("profiles", profiles)
		land := info.Get("land").(*jsonfmt.Dict)
		info.Set("land", jsonfmt.NewDict("2016", land.Get("2016"), "2026", land.Get("2026")))
	}
	if err := indexEvidence(directory, br, us, apartments); err != nil {
		return err
	}
	data := filepath.Join(root, "app", "globe", "data")
	manifest, err := ExportTiles(directory, filepath.Join(root, "app", "globe", "public", "city"))
	if err != nil {
		return err
	}
	for _, n := range manifest {
		total -= n
	}
	if total != 0 {
		return errors.New("tiles and profiles differ")
	}
	for name, value := range map[string]any{"tiles": manifest, "evidence": jsonfmt.NewDict("BR", br, "US", us, "apartments", apartments)} {
		text, err := jsonfmt.Marshal(value, jsonfmt.Compact)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(data, name+".json"), append(text, '\n'), 0o644); err != nil {
			return err
		}
	}
	return nil
}
