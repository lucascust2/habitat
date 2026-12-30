package globe

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/lucascust2/real-estate-speculation/internal/geo"
	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
)

type Area struct {
	ID, Name string
	Shape    geo.Multi
}

type Areas struct {
	areas []Area
	// overlapping marks official outlines that do not share exact edges.
	overlapping bool
	index       *geo.Index
	Groups      map[string]map[int][]Sale
}

func NewAreas(rows []Area, expected int) (*Areas, error) {
	areas, err := NewLooseAreas(rows, expected)
	if err == nil && areas.overlapping {
		err = errors.New("overlaps or inconsistent edges between areas")
	}
	return areas, err
}

// NewLooseAreas accepts outlines that overlap or leave slivers. A point in two
// of them is left out.
func NewLooseAreas(rows []Area, expected int) (*Areas, error) {
	rows = slices.Clone(rows)
	slices.SortFunc(rows, func(a, b Area) int { return cmp.Compare(a.ID, b.ID) })
	ids := map[string]bool{}
	shapes := make([]geo.Multi, len(rows))
	for i := range rows {
		ids[rows[i].ID] = true
		// Snap tiny discrepancies between adjacent GeoJSON vertices before simplifying.
		rows[i].Shape = rows[i].Shape.SetPrecision(1e-7)
		shapes[i] = rows[i].Shape
	}
	if len(ids) != expected || len(rows) != expected {
		return nil, errors.New("review changes to the boundary inventory")
	}
	return &Areas{areas: rows, overlapping: geo.ValidateCoverage(shapes) != nil, index: geo.NewIndex(shapes),
		Groups: map[string]map[int][]Sale{}}, nil
}

func (a *Areas) Locate(lon, lat float64) string {
	if found := a.index.Containing(geo.Point{lon, lat}); len(found) == 1 {
		return a.areas[found[0]].ID
	}
	return ""
}

func (a *Areas) Add(id string, year int, sale Sale) {
	if a.Groups[id] == nil {
		a.Groups[id] = map[int][]Sale{}
	}
	a.Groups[id][year] = append(a.Groups[id][year], sale)
}

func (a *Areas) Write(path string, low, high float64) error {
	// Simplify the whole coverage together so adjacent borders stay identical.
	shapes := make([]geo.Multi, len(a.areas))
	for i, area := range a.areas {
		shapes[i] = area.Shape
	}
	var drawing []geo.Multi
	if a.overlapping {
		for _, shape := range shapes {
			drawing = append(drawing, geo.CoverageSimplify([]geo.Multi{shape}, 0.000045)[0])
		}
	} else {
		drawing = geo.CoverageSimplify(shapes, 0.000045)
		if err := geo.ValidateCoverage(drawing); err != nil {
			return fmt.Errorf("review simplified geometry: %w", err)
		}
	}
	var result []any
	comparable, records := 0, 0
	for i, area := range a.areas {
		shape := drawing[i]
		largest := shape[0]
		for _, p := range shape[1:] {
			if p.Area() > largest.Area() {
				largest = p
			}
		}
		anchor := largest.PoleOfInaccessibility(0.00005)
		samples := Summarize(a.Groups[area.ID], low, high)
		if samples.Len() < 2 {
			samples = jsonfmt.NewDict()
		} else {
			comparable++
		}
		for _, year := range samples.Keys() {
			records += samples.Get(year).([]any)[1].(int)
		}
		box := shape.Bounds()
		result = append(result, jsonfmt.NewDict(
			"id", area.ID, "name", area.Name,
			"at", []float64{stats.Round(anchor[0], 7), stats.Round(anchor[1], 7)},
			"bbox", []float64{box.MinX, box.MinY, box.MaxX, box.MaxY},
			"polygons", shape, "samples", samples))
	}
	fmt.Println("areas", len(result), "comparable", comparable, "records", records)
	data, err := jsonfmt.Marshal(result, jsonfmt.Compact)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
