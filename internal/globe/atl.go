package globe

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/store"
)

const (
	dekalb  = "https://services2.arcgis.com/IxVN2oUE9EYLSnPE/arcgis/rest/services/"
	atlanta = "https://services5.arcgis.com/5RxyIIJ9boPdptdo/arcgis/rest/services/"
)

func arcgis(address string, params url.Values) (*jsonfmt.Dict, error) {
	client := http.Client{Timeout: 2 * time.Minute}
	var body []byte
	var err error
	for attempt := range 3 {
		time.Sleep(time.Duration(attempt) * time.Second)
		var response *http.Response
		if response, err = client.PostForm(address, params); err != nil {
			continue
		}
		body, err = io.ReadAll(response.Body)
		response.Body.Close()
		if err == nil && response.StatusCode != http.StatusOK {
			err = errors.New(response.Status + ": " + address)
		}
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	value, err := jsonfmt.Unmarshal(body)
	if err != nil {
		return nil, err
	}
	result, ok := value.(*jsonfmt.Dict)
	if !ok || result.Has("error") {
		return nil, errors.New("query failed: " + address)
	}
	return result, nil
}

func cache(path string, load func() (any, error)) (any, error) {
	if _, err := os.Stat(path); err != nil {
		value, err := load()
		if err != nil {
			return nil, err
		}
		data, err := jsonfmt.Marshal(value, jsonfmt.Default)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return nil, err
		}
	}
	return jsonfmt.ReadFile(path)
}

func layer(directory, service, name, key, fields string) ([]*jsonfmt.Dict, error) {
	value, err := cache(filepath.Join(directory, name), func() (any, error) {
		address := dekalb + service + "/query"
		count, err := arcgis(address, url.Values{"where": {"1=1"}, "returnCountOnly": {"true"}, "f": {"json"}})
		if err != nil {
			return nil, err
		}
		total, err := number(count.Get("count"))
		if err != nil {
			return nil, err
		}
		var rows []any
		for len(rows) < int(total) {
			page, err := arcgis(address, url.Values{"where": {"1=1"}, "outFields": {fields}, "orderByFields": {key},
				"returnGeometry": {"false"}, "resultOffset": {strconv.Itoa(len(rows))}, "resultRecordCount": {"1000"}, "f": {"json"}})
			if err != nil {
				return nil, err
			}
			features, _ := page.Get("features").([]any)
			if len(features) == 0 {
				return nil, errors.New("incomplete " + name)
			}
			for _, f := range features {
				record, ok := f.(*jsonfmt.Dict)
				if !ok {
					return nil, errors.New("bad page in " + name)
				}
				rows = append(rows, record.Get("attributes"))
			}
		}
		return rows, nil
	})
	if err != nil {
		return nil, err
	}
	list, ok := value.([]any)
	if !ok {
		return nil, errors.New("unexpected " + name)
	}
	rows := make([]*jsonfmt.Dict, len(list))
	for i, item := range list {
		if rows[i], ok = item.(*jsonfmt.Dict); !ok {
			return nil, errors.New("unexpected " + name)
		}
	}
	return rows, nil
}

// Atlanta summarizes one- and two-family sales from DeKalb County inside Atlanta.
// Fulton County, which holds most of the city, publishes no open sales with
// living area, so its neighborhoods stay without data.
func (b Builder) Atlanta(directory string) error {
	const first, last = 2000, lastYear
	if err := b.external(directory); err != nil {
		return err
	}
	boundaries := filepath.Join(directory, "nsa.geojson")
	if _, err := cache(boundaries, func() (any, error) {
		return arcgis(atlanta+"Official_Neighborhood_Statistical_Areas/FeatureServer/0/query",
			url.Values{"where": {"1=1"}, "outFields": {"GEOID,NAME"}, "outSR": {"4326"}, "f": {"geojson"}})
	}); err != nil {
		return err
	}
	features, err := ReadFeatures(boundaries, nil)
	if err != nil {
		return err
	}
	var shapes []Area
	for _, f := range features {
		shapes = append(shapes, Area{"atl-" + f.Text("GEOID"), f.Text("NAME"), f.Shape})
	}
	areas, err := NewAreas(shapes, 103)
	if err != nil {
		return err
	}
	points, err := layer(directory, "TaxParcelsOD/FeatureServer/0", "atl-points.json", "OBJECTID", "PARCELID,Lat,Longitude")
	if err != nil {
		return err
	}
	parcels := map[string]string{}
	for _, row := range points {
		lat, lon := jsonfmt.Float(row.Get("Lat")), jsonfmt.Float(row.Get("Longitude"))
		if lat != 0 && lon != 0 {
			if area := areas.Locate(lon, lat); area != "" {
				parcels[jsonfmt.Text(row.Get("PARCELID"))] = area
			}
		}
	}
	joined, err := layer(directory, "PARCEL_TAX_JOIN/FeatureServer/0", "atl-homes.json", "OBJECTID", "PARCELID,SFLA,YRBLT,Land_use_code")
	if err != nil {
		return err
	}
	type home struct{ sqft, built float64 }
	homes := map[string]home{}
	for _, row := range joined {
		// 101 and 102 are one and two family houses, 107 townhouses. Condominiums are 106.
		code := jsonfmt.Text(row.Get("Land_use_code"))
		if sqft := jsonfmt.Float(row.Get("SFLA")); sqft != 0 && (code == "101" || code == "102" || code == "107") {
			homes[jsonfmt.Text(row.Get("PARCELID"))] = home{sqft, jsonfmt.Float(row.Get("YRBLT"))}
		}
	}
	sales, err := layer(directory, "TYLER_SALES/FeatureServer/3", "atl-sales.json", "ESRI_OID", "PARID,PRICE,SALEDT,SALEVAL,SALETYPE,NOPAR")
	if err != nil {
		return err
	}
	cpi, err := store.CPI(b.Root, "us")
	if err != nil {
		return err
	}
	type key struct {
		parcel string
		date   int64
		price  float64
	}
	counts := map[int]int{}
	seen := map[key]bool{}
	for _, row := range sales {
		// Code 0 is the county's "Valid Sale FMV".
		if row.Get("SALEVAL") != "0" || row.Get("SALETYPE") == "V" || jsonfmt.Float(row.Get("NOPAR")) > 1 || row.Get("SALEDT") == nil {
			continue
		}
		stamp := int64(jsonfmt.Float(row.Get("SALEDT")))
		date := time.UnixMilli(stamp).UTC()
		k := key{jsonfmt.Text(row.Get("PARID")), stamp, jsonfmt.Float(row.Get("PRICE"))}
		if date.Year() < first || date.Year() > last || date.Month() > 8 || seen[k] {
			continue
		}
		seen[k] = true
		area := parcels[k.parcel]
		house, ok := homes[k.parcel]
		if area == "" || !ok {
			continue
		}
		price := k.price
		// The floor is below the NYC one because valid south DeKalb sales after 2009 were that cheap.
		if house.sqft >= 500 && house.sqft <= 8000 && price >= 10000 && house.built <= float64(date.Year()) &&
			price/house.sqft >= 15 && price/house.sqft <= 5000 {
			then, found := cpi[date.Year()*100+int(date.Month())]
			if !found {
				return fmt.Errorf("no price index for %s", date.Format("2006-01"))
			}
			areas.Add(area, date.Year(), Sale{price / house.sqft * cpi[store.BaseMonth] / then, house.sqft})
			counts[date.Year()]++
		}
	}
	fmt.Println(counts)
	for year := first; year <= last; year++ {
		if counts[year] < MinRecords {
			return errors.New("check parcel joins and validity codes")
		}
	}
	return areas.Write(filepath.Join(b.Dest, "atl.json"), 1200, 2500)
}
