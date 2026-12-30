package globe

import "testing"

func TestHouseFloorWithholdsDistortedYears(t *testing.T) {
	sale := Transfer{Year: 2010, Month: 3, Price: 30000, Area: 1000}
	if _, ok, cheap := sale.houseRate(); ok || !cheap {
		t.Fatal("a sale under the floor was not counted as cut")
	}
	areas := &Areas{Groups: map[string]map[int][]Sale{"a": {2010: make([]Sale, 90), 2011: make([]Sale, 90)}}}
	below := cheapSales{{"a", 2010}: 11, {"a", 2011}: 10}
	if below.withhold(areas) != 1 || areas.Groups["a"][2010] != nil || areas.Groups["a"][2011] == nil {
		t.Fatal("expected only the year losing over a tenth of its sales to be withheld")
	}
}

func TestMilwaukeeDates(t *testing.T) {
	for _, text := range []string{"5/14/2026", "2026-05-14", "2026-05"} {
		if year, month := milwaukeeDate(text); year != 2026 || month != 5 {
			t.Fatal(text, year, month)
		}
	}
}
