package city

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/lucascust2/real-estate-speculation/internal/globe"
	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/source"
)

const spStudy = "https://raw.githubusercontent.com/gtvsantos/mapa-imoveis-sp/7d606908aa1dc449659ee9f23244bf9835f3d34c/"

func Sources() []source.Entry {
	var list []source.Entry
	add := func(name, address string) { list = append(list, source.Entry{Name: name, URL: address}) }
	for _, name := range []string{"meta", "serie_apto"} {
		add(name+".json", spStudy+"flips/"+name+".json")
	}
	for _, code := range []string{"CUURS12ASEHA", "WPUIP231100", "SMU36935610500000003"} {
		for _, start := range []int{2010, 2020} {
			add(fmt.Sprintf("%s%d.json", code, start), fmt.Sprintf("https://api.bls.gov/publicAPI/v2/timeseries/data/%s?startyear=%d&endyear=%d", code, start, start+9))
		}
	}
	var units []string
	for y := 2010; y <= Last; y++ {
		units = append(units, "comp"+strconv.Itoa(y))
	}
	add("units.csv", source.SocrataURL("kyz5-72x5", "select", "nta2010,"+strings.Join(units, ","), "order", "nta2010", "limit", "500"))
	for year := 2016; year <= Last; year++ {
		dataset := "w2pb-icbu"
		if year == Last {
			dataset = "usep-8jbt"
		}
		add(fmt.Sprintf("sales%d.csv", year), source.SocrataURL(dataset,
			"select", "borough,block,lot,building_class_category,year_built,gross_square_feet,land_square_feet,sale_date,sale_price",
			"where", fmt.Sprintf("sale_date >= '%d-01-01' and sale_date < '%d-01-01' and sale_price>=10000", year, year+1),
			"order", "sale_date,borough,block,lot,sale_price", "limit", "120000"))
	}
	for _, code := range globe.BoroughCodes[1:] {
		add("lots"+code+".csv", source.SocrataURL("64uk-42ks", "select", "block,lot,yearbuilt,bldgarea,latitude,longitude",
			"where", "borough='"+code+"' and (bldgclass like 'A%' or bldgclass like 'B%') and numbldgs=1 and unitsres=unitstotal and bldgarea between 800 and 5000 and yearbuilt between 1750 and 2026",
			"order", "block,lot", "limit", "300000"))
	}
	add("population2010.json", "https://apisidra.ibge.gov.br/values/t/200/n6/3550308/v/93/p/2010")
	add("population.json", "https://apisidra.ibge.gov.br/values/t/4709/n6/3550308/v/93/p/all")
	for _, census := range [][2]int{{2010, 1310}, {2022, 4711}} {
		add(fmt.Sprintf("vacancy%d.json", census[0]), fmt.Sprintf("https://apisidra.ibge.gov.br/values/t/%d/n6/3550308/v/617/p/%d/c3/all", census[1], census[0]))
	}
	for _, year := range []int{2010, 2020} {
		add(fmt.Sprintf("dec%d.zip", year), fmt.Sprintf("https://www2.census.gov/programs-surveys/decennial/%d/data/01-Redistricting_File--PL_94-171/New_York/ny%d.pl.zip", year, year))
	}
	add("str.csv", source.SocrataURL("abkk-hidd", "select", "registration_status,count(distinct certificate_id),count(distinct listing_url)", "group", "registration_status"))
	// Keep the corporate lookup private. No addresses or natural-person searches.
	for _, year := range []int{2015, 2016, 2024, 2025, 2026} {
		ids := fmt.Sprintf("document_id >= '%d0101' and document_id < '%d0901'", year, year)
		add(fmt.Sprintf("deeds%d.csv", year), source.SocrataURL("bnx9-e6tj", "select", "document_id",
			"where", ids+" and doc_type='DEED' and document_amt>=10000", "limit", "100000", "order", "document_id"))
		add(fmt.Sprintf("legal%d.csv", year), source.SocrataURL("8h5j-fqxa", "select", "document_id,property_type",
			"where", ids+" and property_type in ('D1','D2','RG','SC')", "limit", "400000", "order", "document_id,property_type"))
		predicate := ids + " and party_type='2' and (upper(name) like '% LLC' or upper(name) like '% L.L.C.' or upper(name) like '% L.L.C')"
		add(fmt.Sprintf("llc%d.csv", year), source.SocrataURL("636b-3b5g", "select", "distinct document_id", "where", predicate, "limit", "250000", "order", "document_id"))
		if year == 2016 || year == 2026 {
			add(fmt.Sprintf("corporate%d.csv", year), source.SocrataURL("636b-3b5g", "select", "document_id,upper(name) as entity", "where", predicate, "limit", "250000", "order", "document_id,entity"))
		}
	}
	return list
}

func blsData(response *jsonfmt.Dict) ([]any, error) {
	if results, ok := response.Get("Results").(*jsonfmt.Dict); ok {
		if series, ok := results.Get("series").([]any); ok && len(series) > 0 {
			if first, ok := series[0].(*jsonfmt.Dict); ok {
				if data, ok := first.Get("data").([]any); ok && len(data) > 0 {
					return data, nil
				}
			}
		}
	}
	return nil, errors.New("response without observations")
}

// normalizeBLS drops the elapsed server time so that the pinned checksum is stable.
func normalizeBLS(path, name string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	value, err := jsonfmt.Unmarshal(raw)
	if err != nil {
		return err
	}
	response, ok := value.(*jsonfmt.Dict)
	if !ok {
		return errors.New("unexpected response: " + name)
	}
	if _, err := blsData(response); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	response.Delete("responseTime")
	format := jsonfmt.Default
	format.SortKeys = true
	data, err := jsonfmt.Marshal(response, format)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func Acquire(root, directory string) error {
	if source.Within(directory, root) {
		return errors.New("use an external private directory")
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	fetch := func(e source.Entry) ([]any, error) {
		path := filepath.Join(directory, e.Name)
		if err := source.Ensure(e.URL, path); err != nil {
			return nil, err
		}
		if strings.HasPrefix(e.URL, "https://api.bls.gov") {
			if err := normalizeBLS(path, e.Name); err != nil {
				return nil, err
			}
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		fmt.Println(e.Name, len(data))
		return []any{e.Name, hex.EncodeToString(sum[:]), e.URL}, nil
	}
	list := Sources()
	rows := make([]any, len(list))
	failures := make([]error, len(list))
	var group sync.WaitGroup
	slots := make(chan struct{}, 3)
	for i, e := range list {
		slots <- struct{}{}
		group.Go(func() {
			rows[i], failures[i] = fetch(e)
			<-slots
		})
	}
	group.Wait()
	if err := errors.Join(failures...); err != nil {
		return err
	}
	format := jsonfmt.Default
	format.Item, format.Indent = ",", 2
	data, err := jsonfmt.Marshal(rows, format)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(directory, "inventory.json"), data, 0o644)
}
