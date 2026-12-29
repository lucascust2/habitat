package tabular

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/stats"
)

func Text(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return jsonfmt.Repr(x)
	case bool:
		return strings.ToUpper(strconv.FormatBool(x)[:1]) + strconv.FormatBool(x)[1:]
	case time.Time:
		return x.Format("2006-01-02 15:04:05")
	}
	return fmt.Sprint(v)
}

func Number(v any) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

func Empty(v any) bool {
	n, ok := Number(v)
	return v == nil || v == "" || ok && n == 0
}

func Float(v any) (float64, error) {
	if Empty(v) {
		return 0, nil
	}
	if n, ok := Number(v); ok {
		return n, nil
	}
	if s, ok := v.(string); ok {
		return stats.Float(s)
	}
	return 0, errors.New("not a number: " + Text(v))
}
