// Package tabular reads the delimited, spreadsheet, DBF and shapefile sources.
package tabular

import (
	"bufio"
	"io"
	"iter"
	"os"
	"strings"
)

// CSV follows Python's default csv dialect. Unlike encoding/csv it keeps line
// endings inside quoted fields, which the source checksums depend on.
func CSV(r io.Reader, sep rune) iter.Seq2[[]string, error] {
	return func(yield func([]string, error) bool) {
		in := bufio.NewReaderSize(r, 1<<16)
		var (
			row                   []string
			field                 strings.Builder
			quoted, started, seen bool
		)
		end := func() {
			row = append(row, field.String())
			field.Reset()
			started = false
		}
		for {
			c, _, err := in.ReadRune()
			if err != nil {
				if err != io.EOF {
					yield(nil, err)
				} else if seen {
					end()
					yield(row, nil)
				}
				return
			}
			switch {
			case quoted:
				if c != '"' {
					field.WriteRune(c)
				} else if next, _ := in.Peek(1); len(next) == 1 && next[0] == '"' {
					in.ReadByte()
					field.WriteByte('"')
				} else {
					quoted = false
				}
				continue
			case c == '"' && !started:
				quoted, started, seen = true, true, true
			case c == sep:
				end()
				seen = true
			case c == '\n' || c == '\r':
				if next, _ := in.Peek(1); c == '\r' && len(next) == 1 && next[0] == '\n' {
					in.ReadByte()
				}
				if seen {
					end()
				}
				if !yield(row, nil) {
					return
				}
				row, seen = nil, false
			default:
				field.WriteRune(c)
				started, seen = true, true
			}
		}
	}
}

func Records(r io.Reader, sep rune) iter.Seq2[map[string]string, error] {
	return func(yield func(map[string]string, error) bool) {
		var header []string
		for row, err := range CSV(r, sep) {
			if err != nil {
				yield(nil, err)
				return
			}
			if header == nil {
				header = row
				if len(header) > 0 {
					header[0] = strings.TrimPrefix(header[0], "\ufeff")
				}
				continue
			}
			if len(row) == 0 {
				continue
			}
			record := make(map[string]string, len(header))
			for i, name := range header {
				if i < len(row) {
					record[name] = row[i]
				}
			}
			if !yield(record, nil) {
				return
			}
		}
	}
}

func ReadRecords(path string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []map[string]string
	for r, err := range Records(f, ',') {
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}
