package city

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestConstructionExceptionAndDecadeBoundary(t *testing.T) {
	for _, c := range []struct {
		start, end, built int
		want              bool
	}{{2016, 2026, 1980, true}, {2017, 2026, 2016, false}, {2025, 2026, 2024, true}, {2026, 2026, 2024, false}, {2024, 2026, 2025, false}} {
		if Eligible(c.start, c.end, c.built) != c.want {
			t.Errorf("%+v", c)
		}
	}
}

func TestJointDeedsCountOnceAndOnlyForEligibleCategories(t *testing.T) {
	folder := t.TempDir()
	for _, y := range []int{2015, 2016, 2024, 2025, 2026} {
		for prefix, ids := range map[string]string{"deeds": "aabbcde", "legal": "abcdff", "llc": "abcef"} {
			write(t, filepath.Join(folder, fmt.Sprintf("%s%d.csv", prefix, y)), "document_id\n"+strings.Join(strings.Split(ids, ""), "\n"))
		}
		write(t, filepath.Join(folder, fmt.Sprintf("corporate%d.csv", y)), "document_id,entity\na,A\na,B\nb,A\nb,B\nc,C\nf,C\n")
	}
	result, err := BusinessDeeds(folder)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := jsonfmt.Marshal([]any{result.Get("2016"), result.Get("2025")}, jsonfmt.CompactASCII)
	if string(got) != "[[3,4,2,0],[3,4]]" {
		t.Fatalf("got %s", got)
	}
}

func TestTruncatedPagesCannotPass(t *testing.T) {
	folder := t.TempDir()
	write(t, filepath.Join(folder, "page.csv"), "id\n1\n2\n")
	if _, err := Read(folder, "page.csv", 2); err == nil {
		t.Fatal("a page at its limit was accepted")
	}
}

func TestNearestMatchesExhaustiveSearch(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	point := func() vector4 {
		return vector4{float64(random.IntN(20)), float64(random.IntN(20)), random.Float64(), float64(random.IntN(3))}
	}
	points := make([]vector4, 700)
	for i := range points {
		points[i] = point()
	}
	tree := newKDTree(points)
	for range 100 {
		q := point()
		var all []neighbor
		for i, p := range points {
			d := 0.0
			for axis := range p {
				d += float64((p[axis] - q[axis]) * (p[axis] - q[axis]))
			}
			all = append(all, neighbor{d, int32(i)})
		}
		slices.SortFunc(all, func(a, b neighbor) int {
			if nearer(a, b) {
				return -1
			}
			return 1
		})
		if got := tree.nearest(q, 80, nil); !slices.Equal(got, all[:80]) {
			t.Fatalf("neighbors differ for %v", q)
		}
	}
}

func TestComparableNeedsThirtyPeersAndExcludesTheTarget(t *testing.T) {
	parcels := map[string]parcel{}
	var pool []pooled
	for i := range 31 {
		key := fmt.Sprintf("%02d", i)
		parcels[key] = parcel{x: float64(i), built: 1990, size: 100}
		pool = append(pool, pooled{key, 100, float64(1000 + i)})
	}
	if got := comparable("00", parcels, pool); !slices.Equal(got, []int{1016, 1008, 1023, 30}) {
		t.Fatalf("got %v", got)
	}
	if got := comparable("00", parcels, pool[:30]); got != nil {
		t.Fatalf("29 peers gave %v", got)
	}
}
