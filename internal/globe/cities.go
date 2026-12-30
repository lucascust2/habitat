package globe

import (
	"errors"
	"fmt"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lucascust2/real-estate-speculation/internal/geo"
	"github.com/lucascust2/real-estate-speculation/internal/store"
)

const EligibleYears = 10

type Value string

const (
	Declared  Value = "declared"
	Appraisal Value = "appraisal"
	TaxBase   Value = "taxBase"
)

type Transfer struct {
	Neighborhood string
	Year, Month  int
	Price, Area  float64
	Lon, Lat     float64
}

// Boundaries names the official neighborhood file of a city that locates sales by coordinates.
type Boundaries struct {
	File, ID, Name string
	Count          int
}

type City struct {
	ID, UF, Code string
	Boundaries   *Boundaries
	Value        Value
	Aliases      map[string]string
	Transfers    func(directory string) iter.Seq2[Transfer, error]
}

var Cities = []City{
	{ID: "rio", UF: "RJ", Code: "3304557", Value: Declared, Aliases: rioAliases, Transfers: rioTransfers},
	{ID: "bh", UF: "MG", Code: "3106200", Value: Declared, Transfers: beloTransfers},
	{ID: "recife", UF: "PE", Code: "2611606", Value: Appraisal, Transfers: recifeTransfers},
	{ID: "porto-alegre", UF: "RS", Code: "4314902", Value: TaxBase, Transfers: portoTransfers},
	{ID: "fortaleza", UF: "CE", Code: "2304400", Value: TaxBase, Transfers: fortalezaTransfers},
	{ID: "chicago", Value: Declared, Transfers: chicagoTransfers,
		Boundaries: &Boundaries{"chi-areas.geojson", "area_numbe", "community", 77}},
	{ID: "philadelphia", Value: Declared, Transfers: philadelphiaTransfers,
		Boundaries: &Boundaries{"phl-areas.geojson", "abbrev", "dist_name", 18}},
	{ID: "washington", Value: Declared, Transfers: washingtonTransfers,
		Boundaries: &Boundaries{"dc-areas.geojson", "NAME", "NBH_NAMES", 46}},
	{ID: "milwaukee", Value: Declared, Transfers: milwaukeeTransfers,
		Boundaries: &Boundaries{"mke-areas.geojson", "NEIGHBORHD", "NEIGHBORHD", 190}},
}

var accents = strings.NewReplacer("Á", "A", "À", "A", "Â", "A", "Ã", "A", "Ä", "A", "É", "E", "Ê", "E", "È", "E",
	"Í", "I", "Ì", "I", "Ó", "O", "Ô", "O", "Õ", "O", "Ö", "O", "Ú", "U", "Ü", "U", "Ç", "C", "Ñ", "N",
	"-", " ", ".", " ", "'", " ", "’", " ", "(", " ", ")", " ")

func PlaceKey(name string) string {
	return strings.Join(strings.Fields(accents.Replace(strings.ToUpper(name))), " ")
}

func (t Transfer) rate() (float64, bool) {
	if t.Month < 1 || t.Month > 8 || t.Price <= 10000 || t.Area < 20 || t.Area > 400 {
		return 0, false
	}
	rate := t.Price / t.Area
	return rate, rate >= 500 && rate <= 100000
}

type cell struct {
	id   string
	year int
}

// cheapSales counts, per neighborhood year, the sales under the price floor.
type cheapSales map[cell]int

func (c cheapSales) withhold(areas *Areas) (withheld int) {
	for at, n := range c {
		sales := areas.Groups[at.id][at.year]
		if len(sales) >= MinRecords && float64(n) > MaxBelowFloor*float64(n+len(sales)) {
			delete(areas.Groups[at.id], at.year)
			withheld++
		}
	}
	return withheld
}

// MaxBelowFloor withholds a neighborhood year whose median the New York price
// floor would distort by cutting off its cheap sales.
const MaxBelowFloor = 0.10

func (t Transfer) houseRate() (rate float64, ok, cheap bool) {
	if t.Month < 1 || t.Month > 8 || t.Area < 500 || t.Area > 8000 || t.Price < 10000 {
		return 0, false, false
	}
	if PlausibleHome(t.Area, t.Price) {
		return t.Price / t.Area, true, false
	}
	return 0, false, t.Price/t.Area < 40
}

func Eligible(years []int) bool {
	return len(years) > 1 && slices.Max(years)-slices.Min(years) >= EligibleYears
}

func title(name string) string {
	if name != strings.ToUpper(name) {
		return name
	}
	words := strings.Fields(strings.ToLower(name))
	for i, word := range words {
		if word == "ohare" {
			words[i] = "O'Hare"
			continue
		}
		parts := strings.Split(word, "-")
		for j, part := range parts {
			if part != "" {
				parts[j] = strings.ToUpper(part[:1]) + part[1:]
			}
		}
		words[i] = strings.Join(parts, "-")
	}
	return strings.Join(words, " ")
}

func (b Builder) polygons(directory string, city City) (*Areas, error) {
	spec := city.Boundaries
	features, err := ReadFeatures(filepath.Join(directory, spec.File), nil)
	if err != nil {
		return nil, err
	}
	rows := make([]Area, len(features))
	for i, f := range features {
		id := strings.ReplaceAll(PlaceKey(f.Text(spec.ID)), " ", "-")
		rows[i] = Area{city.ID + "-" + id, title(f.Text(spec.Name)), f.Shape}
	}
	return NewLooseAreas(rows, spec.Count)
}

func (b Builder) boundaries(directory string, city City) (*Areas, map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(directory, "bairros_"+city.UF+".zip"))
	if err != nil {
		return nil, nil, err
	}
	shapes, _, records, err := Shapefile(data, false)
	if err != nil {
		return nil, nil, err
	}
	var rows []Area
	ids := map[string]string{}
	for i, r := range records {
		if r["CD_MUN"] != city.Code {
			continue
		}
		id := city.ID + "-" + r["CD_BAIRRO"]
		rows = append(rows, Area{id, r["NM_BAIRRO"], geo.FromShapefile(shapes[i].Rings)})
		ids[PlaceKey(r["NM_BAIRRO"])] = id
	}
	areas, err := NewAreas(rows, len(ids))
	return areas, ids, err
}

func (b Builder) neighborhoods(directory string, city City, cpi map[int]float64) error {
	var areas *Areas
	var ids map[string]string
	var err error
	us := city.Boundaries != nil
	if us {
		areas, err = b.polygons(directory, city)
	} else {
		areas, ids, err = b.boundaries(directory, city)
	}
	if err != nil {
		return err
	}
	read, kept := 0, 0
	missing := map[string]int{}
	below := cheapSales{}
	for t, err := range city.Transfers(directory) {
		if err != nil {
			return err
		}
		var rate float64
		var ok, cheap bool
		if us {
			rate, ok, cheap = t.houseRate()
		} else {
			rate, ok = t.rate()
		}
		if !ok && !cheap {
			continue
		}
		var id string
		if us {
			id = areas.Locate(t.Lon, t.Lat)
			if cheap {
				below[cell{id, t.Year}]++
				continue
			}
			read++
			if id == "" {
				missing["outside one boundary"]++
				continue
			}
		} else {
			read++
			name := PlaceKey(t.Neighborhood)
			if alias, ok := city.Aliases[name]; ok {
				name = alias
			}
			if id, ok = ids[name]; !ok {
				missing[name]++
				continue
			}
		}
		then, ok := cpi[t.Year*100+t.Month]
		if !ok {
			return fmt.Errorf("no price index for %d-%02d", t.Year, t.Month)
		}
		areas.Add(id, t.Year, Sale{rate * cpi[store.BaseMonth] / then, t.Area})
		kept++
	}
	if us {
		fmt.Println(city.ID, "neighborhood-years withheld by the price floor", below.withhold(areas))
	}
	names := slices.SortedFunc(maps.Keys(missing), func(a, b string) int { return missing[b] - missing[a] })
	fmt.Println(city.ID, "eligible records", read, "matched to a neighborhood", kept, "unmatched names", len(names))
	for _, name := range names[:min(8, len(names))] {
		fmt.Println("  unmatched", name, missing[name])
	}
	eligible := 0
	all := map[int]bool{}
	for _, groups := range areas.Groups {
		var years []int
		for year, sales := range groups {
			if len(sales) >= MinRecords {
				years, all[year] = append(years, year), true
			}
		}
		if Eligible(years) {
			eligible++
		}
	}
	years := slices.Sorted(maps.Keys(all))
	if len(years) == 0 {
		return errors.New("no publishable years for " + city.ID)
	}
	fmt.Println(city.ID, "years", years[0], years[len(years)-1], "eligible neighborhoods", eligible)
	if eligible == 0 {
		fmt.Println(city.ID, "has no ten-year history and is not published")
		return nil
	}
	low, high := 40.0, 90.0
	if us {
		low, high = 1200, 2500
	}
	return areas.Write(filepath.Join(b.Dest, city.ID+".json"), low, high)
}

func (b Builder) Neighborhoods(directory string) error {
	if err := b.external(directory); err != nil {
		return err
	}
	br, err := store.CPI(b.Root, "br")
	if err != nil {
		return err
	}
	us, err := store.CPI(b.Root, "us")
	if err != nil {
		return err
	}
	for _, city := range Cities {
		cpi := br
		if city.Boundaries != nil {
			cpi = us
		}
		if err := b.neighborhoods(directory, city, cpi); err != nil {
			return fmt.Errorf("%s: %w", city.ID, err)
		}
	}
	return nil
}
