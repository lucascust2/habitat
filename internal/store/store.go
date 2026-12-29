// Package store opens the SQLite research databases.
package store

import (
	"database/sql"
	"net/url"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// BaseMonth is the month whose money every real price is expressed in.
const BaseMonth = 202608

type Querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

func Open(path string, readOnly bool) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	u := url.URL{Scheme: "file", Path: abs}
	if readOnly {
		u.RawQuery = "mode=ro"
	}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, db.Ping()
}

func Series(db Querier, measure, area string) (map[int]float64, error) {
	rows, err := db.Query("SELECT ym,value FROM observations WHERE measure=? AND (?='' OR area=?)", measure, area, area)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[int]float64{}
	for rows.Next() {
		var ym int
		var value float64
		if err := rows.Scan(&ym, &value); err != nil {
			return nil, err
		}
		result[ym] = value
	}
	return result, rows.Err()
}

func CPI(root, country string) (map[int]float64, error) {
	db, err := Open(filepath.Join(root, "research", "housing.sqlite"), true)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return Series(db, "cpi_"+country, "")
}
