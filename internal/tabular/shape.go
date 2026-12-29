package tabular

import (
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"unicode/utf8"
)

// DBF returns the records of a dBASE table as trimmed text keyed by field name.
// Fields lists the names in file order. Deleted records are kept, so indexes
// stay aligned with the shapes.
func DBF(data []byte, latin1 bool) (fields []string, records []map[string]string, err error) {
	if len(data) < 32 {
		return nil, nil, errors.New("short DBF")
	}
	count := int(le.Uint32(data[4:]))
	header, size := int(le.Uint16(data[8:])), int(le.Uint16(data[10:]))
	var widths []int
	for at := 32; at+32 <= header && data[at] != 0x0d; at += 32 {
		name, _, _ := strings.Cut(string(data[at:at+11]), "\x00")
		fields = append(fields, name)
		widths = append(widths, int(data[at+16]))
	}
	if header+count*size > len(data) {
		return nil, nil, errors.New("truncated DBF")
	}
	records = make([]map[string]string, count)
	for i := range records {
		at := header + i*size + 1
		records[i] = make(map[string]string, len(fields))
		for j, name := range fields {
			raw := data[at : at+widths[j]]
			at += widths[j]
			value := string(raw)
			if latin1 || !utf8.Valid(raw) {
				value = Latin1(raw)
			}
			records[i][name] = strings.TrimSpace(strings.TrimRight(value, "\x00"))
		}
	}
	return fields, records, nil
}

func Latin1(data []byte) string {
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes)
}

type Shape struct {
	BBox  [4]float64
	Rings [][][2]float64
}

func SHP(data []byte) (shapes []Shape, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("malformed shapefile")
		}
	}()
	float := func(at int) float64 { return math.Float64frombits(le.Uint64(data[at:])) }
	for at := 100; at+8 <= len(data); {
		length := int(binary.BigEndian.Uint32(data[at+4:])) * 2
		body := at + 8
		at = body + length
		var s Shape
		switch kind := le.Uint32(data[body:]); kind {
		case 0:
		case 5, 15, 25:
			for i := range 4 {
				s.BBox[i] = float(body + 4 + 8*i)
			}
			parts, points := int(le.Uint32(data[body+36:])), int(le.Uint32(data[body+40:]))
			start := body + 44 + 4*parts
			for p := range parts {
				from := int(le.Uint32(data[body+44+4*p:]))
				to := points
				if p+1 < parts {
					to = int(le.Uint32(data[body+48+4*p:]))
				}
				ring := make([][2]float64, 0, to-from)
				for i := from; i < to; i++ {
					ring = append(ring, [2]float64{float(start + 16*i), float(start + 16*i + 8)})
				}
				s.Rings = append(s.Rings, ring)
			}
		default:
			return nil, errors.New("only polygon shapefiles are supported")
		}
		shapes = append(shapes, s)
	}
	return shapes, nil
}
