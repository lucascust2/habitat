package globe

import (
	"fmt"
	"iter"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

const usFirstYear = 2000

type spot struct{ lon, lat float64 }

type house struct {
	sqft        float64
	built       int
	first, last int
}

func records(directory, name string, required ...string) iter.Seq2[map[string]string, error] {
	return func(yield func(map[string]string, error) bool) {
		f, err := file(filepath.Join(directory, name))()
		if err != nil {
			yield(nil, err)
			return
		}
		defer f.Close()
		first := true
		for row, err := range tabular.Records(f, ',') {
			if err == nil && first {
				first = false
				for _, key := range required {
					if _, ok := row[key]; !ok {
						err = fmt.Errorf("%s: missing column %s", name, key)
					}
				}
			}
			if !yield(row, err) || err != nil {
				return
			}
		}
	}
}

func coordinates(directory, name, key, x, y string, points map[string]spot) error {
	for r, err := range records(directory, name, key, x, y) {
		if err != nil {
			return err
		}
		if lon, lat := stats.Amount(r[x]), stats.Amount(r[y]); lon != 0 && lat != 0 {
			points[r[key]] = spot{lon, lat}
		}
	}
	return nil
}

func isoDate(text string) (int, int) {
	year, month, err := isoMonth(text)
	if err != nil {
		return 0, 0
	}
	return year, month
}

type sale struct {
	id          string
	year, month int
	price, sqft float64
	at          spot
}

// emit drops repeated records of one deed before yielding it.
func emit(seen map[sale]bool, s sale, yield func(Transfer, error) bool) bool {
	if s.year < usFirstYear || seen[s] {
		return true
	}
	seen[s] = true
	return yield(Transfer{Year: s.year, Month: s.month, Price: s.price, Area: s.sqft, Lon: s.at.lon, Lat: s.at.lat}, nil)
}

func chicagoTransfers(directory string) iter.Seq2[Transfer, error] {
	return func(yield func(Transfer, error) bool) {
		points := map[string]spot{}
		if err := coordinates(directory, "chi-points.csv", "pin", "lon", "lat", points); err != nil {
			yield(Transfer{}, err)
			return
		}
		homes := map[string][]house{}
		for r, err := range records(directory, "chi-homes.csv", "pin", "class", "char_apts", "char_bldg_sf", "first", "last") {
			if err != nil {
				yield(Transfer{}, err)
				return
			}
			// Class 211 covers two to six flats.
			if r["class"] == "211" && r["char_apts"] != "Two" {
				continue
			}
			homes[r["pin"]] = append(homes[r["pin"]], house{stats.Amount(r["char_bldg_sf"]), int(stats.Amount(r["char_yrblt"])),
				int(stats.Amount(r["first"])), int(stats.Amount(r["last"]))})
		}
		seen := map[sale]bool{}
		for r, err := range records(directory, "chi-sales.csv", "pin", "sale_date", "sale_price", "sale_type") {
			if err != nil {
				yield(Transfer{}, err)
				return
			}
			year, month := isoDate(r["sale_date"])
			if r["sale_type"] == "LAND" {
				continue
			}
			i := slices.IndexFunc(homes[r["pin"]], func(h house) bool { return h.first <= year && year <= h.last })
			if i < 0 {
				continue
			}
			h, at := homes[r["pin"]][i], points[r["pin"]]
			if h.built > year || at == (spot{}) {
				continue
			}
			if !emit(seen, sale{r["pin"], year, month, stats.Amount(r["sale_price"]), h.sqft, at}, yield) {
				return
			}
		}
	}
}

func philadelphiaTransfers(directory string) iter.Seq2[Transfer, error] {
	return func(yield func(Transfer, error) bool) {
		seen := map[sale]bool{}
		for r, err := range records(directory, "phl-sales.csv", "date", "price", "sqft", "built", "x", "y") {
			if err != nil {
				yield(Transfer{}, err)
				return
			}
			year, month := isoDate(r["date"])
			if int(stats.Amount(r["built"])) > year {
				continue
			}
			at := spot{stats.Amount(r["x"]), stats.Amount(r["y"])}
			if !emit(seen, sale{"", year, month, stats.Amount(r["price"]), stats.Amount(r["sqft"]), at}, yield) {
				return
			}
		}
	}
}

func washingtonTransfers(directory string) iter.Seq2[Transfer, error] {
	return func(yield func(Transfer, error) bool) {
		points := map[string]spot{}
		if err := coordinates(directory, "dc-points.csv", "SSL", "x", "y", points); err != nil {
			yield(Transfer{}, err)
			return
		}
		homes := map[string]house{}
		buildings := map[string]int{}
		for r, err := range records(directory, "dc-homes.csv", "SSL", "GBA", "AYB") {
			if err != nil {
				yield(Transfer{}, err)
				return
			}
			buildings[r["SSL"]]++
			homes[r["SSL"]] = house{sqft: stats.Amount(r["GBA"]), built: int(stats.Amount(r["AYB"]))}
		}
		// A deed covering several lots repeats its total price on each one.
		type deed struct {
			date  string
			price float64
		}
		lots := map[deed]map[string]bool{}
		var sales []map[string]string
		for r, err := range records(directory, "dc-sales.csv", "SSL", "SALE_DATE", "SALE_PRICE") {
			if err != nil {
				yield(Transfer{}, err)
				return
			}
			k := deed{r["SALE_DATE"], stats.Amount(r["SALE_PRICE"])}
			if lots[k] == nil {
				lots[k] = map[string]bool{}
			}
			lots[k][r["SSL"]] = true
			sales = append(sales, r)
		}
		seen := map[sale]bool{}
		for _, r := range sales {
			ssl, price := r["SSL"], stats.Amount(r["SALE_PRICE"])
			date := time.UnixMilli(int64(stats.Amount(r["SALE_DATE"]))).UTC()
			h, ok := homes[ssl]
			at := points[ssl]
			if !ok || buildings[ssl] != 1 || at == (spot{}) || h.built > date.Year() || len(lots[deed{r["SALE_DATE"], price}]) > 1 {
				continue
			}
			if !emit(seen, sale{ssl, date.Year(), int(date.Month()), price, h.sqft, at}, yield) {
				return
			}
		}
	}
}

func milwaukeeDate(text string) (int, int) {
	if parts := strings.Split(text, "/"); len(parts) == 3 {
		return int(stats.Amount(parts[2])), int(stats.Amount(parts[0]))
	}
	return isoDate(text)
}

func milwaukeeTransfers(directory string) iter.Seq2[Transfer, error] {
	return func(yield func(Transfer, error) bool) {
		points := map[string]spot{}
		if err := coordinates(directory, "mke-points.csv", "TAXKEY", "x", "y", points); err != nil {
			yield(Transfer{}, err)
			return
		}
		names := []string{"2002-2018"}
		for year := 2019; year <= lastYear; year++ {
			names = append(names, strconv.Itoa(year))
		}
		seen := map[sale]bool{}
		for _, name := range names {
			for r, err := range records(directory, "mke-"+name+".csv", "PropType", "Units", "Sale_date", "Sale_price") {
				if err != nil {
					yield(Transfer{}, err)
					return
				}
				// Older files use different column spellings.
				taxkey := r["taxkey"] + r["Taxkey"]
				sqft := stats.Amount(r["FinishedSqft"] + r["Fin_sqft"])
				year, month := milwaukeeDate(r["Sale_date"])
				if year > lastYear {
					continue
				}
				units := stats.Amount(r["Units"])
				if r["PropType"] != "Residential" || units < 1 || units > 2 || r["SoldasVacantFlag"] == "1" ||
					int(stats.Amount(r["Year_Built"])) > year {
					continue
				}
				at := points[fmt.Sprintf("%010s", taxkey)]
				if at == (spot{}) {
					continue
				}
				price := math.Round(stats.Amount(strings.ReplaceAll(strings.TrimPrefix(r["Sale_price"], "$"), ",", "")))
				if !emit(seen, sale{taxkey, year, month, price, sqft, at}, yield) {
					return
				}
			}
		}
	}
}
