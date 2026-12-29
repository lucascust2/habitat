package housing

import (
	"database/sql"
	"errors"
	"math"
	"slices"
)

// monthlyFactor is the fixed monthly payment per unit borrowed over 360 months.
// Brazilian rates are annual effective, US rates are nominal.
func monthlyFactor(annualPct float64, currency string) float64 {
	if annualPct == 0 {
		return 1.0 / 360
	}
	monthly := annualPct / 1200
	if currency == "BRL" {
		monthly = math.Pow(1+annualPct/100, 1.0/12) - 1
	}
	return monthly / (1 - math.Pow(1+monthly, -360))
}

// auction is an illustrative uniform price for 100 identical completed units.
func auction(reference, lastBidPct float64, limit int) (owners, investors int, price, changePct float64) {
	type bid struct {
		amount float64
		owner  bool
	}
	var bids []bid
	for rank := 1; rank <= 40; rank++ {
		bids = append(bids, bid{reference * (1 + float64(40-rank)/200), true})
	}
	for rank := 1; rank <= 60; rank++ {
		bids = append(bids, bid{reference * (1 - float64(rank)/60*(1-lastBidPct/100)), true})
	}
	for range limit {
		bids = append(bids, bid{1.10 * reference, false})
	}
	slices.SortFunc(bids, func(a, b bid) int {
		switch {
		case a.amount > b.amount || a.amount == b.amount && !a.owner && b.owner:
			return -1
		case a.amount == b.amount && a.owner == b.owner:
			return 0
		}
		return 1
	})
	winners := bids[:100]
	price = winners[99].amount
	for _, w := range winners {
		if w.owner {
			owners++
		}
	}
	return owners, 100 - owners, price, 100 * (price/reference - 1)
}

func scenarios(db *sql.Tx) error {
	cases := []struct {
		area, currency, homes string
		size                  float64
		pay                   string
		earners               float64
		rate, country         string
	}{
		{"São Paulo", "BRL", "asking_sale", 60, "br_pay", 2, "br_rate", "BR"},
		{"Belo Horizonte", "BRL", "asking_sale", 60, "br_pay", 2, "br_rate", "BR"},
		{"US", "USD", "new_home", 1, "us_income", 1.0 / 12, "us_rate", "US"},
	}
	for _, c := range cases {
		type sample struct {
			year                 int
			perUnit, income, pct float64
		}
		rows, err := db.Query(`SELECT p.ym/100,p.value,i.value,r.value FROM observations p
			JOIN observations i ON i.area=p.area AND i.ym=p.ym AND i.measure=?
			JOIN observations r ON r.area=? AND r.ym=p.ym AND r.measure=?
			WHERE p.measure=? AND p.area=? AND p.ym%100=12 AND p.ym<=202512
			ORDER BY p.ym`, c.pay, c.country, c.rate, c.homes, c.area)
		if err != nil {
			return err
		}
		var samples []sample
		for rows.Next() {
			var s sample
			if err := rows.Scan(&s.year, &s.perUnit, &s.income, &s.pct); err != nil {
				return err
			}
			samples = append(samples, s)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for _, s := range samples {
			price, income := c.size*s.perUnit, c.earners*s.income
			factor := monthlyFactor(s.pct, c.currency)
			payment := price * 0.80 * factor
			if _, err := db.Exec("INSERT INTO affordability VALUES(?,?,?,?,?,?,?,?,?,?)",
				c.area, s.year, c.currency, price, income, s.pct, price*0.20, payment,
				100*payment/income, 0.30*income/(0.80*factor)); err != nil {
				return err
			}
			if s.year != 2025 {
				continue
			}
			alternatives := []float64{s.pct}
			var old float64
			err := db.QueryRow("SELECT value FROM observations WHERE measure=? AND area=? AND ym=201912",
				c.rate, c.country).Scan(&old)
			switch {
			case err == nil && old != s.pct:
				alternatives = append(alternatives, old)
				slices.Sort(alternatives)
			case err != nil && !errors.Is(err, sql.ErrNoRows):
				return err
			}
			for _, rate := range alternatives {
				for _, cut := range []float64{0, 10, 20, 30} {
					reduced := price * (1 - cut/100)
					cost := reduced * 0.80 * monthlyFactor(rate, c.currency)
					if _, err := db.Exec("INSERT INTO interventions VALUES(?,?,?,?,?,?,?,?)",
						c.area, s.year, cut, rate, reduced, reduced*0.20, cost, 100*cost/income); err != nil {
						return err
					}
				}
			}
		}
	}
	var reference float64
	if err := db.QueryRow("SELECT reference_price FROM affordability WHERE area='São Paulo' AND year=2025").Scan(&reference); err != nil {
		return err
	}
	for _, last := range []float64{97, 85, 70} {
		for _, limit := range []int{60, 20, 0} {
			owners, investors, price, change := auction(reference, last, limit)
			if _, err := db.Exec("INSERT INTO bids VALUES(?,?,?,?,?,?)", last, limit, owners, investors, price, change); err != nil {
				return err
			}
		}
	}
	return nil
}
