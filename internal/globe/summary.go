// Package globe builds the aggregate atlas shown by the globe app.
package globe

import (
	"maps"
	"slices"
	"strconv"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
)

const MinRecords = 30

type Sale struct{ Price, Size float64 }

func Summarize(groups map[int][]Sale, low, high float64) *jsonfmt.Dict {
	samples := jsonfmt.NewDict()
	for _, year := range slices.Sorted(maps.Keys(groups)) {
		records := groups[year]
		if len(records) < MinRecords {
			continue
		}
		var rates, comparable []float64
		for _, r := range records {
			rates = append(rates, r.Price)
			if low <= r.Size && r.Size <= high {
				comparable = append(comparable, r.Price)
			}
		}
		q := stats.Quantiles(rates, 4, true)
		row := []any{stats.Round(q[1], 2), len(records), stats.Round(q[0], 2), stats.Round(q[2], 2)}
		if len(comparable) >= MinRecords {
			row = append(row, stats.Round(stats.Median(comparable), 2), len(comparable))
		}
		samples.Set(strconv.Itoa(year), row)
	}
	return samples
}
