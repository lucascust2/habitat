package housing

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/lucascust2/real-estate-speculation/internal/store"
)

func TestGrowthRemovesInflationAcrossCurrencies(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.sqlite"), false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	schema, err := os.ReadFile("../../research/housing.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		ym         int
		price, cpi float64
	}{{198512, 2e-9, 1e-8}, {202609, 40, 100}} {
		for measure, value := range map[string]float64{"sp_long": row.price, "cpi_br": row.cpi} {
			area := "BR"
			if measure == "sp_long" {
				area = "São Paulo"
			}
			if _, err := db.Exec("INSERT OR IGNORE INTO series VALUES(?,'BR','unit','test','fixture')", measure); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec("INSERT INTO observations VALUES(?,?,?,?)", measure, area, row.ym, value); err != nil {
				t.Fatal(err)
			}
		}
	}
	var benchmark, change float64
	if err := db.QueryRow("SELECT inflation_only,real_pct FROM growth").Scan(&benchmark, &change); err != nil {
		t.Fatal(err)
	}
	if math.Abs(benchmark-20) > 1e-9 || math.Abs(change-100) > 1e-9 {
		t.Fatalf("got %v %v", benchmark, change)
	}
}

func TestLinkRejectsIncompatibleSeries(t *testing.T) {
	old := map[int]float64{198512: 1.2e-8, 200812: 72, 200912: 82}
	joined, err := linked(old, map[int]float64{200812: 72, 200912: 82, 202609: 200})
	if err != nil || joined[198512] != old[198512] {
		t.Fatal(joined, err)
	}
	if _, err := linked(old, map[int]float64{200812: 72, 200912: 90}); err == nil {
		t.Fatal("diverging series were linked")
	}
}
