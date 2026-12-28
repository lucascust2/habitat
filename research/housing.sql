PRAGMA foreign_keys=ON;
CREATE TABLE inputs (
  file TEXT PRIMARY KEY, sha256 TEXT NOT NULL, url TEXT NOT NULL,
  snapshot TEXT NOT NULL
);
CREATE TABLE series (
  measure TEXT PRIMARY KEY, country TEXT NOT NULL CHECK(country IN ('BR','US')),
  units TEXT NOT NULL, description TEXT NOT NULL, files TEXT NOT NULL
);
CREATE TABLE observations (
  measure TEXT REFERENCES series, area TEXT, ym INTEGER CHECK(ym%100 BETWEEN 1 AND 12),
  value REAL NOT NULL CHECK(value>0), PRIMARY KEY(measure,area,ym)
) WITHOUT ROWID;

-- End-of-quarter CPI for US quarterly indices. Annual income is keyed to December.
CREATE VIEW adjusted AS
SELECT o.*,s.country,s.units,c.value AS cpi,o.value/c.value AS deflated
FROM observations o JOIN series s USING(measure)
LEFT JOIN observations c ON c.measure='cpi_'||lower(s.country)
   AND c.area=s.country AND c.ym=o.ym
WHERE o.measure IN ('sp_long','asking_sale','asking_rent','ivgr','construction',
                    'fhfa','new_home','br_pay','us_income','minimum');
CREATE VIEW growth AS
SELECT b.country,b.measure,b.area,b.ym AS start_ym,e.ym AS end_ym,
       b.value AS initial,e.value AS final,b.units,
       b.value*e.cpi/b.cpi AS inflation_only,
       100*(e.deflated/b.deflated-1) AS real_pct
FROM adjusted b JOIN adjusted e ON e.measure=b.measure AND e.area=b.area
 AND e.ym>b.ym AND e.ym IN (202512,202609,202611);

CREATE TABLE repeats (
  area TEXT, kind TEXT, currency TEXT, built TEXT, first_year INTEGER, through_year INTEGER, last_year INTEGER,
  pairs INTEGER CHECK(pairs>=10), above INTEGER CHECK(above BETWEEN 0 AND pairs),
  median_before REAL, median_inflation_only REAL, median_after REAL,
  median_gap REAL, median_real_pct REAL,
  PRIMARY KEY(area,kind,built,first_year,through_year,last_year)
);
CREATE TABLE lots (
  area TEXT, year INTEGER, currency TEXT, records INTEGER CHECK(records>=10),
  median_m2 REAL, median_reported REAL, reported_dec25 REAL, tax_base_dec25 REAL,
  PRIMARY KEY(area,year)
);
CREATE TABLE lot_groups (
  start_year INTEGER, end_year INTEGER, groups_count INTEGER, groups_higher INTEGER,
  median_price_ratio REAL, median_tax_ratio REAL, PRIMARY KEY(start_year,end_year)
);

-- Scenario only. Subtract operating costs from rent, then assume flat real net rent.
CREATE VIEW rent_scenarios AS
WITH assumptions(real_yield,expense_share) AS (
  VALUES (0.04,0.20),(0.05,0.20),(0.06,0.20),(0.05,0.30)
)
SELECT p.area,p.ym,p.value*60 AS asking_60m2,r.value*60 AS monthly_rent,
       real_yield,expense_share,r.value*60*12*(1-expense_share)/real_yield AS flat_rent_value
FROM observations p JOIN observations r USING(area,ym)
CROSS JOIN assumptions
WHERE p.measure='asking_sale' AND r.measure='asking_rent';

-- All 100 planned units are assumed sold in the baseline. Quantities are hypothetical.
CREATE VIEW allocation AS
WITH cases(investor_units,additional_resident_buyers,unbuilt) AS (
  VALUES (60,0,0),(20,40,0),(20,20,0),(20,20,20),(0,20,40),(0,60,0),(0,-40,100)
)
SELECT investor_units,40+additional_resident_buyers AS owner_units,
       60-investor_units-additional_resident_buyers-unbuilt AS unsold,
       100-unbuilt AS completed
FROM cases;

CREATE VIEW sp_example AS
SELECT g.start_ym,g.end_ym,p.value*60 AS asking_60m2,
       p.value*60/(1+g.real_pct/100) AS inflation_only_60m2,
       p.value*60/((1+g.real_pct/100)*m.value) * c.value / d.value AS old_minimum_wages,
       p.value*60/n.value AS new_minimum_wages
FROM growth g
JOIN observations p ON p.area=g.area AND p.ym=g.end_ym AND p.measure='asking_sale'
JOIN observations m ON m.measure='minimum' AND m.ym=g.start_ym
JOIN observations n ON n.measure='minimum' AND n.ym=g.end_ym
JOIN observations c ON c.measure='cpi_br' AND c.ym=g.start_ym
JOIN observations d ON d.measure='cpi_br' AND d.ym=g.end_ym
WHERE g.measure='sp_long';

CREATE TABLE affordability (
  area TEXT, year INTEGER, currency TEXT, reference_price REAL,
  monthly_income REAL, annual_rate_pct REAL, down_payment REAL,
  principal_interest REAL, payment_pct REAL, max_price_at_30pct REAL,
  PRIMARY KEY(area,year)
);
CREATE VIEW income_benchmark AS
SELECT a.area,a.year AS start_year,b.year AS end_year,a.reference_price AS old_price,
       a.reference_price*b.monthly_income/a.monthly_income AS income_only,
       b.reference_price AS later_price
FROM affordability a JOIN affordability b ON a.area=b.area AND b.year=2025
WHERE a.year<b.year;

CREATE TABLE bids (
  hundredth_family_bid_pct REAL, investor_limit INTEGER, owner_units INTEGER,
  investor_units INTEGER, price_brl REAL, price_change_pct REAL,
  PRIMARY KEY(hundredth_family_bid_pct,investor_limit)
);

CREATE TABLE interventions (
  area TEXT, year INTEGER, price_cut_pct REAL, annual_rate_pct REAL,
  price REAL, down_payment REAL, principal_interest REAL, payment_pct REAL,
  PRIMARY KEY(area,year,price_cut_pct,annual_rate_pct)
);

-- 2025 household survey incomes. US bounds reflect interval-censored income only.
CREATE TABLE renter_access (
  area TEXT, currency TEXT, price_cut_pct REAL, annual_rate_pct REAL, price REAL,
  minimum_monthly_income REAL, share_low_pct REAL, share_high_pct REAL,
  sampled_households INTEGER, missing_income INTEGER,
  PRIMARY KEY(area,price_cut_pct,annual_rate_pct)
);
CREATE TABLE access_target (
  area TEXT, currency TEXT, annual_rate_pct REAL, reach_pct REAL,
  price_low REAL, price_high REAL, PRIMARY KEY(area,annual_rate_pct,reach_pct)
);
