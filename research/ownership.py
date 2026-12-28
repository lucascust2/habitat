"""Counterfactual illustrations. No observed bidder identities or individual applications."""


def monthly_factor(annual_pct, currency):
    """Monthly payment per unit borrowed, 360 fixed payments."""
    if annual_pct == 0:
        return 1 / 360
    monthly = ((1 + annual_pct / 100) ** (1 / 12) - 1
               if currency == "BRL" else annual_pct / 1200)
    return monthly / (1 - (1 + monthly) ** -360)


def auction(reference, last_bid_pct, limit):
    """Illustrative uniform price for 100 identical, completed units. No reserve."""
    if not 0 < last_bid_pct < 100 or not 0 <= limit <= 60:
        raise ValueError("Check the bid range and investor limit")
    residents = [(reference * (1 + (40 - rank) / 200), "owner") for rank in range(1, 41)]
    residents += [(reference * (1 - rank / 60 * (1 - last_bid_pct / 100)), "owner")
                  for rank in range(1, 61)]
    investors = [(1.10 * reference, "investor")] * 60
    winners = sorted(residents + investors[:limit], reverse=True)[:100]
    price = winners[-1][0]
    owners = sum(kind == "owner" for _, kind in winners)
    return owners, 100 - owners, price, 100 * (price / reference - 1)


def scenarios(db):
    cases = [
        ("São Paulo", "BRL", "asking_sale", 60, "br_pay", 2, "br_rate", "BR"),
        ("Belo Horizonte", "BRL", "asking_sale", 60, "br_pay", 2, "br_rate", "BR"),
        ("US", "USD", "new_home", 1, "us_income", 1/12, "us_rate", "US")
    ]
    for area, currency, homes, size, pay, earners, rate, country in cases:
        samples = db.execute("""
            SELECT p.ym/100,p.value,i.value,r.value FROM observations p
            JOIN observations i ON i.area=p.area AND i.ym=p.ym AND i.measure=?
            JOIN observations r ON r.area=? AND r.ym=p.ym AND r.measure=?
            WHERE p.measure=? AND p.area=? AND p.ym%100=12 AND p.ym<=202512
        """, (pay, country, rate, homes, area))
        for year, per_unit, base_income, pct in samples:
            price, income = size * per_unit, earners * base_income
            factor = monthly_factor(pct, currency)
            payment = price * 0.80 * factor
            db.execute("INSERT INTO affordability VALUES(?,?,?,?,?,?,?,?,?,?)",
                       (area, year, currency, price, income, pct, price * 0.20, payment,
                        100 * payment / income, 0.30 * income / (0.80 * factor)))
            if year == 2025:
                old_rate = db.execute(
                    "SELECT value FROM observations WHERE measure=? AND area=? AND ym=201912",
                    (rate, country)).fetchone()
                for alternative in sorted({pct, old_rate[0] if old_rate else pct}):
                    for cut in (0, 10, 20, 30):
                        reduced = price * (1 - cut / 100)
                        cost = reduced * 0.80 * monthly_factor(alternative, currency)
                        db.execute("INSERT INTO interventions VALUES(?,?,?,?,?,?,?,?)",
                                   (area, year, cut, alternative, reduced, reduced * 0.20,
                                    cost, 100 * cost / income))
    anchor = db.execute("SELECT reference_price FROM affordability WHERE area='São Paulo' AND year=2025")
    reference = anchor.fetchone()[0]
    for last in (97, 85, 70):
        for limit in (60, 20, 0):
            db.execute("INSERT INTO bids VALUES(?,?,?,?,?,?)", (last, limit, *auction(reference, last, limit)))
