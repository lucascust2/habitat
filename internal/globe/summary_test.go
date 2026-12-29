package globe

import (
	"slices"
	"testing"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
)

func repeat(n int, price, size float64) []Sale {
	return slices.Repeat([]Sale{{price, size}}, n)
}

func TestThresholdsApplyToEachYearAndSizeBand(t *testing.T) {
	groups := map[int][]Sale{
		2023: repeat(29, 100, 40),
		2024: append(repeat(29, 100, 40), Sale{200, 91}),
		2025: slices.Concat(repeat(15, 100, 40), repeat(15, 200, 90), repeat(10, 300, 110)),
	}
	got, err := jsonfmt.Marshal(Summarize(groups, 40, 90), jsonfmt.CompactASCII)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"2024":[100.0,30,100.0,100.0],"2025":[200.0,40,100.0,225.0,150.0,30]}`
	if string(got) != want {
		t.Fatalf("got %s", got)
	}
}
