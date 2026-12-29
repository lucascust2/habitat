package housing

import (
	"database/sql"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucascust2/real-estate-speculation/internal/store"
)

func testDB(t *testing.T) *sql.Tx {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.sqlite"), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	schema, err := os.ReadFile("../../research/housing.sql")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tx.Rollback() })
	if _, err := tx.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}
	return tx
}

func close2(a, b float64) bool { return math.Abs(a-b) < 0.005 }

func TestMatchingRejectsAmbiguousKeysAndMissingInflation(t *testing.T) {
	cpi := map[int]float64{201903: 100, 202509: 150}
	early, late := map[homeKey][]deal{}, map[homeKey][]deal{}
	key := func(n int) homeKey { return homeKey{built: 1991, match: string(rune('a' + n))} }
	for n := range 4 {
		early[key(n)] = []deal{{ym: 201903, price: 200}}
		late[key(n)] = []deal{{ym: 202509, price: 420}}
	}
	early[key(0)] = append(early[key(0)], early[key(0)]...)
	late[key(1)] = append(late[key(1)], late[key(1)]...)
	late[key(2)] = []deal{{ym: 202510, price: 420}}
	got := matched(early, late, cpi)
	if len(got) != 1 || got[0].benchmark != 300 || got[0].after != 420 || got[0].gap != 120 || !close2(got[0].pct, 40) {
		t.Fatalf("got %+v", got)
	}
}

func TestCohortsAndSuppression(t *testing.T) {
	db := testDB(t)
	homes := homeYears{}
	for year, price := range map[int]float64{2008: 200, 2025: 300} {
		for i := range 11 {
			built := 1989
			if i == 0 {
				built = 1990
			}
			homes.add(sale{ym: year*100 + 12, price: price, key: homeKey{built, string(rune('a' + i))}})
		}
	}
	if err := summarizeHomes(db, "test", "house", "USD", homes, map[int]float64{200812: 1, 202512: 2}); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query("SELECT built||' '||pairs||' '||median_real_pct FROM repeats WHERE first_year=through_year ORDER BY built")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		got = append(got, s)
	}
	want := []string{"1800-2000 11 -25.0", "1980-1989 10 -25.0", "1980-1999 11 -25.0"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestZoningGroupsRequireThreeInEachPeriod(t *testing.T) {
	first, final := map[int][]plot{}, map[int][]plot{}
	for i := range 12 {
		first[i] = []plot{{10, 8}, {10, 8}, {10, 8}}
		if i < 11 {
			final[i] = []plot{{20, 24}, {20, 24}, {20, 24}}
		}
	}
	final[10] = final[10][:2]
	got, ok := groupRatios(first, final)
	if !ok || got != (groupChange{10, 10, 2, 3}) {
		t.Fatalf("got %+v %v", got, ok)
	}
}

func TestLoanAndRentScenarios(t *testing.T) {
	if !close2(monthlyFactor(0, "USD")*360, 1) || !close2(monthlyFactor(3.74, "USD")*200000, 925.10) {
		t.Fatal(monthlyFactor(3.74, "USD") * 200000)
	}
	db := testDB(t)
	for _, o := range []struct {
		measure, area string
		value         float64
	}{{"asking_sale", "São Paulo", 12000}, {"asking_rent", "São Paulo", 50}, {"br_pay", "São Paulo", 5000}, {"br_rate", "BR", 10.78}} {
		if _, err := db.Exec("INSERT INTO series VALUES(?,'BR','unit','test','fixture')", o.measure); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("INSERT INTO observations VALUES(?,?,202512,?)", o.measure, o.area, o.value); err != nil {
			t.Fatal(err)
		}
	}
	if err := scenarios(db); err != nil {
		t.Fatal(err)
	}
	var price, pay, flat float64
	if err := db.QueryRow("SELECT reference_price,monthly_income FROM affordability").Scan(&price, &pay); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT flat_rent_value FROM rent_scenarios WHERE real_yield=.05 AND expense_share=.2").Scan(&flat); err != nil {
		t.Fatal(err)
	}
	if price != 720000 || pay != 10000 || !close2(flat, 576000) {
		t.Fatal(price, pay, flat)
	}
	var broken int
	if err := db.QueryRow(`SELECT count(*) FROM allocation WHERE investor_units+owner_units+unsold<>completed
		OR min(investor_units,owner_units,unsold)<0`).Scan(&broken); err != nil || broken != 0 {
		t.Fatal(broken, err)
	}
}

func TestOwnerPriorityCanChangeAllocationWithoutABigPriceChange(t *testing.T) {
	for _, c := range []struct {
		last      float64
		limit     int
		owners    int
		investors int
		price     float64
	}{{97, 60, 40, 60, 100}, {97, 20, 80, 20, 98}, {70, 20, 80, 20, 80}} {
		owners, investors, price, _ := auction(100, c.last, c.limit)
		if owners != c.owners || investors != c.investors || !close2(price, c.price) {
			t.Fatal(c, owners, investors, price)
		}
	}
}

func TestRenterIncomeWeightsAndUnknownsWithinBands(t *testing.T) {
	exact := []band{{100, 100, 20}, {500, 500, 70}, {900, 900, 10}}
	if floor, err := incomeFloor(exact, 0.8); err != nil || floor.low != 500 || floor.high != 500 {
		t.Fatal(floor, err)
	}
	if low, high := sufficient(exact, 500); low != 80 || high != 80 {
		t.Fatal(low, high)
	}
	bands := []band{{0, 500, 20}, {500, 1000, 70}, {1000, math.Inf(1), 10}}
	if low, high := sufficient(bands, 750); low != 10 || high != 80 {
		t.Fatal(low, high)
	}
	if floor, err := incomeFloor(bands, 0.9); err != nil || floor.low != 0 || floor.high != 500 {
		t.Fatal(floor, err)
	}
}

func TestPNADSelectsOneReferencePersonAndExcludesOwners(t *testing.T) {
	var lines []string
	for _, c := range [][2]string{{"01", "3"}, {"02", "3"}, {"01", "2"}} {
		row := []byte(strings.Repeat(" ", 3699))
		copy(row[0:], "2025")
		copy(row[7:], "35")
		copy(row[57:], "            1.5")
		copy(row[91:], c[0])
		copy(row[490:], c[1])
		copy(row[665:], "    4000")
		lines = append(lines, string(row))
	}
	got, err := renterHouseholds(strings.NewReader(strings.Join(lines, "\r\n")), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].area != "São Paulo" || got[0].income != 4000 || !slices.Equal(got[0].weights, []float64{1.5}) {
		t.Fatalf("got %+v", got)
	}
}

func TestBrazilianAmountsAndFilters(t *testing.T) {
	if x, err := brNumber("1.275.234,56"); err != nil || x != 1275234.56 {
		t.Fatal(x, err)
	}
	if x, err := brNumber(" - "); err != nil || x != 0 {
		t.Fatal(x, err)
	}
	row := []string{"Rua A  AP 1", "Centro", "1990", "300", "80", "80", "A", "0,1", "AP", "RESIDENCIAL", "250.000,00", "0", "", "01/03/2019"}
	s, ok, err := itbiSale(row)
	if err != nil || !ok || s.kind != "apartment" || s.ym != 201903 || s.price != 250000 || s.key.built != 1990 {
		t.Fatalf("got %+v %v %v", s, ok, err)
	}
}
