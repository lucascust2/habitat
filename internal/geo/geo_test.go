package geo

import (
	"math"
	"reflect"
	"testing"
)

func square(x, y, side float64) Ring {
	return Ring{{x, y}, {x, y + side}, {x + side, y + side}, {x + side, y}, {x, y}}
}

func TestSetPrecisionSplitsASelfTouchingShell(t *testing.T) {
	ring := Ring{{0, 0}, {0, 4}, {4, 4}, {4, 0}, {2, 0}, {3, 1}, {1, 1}, {2, 0}, {0, 0}}
	got := Multi{{ring}}.SetPrecision(1e-7)
	if len(got) != 1 || len(got[0]) != 2 || math.Abs(got.Area()-15) > 1e-9 {
		t.Fatalf("got %v", got)
	}
}

func TestSimplifiedCoverageKeepsSharedBorders(t *testing.T) {
	border := []Point{{10, 0}, {10.001, 5}, {10, 10}}
	left := Multi{{Ring{{0, 0}, {0, 10}, border[2], border[1], border[0], {0, 0}}}}
	right := Multi{{Ring{border[0], border[1], border[2], {20, 10}, {20, 0}, border[0]}}}
	shapes := []Multi{left, right}
	if err := ValidateCoverage(shapes); err != nil {
		t.Fatal(err)
	}
	got := CoverageSimplify(shapes, 0.5)
	if err := ValidateCoverage(got); err != nil {
		t.Fatal(err)
	}
	if got[0].Area()+got[1].Area() != 200 {
		t.Fatalf("got %v", got)
	}
	if err := ValidateCoverage([]Multi{{{square(0, 0, 2)}}, {{square(1, 1, 2)}}}); err == nil {
		t.Fatal("overlapping areas were accepted")
	}
}

func TestSimplifyDropsFlatVertices(t *testing.T) {
	got := SimplifyLine([]Point{{0, 0}, {1, 0.01}, {2, 0}, {3, 5}}, 0.1)
	if !reflect.DeepEqual(got, []Point{{0, 0}, {2, 0}, {3, 5}}) {
		t.Fatalf("got %v", got)
	}
}

func TestUTMRoundTripAndCentralMeridian(t *testing.T) {
	grid := NewYork()
	if x, y := grid.Forward(-75, 0); math.Abs(x-500000) > 1e-6 || math.Abs(y) > 1e-6 {
		t.Fatal(x, y)
	}
	for _, c := range []struct {
		grid     *UTM
		lon, lat float64
	}{{grid, -73.98, 40.67}, {SaoPaulo(), -46.69, -23.57}} {
		lon, lat := c.grid.Inverse(c.grid.Forward(c.lon, c.lat))
		if math.Abs(lon-c.lon) > 1e-10 || math.Abs(lat-c.lat) > 1e-10 {
			t.Fatal(lon, lat)
		}
	}
}
