package globe

import (
	"errors"
	"path/filepath"

	"github.com/lucascust2/real-estate-speculation/internal/geo"
	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
)

func roofLocator(path string) (func([]geo.Point) string, error) {
	value, err := jsonfmt.ReadFile(path)
	if err != nil {
		return nil, err
	}
	list, ok := value.([]any)
	if !ok {
		return nil, errors.New("unexpected areas file: " + path)
	}
	var ids []string
	var shapes []geo.Multi
	for _, item := range list {
		r, ok := item.(*jsonfmt.Dict)
		if !ok {
			return nil, errors.New("unexpected areas file: " + path)
		}
		shape, err := geo.Decode("MultiPolygon", r.Get("polygons"))
		if err != nil {
			return nil, err
		}
		id, _ := r.Get("id").(string)
		ids, shapes = append(ids, id), append(shapes, shape)
	}
	index := geo.NewIndex(shapes)
	return func(coordinates []geo.Point) string {
		ring := append(geo.Ring{}, coordinates...)
		if ring[0] != ring[len(ring)-1] {
			ring = append(ring, ring[0])
		}
		point := geo.Multi{{ring}}.Centroid()
		if found := index.Containing(point); len(found) == 1 {
			return ids[found[0]]
		}
		return ""
	}, nil
}

// Footprint is one building of the two dated samples, in metres around the
// sample centre with y pointing south.
type Footprint struct {
	Height, Year, Match any
	Ring                []float64
	Home                bool
}

type Sample struct {
	Name, areas      string
	Lon, Lat, Radius float64
	Grid             *geo.UTM
}

func Samples() []Sample {
	return []Sample{
		{"pinheiros", "sp.json", -46.688, -23.566, 1020, geo.SaoPaulo()},
		{"brooklyn", "ny.json", -73.9795, 40.6715, 630, geo.NewYork()},
	}
}

func footprintPath(root, name string) string {
	return filepath.Join(root, "research", "footprints", name+".json")
}

func ReadFootprints(root, name string) ([]Footprint, error) {
	value, err := jsonfmt.ReadFile(footprintPath(root, name))
	if err != nil {
		return nil, err
	}
	list, ok := value.([]any)
	if !ok {
		return nil, errors.New("unexpected footprints: " + name)
	}
	result := make([]Footprint, len(list))
	for i, item := range list {
		fields, ok := item.([]any)
		if !ok || len(fields) != 5 {
			return nil, errors.New("unexpected building in " + name)
		}
		ring, ok := fields[3].([]any)
		if !ok {
			return nil, errors.New("unexpected building ring in " + name)
		}
		f := Footprint{Height: fields[0], Year: fields[1], Match: jsonfmt.Float(fields[2]), Home: jsonfmt.Float(fields[4]) != 0}
		for _, v := range ring {
			f.Ring = append(f.Ring, jsonfmt.Float(v))
		}
		result[i] = f
	}
	return result, nil
}

func (b Builder) Roofs() error {
	for _, place := range Samples() {
		buildings, err := ReadFootprints(b.Root, place.Name)
		if err != nil {
			return err
		}
		u, v := place.Grid.Forward(place.Lon, place.Lat)
		locate, err := roofLocator(filepath.Join(b.Dest, place.areas))
		if err != nil {
			return err
		}
		var output []any
		for _, building := range buildings {
			var coordinates []geo.Point
			for i := 0; i+1 < len(building.Ring); i += 2 {
				lon, lat := place.Grid.Inverse(u+building.Ring[i], v-building.Ring[i+1])
				coordinates = append(coordinates, geo.Point{stats.Round(lon, 6), stats.Round(lat, 6)})
			}
			area := ""
			if building.Home {
				area = locate(coordinates)
			}
			output = append(output, []any{building.Height, building.Year, area, coordinates})
		}
		if err := b.save(place.Name+".json", output, jsonfmt.CompactASCII); err != nil {
			return err
		}
	}
	return nil
}
