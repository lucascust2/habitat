// Package stats holds the summary statistics the datasets publish.
package stats

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

func Round(x float64, digits int) float64 {
	y, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', digits, 64), 64)
	return y
}

func RoundInt(x float64) int { return int(math.RoundToEven(x)) }

func Median(values []float64) float64 {
	s := slices.Sorted(slices.Values(values))
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

func Quantiles(values []float64, n int, inclusive bool) []float64 {
	s := slices.Sorted(slices.Values(values))
	result := make([]float64, 0, n-1)
	for i := 1; i < n; i++ {
		if inclusive {
			j, delta := i*(len(s)-1)/n, i*(len(s)-1)%n
			result = append(result, (s[j]*float64(n-delta)+s[j+1]*float64(delta))/float64(n))
			continue
		}
		m := len(s) + 1
		j := min(max(i*m/n, 1), len(s)-1)
		delta := i*m - j*n
		result = append(result, (s[j-1]*float64(n-delta)+s[j]*float64(delta))/float64(n))
	}
	return result
}

func Float(text string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(text), 64)
}

var currency = strings.NewReplacer(",", "", "$", "")

// Amount parses a price or area such as "$1,200", and is zero when it cannot.
func Amount(text string) float64 {
	x, err := Float(currency.Replace(text))
	if err != nil {
		return 0
	}
	return x
}

// MedianWithout is the median of the sorted values after dropping one that equals skip.
func MedianWithout(sorted []float64, skip float64) float64 {
	at, _ := slices.BinarySearch(sorted, skip)
	value := func(i int) float64 {
		if i >= at {
			i++
		}
		return sorted[i]
	}
	n := len(sorted) - 1
	if n%2 == 1 {
		return value(n / 2)
	}
	return (value(n/2-1) + value(n/2)) / 2
}

func MedianLow(values []int) int {
	s := slices.Sorted(slices.Values(values))
	return s[(len(s)-1)/2]
}
