package globe

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/lucascust2/real-estate-speculation/internal/source"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
	"github.com/lucascust2/real-estate-speculation/internal/store"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

func NYAreas(path string) (*Areas, error) {
	features, err := ReadFeatures(path, func(f Feature) bool { return f.Text("ntatype") == "0" })
	if err != nil {
		return nil, err
	}
	rows := make([]Area, len(features))
	for i, f := range features {
		rows[i] = Area{"ny-" + f.Text("nta2020"), f.Text("ntaname"), f.Shape}
	}
	return NewAreas(rows, 197)
}

func openData(directory, dataset, name string, limit int, params ...string) ([]map[string]string, error) {
	path := filepath.Join(directory, name)
	address := source.SocrataURL(dataset, append(params, "limit", strconv.Itoa(limit))...)
	if err := source.Ensure(address, path); err != nil {
		return nil, err
	}
	data, err := tabular.ReadRecords(path)
	if err != nil {
		return nil, err
	}
	if len(data) >= limit || len(data) == 0 {
		return nil, errors.New("empty or truncated: " + name)
	}
	return data, nil
}

// BoroughCodes is indexed by the numeric borough of the city's records.
var BoroughCodes = []string{"", "MN", "BX", "BK", "QN", "SI"}

type Block struct {
	Borough string
	Number  int
}

// NYBlocks maps each block, given its average coordinates, to a neighborhood.
func NYBlocks(rows []map[string]string, areas *Areas) (map[Block]string, error) {
	blocks := map[Block]string{}
	for _, r := range rows {
		if r["avg_longitude"] == "" || r["avg_latitude"] == "" || r["block"] == "" {
			continue
		}
		var x [3]float64
		for i, key := range []string{"avg_longitude", "avg_latitude", "block"} {
			var err error
			if x[i], err = stats.Float(r[key]); err != nil {
				return nil, err
			}
		}
		blocks[Block{r["borough"], int(x[2])}] = areas.Locate(x[0], x[1])
	}
	return blocks, nil
}

// PlausibleHome rejects sizes and prices that cannot be a one or two family sale.
func PlausibleHome(sqft, price float64) bool {
	return sqft >= 500 && sqft <= 8000 && price >= 10000 && price/sqft >= 40 && price/sqft <= 5000
}

func (b Builder) NewYork(directory string) error {
	if err := b.external(directory); err != nil {
		return err
	}
	points, err := openData(directory, "64uk-42ks", "ny-blocks.csv", 50000,
		"select", "borough,block,avg(latitude),avg(longitude)", "group", "borough,block")
	if err != nil {
		return err
	}
	areas, err := NYAreas(filepath.Join(directory, "nta.geojson"))
	if err != nil {
		return err
	}
	blocks, err := NYBlocks(points, areas)
	if err != nil {
		return err
	}
	cpi, err := store.CPI(b.Root, "us")
	if err != nil {
		return err
	}
	for year := 2016; year <= lastYear; year++ {
		dataset := "w2pb-icbu"
		if year == lastYear {
			dataset = "usep-8jbt"
		}
		rows, err := openData(directory, dataset, fmt.Sprintf("ny%d.csv", year), 60000,
			"select", "borough,block,neighborhood,gross_square_feet,sale_date,sale_price",
			"where", fmt.Sprintf("sale_date >= '%d-01-01' and sale_date < '%d-09-01' and (building_class_category like '01%%' or building_class_category like '02%%')", year, year))
		if err != nil {
			return err
		}
		count := 0
		for _, row := range rows {
			code := row["borough"]
			if n, err := strconv.Atoi(code); err == nil && n > 0 && n < len(BoroughCodes) {
				code = BoroughCodes[n]
			}
			area := blocks[Block{code, int(stats.Amount(row["block"]))}]
			sqft, price := stats.Amount(row["gross_square_feet"]), stats.Amount(row["sale_price"])
			if area == "" || !PlausibleHome(sqft, price) {
				continue
			}
			month, err := strconv.Atoi(row["sale_date"][5:7])
			if err != nil {
				return err
			}
			then, ok := cpi[year*100+month]
			if !ok {
				return fmt.Errorf("no price index for %d-%02d", year, month)
			}
			areas.Add(area, year, Sale{price / sqft * cpi[store.BaseMonth] / then, sqft})
			count++
		}
		fmt.Println(year, len(rows), count)
		if count < 5000 {
			return errors.New("check borough and class definitions")
		}
	}
	return areas.Write(filepath.Join(b.Dest, "ny.json"), 1200, 2500)
}
