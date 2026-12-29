package tabular

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"io"
	"iter"
	"math"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Row holds cells as nil, string, int64, float64, bool or time.Time.
type Row []any

func (r Row) Cell(i int) any {
	if i < len(r) {
		return r[i]
	}
	return nil
}

type Sheet struct {
	Name string
	file *zip.File
	book *Workbook
}

type Workbook struct {
	Sheets []*Sheet

	closer io.Closer
	shared []string
	dates  map[int]bool
	epoch  time.Time
	mac    bool
}

func (w *Workbook) Close() error { return w.closer.Close() }

func Open(file string) (*Workbook, error) {
	archive, err := zip.OpenReader(file)
	if err != nil {
		return nil, err
	}
	w := &Workbook{closer: archive, dates: map[int]bool{}, epoch: time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)}
	if err := w.load(&archive.Reader); err != nil {
		archive.Close()
		return nil, err
	}
	return w, nil
}

func Parse(r io.ReaderAt, size int64) (*Workbook, error) {
	archive, err := zip.NewReader(r, size)
	if err != nil {
		return nil, err
	}
	w := &Workbook{closer: io.NopCloser(nil), dates: map[int]bool{}, epoch: time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)}
	return w, w.load(archive)
}

func decodePart(f *zip.File, v any) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	return xml.NewDecoder(r).Decode(v)
}

type text struct {
	T string `xml:"t"`
	R []struct {
		T string `xml:"t"`
	} `xml:"r"`
}

func (t text) value() string {
	s := t.T
	for _, run := range t.R {
		s += run.T
	}
	return s
}

func (w *Workbook) load(archive *zip.Reader) error {
	files := map[string]*zip.File{}
	for _, f := range archive.File {
		files[f.Name] = f
	}
	var book struct {
		Pr struct {
			Date1904 string `xml:"date1904,attr"`
		} `xml:"workbookPr"`
		Sheets []struct {
			Name string     `xml:"name,attr"`
			Attr []xml.Attr `xml:",any,attr"`
		} `xml:"sheets>sheet"`
	}
	var rels struct {
		Items []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if files["xl/workbook.xml"] == nil || files["xl/_rels/workbook.xml.rels"] == nil {
		return errors.New("not a workbook")
	}
	if err := decodePart(files["xl/workbook.xml"], &book); err != nil {
		return err
	}
	if err := decodePart(files["xl/_rels/workbook.xml.rels"], &rels); err != nil {
		return err
	}
	if book.Pr.Date1904 == "1" || book.Pr.Date1904 == "true" {
		w.mac, w.epoch = true, time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	targets := map[string]string{}
	for _, r := range rels.Items {
		if strings.HasPrefix(r.Target, "/") {
			targets[r.ID] = r.Target[1:]
		} else {
			targets[r.ID] = path.Join("xl", r.Target)
		}
	}
	for _, s := range book.Sheets {
		for _, a := range s.Attr {
			if a.Name.Local == "id" && files[targets[a.Value]] != nil {
				w.Sheets = append(w.Sheets, &Sheet{Name: s.Name, file: files[targets[a.Value]], book: w})
			}
		}
	}
	if f := files["xl/sharedStrings.xml"]; f != nil {
		var table struct {
			Items []text `xml:"si"`
		}
		if err := decodePart(f, &table); err != nil {
			return err
		}
		for _, item := range table.Items {
			w.shared = append(w.shared, item.value())
		}
	}
	if f := files["xl/styles.xml"]; f != nil {
		var styles struct {
			Formats []struct {
				ID   int    `xml:"numFmtId,attr"`
				Code string `xml:"formatCode,attr"`
			} `xml:"numFmts>numFmt"`
			Cells []struct {
				ID int `xml:"numFmtId,attr"`
			} `xml:"cellXfs>xf"`
		}
		if err := decodePart(f, &styles); err != nil {
			return err
		}
		custom := map[int]string{}
		for _, f := range styles.Formats {
			custom[f.ID] = f.Code
		}
		for i, x := range styles.Cells {
			code, ok := custom[x.ID]
			w.dates[i] = ok && isDateFormat(code) || !ok && (x.ID >= 14 && x.ID <= 22 || x.ID >= 45 && x.ID <= 47)
		}
	}
	return nil
}

var formatLiterals = regexp.MustCompile(`"[^"]*"|\\.|\[[^\]]*\]|_.`)

func isDateFormat(code string) bool {
	code, _, _ = strings.Cut(code, ";")
	return strings.ContainsAny(formatLiterals.ReplaceAllString(code, ""), "dmhysDMHYS")
}

func column(ref string) int {
	n := 0
	for _, c := range ref {
		if c < 'A' || c > 'Z' {
			break
		}
		n = n*26 + int(c-'A') + 1
	}
	return n
}

func (w *Workbook) serial(value float64) time.Time {
	day, fraction := math.Modf(value)
	if !w.mac && value > 0 && value < 60 {
		day++
	}
	ms := int64(math.RoundToEven(fraction * 86400 * 1000))
	return w.epoch.AddDate(0, 0, int(day)).Add(time.Duration(ms) * time.Millisecond)
}

type cell struct {
	Ref    string  `xml:"r,attr"`
	Type   string  `xml:"t,attr"`
	Style  int     `xml:"s,attr"`
	Value  *string `xml:"v"`
	Inline *text   `xml:"is"`
}

func (w *Workbook) value(c cell) (any, error) {
	if c.Type == "inlineStr" {
		if c.Inline == nil {
			return nil, nil
		}
		return c.Inline.value(), nil
	}
	if c.Value == nil || *c.Value == "" {
		return nil, nil
	}
	v := *c.Value
	switch c.Type {
	case "s":
		i, err := strconv.Atoi(v)
		if err != nil || i < 0 || i >= len(w.shared) {
			return nil, errors.New("bad shared string " + v)
		}
		return w.shared[i], nil
	case "str", "e":
		return v, nil
	case "b":
		return v == "1", nil
	case "d":
		for _, layout := range []string{"2006-01-02T15:04:05.999", "2006-01-02"} {
			if t, err := time.Parse(layout, strings.TrimSuffix(v, "Z")); err == nil {
				return t, nil
			}
		}
		return v, nil
	}
	if !w.dates[c.Style] && !strings.ContainsAny(v, ".eE") {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n, nil
		}
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return nil, err
	}
	if w.dates[c.Style] {
		return w.serial(f), nil
	}
	return f, nil
}

func (s *Sheet) Rows() iter.Seq2[Row, error] {
	return func(yield func(Row, error) bool) {
		r, err := s.file.Open()
		if err != nil {
			yield(nil, err)
			return
		}
		defer r.Close()
		dec := xml.NewDecoder(r)
		width, next := 0, 1
		for {
			token, err := dec.Token()
			if err == io.EOF {
				return
			}
			if err != nil {
				yield(nil, err)
				return
			}
			start, ok := token.(xml.StartElement)
			if !ok {
				continue
			}
			switch start.Name.Local {
			case "dimension":
				for _, a := range start.Attr {
					if _, last, ok := strings.Cut(a.Value, ":"); a.Name.Local == "ref" && ok {
						width = column(last)
					}
				}
			case "row":
				var data struct {
					Number int    `xml:"r,attr"`
					Cells  []cell `xml:"c"`
				}
				if err := dec.DecodeElement(&data, &start); err != nil {
					yield(nil, err)
					return
				}
				if data.Number == 0 {
					data.Number = next
				}
				for ; next < data.Number; next++ {
					if !yield(make(Row, width), nil) {
						return
					}
				}
				row := make(Row, width)
				position := 0
				for _, c := range data.Cells {
					if position = position + 1; c.Ref != "" {
						position = column(c.Ref)
					}
					value, err := s.book.value(c)
					if err != nil {
						yield(nil, err)
						return
					}
					for len(row) < position {
						row = append(row, nil)
					}
					row[position-1] = value
				}
				next++
				if !yield(row, nil) {
					return
				}
			}
		}
	}
}

func (s *Sheet) All() ([]Row, error) {
	var rows []Row
	for row, err := range s.Rows() {
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}
