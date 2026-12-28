-- Read with sqlite3 -readonly -header -column research/housing.sqlite < research/questions.sql
SELECT measure, count(DISTINCT area) AS areas, min(ym) AS first_ym, max(ym) AS last_ym,
       count(*) AS observations FROM observations GROUP BY measure;

-- Through September 2026, the last common quarter.
SELECT area, measure, start_ym, end_ym, round(real_pct,1) AS above_inflation_pct
FROM growth
WHERE end_ym=202609 AND start_ym IN (198012,198512,199012,199512,199912,200812,201512,201912)
  AND (measure IN ('sp_long','ivgr') OR
       (measure='fhfa' AND (area='US' OR area LIKE 'New York-%')))
ORDER BY start_ym,area;

-- November 2026 monetary illustrations. US new construction includes the lot.
SELECT start_ym,round(asking_60m2) AS asking_brl,round(inflation_only_60m2) AS inflation_only_brl,
       round(old_minimum_wages) AS old_wage_months,round(new_minimum_wages) AS new_wage_months
FROM sp_example WHERE start_ym IN (198512,199512,200812,201512,201912) AND end_ym=202611;
SELECT start_ym,initial,round(inflation_only) AS inflation_only_usd, final,round(real_pct,1) AS real_pct
FROM growth WHERE measure='new_home' AND start_ym IN (198512,199512,200812,201512,201912) AND end_ym=202611;

-- One unique matching record per window. End year 2026 covers January to November.
SELECT area,kind,built,first_year,through_year,last_year,pairs,currency,
       round(median_gap) AS typical_gap,round(median_real_pct,1) AS real_pct
FROM repeats WHERE first_year=2008 AND through_year=2012
  AND built IN ('1980-1989','1990-1999','1980-1999') AND last_year=2026
ORDER BY area,kind,built;
SELECT area,year,records,currency,round(median_m2) AS lot_m2,round(reported_dec25) AS real_price,
       round(tax_base_dec25) AS real_tax_base FROM lots WHERE year IN (2008,2015,2019,2025,2026)
ORDER BY area,year;
SELECT * FROM lot_groups WHERE start_year IN (2008,2015,2019) ORDER BY start_year,end_year;

-- Historical and hypothetical paths. No causal estimate of speculation.
SELECT * FROM income_benchmark WHERE start_year IN (1995,2015,2019);
SELECT * FROM rent_scenarios WHERE area='São Paulo' AND ym=202609;
SELECT * FROM affordability WHERE year IN (1985,1995,2019,2025) ORDER BY area,year;
SELECT * FROM interventions WHERE area IN ('São Paulo','US') ORDER BY area,annual_rate_pct,price_cut_pct;
SELECT * FROM allocation;
SELECT * FROM bids ORDER BY hundredth_family_bid_pct DESC,investor_limit DESC;

-- 2025 renter incomes, assuming the deposit is available.
SELECT area,price_cut_pct,annual_rate_pct, round(minimum_monthly_income) AS income_needed,
       round(share_low_pct,1) AS low_pct,round(share_high_pct,1) AS high_pct
FROM renter_access ORDER BY area,annual_rate_pct DESC,price_cut_pct;
SELECT area,annual_rate_pct,reach_pct,round(price_low) AS price_low,round(price_high) AS price_high
FROM access_target ORDER BY area,annual_rate_pct DESC,reach_pct;
